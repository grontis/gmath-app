import { inject } from '@angular/core';
import { HttpClient, HttpErrorResponse } from '@angular/common/http';
import { signalStore, withState, withMethods, patchState } from '@ngrx/signals';
import { environment } from '../../../environments/environment';

export interface LessonProgress {
  status: 'not_started' | 'in_progress' | 'completed';
  lastScore: number | null;
  completedAt: string | null;
}

export interface ProgressState {
  progress: Record<string, LessonProgress>;
  error: string | null;
}

export const ProgressStore = signalStore(
  { providedIn: 'root' },
  withState<ProgressState>({
    progress: {} as Record<string, LessonProgress>,
    error: null,
  }),
  withMethods((store) => {
    const http = inject(HttpClient);

    return {
      load(lessonId: string): void {
        http.get<LessonProgress>(`${environment.apiBaseUrl}/progress/${lessonId}`).subscribe({
          next: (data) => {
            patchState(store, {
              progress: { ...store.progress(), [lessonId]: data },
              error: null,
            });
          },
          error: (err: HttpErrorResponse) => {
            if (err.status === 404) {
              // First visit — initialize to not_started
              patchState(store, {
                progress: {
                  ...store.progress(),
                  [lessonId]: { status: 'not_started', lastScore: null, completedAt: null },
                },
                error: null,
              });
            } else {
              patchState(store, { error: `Failed to load progress for lesson: ${lessonId}` });
            }
          },
        });
      },

      update(lessonId: string, data: LessonProgress): void {
        const body: Record<string, unknown> = {
          status: data.status,
          lastScore: data.lastScore,
        };
        if (data.completedAt) {
          body['completedAt'] = data.completedAt;
        }
        http
          .put<LessonProgress>(`${environment.apiBaseUrl}/progress/${lessonId}`, body)
          .subscribe({
            next: (updated) => {
              patchState(store, {
                progress: { ...store.progress(), [lessonId]: updated },
                error: null,
              });
            },
            error: () => {
              patchState(store, { error: `Failed to update progress for lesson: ${lessonId}` });
            },
          });
      },

      recordVerdict(lessonId: string | null, _problemId: string, score: number): void {
        // lessonId is null when problem is accessed standalone — skip progress update
        if (!lessonId) return;
        const current = store.progress()[lessonId] ?? {
          status: 'not_started' as const,
          lastScore: null,
          completedAt: null,
        };
        // score >= 1.0 marks the lesson as completed; anything lower is in_progress
        const newStatus = score >= 1.0 ? ('completed' as const) : ('in_progress' as const);
        const newProgress: LessonProgress = {
          status: newStatus,
          lastScore: score,
          completedAt: newStatus === 'completed' ? new Date().toISOString() : null,
        };
        patchState(store, {
          progress: {
            ...store.progress(),
            [lessonId]: newProgress,
          },
        });
        // Persist the updated progress to the API
        this.update(lessonId, newProgress);
      },
    };
  }),
);
