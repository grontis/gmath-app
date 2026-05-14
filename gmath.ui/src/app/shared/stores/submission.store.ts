import { inject } from '@angular/core';
import { signalStore, withState, withMethods, patchState } from '@ngrx/signals';
import { SubmissionState } from '../models/submission.model';
import { GRADER_SERVICE_TOKEN, GradeSubmission } from '../../core/grader.service';
import { TRANSCRIPTION_SERVICE_TOKEN } from '../../core/transcription.service';

// NOTE — per-ID reactive access:
// withComputed() cannot produce computed signals that accept arguments.
// Components needing a specific submission state derive it locally:
//   readonly submission = computed(() =>
//     this.submissionStore.submissions()[this.problemId] ?? INITIAL_SUBMISSION
//   );
// See also: ProblemsStore for the same pattern applied to problems.

const INITIAL_SUBMISSION: SubmissionState = {
  status: 'idle',
  transcription: null,
  verdict: null,
  feedback: null,
};

export const SubmissionStore = signalStore(
  { providedIn: 'root' },
  withState({ submissions: {} as Record<string, SubmissionState> }),
  withMethods((store) => {
    const graderService = inject(GRADER_SERVICE_TOKEN);
    const transcriptionService = inject(TRANSCRIPTION_SERVICE_TOKEN);

    return {
      initSubmission(problemId: string): void {
        // No-op if already initialized
        if (store.submissions()[problemId]) return;
        patchState(store, {
          submissions: { ...store.submissions(), [problemId]: { ...INITIAL_SUBMISSION } },
        });
      },

      submitAnswer(problemId: string, submission: GradeSubmission): void {
        const current = store.submissions()[problemId];
        // Guard: no-op if already grading or not yet initialized
        if (!current || current.status === 'grading') return;
        patchState(store, {
          submissions: {
            ...store.submissions(),
            [problemId]: { ...current, status: 'grading', verdict: null, feedback: null },
          },
        });
        graderService.grade(problemId, submission).subscribe({
          next: (result) => {
            patchState(store, {
              submissions: {
                ...store.submissions(),
                [problemId]: {
                  ...store.submissions()[problemId],
                  status: 'graded',
                  verdict: result.verdict,
                  feedback: result.feedback.blocks,
                },
              },
            });
          },
          error: () => {
            patchState(store, {
              submissions: {
                ...store.submissions(),
                [problemId]: {
                  ...store.submissions()[problemId],
                  status: 'error',
                },
              },
            });
          },
        });
      },

      uploadImage(problemId: string, file: File): void {
        const current = store.submissions()[problemId];
        if (!current) return;
        patchState(store, {
          submissions: {
            ...store.submissions(),
            [problemId]: { ...current, status: 'awaiting_transcription' },
          },
        });
        transcriptionService.transcribe(problemId, file).subscribe({
          next: (result) => {
            patchState(store, {
              submissions: {
                ...store.submissions(),
                [problemId]: {
                  ...store.submissions()[problemId],
                  status: 'transcription_ready',
                  transcription: result,
                },
              },
            });
          },
          error: () => {
            patchState(store, {
              submissions: {
                ...store.submissions(),
                [problemId]: {
                  ...store.submissions()[problemId],
                  status: 'error',
                },
              },
            });
          },
        });
      },

      confirmTranscription(problemId: string, editedLatex: string): void {
        const current = store.submissions()[problemId];
        // Guard: only proceed if status is transcription_ready
        if (!current || current.status !== 'transcription_ready') return;
        patchState(store, {
          submissions: {
            ...store.submissions(),
            [problemId]: { ...current, status: 'grading' },
          },
        });
        const submission: GradeSubmission = { type: 'symbolic', value: editedLatex };
        graderService.grade(problemId, submission).subscribe({
          next: (result) => {
            patchState(store, {
              submissions: {
                ...store.submissions(),
                [problemId]: {
                  ...store.submissions()[problemId],
                  status: 'graded',
                  verdict: result.verdict,
                  feedback: result.feedback.blocks,
                },
              },
            });
          },
          error: () => {
            patchState(store, {
              submissions: {
                ...store.submissions(),
                [problemId]: {
                  ...store.submissions()[problemId],
                  status: 'error',
                },
              },
            });
          },
        });
      },

      resetSubmission(problemId: string): void {
        patchState(store, {
          submissions: {
            ...store.submissions(),
            [problemId]: { ...INITIAL_SUBMISSION },
          },
        });
      },
    };
  }),
);
