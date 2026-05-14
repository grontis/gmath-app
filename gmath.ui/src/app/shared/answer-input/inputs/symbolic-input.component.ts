import { Component, Input } from '@angular/core';
import { GradeSubmission } from '../../../core/grader.service';
import { SymbolicAnswer } from '../../models/problem.model';
import { MathInputComponent } from '../../math-input/math-input.component';

@Component({
  selector: 'app-symbolic-input',
  standalone: true,
  imports: [MathInputComponent],
  template: `
    <app-math-input
      (valueChange)="onMathChange($event)"
      [placeholder]="'Enter LaTeX...'"
    />
  `,
})
export class SymbolicInputComponent {
  @Input() answer!: SymbolicAnswer;
  @Input() onValueChange!: (val: GradeSubmission | null) => void;

  onMathChange(latex: string): void {
    if (latex.trim()) {
      this.onValueChange({ type: 'symbolic', value: latex });
    } else {
      this.onValueChange(null);
    }
  }
}
