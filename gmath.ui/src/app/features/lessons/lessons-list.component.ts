import { Component, inject } from '@angular/core';
import { RouterLink } from '@angular/router';
import { LessonsStore } from '../../shared/stores/lessons.store';

@Component({
  selector: 'app-lessons-list',
  imports: [RouterLink],
  template: `
    <main class="lessons-list">
      <h1>Lessons</h1>
      @if (store.loading()) {
        <p class="lessons-list__loading">Loading...</p>
      } @else if (store.error()) {
        <p class="lessons-list__error">{{ store.error() }}</p>
      } @else {
        <ul class="lessons-list__items">
          @for (lesson of store.lessons(); track lesson.id) {
            <li class="lessons-list__item">
              <a [routerLink]="['/lessons', lesson.id]" class="lessons-list__link">
                {{ lesson.metadata.title }}
              </a>
              <span class="lessons-list__meta">
                {{ lesson.metadata.topic }} · ~{{ lesson.metadata.estimatedMinutes }} min
              </span>
            </li>
          }
        </ul>
      }
    </main>
  `,
  styles: [
    `
      .lessons-list {
        max-width: 720px;
        margin: var(--space-8) auto;
        padding: 0 var(--space-4);
      }

      h1 {
        font-size: var(--font-size-2xl);
        margin-bottom: var(--space-6);
      }

      .lessons-list__loading,
      .lessons-list__error {
        color: var(--color-text-muted);
        font-size: var(--font-size-sm);
      }

      .lessons-list__items {
        list-style: none;
      }

      .lessons-list__item {
        padding: var(--space-4) 0;
        border-bottom: 1px solid var(--color-border);
        display: flex;
        flex-direction: column;
        gap: var(--space-1);
      }

      .lessons-list__link {
        font-size: var(--font-size-lg);
        font-weight: 600;
      }

      .lessons-list__meta {
        font-size: var(--font-size-sm);
        color: var(--color-text-muted);
      }
    `,
  ],
})
export class LessonsListComponent {
  readonly store = inject(LessonsStore);
}
