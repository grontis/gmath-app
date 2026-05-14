import { Component, Input } from '@angular/core';
import { MarkdownComponent } from 'ngx-markdown';
import { ProseBlock } from '../../models/block.model';

@Component({
  selector: 'app-prose-block',
  imports: [MarkdownComponent],
  template: `<markdown [data]="block.markdown" katex />`,
  styles: [
    `
      :host {
        display: block;
        margin-bottom: var(--space-4);
      }
    `,
  ],
})
export class ProseBlockComponent {
  @Input() block!: ProseBlock;
}
