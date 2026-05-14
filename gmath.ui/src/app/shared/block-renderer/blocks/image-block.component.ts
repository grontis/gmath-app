import { Component, Input } from '@angular/core';
import { ImageBlock } from '../../models/block.model';

@Component({
  selector: 'app-image-block',
  template: `
    <figure class="image-block">
      <img [src]="block.url" [alt]="block.alt" class="image-block__img" />
      @if (block.caption) {
        <figcaption class="image-block__caption">{{ block.caption }}</figcaption>
      }
    </figure>
  `,
  styles: [
    `
      .image-block {
        margin: var(--space-4) 0;
      }

      .image-block__img {
        max-width: 100%;
        height: auto;
        border-radius: 4px;
        border: 1px solid var(--color-border);
      }

      .image-block__caption {
        margin-top: var(--space-2);
        font-size: var(--font-size-sm);
        color: var(--color-text-muted);
        font-style: italic;
      }
    `,
  ],
})
export class ImageBlockComponent {
  @Input() block!: ImageBlock;
}
