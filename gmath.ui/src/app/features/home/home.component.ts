import { Component } from '@angular/core';
import { RouterLink } from '@angular/router';

@Component({
  selector: 'app-home',
  imports: [RouterLink],
  template: `
    <main class="home">
      <h1>Math Learning Platform</h1>
      <p class="home__tagline">
        Work through authored lessons, solve problems, and get instant feedback.
      </p>
      <nav class="home__nav">
        <a routerLink="/lessons" class="home__nav-link">Browse Lessons</a>
      </nav>
    </main>
  `,
  styles: [
    `
      .home {
        max-width: 640px;
        margin: var(--space-12) auto;
        padding: 0 var(--space-4);
      }

      h1 {
        font-size: var(--font-size-2xl);
        line-height: var(--line-height-tight);
        margin-bottom: var(--space-4);
      }

      .home__tagline {
        color: var(--color-text-muted);
        margin-bottom: var(--space-8);
      }

      .home__nav-link {
        display: inline-block;
        padding: var(--space-2) var(--space-4);
        background: var(--color-primary);
        color: #fff;
        border-radius: 4px;
        text-decoration: none;
      }

      .home__nav-link:hover {
        opacity: 0.9;
        text-decoration: none;
      }
    `,
  ],
})
export class HomeComponent {}
