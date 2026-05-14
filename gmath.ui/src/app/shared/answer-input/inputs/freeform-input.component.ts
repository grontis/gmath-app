import { Component, Input } from '@angular/core';
import { GradeSubmission } from '../../../core/grader.service';
import { Answer } from '../../models/problem.model';

@Component({
  selector: 'app-freeform-input',
  standalone: true,
  imports: [],
  template: `
    <textarea
      class="freeform-input"
      rows="4"
      placeholder="Enter your answer..."
      (input)="onInput($event)"
    ></textarea>
  `,
  styles: [
    `
      .freeform-input {
        width: 100%;
        padding: 0.5rem;
        border: 1px solid var(--color-border);
        border-radius: 4px;
        font-size: var(--font-size-base);
        font-family: var(--font-family-base);
        resize: vertical;
        box-sizing: border-box;
      }
    `,
  ],
})
export class FreeformInputComponent {
  /** No FreeformAnswer type exists yet; answer is passed through but unused in Phase C */
  @Input() answer!: Answer;
  @Input() onValueChange!: (val: GradeSubmission | null) => void;

  onInput(event: Event): void {
    const text = (event.target as HTMLTextAreaElement).value;
    if (text) {
      this.onValueChange({ type: 'freeform', text });
    } else {
      this.onValueChange(null);
    }
  }
}
