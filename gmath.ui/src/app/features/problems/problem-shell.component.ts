import { Component, computed, effect, inject, OnDestroy, OnInit, signal } from '@angular/core';
import { ActivatedRoute } from '@angular/router';
import { BlockRendererComponent } from '../../shared/block-renderer/block-renderer.component';
import { ProblemsStore } from '../../shared/stores/problems.store';
import { SubmissionStore } from '../../shared/stores/submission.store';
import { ProgressStore } from '../../shared/stores/progress.store';
import { SubmissionState } from '../../shared/models/submission.model';
import { GradeSubmission } from '../../core/grader.service';
import { AnswerInputComponent } from '../../shared/answer-input/answer-input.component';
import { MathInputComponent } from '../../shared/math-input/math-input.component';

// Verdict-to-score mapping per domain terminology
function verdictToScore(verdict: string | null): number {
  if (verdict === 'correct') return 1.0;
  if (verdict === 'partiallyCorrect') return 0.5;
  return 0.0;
}

const INITIAL_SUBMISSION: SubmissionState = {
  status: 'idle',
  transcription: null,
  verdict: null,
  feedback: null,
};

@Component({
  selector: 'app-problem-shell',
  imports: [BlockRendererComponent, AnswerInputComponent, MathInputComponent],
  template: `
    <main class="problem-shell">
      @if (problemsStore.loading()[problemId]) {
        <p class="problem-shell__loading">Loading problem...</p>
      } @else if (problemsStore.error()[problemId]) {
        <p class="problem-shell__error">{{ problemsStore.error()[problemId] }}</p>
      } @else if (problem()) {
        <header class="problem-shell__header">
          <h1 class="problem-shell__title">Problem</h1>
          <span class="problem-shell__meta">
            {{ problem()!.metadata.topic }} · difficulty {{ problem()!.metadata.difficulty }}
          </span>
        </header>

        <div class="problem-shell__prompt">
          @for (block of problem()!.prompt; track $index) {
            <app-block-renderer [block]="block" />
          }
        </div>

        <!-- Submission area — switches on submission status -->
        @if (submission().status === 'idle' || submission().status === 'pending') {
          <div class="problem-shell__answer-area">
            <app-answer-input
              [answer]="problem()!.answer"
              [onValueChange]="onAnswerChange"
            />
            <button
              class="problem-shell__submit-btn"
              (click)="onSubmit()"
              [disabled]="currentAnswer() === null"
            >
              Submit
            </button>

            <!-- Image upload path -->
            <div class="problem-shell__image-area">
              <label class="problem-shell__image-label" for="image-input">
                Or upload a photo of your handwritten work:
              </label>
              <input
                id="image-input"
                type="file"
                accept="image/*"
                class="problem-shell__image-input"
                (change)="onImageChange($event)"
              />
            </div>
          </div>
        }

        @if (submission().status === 'grading') {
          <p class="problem-shell__status">Grading...</p>
        }

        @if (submission().status === 'awaiting_transcription') {
          <p class="problem-shell__status">Reading your work...</p>
        }

        @if (submission().status === 'transcription_ready') {
          <div class="problem-shell__transcription">
            <p class="problem-shell__transcription-label">
              We read your handwriting as LaTeX. Review and edit if needed:
            </p>
            <app-math-input
              class="problem-shell__transcription-input"
              [value]="submission().transcription?.finalAnswer?.latex ?? ''"
              (valueChange)="transcriptionEditText.set($event)"
            />
            @if (submission().transcription?.steps?.length) {
              <div class="problem-shell__transcription-steps">
                <p class="problem-shell__transcription-steps-label">Detected steps:</p>
                <ul>
                  @for (step of submission().transcription!.steps; track $index) {
                    <li>{{ step.latex }}</li>
                  }
                </ul>
              </div>
            }
            <div class="problem-shell__transcription-actions">
              <button
                class="problem-shell__confirm-btn"
                (click)="onConfirmTranscription()"
              >
                Confirm
              </button>
              <button
                class="problem-shell__cancel-btn"
                (click)="onCancelTranscription()"
              >
                Cancel
              </button>
            </div>
          </div>
        }

        @if (submission().status === 'graded') {
          <div class="problem-shell__feedback">
            <div class="problem-shell__verdict problem-shell__verdict--{{ submission().verdict }}">
              Verdict: {{ submission().verdict }}
            </div>
            @for (block of submission().feedback ?? []; track $index) {
              <app-block-renderer [block]="block" />
            }
            <button class="problem-shell__retry-btn" (click)="onRetry()">Try again</button>
          </div>
        }

        @if (problem()?.hints?.length) {
          <div class="problem-shell__hints">
            @if (hintLevel() < problem()!.hints.length) {
              <button class="problem-shell__hint-btn" (click)="hintLevel.set(hintLevel() + 1)">
                {{ hintLevel() === 0 ? 'Show hint' : 'Show next hint' }}
              </button>
            }
            @for (hint of problem()!.hints.slice(0, hintLevel()); track hint.level) {
              <div class="problem-shell__hint">
                <span class="problem-shell__hint-label">Hint {{ hint.level }}</span>
                @for (b of hint.blocks; track $index) {
                  <app-block-renderer [block]="b" />
                }
              </div>
            }
          </div>
        }

        @if (submission().status === 'graded' && problem()?.solution?.blocks?.length) {
          <div class="problem-shell__solution-area">
            @if (!showSolution()) {
              <button class="problem-shell__solution-btn" (click)="showSolution.set(true)">
                Show solution
              </button>
            } @else {
              <div class="problem-shell__solution">
                <span class="problem-shell__solution-label">Solution</span>
                @for (b of problem()!.solution.blocks; track $index) {
                  <app-block-renderer [block]="b" />
                }
              </div>
            }
          </div>
        }

        @if (submission().status === 'error') {
          <div class="problem-shell__error-area">
            <p class="problem-shell__error">Something went wrong. Please try again.</p>
            <button class="problem-shell__retry-btn" (click)="onRetry()">Retry</button>
          </div>
        }
      } @else {
        <p class="problem-shell__not-found">Problem not found: <code>{{ problemId }}</code></p>
      }
    </main>
  `,
  styles: [
    `
      .problem-shell {
        max-width: 720px;
        margin: var(--space-8) auto;
        padding: 0 var(--space-4);
      }

      .problem-shell__title {
        font-size: var(--font-size-2xl);
        margin-bottom: var(--space-2);
      }

      .problem-shell__meta {
        font-size: var(--font-size-sm);
        color: var(--color-text-muted);
        display: block;
        margin-bottom: var(--space-6);
      }

      .problem-shell__prompt {
        display: flex;
        flex-direction: column;
        gap: var(--space-4);
        margin-bottom: var(--space-6);
      }

      .problem-shell__answer-area {
        display: flex;
        flex-direction: column;
        gap: var(--space-3);
        margin-bottom: var(--space-6);
      }

      .problem-shell__image-label {
        font-size: var(--font-size-sm);
        color: var(--color-text-muted);
      }

      .problem-shell__image-area {
        display: flex;
        flex-direction: column;
        gap: var(--space-2);
        padding-top: var(--space-4);
        border-top: 1px solid var(--color-border);
      }

      .problem-shell__submit-btn,
      .problem-shell__confirm-btn,
      .problem-shell__cancel-btn,
      .problem-shell__retry-btn {
        padding: var(--space-2) var(--space-4);
        border-radius: 4px;
        cursor: pointer;
        font-size: var(--font-size-base);
        border: 1px solid var(--color-border);
      }

      .problem-shell__submit-btn,
      .problem-shell__confirm-btn {
        background: var(--color-primary);
        color: var(--color-bg);
        border-color: var(--color-primary);
      }

      .problem-shell__submit-btn:disabled {
        opacity: 0.5;
        cursor: not-allowed;
      }

      .problem-shell__status {
        color: var(--color-text-muted);
        font-style: italic;
      }

      .problem-shell__loading,
      .problem-shell__not-found {
        color: var(--color-text-muted);
      }

      .problem-shell__error {
        color: var(--color-error, #c0392b);
      }

      .problem-shell__transcription {
        display: flex;
        flex-direction: column;
        gap: var(--space-3);
      }

      .problem-shell__transcription-input {
        width: 100%;
        min-height: 80px;
        font-family: var(--font-family-mono);
        font-size: var(--font-size-sm);
        padding: var(--space-2);
        border: 1px solid var(--color-border);
        border-radius: 4px;
        box-sizing: border-box;
      }

      .problem-shell__transcription-actions {
        display: flex;
        gap: var(--space-2);
      }

      .problem-shell__feedback {
        display: flex;
        flex-direction: column;
        gap: var(--space-4);
      }

      .problem-shell__verdict {
        font-weight: 600;
        padding: var(--space-2) var(--space-4);
        border-radius: 4px;
        background: var(--color-surface-raised);
      }

      .problem-shell__hints {
        display: flex;
        flex-direction: column;
        gap: var(--space-3);
        margin-top: var(--space-4);
        padding-top: var(--space-4);
        border-top: 1px solid var(--color-border);
      }

      .problem-shell__hint {
        display: flex;
        flex-direction: column;
        gap: var(--space-2);
        padding: var(--space-3);
        background: var(--color-surface-raised);
        border-radius: 4px;
        border-left: 3px solid var(--color-primary);
      }

      .problem-shell__hint-label,
      .problem-shell__solution-label {
        font-size: var(--font-size-sm);
        font-weight: 600;
        color: var(--color-text-muted);
        text-transform: uppercase;
        letter-spacing: 0.05em;
      }

      .problem-shell__hint-btn,
      .problem-shell__solution-btn {
        align-self: flex-start;
        padding: var(--space-2) var(--space-4);
        border-radius: 4px;
        cursor: pointer;
        font-size: var(--font-size-base);
        border: 1px solid var(--color-border);
        background: var(--color-surface-raised);
      }

      .problem-shell__solution-area {
        display: flex;
        flex-direction: column;
        gap: var(--space-3);
        margin-top: var(--space-4);
        padding-top: var(--space-4);
        border-top: 1px solid var(--color-border);
      }

      .problem-shell__solution {
        display: flex;
        flex-direction: column;
        gap: var(--space-2);
        padding: var(--space-3);
        background: var(--color-surface-raised);
        border-radius: 4px;
        border-left: 3px solid var(--color-text-muted);
      }
    `,
  ],
})
export class ProblemShellComponent implements OnInit, OnDestroy {
  private readonly route = inject(ActivatedRoute);
  protected readonly problemsStore = inject(ProblemsStore);
  private readonly submissionStore = inject(SubmissionStore);
  private readonly progressStore = inject(ProgressStore);

  readonly problemId = this.route.snapshot.paramMap.get('id') ?? '';
  readonly lessonId = this.route.snapshot.queryParamMap.get('lessonId') ?? null;

  // Per-ID derived signals — withComputed cannot accept arguments; components derive locally
  readonly problem = computed(() => this.problemsStore.problems()[this.problemId]);
  readonly submission = computed(
    () => this.submissionStore.submissions()[this.problemId] ?? INITIAL_SUBMISSION,
  );

  readonly currentAnswer = signal<GradeSubmission | null>(null);
  readonly transcriptionEditText = signal('');
  readonly hintLevel = signal(0);
  readonly showSolution = signal(false);

  /** Arrow function preserves `this` when passed as a callback input to AnswerInputComponent */
  readonly onAnswerChange = (val: GradeSubmission | null): void => {
    this.currentAnswer.set(val);
  };

  constructor() {
    effect(() => {
      const sub = this.submission();
      if (sub.status === 'graded' && sub.verdict) {
        const score = verdictToScore(sub.verdict);
        this.progressStore.recordVerdict(this.lessonId, this.problemId, score);
      }
    });

    // Keep transcriptionEditText in sync for onConfirmTranscription()
    effect(() => {
      const sub = this.submission();
      if (sub.status === 'transcription_ready') {
        this.transcriptionEditText.set(sub.transcription?.finalAnswer?.latex ?? '');
      }
    });
  }

  ngOnInit(): void {
    this.problemsStore.loadProblem(this.problemId);
    this.submissionStore.initSubmission(this.problemId);
    if (this.lessonId) {
      this.progressStore.load(this.lessonId);
    }
  }

  ngOnDestroy(): void {
    this.submissionStore.resetSubmission(this.problemId);
  }

  onSubmit(): void {
    const answer = this.currentAnswer();
    if (!answer) return;
    this.submissionStore.submitAnswer(this.problemId, answer);
  }

  onImageChange(event: Event): void {
    const input = event.target as HTMLInputElement;
    const file = input.files?.[0];
    if (!file) return;
    this.submissionStore.uploadImage(this.problemId, file);
  }

  onConfirmTranscription(): void {
    this.submissionStore.confirmTranscription(this.problemId, this.transcriptionEditText());
  }

  onCancelTranscription(): void {
    this.submissionStore.resetSubmission(this.problemId);
    this.submissionStore.initSubmission(this.problemId);
    this.transcriptionEditText.set('');
  }

  onRetry(): void {
    this.submissionStore.resetSubmission(this.problemId);
    this.submissionStore.initSubmission(this.problemId);
    this.currentAnswer.set(null);
    this.transcriptionEditText.set('');
    this.hintLevel.set(0);
    this.showSolution.set(false);
  }
}
