import { Component } from '@angular/core';
import { RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';

@Component({
  selector: 'app-root',
  imports: [RouterOutlet, RouterLink, RouterLinkActive],
  template: `
    <nav class="app-nav">
      <a routerLink="/" routerLinkActive="app-nav__link--active" [routerLinkActiveOptions]="{ exact: true }" class="app-nav__link app-nav__brand">gmath</a>
      <a routerLink="/lessons" routerLinkActive="app-nav__link--active" class="app-nav__link">Lessons</a>
    </nav>
    <router-outlet />
  `,
  styles: [
    `
      .app-nav {
        display: flex;
        align-items: center;
        gap: var(--space-6);
        padding: var(--space-3) var(--space-6);
        border-bottom: 1px solid var(--color-border);
        background: var(--color-surface);
      }

      .app-nav__brand {
        font-weight: 700;
        font-size: var(--font-size-lg);
      }

      .app-nav__link {
        color: var(--color-text-muted);
        text-decoration: none;
        font-size: var(--font-size-base);
      }

      .app-nav__link--active {
        color: var(--color-primary);
      }

      .app-nav__link:hover {
        color: var(--color-text);
        text-decoration: none;
      }
    `,
  ],
})
export class App {}
