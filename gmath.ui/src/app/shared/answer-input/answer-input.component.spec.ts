import { ComponentFixture, TestBed } from '@angular/core/testing';
import { Component, Input } from '@angular/core';
import { AnswerInputComponent } from './answer-input.component';
import { ANSWER_INPUT_REGISTRY } from './answer-input-registry';
import { Answer } from '../models/problem.model';
import { GradeSubmission } from '../../core/grader.service';

// Stub component for registry injection in tests
@Component({
  selector: 'app-stub-input',
  standalone: true,
  template: '<div class="stub-input">Stub</div>',
})
class StubInputComponent {
  @Input() answer!: Answer;
  @Input() onValueChange!: (val: GradeSubmission) => void;
}

describe('AnswerInputComponent', () => {
  let fixture: ComponentFixture<AnswerInputComponent>;
  let component: AnswerInputComponent;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [AnswerInputComponent],
    }).compileComponents();

    fixture = TestBed.createComponent(AnswerInputComponent);
    component = fixture.componentInstance;
  });

  it('should create', () => {
    component.answer = { type: 'symbolic', expected: 'x', variables: [], tolerance: { kind: 'symbolic_equivalence' } };
    component.onValueChange = () => {};
    fixture.detectChanges();
    expect(component).toBeTruthy();
  });

  describe('componentType getter', () => {
    it('should resolve to a component for a known answer type (symbolic)', () => {
      component.answer = { type: 'symbolic', expected: 'x', variables: [], tolerance: { kind: 'symbolic_equivalence' } };
      component.onValueChange = () => {};
      expect(component.componentType).not.toBeNull();
    });

    it('should resolve to a component for numeric answer type', () => {
      component.answer = { type: 'numeric', expected: 42, tolerance: { kind: 'absolute', value: 0.1 } };
      component.onValueChange = () => {};
      expect(component.componentType).not.toBeNull();
    });

    it('should resolve to a component for multipleChoice answer type', () => {
      component.answer = { type: 'multipleChoice', choices: [{ id: 'a', text: 'Choice A' }], correctIds: ['a'] };
      component.onValueChange = () => {};
      expect(component.componentType).not.toBeNull();
    });

    it('should return null for an unknown answer type', () => {
      component.answer = { type: 'unknown' } as unknown as Answer;
      component.onValueChange = () => {};
      expect(component.componentType).toBeNull();
    });
  });

  describe('componentInputs getter', () => {
    it('should include answer and onValueChange in componentInputs', () => {
      const answer: Answer = { type: 'symbolic', expected: 'x', variables: [], tolerance: { kind: 'symbolic_equivalence' } };
      const cb = () => {};
      component.answer = answer;
      component.onValueChange = cb;

      const inputs = component.componentInputs;
      expect(inputs['answer']).toBe(answer);
      expect(inputs['onValueChange']).toBe(cb);
    });
  });

  describe('unknown type warning', () => {
    it('should show unknown-answer-warning in dev mode for unknown type', () => {
      component.answer = { type: 'unknownType' } as unknown as Answer;
      component.onValueChange = () => {};
      fixture.detectChanges();

      const compiled = fixture.nativeElement as HTMLElement;
      // devMode is true in test environment
      const warning = compiled.querySelector('.unknown-answer-warning');
      expect(warning).toBeTruthy();
      expect(warning?.textContent).toContain('unknownType');
    });

    it('should not render unknown-answer-warning for a known type', () => {
      component.answer = { type: 'symbolic', expected: 'x', variables: [], tolerance: { kind: 'symbolic_equivalence' } };
      component.onValueChange = () => {};
      fixture.detectChanges();

      const compiled = fixture.nativeElement as HTMLElement;
      const warning = compiled.querySelector('.unknown-answer-warning');
      expect(warning).toBeNull();
    });
  });
});
