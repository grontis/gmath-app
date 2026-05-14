import { Component, Input, isDevMode } from '@angular/core';
import { NgComponentOutlet } from '@angular/common';
import { Block } from '../models/block.model';
import { BLOCK_REGISTRY } from './block-registry';

@Component({
  selector: 'app-block-renderer',
  imports: [NgComponentOutlet],
  template: `
    @if (componentType) {
      <ng-container
        [ngComponentOutlet]="componentType"
        [ngComponentOutletInputs]="componentInputs"
      />
    } @else if (devMode) {
      <div class="unknown-block-warning">[Unknown block: "{{ block.type }}"]</div>
    }
  `,
  styles: [
    `
      .unknown-block-warning {
        padding: var(--space-2) var(--space-4);
        background: #fff3cd;
        border: 1px solid var(--color-warning);
        border-radius: 4px;
        font-family: var(--font-family-mono);
        font-size: var(--font-size-sm);
        color: var(--color-warning);
        margin: var(--space-2) 0;
      }
    `,
  ],
})
export class BlockRendererComponent {
  @Input() block!: Block;
  @Input() context: Record<string, unknown> = {};

  readonly devMode = isDevMode();

  get componentType() {
    return BLOCK_REGISTRY[this.block.type]?.() ?? null;
  }

  get componentInputs(): Record<string, unknown> {
    // Angular 20 enforces strict input binding via ngComponentOutletInputs and throws NG0303
    // for inputs not declared on the target component. Context is only merged for block types
    // that are registered as context-aware (exerciseRef declares @Input() lessonId).
    if (this.block.type === 'exerciseRef') {
      return { block: this.block, ...this.context };
    }
    return { block: this.block };
  }
}
