import { ComponentFixture, TestBed } from '@angular/core/testing';
import { NumericInputComponent } from './numeric-input.component';
import { NumericAnswer } from '../../models/problem.model';
import { GradeSubmission } from '../../../core/grader.service';

describe('NumericInputComponent', () => {
  let fixture: ComponentFixture<NumericInputComponent>;
  let component: NumericInputComponent;

  const mockAnswerNoUnit: NumericAnswer = {
    type: 'numeric',
    expected: 42,
    tolerance: { kind: 'absolute', value: 0.1 },
  };

  const mockAnswerWithUnit: NumericAnswer = {
    type: 'numeric',
    expected: 9.8,
    unit: 'm/s²',
    tolerance: { kind: 'relative', value: 0.05 },
  };

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [NumericInputComponent],
    }).compileComponents();

    fixture = TestBed.createComponent(NumericInputComponent);
    component = fixture.componentInstance;
    component.onValueChange = jasmine.createSpy('onValueChange');
  });

  it('should create', () => {
    component.answer = mockAnswerNoUnit;
    fixture.detectChanges();
    expect(component).toBeTruthy();
  });

  describe('without unit', () => {
    beforeEach(() => {
      component.answer = mockAnswerNoUnit;
      fixture.detectChanges();
    });

    it('should call onValueChange with numeric submission when a number is entered', () => {
      const mockEvent = { target: { valueAsNumber: 42 } } as unknown as Event;
      component.onValueInput(mockEvent);

      expect(component.onValueChange).toHaveBeenCalledWith({
        type: 'numeric',
        value: 42,
      } as GradeSubmission);
    });

    it('should call onValueChange with null when input is NaN (field cleared)', () => {
      const mockEvent = { target: { valueAsNumber: NaN } } as unknown as Event;
      component.onValueInput(mockEvent);

      expect(component.onValueChange).toHaveBeenCalledWith(null);
    });

    it('should not render the unit input when answer.unit is undefined', () => {
      const compiled = fixture.nativeElement as HTMLElement;
      const unitInput = compiled.querySelector('.numeric-input__unit');
      expect(unitInput).toBeNull();
    });
  });

  describe('with unit', () => {
    beforeEach(() => {
      component.answer = mockAnswerWithUnit;
      fixture.detectChanges();
    });

    it('should render unit input when answer.unit is defined', () => {
      const compiled = fixture.nativeElement as HTMLElement;
      const unitInput = compiled.querySelector('.numeric-input__unit');
      expect(unitInput).toBeTruthy();
    });

    it('should include unit in onValueChange when both value and unit are set', () => {
      // First set a numeric value
      const valueEvent = { target: { valueAsNumber: 9.8 } } as unknown as Event;
      component.onValueInput(valueEvent);

      // Then set a unit
      const unitEvent = { target: { value: 'm/s²' } } as unknown as Event;
      component.onUnitInput(unitEvent);

      expect(component.onValueChange).toHaveBeenCalledWith({
        type: 'numeric',
        value: 9.8,
        unit: 'm/s²',
      } as GradeSubmission);
    });

    it('should call onValueChange with null when only unit is set but no numeric value', () => {
      (component.onValueChange as jasmine.Spy).calls.reset();
      const unitEvent = { target: { value: 'kg' } } as unknown as Event;
      component.onUnitInput(unitEvent);

      expect(component.onValueChange).toHaveBeenCalledWith(null);
    });
  });
});
