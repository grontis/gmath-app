import { Type } from '@angular/core';
import { SymbolicInputComponent } from './inputs/symbolic-input.component';
import { NumericInputComponent } from './inputs/numeric-input.component';
import { MultipleChoiceInputComponent } from './inputs/multiple-choice-input.component';
import { FreeformInputComponent } from './inputs/freeform-input.component';

// Factory functions defer class reference reads until call time — mirrors BLOCK_REGISTRY pattern.
export const ANSWER_INPUT_REGISTRY: Record<string, () => Type<unknown>> = {
  symbolic: () => SymbolicInputComponent,
  numeric: () => NumericInputComponent,
  multipleChoice: () => MultipleChoiceInputComponent,
  freeform: () => FreeformInputComponent,
};
