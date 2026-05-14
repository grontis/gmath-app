import { ApplicationConfig, provideBrowserGlobalErrorListeners, provideZoneChangeDetection } from '@angular/core';
import { provideRouter } from '@angular/router';
import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { provideMarkdown } from 'ngx-markdown';

import { routes } from './app.routes';
import { AUTH_SERVICE_TOKEN } from './core/auth.service';
import { GRADER_SERVICE_TOKEN } from './core/grader.service';
import { TRANSCRIPTION_SERVICE_TOKEN } from './core/transcription.service';
import { MockAuthService } from './shared/mock-data/mock-auth.service';
import { authInterceptor } from './core/auth.interceptor';
import { HttpGraderService } from './core/http-grader.service';
import { HttpTranscriptionService } from './core/http-transcription.service';

export const appConfig: ApplicationConfig = {
  providers: [
    provideBrowserGlobalErrorListeners(),
    provideZoneChangeDetection({ eventCoalescing: true }),
    provideRouter(routes),
    provideHttpClient(withInterceptors([authInterceptor])),
    provideMarkdown(),
    { provide: AUTH_SERVICE_TOKEN, useClass: MockAuthService },
    { provide: GRADER_SERVICE_TOKEN, useClass: HttpGraderService },
    { provide: TRANSCRIPTION_SERVICE_TOKEN, useClass: HttpTranscriptionService },
  ],
};
