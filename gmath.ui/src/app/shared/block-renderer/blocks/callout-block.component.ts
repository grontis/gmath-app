import { Component, forwardRef, Input } from '@angular/core';
import { CalloutBlock } from '../../models/block.model';
import { BlockRendererComponent } from '../block-renderer.component';

@Component({
  selector: 'app-callout-block',
  // forwardRef breaks the circular import cycle: callout → BlockRenderer → BLOCK_REGISTRY → callout
  imports: [forwardRef(() => BlockRendererComponent)],
  template: `
    <div [class]="'callout callout-' + block.kind">
      <div class="callout__content">
        @for (childBlock of block.blocks; track $index) {
          <app-block-renderer [block]="childBlock" />
        }
      </div>
    </div>
  `,
  styles: [
    `
      .callout {
        border-radius: 4px;
        padding: var(--space-4);
        margin: var(--space-4) 0;
        border-left: 4px solid;
      }

      .callout-info {
        background: #eff6ff;
        border-color: var(--color-primary);
        color: #1e40af;
      }

      .callout-warning {
        background: #fffbeb;
        border-color: var(--color-warning);
        color: #92400e;
      }

      .callout-tip {
        background: #f0fdf4;
        border-color: var(--color-correct);
        color: #14532d;
      }

      .callout__content {
        display: flex;
        flex-direction: column;
        gap: var(--space-2);
      }
    `,
  ],
})
export class CalloutBlockComponent {
  @Input() block!: CalloutBlock;
}
