import {
  ComponentFixture,
  TestBed,
} from '@angular/core/testing';
import { CUSTOM_ELEMENTS_SCHEMA, SimpleChange } from '@angular/core';
import { ReactiveFormsModule } from '@angular/forms';
import { MathInputComponent } from './math-input.component';

describe('MathInputComponent', () => {
  let fixture: ComponentFixture<MathInputComponent>;
  let component: MathInputComponent;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [MathInputComponent, ReactiveFormsModule],
      schemas: [CUSTOM_ELEMENTS_SCHEMA],
    }).compileComponents();

    fixture = TestBed.createComponent(MathInputComponent);
    component = fixture.componentInstance;
    fixture.detectChanges();
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });

  describe('writeValue', () => {
    it('should set currentValue to the provided LaTeX string', () => {
      component.writeValue('\\frac{1}{2}');
      expect(component.currentValue()).toBe('\\frac{1}{2}');
    });

    it('should set currentValue to empty string when null is passed', () => {
      component.writeValue(null);
      expect(component.currentValue()).toBe('');
    });

    it('should set currentValue to empty string when empty string is passed', () => {
      component.writeValue('');
      expect(component.currentValue()).toBe('');
    });
  });

  describe('registerOnChange', () => {
    it('should call the registered onChange callback when onInput is triggered', () => {
      const onChangeSpy = jasmine.createSpy('onChange');
      component.registerOnChange(onChangeSpy);

      const mockEvent = { target: { value: 'x^2' } } as unknown as Event;
      component.onInput(mockEvent);

      expect(onChangeSpy).toHaveBeenCalledWith('x^2');
    });

    it('should call onChange with the exact latex value from the event target', () => {
      const onChangeSpy = jasmine.createSpy('onChange');
      component.registerOnChange(onChangeSpy);

      const mockEvent = { target: { value: '\\sqrt{3}' } } as unknown as Event;
      component.onInput(mockEvent);

      expect(onChangeSpy).toHaveBeenCalledWith('\\sqrt{3}');
    });
  });

  describe('registerOnTouched', () => {
    it('should store the onTouched callback without error', () => {
      const onTouchedSpy = jasmine.createSpy('onTouched');
      expect(() => component.registerOnTouched(onTouchedSpy)).not.toThrow();
    });
  });

  describe('setDisabledState', () => {
    it('should set readOnly to true when disabled', () => {
      component.setDisabledState(true);
      expect(component.readOnly).toBe(true);
    });

    it('should set readOnly to false when enabled', () => {
      component.readOnly = true;
      component.setDisabledState(false);
      expect(component.readOnly).toBe(false);
    });
  });

  describe('valueChange output', () => {
    it('should emit the LaTeX string via valueChange on onInput', () => {
      const emittedValues: string[] = [];
      component.valueChange.subscribe((v: string) => emittedValues.push(v));

      const mockEvent = { target: { value: 'a+b' } } as unknown as Event;
      component.onInput(mockEvent);

      expect(emittedValues).toEqual(['a+b']);
    });

    it('should not emit valueChange from writeValue', () => {
      const emittedValues: string[] = [];
      component.valueChange.subscribe((v: string) => emittedValues.push(v));

      component.writeValue('\\pi');

      expect(emittedValues).toEqual([]);
    });
  });

  describe('value input via ngOnChanges', () => {
    it('should update currentValue when value input changes', () => {
      component.ngOnChanges({
        value: new SimpleChange(null, '\\alpha', true),
      });
      expect(component.currentValue()).toBe('\\alpha');
    });

    it('should handle undefined value gracefully', () => {
      component.ngOnChanges({
        value: new SimpleChange(null, undefined, true),
      });
      expect(component.currentValue()).toBe('');
    });
  });

  describe('onInput', () => {
    it('should update currentValue signal on input', () => {
      const mockEvent = { target: { value: 'y=mx+b' } } as unknown as Event;
      component.onInput(mockEvent);
      expect(component.currentValue()).toBe('y=mx+b');
    });
  });
});
