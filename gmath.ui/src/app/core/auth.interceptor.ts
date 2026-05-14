import { inject } from '@angular/core';
import { HttpInterceptorFn } from '@angular/common/http';
import { AUTH_SERVICE_TOKEN } from './auth.service';
import { environment } from '../../environments/environment';

export const authInterceptor: HttpInterceptorFn = (req, next) => {
  const base = environment.apiBaseUrl;
  // Skip for external URLs (e.g. S3 pre-signed uploads).
  // Also skip if apiBaseUrl is not configured (empty string guard).
  if (!base || !req.url.startsWith(base)) {
    return next(req);
  }
  const auth = inject(AUTH_SERVICE_TOKEN);
  const user = auth.currentUser();
  if (user) {
    req = req.clone({ setHeaders: { 'X-User-Id': user.userId } });
  }
  return next(req);
};
