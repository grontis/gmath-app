import { InjectionToken, Signal } from '@angular/core';

export interface AuthUser {
  userId: string;
  name: string;
}

export interface AuthService {
  currentUser: Signal<AuthUser | null>;
}

export const AUTH_SERVICE_TOKEN = new InjectionToken<AuthService>('AuthService');
