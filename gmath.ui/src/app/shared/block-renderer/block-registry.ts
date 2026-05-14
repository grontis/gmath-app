import { Type } from '@angular/core';
import { ProseBlockComponent } from './blocks/prose-block.component';
import { MathBlockComponent } from './blocks/math-block.component';
import { ExampleBlockComponent } from './blocks/example-block.component';
import { ExerciseRefBlockComponent } from './blocks/exercise-ref-block.component';
import { ImageBlockComponent } from './blocks/image-block.component';
import { CalloutBlockComponent } from './blocks/callout-block.component';

// Factory functions defer class reference reads until call time, breaking the static
// circular import: ExerciseRefBlock → BlockRenderer → BLOCK_REGISTRY → ExerciseRefBlock.
export const BLOCK_REGISTRY: Record<string, () => Type<unknown>> = {
  prose:       () => ProseBlockComponent,
  math:        () => MathBlockComponent,
  example:     () => ExampleBlockComponent,
  exerciseRef: () => ExerciseRefBlockComponent,
  image:       () => ImageBlockComponent,
  callout:     () => CalloutBlockComponent,
};
