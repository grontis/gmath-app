import {
  Component,
  CUSTOM_ELEMENTS_SCHEMA,
  EventEmitter,
  forwardRef,
  Input,
  OnChanges,
  Output,
  signal,
  SimpleChanges,
} from '@angular/core';
import { ControlValueAccessor, NG_VALUE_ACCESSOR } from '@angular/forms';
import 'mathlive';

@Component({
  selector: 'app-math-input',
  standalone: true,
  schemas: [CUSTOM_ELEMENTS_SCHEMA],
  imports: [],
  providers: [
    {
      provide: NG_VALUE_ACCESSOR,
      useExisting: forwardRef(() => MathInputComponent),
      multi: true,
    },
  ],
  template: `<math-field
    [value]="currentValue()"
    (input)="onInput($event)"
    [attr.readonly]="readOnly || null"
    [attr.placeholder]="placeholder || null"
  ></math-field>`,
})
export class MathInputComponent implements ControlValueAccessor, OnChanges {
  @Input() placeholder = '';
  @Input() readOnly = false;
  /** Template-driven pre-fill: binding [value]="someSignal()" updates currentValue reactively. */
  @Input() value = '';

  @Output() valueChange = new EventEmitter<string>();

  readonly currentValue = signal('');

  private onChange: (val: string) => void = () => {};
  private onTouched: () => void = () => {};

  ngOnChanges(changes: SimpleChanges): void {
    if (changes['value']) {
      this.currentValue.set(changes['value'].currentValue ?? '');
    }
  }

  onInput(event: Event): void {
    const latex = (event.target as EventTarget & { value: string }).value;
    this.currentValue.set(latex);
    this.onChange(latex);
    this.valueChange.emit(latex);
  }

  // ControlValueAccessor implementation
  writeValue(val: string | null): void {
    this.currentValue.set(val ?? '');
  }

  registerOnChange(fn: (val: string) => void): void {
    this.onChange = fn;
  }

  registerOnTouched(fn: () => void): void {
    this.onTouched = fn;
  }

  setDisabledState(isDisabled: boolean): void {
    this.readOnly = isDisabled;
  }
}
