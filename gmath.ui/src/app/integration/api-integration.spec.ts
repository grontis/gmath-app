/**
 * Integration tests for Angular UI ↔ Go API wiring.
 *
 * These tests exercise cross-component interactions that unit tests cannot
 * cover in isolation: the auth interceptor running alongside real stores,
 * the S3 bypass guarantee, and the ProgressStore load→update round-trip.
 *
 * All HTTP is intercepted by HttpTestingController — no live server required.
 */
import { TestBed } from '@angular/core/testing';
import { HttpClient, provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { signal } from '@angular/core';
import { authInterceptor } from '../core/auth.interceptor';
import { AUTH_SERVICE_TOKEN, AuthService, AuthUser } from '../core/auth.service';
import { LessonsStore } from '../shared/stores/lessons.store';
import { ProgressStore } from '../shared/stores/progress.store';

const API_BASE = 'http://localhost:8080';
const S3_PUT_URL = 'https://s3.amazonaws.com/gmath-bucket/uploads/img-001.jpg?AWSAccessKeyId=KEY&Signature=SIG&Expires=9999';

// ─── Helpers ──────────────────────────────────────────────────────────────────

function makeAuthService(user: AuthUser | null): AuthService {
  return { currentUser: signal(user) };
}

// ─── 1. Auth interceptor + LessonsStore interaction ───────────────────────────

describe('Integration: auth interceptor attaches X-User-Id to API requests', () => {
  let controller: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(withInterceptors([authInterceptor])),
        provideHttpClientTesting(),
        {
          provide: AUTH_SERVICE_TOKEN,
          useValue: makeAuthService({ userId: 'user_test_01', name: 'Test Student' }),
        },
      ],
    });
    controller = TestBed.inject(HttpTestingController);
  });

  afterEach(() => {
    controller.verify();
    TestBed.resetTestingModule();
  });

  it('LessonsStore.loadLessons() outgoing request carries X-User-Id: user_test_01', () => {
    // Injecting the store triggers onInit → loadLessons() → GET /lessons
    TestBed.inject(LessonsStore);

    const req = controller.expectOne(`${API_BASE}/lessons`);
    expect(req.request.headers.get('X-User-Id')).toBe('user_test_01');
    req.flush({ lessons: [] });
  });
});

// ─── 2. S3 bypass — interceptor must NOT attach X-User-Id to S3 PUT ───────────

describe('Integration: S3 pre-signed PUT does not receive X-User-Id header', () => {
  let http: HttpClient;
  let controller: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(withInterceptors([authInterceptor])),
        provideHttpClientTesting(),
        {
          provide: AUTH_SERVICE_TOKEN,
          useValue: makeAuthService({ userId: 'user_test_01', name: 'Test Student' }),
        },
      ],
    });
    http = TestBed.inject(HttpClient);
    controller = TestBed.inject(HttpTestingController);
  });

  afterEach(() => {
    controller.verify();
    TestBed.resetTestingModule();
  });

  it('PUT to S3 pre-signed URL has no X-User-Id header even when a user is authenticated', () => {
    http.put(S3_PUT_URL, new Blob(['img']), {
      headers: { 'Content-Type': 'image/jpeg' },
      responseType: 'text',
    }).subscribe();

    const req = controller.expectOne(S3_PUT_URL);
    expect(req.request.headers.has('X-User-Id')).toBeFalse();
    req.flush('');
  });

  it('concurrent API request still receives X-User-Id while S3 PUT does not', () => {
    // Simulate what HttpTranscriptionService does: POST to API then PUT to S3
    http.post(`${API_BASE}/problems/prob_01/submissions`, { type: 'image', objectKey: 'k' }).subscribe();
    const apiReq = controller.expectOne(`${API_BASE}/problems/prob_01/submissions`);
    expect(apiReq.request.headers.get('X-User-Id')).toBe('user_test_01');
    apiReq.flush({ submissionId: 'sub_001', transcriptionId: 'tx_001', status: 'pending' });

    http.put(S3_PUT_URL, new Blob(['img']), { responseType: 'text' }).subscribe();
    const s3Req = controller.expectOne(S3_PUT_URL);
    expect(s3Req.request.headers.has('X-User-Id')).toBeFalse();
    s3Req.flush('');
  });
});

// ─── 3. ProgressStore load-then-update round-trip ─────────────────────────────

describe('Integration: ProgressStore load then recordVerdict triggers PUT', () => {
  let store: InstanceType<typeof ProgressStore>;
  let controller: HttpTestingController;

  const LESSON_ID = 'lesson_derivatives_intro';

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(withInterceptors([authInterceptor])),
        provideHttpClientTesting(),
        {
          provide: AUTH_SERVICE_TOKEN,
          useValue: makeAuthService({ userId: 'user_test_01', name: 'Test Student' }),
        },
      ],
    });
    store = TestBed.inject(ProgressStore);
    controller = TestBed.inject(HttpTestingController);
  });

  afterEach(() => {
    controller.verify();
    TestBed.resetTestingModule();
  });

  it('after load() returns in_progress, recordVerdict(1.0) PUTs completed status with completedAt present', () => {
    // Step 1 — load existing progress from the server
    store.load(LESSON_ID);
    const getReq = controller.expectOne(`${API_BASE}/progress/${LESSON_ID}`);
    expect(getReq.request.method).toBe('GET');
    getReq.flush({ status: 'in_progress', lastScore: 0.5, completedAt: null });

    // Verify state loaded correctly
    expect(store.progress()[LESSON_ID].status).toBe('in_progress');
    expect(store.progress()[LESSON_ID].lastScore).toBe(0.5);

    // Step 2 — record a perfect score
    store.recordVerdict(LESSON_ID, 'prob_power_rule_01', 1.0);

    // Should emit a PUT with completed status
    const putReq = controller.expectOne(`${API_BASE}/progress/${LESSON_ID}`);
    expect(putReq.request.method).toBe('PUT');

    const body = putReq.request.body as Record<string, unknown>;
    expect(body['status']).toBe('completed');
    expect(body['lastScore']).toBe(1.0);

    // completedAt must be present (non-empty ISO string) because score >= 1.0
    expect(body['completedAt']).toBeTruthy();
    expect(typeof body['completedAt']).toBe('string');
    // Validate it is a parseable ISO date
    const parsed = new Date(body['completedAt'] as string);
    expect(isNaN(parsed.getTime())).toBeFalse();

    putReq.flush({ status: 'completed', lastScore: 1.0, completedAt: body['completedAt'] });
  });
});

// ─── 4. ProgressStore.update() omits completedAt when null ────────────────────

describe('Integration: ProgressStore.update() with null completedAt omits the key from PUT body', () => {
  let store: InstanceType<typeof ProgressStore>;
  let controller: HttpTestingController;

  const LESSON_ID = 'lesson_derivatives_intro';

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(withInterceptors([authInterceptor])),
        provideHttpClientTesting(),
        {
          provide: AUTH_SERVICE_TOKEN,
          useValue: makeAuthService({ userId: 'user_test_01', name: 'Test Student' }),
        },
      ],
    });
    store = TestBed.inject(ProgressStore);
    controller = TestBed.inject(HttpTestingController);
  });

  afterEach(() => {
    controller.verify();
    TestBed.resetTestingModule();
  });

  it('PUT body does not contain a completedAt key when completedAt is null', () => {
    store.update(LESSON_ID, { status: 'in_progress', lastScore: 0.5, completedAt: null });

    const req = controller.expectOne(`${API_BASE}/progress/${LESSON_ID}`);
    expect(req.request.method).toBe('PUT');

    const body = req.request.body as Record<string, unknown>;

    // The key must be absent entirely — not present as empty string, null, or undefined
    expect(Object.prototype.hasOwnProperty.call(body, 'completedAt')).toBeFalse();

    // Other fields are still present
    expect(body['status']).toBe('in_progress');
    expect(body['lastScore']).toBe(0.5);

    req.flush({ status: 'in_progress', lastScore: 0.5, completedAt: null });
  });

  it('PUT body contains completedAt when it is a non-null ISO string', () => {
    const isoDate = '2026-05-09T12:00:00.000Z';
    store.update(LESSON_ID, { status: 'completed', lastScore: 1.0, completedAt: isoDate });

    const req = controller.expectOne(`${API_BASE}/progress/${LESSON_ID}`);
    const body = req.request.body as Record<string, unknown>;
    expect(body['completedAt']).toBe(isoDate);

    req.flush({ status: 'completed', lastScore: 1.0, completedAt: isoDate });
  });
});
