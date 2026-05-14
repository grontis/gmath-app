import { computed, inject } from '@angular/core';
import { HttpClient, HttpErrorResponse } from '@angular/common/http';
import { signalStore, withState, withComputed, withMethods, withHooks, patchState } from '@ngrx/signals';
import { Lesson } from '../models/lesson.model';
import { environment } from '../../../environments/environment';

export interface LessonsState {
  lessons: Lesson[];
  selectedLessonId: string | null;
  loading: boolean;
  error: string | null;
}

export const LessonsStore = signalStore(
  { providedIn: 'root' },
  withState<LessonsState>({
    lessons: [],
    selectedLessonId: null,
    loading: false,
    error: null,
  }),
  withComputed((store) => ({
    selectedLesson: computed(() =>
      store.lessons().find((l) => l.id === store.selectedLessonId()) ?? null,
    ),
  })),
  withMethods((store) => {
    const http = inject(HttpClient);

    return {
      loadLessons(): void {
        patchState(store, { loading: true, error: null });
        http.get<{ lessons: Lesson[] }>(`${environment.apiBaseUrl}/lessons`).subscribe({
          next: (data) => {
            patchState(store, { lessons: data.lessons, loading: false });
          },
          error: (err: HttpErrorResponse) => {
            const message = err.status === 404 ? 'Not found' : 'Failed to load lessons';
            patchState(store, { loading: false, error: message });
          },
        });
      },
      selectLesson(id: string): void {
        patchState(store, { selectedLessonId: id });
      },
    };
  }),
  withHooks({
    onInit(store) {
      store.loadLessons();
    },
  }),
);
