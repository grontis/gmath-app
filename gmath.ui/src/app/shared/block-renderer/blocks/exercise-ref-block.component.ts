import { Component, computed, forwardRef, inject, Input, OnInit, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { ExerciseRefBlock } from '../../models/block.model';
import { BlockRendererComponent } from '../block-renderer.component';
import { ProblemsStore } from '../../stores/problems.store';

// NOTE: BlockRendererComponent uses NgComponentOutlet with BLOCK_REGISTRY which maps 'exerciseRef'
// to this component. That reference is dynamic (runtime NgComponentOutlet), NOT a static TypeScript
// import — so there is no compile-time circular dependency here.

@Component({
  selector: 'app-exercise-ref-block',
  // forwardRef breaks the circular import cycle: exerciseRef → BlockRenderer → BLOCK_REGISTRY → exerciseRef
  imports: [RouterLink, forwardRef(() => BlockRendererComponent)],
  template: `
    @if (initializing() || loading()) {
      <div class="exercise-ref-card exercise-ref-card--loading">Loading problem...</div>
    } @else if (error()) {
      <div class="exercise-ref-card exercise-ref-card--error">
        Problem not found: {{ block.problemId }}
      </div>
    } @else if (problem()) {
      <div class="exercise-ref-card">
        <div class="exercise-ref-card__prompt">
          @for (b of problem()!.prompt; track $index) {
            <app-block-renderer [block]="b" />
          }
        </div>
        <div class="exercise-ref-card__meta">
          {{ problem()!.metadata.topic }} · difficulty {{ problem()!.metadata.difficulty }}
        </div>
        <a
          [routerLink]="['/problems', block.problemId]"
          [queryParams]="lessonId ? { lessonId: lessonId } : {}"
          class="exercise-ref-card__link"
        >
          Try this problem →
        </a>
      </div>
    }
  `,
  styles: [
    `
      .exercise-ref-card {
        border: 1px solid var(--color-border);
        border-radius: 6px;
        padding: var(--space-4);
        background: var(--color-surface-raised);
        margin: var(--space-2) 0;
        display: flex;
        flex-direction: column;
        gap: var(--space-3);
      }

      .exercise-ref-card--loading,
      .exercise-ref-card--error {
        display: inline-block;
        padding: var(--space-2) var(--space-4);
        background: var(--color-surface-raised);
        border: 1px dashed var(--color-border);
        border-radius: 4px;
        font-family: var(--font-family-mono);
        font-size: var(--font-size-sm);
        color: var(--color-text-muted);
        margin: var(--space-2) 0;
      }

      .exercise-ref-card__meta {
        font-size: var(--font-size-sm);
        color: var(--color-text-muted);
      }

      .exercise-ref-card__link {
        font-size: var(--font-size-sm);
        font-weight: 600;
        align-self: flex-start;
      }
    `,
  ],
})
export class ExerciseRefBlockComponent implements OnInit {
  @Input() block!: ExerciseRefBlock;
  /** Optional: containing lesson ID, passed down for the "Try this problem →" query param */
  @Input() lessonId: string | null = null;

  private readonly problemsStore = inject(ProblemsStore);

  // Ensures the loading branch shows on first paint before ngOnInit fires.
  protected readonly initializing = signal(true);

  // Per-ID derived signals — withComputed cannot accept arguments; components derive locally
  readonly problem = computed(() => this.problemsStore.problems()[this.block.problemId]);
  readonly loading = computed(() => this.problemsStore.loading()[this.block.problemId] ?? false);
  readonly error = computed(() => this.problemsStore.error()[this.block.problemId] ?? null);

  ngOnInit(): void {
    this.problemsStore.loadProblem(this.block.problemId);
    this.initializing.set(false);
  }
}
