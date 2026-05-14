import { Component, Input, signal } from '@angular/core';
import { GradeSubmission } from '../../../core/grader.service';
import { NumericAnswer } from '../../models/problem.model';

@Component({
  selector: 'app-numeric-input',
  standalone: true,
  imports: [],
  template: `
    <div class="numeric-input">
      <input
        type="number"
        class="numeric-input__value"
        placeholder="Enter a number..."
        (input)="onValueInput($event)"
      />
      @if (answer.unit !== undefined) {
        <input
          type="text"
          class="numeric-input__unit"
          placeholder="unit"
          [value]="unitText()"
          (input)="onUnitInput($event)"
        />
      }
    </div>
  `,
  styles: [
    `
      .numeric-input {
        display: flex;
        gap: 0.5rem;
        align-items: center;
      }
      .numeric-input__value {
        flex: 1;
        padding: 0.5rem;
        border: 1px solid var(--color-border);
        border-radius: 4px;
        font-size: var(--font-size-base);
      }
      .numeric-input__unit {
        width: 6rem;
        padding: 0.5rem;
        border: 1px solid var(--color-border);
        border-radius: 4px;
        font-size: var(--font-size-base);
      }
    `,
  ],
})
export class NumericInputComponent {
  @Input() answer!: NumericAnswer;
  @Input() onValueChange!: (val: GradeSubmission | null) => void;

  readonly numericValue = signal<number | null>(null);
  readonly unitText = signal('');

  onValueInput(event: Event): void {
    const raw = (event.target as HTMLInputElement).valueAsNumber;
    this.numericValue.set(isNaN(raw) ? null : raw);
    this.emit();
  }

  onUnitInput(event: Event): void {
    this.unitText.set((event.target as HTMLInputElement).value);
    this.emit();
  }

  private emit(): void {
    const val = this.numericValue();
    if (val === null) {
      this.onValueChange(null);
      return;
    }
    const payload: GradeSubmission =
      this.answer.unit !== undefined
        ? { type: 'numeric', value: val, unit: this.unitText() }
        : { type: 'numeric', value: val };
    this.onValueChange(payload);
  }
}
