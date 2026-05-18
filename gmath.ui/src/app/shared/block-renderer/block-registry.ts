import { Type } from '@angular/core';
import { ProseBlockComponent } from './blocks/prose-block.component';
import { MathBlockComponent } from './blocks/math-block.component';
import { ExampleBlockComponent } from './blocks/example-block.component';
import { ExerciseRefBlockComponent } from './blocks/exercise-ref-block.component';
import { ImageBlockComponent } from './blocks/image-block.component';
import { CalloutBlockComponent } from './blocks/callout-block.component';

// Factory functions defer class reference reads until call time. Note: the actual circular-import
// cycle (e.g. exerciseRef → BlockRenderer → BLOCK_REGISTRY → exerciseRef) is broken via
// forwardRef(() => BlockRendererComponent) in each container block's imports array, not here.
// The factory pattern is still useful for lazy class lookup (avoids eagerly pulling all block
// component modules when the registry is first evaluated).
export const BLOCK_REGISTRY: Record<string, () => Type<unknown>> = {
  prose:       () => ProseBlockComponent,
  math:        () => MathBlockComponent,
  example:     () => ExampleBlockComponent,
  exerciseRef: () => ExerciseRefBlockComponent,
  image:       () => ImageBlockComponent,
  callout:     () => CalloutBlockComponent,
};
