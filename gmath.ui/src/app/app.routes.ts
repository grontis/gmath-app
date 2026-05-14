import { Routes } from '@angular/router';

export const routes: Routes = [
  {
    path: '',
    loadComponent: () =>
      import('./features/home/home.component').then((m) => m.HomeComponent),
  },
  {
    path: 'lessons',
    loadComponent: () =>
      import('./features/lessons/lessons-list.component').then(
        (m) => m.LessonsListComponent,
      ),
  },
  {
    path: 'lessons/:id',
    loadComponent: () =>
      import('./features/lessons/lesson-detail.component').then(
        (m) => m.LessonDetailComponent,
      ),
  },
  {
    path: 'problems/:id',
    loadComponent: () =>
      import('./features/problems/problem-shell.component').then(
        (m) => m.ProblemShellComponent,
      ),
  },
  { path: '**', redirectTo: '' },
];
