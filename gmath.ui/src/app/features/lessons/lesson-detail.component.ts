import { Component, inject, OnInit } from '@angular/core';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { BlockRendererComponent } from '../../shared/block-renderer/block-renderer.component';
import { LessonsStore } from '../../shared/stores/lessons.store';
import { ProgressStore } from '../../shared/stores/progress.store';

@Component({
  selector: 'app-lesson-detail',
  imports: [RouterLink, BlockRendererComponent],
  template: `
    @if (lesson) {
      <main class="lesson-detail">
        <header class="lesson-detail__header">
          <a routerLink="/lessons" class="lesson-detail__back">← Lessons</a>
          <h1 class="lesson-detail__title">{{ lesson.metadata.title }}</h1>
          <p class="lesson-detail__meta">
            {{ lesson.metadata.topic }} · ~{{ lesson.metadata.estimatedMinutes }} min
          </p>
        </header>
        <div class="lesson-detail__body">
          @for (block of lesson.blocks; track $index) {
            <app-block-renderer [block]="block" [context]="{ lessonId: lessonId }" />
          }
        </div>
      </main>
    } @else {
      <main class="lesson-detail lesson-detail--not-found">
        <p>Lesson not found: <code>{{ lessonId }}</code></p>
        <a routerLink="/lessons">Back to lessons</a>
      </main>
    }
  `,
  styles: [
    `
      .lesson-detail {
        max-width: 720px;
        margin: var(--space-8) auto;
        padding: 0 var(--space-4);
      }

      .lesson-detail__header {
        margin-bottom: var(--space-8);
      }

      .lesson-detail__back {
        font-size: var(--font-size-sm);
        color: var(--color-text-muted);
        display: inline-block;
        margin-bottom: var(--space-4);
      }

      .lesson-detail__title {
        font-size: var(--font-size-2xl);
        line-height: var(--line-height-tight);
        margin-bottom: var(--space-2);
      }

      .lesson-detail__meta {
        font-size: var(--font-size-sm);
        color: var(--color-text-muted);
      }

      .lesson-detail__body {
        display: flex;
        flex-direction: column;
        gap: var(--space-4);
      }

      .lesson-detail--not-found {
        color: var(--color-text-muted);
      }
    `,
  ],
})
export class LessonDetailComponent implements OnInit {
  private readonly route = inject(ActivatedRoute);
  private readonly store = inject(LessonsStore);
  private readonly progressStore = inject(ProgressStore);

  readonly lessonId = this.route.snapshot.paramMap.get('id') ?? '';

  ngOnInit(): void {
    this.store.selectLesson(this.lessonId);
    this.progressStore.load(this.lessonId);
  }

  // Expose selected lesson for template and tests
  get lesson() {
    return this.store.selectedLesson();
  }
}
