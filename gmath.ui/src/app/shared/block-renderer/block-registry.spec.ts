import { BLOCK_REGISTRY } from './block-registry';
import { ProseBlockComponent } from './blocks/prose-block.component';
import { MathBlockComponent } from './blocks/math-block.component';
import { ExampleBlockComponent } from './blocks/example-block.component';
import { ExerciseRefBlockComponent } from './blocks/exercise-ref-block.component';
import { ImageBlockComponent } from './blocks/image-block.component';
import { CalloutBlockComponent } from './blocks/callout-block.component';

describe('BLOCK_REGISTRY', () => {
  it('should have exactly 6 entries', () => {
    expect(Object.keys(BLOCK_REGISTRY).length).toBe(6);
  });

  it('should map "prose" to ProseBlockComponent', () => {
    expect(BLOCK_REGISTRY['prose']()).toBe(ProseBlockComponent);
  });

  it('should map "math" to MathBlockComponent', () => {
    expect(BLOCK_REGISTRY['math']()).toBe(MathBlockComponent);
  });

  it('should map "example" to ExampleBlockComponent', () => {
    expect(BLOCK_REGISTRY['example']()).toBe(ExampleBlockComponent);
  });

  it('should map "exerciseRef" to ExerciseRefBlockComponent', () => {
    expect(BLOCK_REGISTRY['exerciseRef']()).toBe(ExerciseRefBlockComponent);
  });

  it('should map "image" to ImageBlockComponent', () => {
    expect(BLOCK_REGISTRY['image']()).toBe(ImageBlockComponent);
  });

  it('should map "callout" to CalloutBlockComponent', () => {
    expect(BLOCK_REGISTRY['callout']()).toBe(CalloutBlockComponent);
  });

  it('should return undefined for an unknown block type', () => {
    expect(BLOCK_REGISTRY['unknownType']).toBeUndefined();
  });

  it('all mapped values should be factory functions returning constructable classes', () => {
    for (const key of Object.keys(BLOCK_REGISTRY)) {
      const factory = BLOCK_REGISTRY[key];
      expect(typeof factory).toBe('function');
      expect(typeof factory()).toBe('function');
    }
  });
});
