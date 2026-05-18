import { Component, forwardRef, Input } from '@angular/core';
import { ExampleBlock } from '../../models/block.model';
import { BlockRendererComponent } from '../block-renderer.component';

@Component({
  selector: 'app-example-block',
  // forwardRef breaks the circular import cycle: example → BlockRenderer → BLOCK_REGISTRY → example
  imports: [forwardRef(() => BlockRendererComponent)],
  template: `
    <section class="example-block">
      <h3 class="example-block__title">{{ block.title }}</h3>
      <div class="example-block__content">
        @for (childBlock of block.blocks; track $index) {
          <app-block-renderer [block]="childBlock" />
        }
      </div>
    </section>
  `,
  styles: [
    `
      .example-block {
        border-left: 4px solid var(--color-primary);
        padding: var(--space-4);
        background: var(--color-surface-raised);
        border-radius: 0 4px 4px 0;
        margin: var(--space-4) 0;
      }

      .example-block__title {
        font-size: var(--font-size-lg);
        font-weight: 600;
        margin-bottom: var(--space-3);
        color: var(--color-primary);
      }

      .example-block__content {
        display: flex;
        flex-direction: column;
        gap: var(--space-2);
      }
    `,
  ],
})
export class ExampleBlockComponent {
  @Input() block!: ExampleBlock;
}
