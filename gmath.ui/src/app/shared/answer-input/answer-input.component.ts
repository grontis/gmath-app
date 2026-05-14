import { Component, Input, isDevMode } from '@angular/core';
import { NgComponentOutlet } from '@angular/common';
import { GradeSubmission } from '../../core/grader.service';
import { Answer } from '../models/problem.model';
import { ANSWER_INPUT_REGISTRY } from './answer-input-registry';

@Component({
  selector: 'app-answer-input',
  standalone: true,
  imports: [NgComponentOutlet],
  template: `
    @if (componentType) {
      <ng-container
        [ngComponentOutlet]="componentType"
        [ngComponentOutletInputs]="componentInputs"
      />
    } @else if (devMode) {
      <div class="unknown-answer-warning">[Unknown answer type: "{{ answer.type }}"]</div>
    }
  `,
  styles: [
    `
      .unknown-answer-warning {
        padding: 0.5rem 1rem;
        background: #fff3cd;
        border: 1px solid var(--color-warning);
        border-radius: 4px;
        font-family: var(--font-family-mono);
        font-size: var(--font-size-sm);
        color: var(--color-warning);
        margin: 0.5rem 0;
      }
    `,
  ],
})
export class AnswerInputComponent {
  @Input() answer!: Answer;
  @Input() onValueChange!: (val: GradeSubmission | null) => void;

  readonly devMode = isDevMode();

  get componentType() {
    return ANSWER_INPUT_REGISTRY[this.answer.type]?.() ?? null;
  }

  get componentInputs(): Record<string, unknown> {
    return { answer: this.answer, onValueChange: this.onValueChange };
  }
}
