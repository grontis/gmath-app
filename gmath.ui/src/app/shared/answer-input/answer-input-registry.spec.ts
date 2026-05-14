import { ANSWER_INPUT_REGISTRY } from './answer-input-registry';
import { SymbolicInputComponent } from './inputs/symbolic-input.component';
import { NumericInputComponent } from './inputs/numeric-input.component';
import { MultipleChoiceInputComponent } from './inputs/multiple-choice-input.component';
import { FreeformInputComponent } from './inputs/freeform-input.component';

describe('ANSWER_INPUT_REGISTRY', () => {
  it('should have entries for all four answer types', () => {
    expect(ANSWER_INPUT_REGISTRY['symbolic']).toBeDefined();
    expect(ANSWER_INPUT_REGISTRY['numeric']).toBeDefined();
    expect(ANSWER_INPUT_REGISTRY['multipleChoice']).toBeDefined();
    expect(ANSWER_INPUT_REGISTRY['freeform']).toBeDefined();
  });

  it('should return SymbolicInputComponent for symbolic key', () => {
    const factory = ANSWER_INPUT_REGISTRY['symbolic'];
    expect(factory()).toBe(SymbolicInputComponent);
  });

  it('should return NumericInputComponent for numeric key', () => {
    const factory = ANSWER_INPUT_REGISTRY['numeric'];
    expect(factory()).toBe(NumericInputComponent);
  });

  it('should return MultipleChoiceInputComponent for multipleChoice key', () => {
    const factory = ANSWER_INPUT_REGISTRY['multipleChoice'];
    expect(factory()).toBe(MultipleChoiceInputComponent);
  });

  it('should return FreeformInputComponent for freeform key', () => {
    const factory = ANSWER_INPUT_REGISTRY['freeform'];
    expect(factory()).toBe(FreeformInputComponent);
  });

  it('should return callable factories (functions)', () => {
    for (const key of ['symbolic', 'numeric', 'multipleChoice', 'freeform']) {
      expect(typeof ANSWER_INPUT_REGISTRY[key]).toBe('function');
    }
  });

  it('should return undefined for unknown answer types', () => {
    expect(ANSWER_INPUT_REGISTRY['unknown']).toBeUndefined();
  });
});
