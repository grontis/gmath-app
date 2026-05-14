import { Component, Input, signal } from '@angular/core';
import { GradeSubmission } from '../../../core/grader.service';
import { MultipleChoiceAnswer } from '../../models/problem.model';

@Component({
  selector: 'app-multiple-choice-input',
  standalone: true,
  imports: [],
  template: `
    <div class="mc-input">
      @for (choice of answer.choices; track choice.id) {
        <button
          class="mc-input__choice"
          [class.mc-input__choice--selected]="selectedId() === choice.id"
          (click)="select(choice.id)"
          type="button"
        >
          {{ choice.text }}
        </button>
      }
    </div>
  `,
  styles: [
    `
      .mc-input {
        display: flex;
        flex-direction: column;
        gap: 0.5rem;
      }
      .mc-input__choice {
        padding: 0.5rem 1rem;
        border: 1px solid var(--color-border);
        border-radius: 4px;
        background: var(--color-surface-raised);
        text-align: left;
        cursor: pointer;
        font-size: var(--font-size-base);
      }
      .mc-input__choice--selected {
        border-color: var(--color-primary);
        background: var(--color-primary);
        color: var(--color-bg);
      }
    `,
  ],
})
export class MultipleChoiceInputComponent {
  @Input() answer!: MultipleChoiceAnswer;
  @Input() onValueChange!: (val: GradeSubmission) => void;

  readonly selectedId = signal<string | null>(null);

  select(id: string): void {
    this.selectedId.set(id);
    this.onValueChange({ type: 'multipleChoice', selectedIds: [id] });
  }
}
