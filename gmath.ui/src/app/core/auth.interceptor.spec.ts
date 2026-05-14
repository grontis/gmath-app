import { TestBed } from '@angular/core/testing';
import { HttpClient, provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { signal } from '@angular/core';
import { authInterceptor } from './auth.interceptor';
import { AUTH_SERVICE_TOKEN, AuthService, AuthUser } from './auth.service';
import { environment } from '../../environments/environment';

// Use the dev environment's apiBaseUrl for testing
const API_BASE = 'http://localhost:8080';
const EXTERNAL_URL = 'https://s3.amazonaws.com/bucket/key?AWSAccessKeyId=xxx';

function makeAuthService(user: AuthUser | null): AuthService {
  return { currentUser: signal(user) };
}

describe('authInterceptor', () => {
  let http: HttpClient;
  let controller: HttpTestingController;

  function setup(user: AuthUser | null): void {
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(withInterceptors([authInterceptor])),
        provideHttpClientTesting(),
        { provide: AUTH_SERVICE_TOKEN, useValue: makeAuthService(user) },
      ],
    });
    http = TestBed.inject(HttpClient);
    controller = TestBed.inject(HttpTestingController);
  }

  afterEach(() => {
    controller.verify();
  });

  it('should attach X-User-Id header when user is present and URL is internal', () => {
    setup({ userId: 'user_abc', name: 'Test User' });

    http.get(`${API_BASE}/lessons`).subscribe();

    const req = controller.expectOne(`${API_BASE}/lessons`);
    expect(req.request.headers.get('X-User-Id')).toBe('user_abc');
    req.flush([]);
  });

  it('should NOT attach X-User-Id header when user is null', () => {
    setup(null);

    http.get(`${API_BASE}/lessons`).subscribe();

    const req = controller.expectOne(`${API_BASE}/lessons`);
    expect(req.request.headers.has('X-User-Id')).toBe(false);
    req.flush([]);
  });

  it('should NOT attach X-User-Id header for external (S3) URLs even when user is present', () => {
    setup({ userId: 'user_abc', name: 'Test User' });

    http.put(EXTERNAL_URL, new Blob()).subscribe();

    const req = controller.expectOne(EXTERNAL_URL);
    expect(req.request.headers.has('X-User-Id')).toBe(false);
    req.flush('');
  });

  it('should attach X-User-Id to API requests but not to external URLs in same session', () => {
    setup({ userId: 'user_xyz', name: 'Another User' });

    http.get(`${API_BASE}/problems/prob_01`).subscribe();
    const apiReq = controller.expectOne(`${API_BASE}/problems/prob_01`);
    expect(apiReq.request.headers.get('X-User-Id')).toBe('user_xyz');
    apiReq.flush({});

    http.put(EXTERNAL_URL, new Blob()).subscribe();
    const extReq = controller.expectOne(EXTERNAL_URL);
    expect(extReq.request.headers.has('X-User-Id')).toBe(false);
    extReq.flush('');
  });

  it('should NOT attach X-User-Id to any URL when apiBaseUrl is empty string', () => {
    // Temporarily set apiBaseUrl to '' to simulate production environment.prod.ts.
    // The guard `!base || !req.url.startsWith(base)` must short-circuit on empty string
    // because every string starts with '' — without the guard, ALL requests would get
    // the auth header including S3 pre-signed uploads.
    const savedBase = environment.apiBaseUrl;
    (environment as { apiBaseUrl: string }).apiBaseUrl = '';

    try {
      setup({ userId: 'user_abc', name: 'Test User' });

      // Even a relative-looking URL should not get the header when base is empty
      http.get('https://api.example.com/some-endpoint').subscribe();
      const req = controller.expectOne('https://api.example.com/some-endpoint');
      expect(req.request.headers.has('X-User-Id')).toBeFalse();
      req.flush({});
    } finally {
      (environment as { apiBaseUrl: string }).apiBaseUrl = savedBase;
    }
  });
});
