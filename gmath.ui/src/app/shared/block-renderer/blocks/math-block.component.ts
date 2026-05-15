import {
  AfterViewInit,
  Component,
  ElementRef,
  Input,
  OnChanges,
  SimpleChanges,
  viewChild,
} from '@angular/core';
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
export class MathBlockComponent implements AfterViewInit, OnChanges {
  @Input() block!: MathBlock;

  private readonly mathContainer = viewChild.required<ElementRef>('mathContainer');

  // Guard: ngOnChanges fires before ngAfterViewInit on first construction.
  // Without this flag, renderKatex() would be called with a null DOM element.
  private viewReady = false;

  ngAfterViewInit(): void {
    this.viewReady = true;
    this.renderKatex();
  }

  ngOnChanges(_changes: SimpleChanges): void {
    if (this.viewReady) {
      this.renderKatex();
    }
  }

  private renderKatex(): void {
    katex.render(this.block.latex, this.mathContainer().nativeElement, {
      displayMode: this.block.display === 'block',
      throwOnError: false,
    });
  }
}
