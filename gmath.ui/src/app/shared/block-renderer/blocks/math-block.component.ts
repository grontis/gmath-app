import { Component, ElementRef, Input, afterNextRender, viewChild } from '@angular/core';
import * as katex from 'katex';
import { MathBlock } from '../../models/block.model';

@Component({
  selector: 'app-math-block',
  template: `
    <span
      class="math-block"
      [class.math-display]="block.display === 'block'"
      #mathContainer
    ></span>
  `,
  styles: [
    `
      :host {
        display: block;
      }

      .math-block {
        display: inline;
      }

      .math-display {
        display: block;
        overflow-x: auto;
        padding: var(--space-2) 0;
        text-align: center;
      }
    `,
  ],
})
export class MathBlockComponent {
  @Input() block!: MathBlock;

  private readonly mathContainer = viewChild.required<ElementRef>('mathContainer');

  constructor() {
    afterNextRender(() => {
      katex.render(this.block.latex, this.mathContainer().nativeElement, {
        displayMode: this.block.display === 'block',
        throwOnError: false,
      });
    });
  }
}
