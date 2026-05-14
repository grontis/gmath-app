import { ComponentFixture, TestBed } from '@angular/core/testing';
import { Component, EventEmitter, Input, Output, CUSTOM_ELEMENTS_SCHEMA } from '@angular/core';
import { SymbolicInputComponent } from './symbolic-input.component';
import { MathInputComponent } from '../../math-input/math-input.component';
import { GradeSubmission } from '../../../core/grader.service';
import { SymbolicAnswer } from '../../models/problem.model';

// Stub MathInputComponent so we don't need MathLive custom element in tests
@Component({
  selector: 'app-math-input',
  standalone: true,
  template: '<div class="stub-math-input"></div>',
})
class StubMathInputComponent {
  @Input() placeholder = '';
  @Input() value = '';
  @Output() valueChange = new EventEmitter<string>();
}

describe('SymbolicInputComponent', () => {
  let fixture: ComponentFixture<SymbolicInputComponent>;
  let component: SymbolicInputComponent;

  const mockAnswer: SymbolicAnswer = {
    type: 'symbolic',
    expected: 'x^2',
    variables: ['x'],
    tolerance: { kind: 'symbolic_equivalence' },
  };

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [SymbolicInputComponent],
    })
      .overrideComponent(SymbolicInputComponent, {
        remove: { imports: [MathInputComponent] },
        add: { imports: [StubMathInputComponent] },
      })
      .compileComponents();

    fixture = TestBed.createComponent(SymbolicInputComponent);
    component = fixture.componentInstance;
    component.answer = mockAnswer;
    component.onValueChange = jasmine.createSpy('onValueChange');
    fixture.detectChanges();
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });

  it('should call onValueChange with symbolic submission when non-empty LaTeX received', () => {
    component.onMathChange('x^2 + 1');

    expect(component.onValueChange).toHaveBeenCalledWith({
      type: 'symbolic',
      value: 'x^2 + 1',
    } as GradeSubmission);
  });

  it('should call onValueChange with null for empty LaTeX string', () => {
    component.onMathChange('');

    expect(component.onValueChange).toHaveBeenCalledWith(null);
  });

  it('should call onValueChange with null for whitespace-only LaTeX', () => {
    component.onMathChange('   ');

    expect(component.onValueChange).toHaveBeenCalledWith(null);
  });

  it('should call onValueChange with the exact LaTeX value', () => {
    component.onMathChange('\\frac{1}{x}');

    expect(component.onValueChange).toHaveBeenCalledWith({
      type: 'symbolic',
      value: '\\frac{1}{x}',
    } as GradeSubmission);
  });
});
