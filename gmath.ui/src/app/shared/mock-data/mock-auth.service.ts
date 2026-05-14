import { Injectable, signal } from '@angular/core';
import { AuthService, AuthUser } from '../../core/auth.service';

@Injectable()
export class MockAuthService implements AuthService {
  readonly currentUser = signal<AuthUser | null>({ userId: 'user_mock_01', name: 'Mock Student' });
}
