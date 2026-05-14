import { inject } from '@angular/core';
import { HttpClient, HttpErrorResponse } from '@angular/common/http';
import { signalStore, withState, withMethods, patchState } from '@ngrx/signals';
import { Problem } from '../models/problem.model';
import { environment } from '../../../environments/environment';

export interface ProblemsState {
  problems: Record<string, Problem>;
  loading: Record<string, boolean>;
  error: Record<string, string | null>;
}

// NOTE — per-ID computed values:
// withComputed() cannot produce computed signals that accept arguments.
// Components needing a specific problem derive it locally:
//   readonly problem = computed(() => this.problemsStore.problems()[this.problemId]);
// See also: SubmissionStore for the same pattern applied to submissions.
export const ProblemsStore = signalStore(
  { providedIn: 'root' },
  withState<ProblemsState>({
    problems: {},
    loading: {},
    error: {},
  }),
  withMethods((store) => {
    const http = inject(HttpClient);

    return {
      loadProblem(id: string): void {
        // No-op if already cached
        if (store.problems()[id]) return;
        // Mark as loading
        patchState(store, {
          loading: { ...store.loading(), [id]: true },
          error: { ...store.error(), [id]: null },
        });
        http.get<Problem>(`${environment.apiBaseUrl}/problems/${id}`).subscribe({
          next: (problem) => {
            patchState(store, {
              problems: { ...store.problems(), [id]: problem },
              loading: { ...store.loading(), [id]: false },
            });
          },
          error: (err: HttpErrorResponse) => {
            const message =
              err.status === 404
                ? `Problem not found: ${id}`
                : `Failed to load problem: ${id}`;
            patchState(store, {
              loading: { ...store.loading(), [id]: false },
              error: { ...store.error(), [id]: message },
            });
          },
        });
      },
    };
  }),
);
