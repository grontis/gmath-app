import { TestBed } from '@angular/core/testing';
import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { signal } from '@angular/core';
import { HttpTranscriptionService } from './http-transcription.service';
import { AUTH_SERVICE_TOKEN, AuthService, AuthUser } from './auth.service';

const API_BASE = 'http://localhost:8080';
const PROBLEM_ID = 'prob_power_rule_01';
const SUBMISSION_ID = 'sub_sse_001';
const UPLOAD_URL = 'https://s3.amazonaws.com/bucket/key?AWSAccessKeyId=abc&sig=xyz';
const OBJECT_KEY = 'uploads/image-001.jpg';

// ─── Mock EventSource ─────────────────────────────────────────────────────────

class MockEventSource {
  static instance: MockEventSource;
  url: string;
  onerror: (() => void) | null = null;
  private listeners: Record<string, ((e: Event) => void)[]> = {};

  constructor(url: string) {
    this.url = url;
    MockEventSource.instance = this;
  }

  addEventListener(event: string, handler: (e: Event) => void): void {
    if (!this.listeners[event]) this.listeners[event] = [];
    this.listeners[event].push(handler);
  }

  emit(event: string, data: unknown): void {
    const msg = new MessageEvent(event, { data: JSON.stringify(data) });
    (this.listeners[event] ?? []).forEach(h => h(msg));
  }

  close(): void {}
}

// ─── Helpers ──────────────────────────────────────────────────────────────────

function makeAuthService(user: AuthUser | null): AuthService {
  return { currentUser: signal(user) };
}

describe('HttpTranscriptionService', () => {
  let service: HttpTranscriptionService;
  let controller: HttpTestingController;

  beforeEach(() => {
    (window as unknown as Record<string, unknown>)['EventSource'] = MockEventSource;

    TestBed.configureTestingModule({
      providers: [
        HttpTranscriptionService,
        provideHttpClient(),
        provideHttpClientTesting(),
        {
          provide: AUTH_SERVICE_TOKEN,
          useValue: makeAuthService({ userId: 'user_01', name: 'Test User' }),
        },
      ],
    });

    service = TestBed.inject(HttpTranscriptionService);
    controller = TestBed.inject(HttpTestingController);
  });

  afterEach(() => {
    controller.verify();
  });

  // ─── Happy path ─────────────────────────────────────────────────────────────

  it('should execute all 4 pipeline steps in order and emit the transcription result', () => {
    const mockFile = new File(['image-data'], 'photo.jpg', { type: 'image/jpeg' });
    const expectedResult = {
      finalAnswer: { latex: 'x^2', plainText: 'x squared' },
      steps: [],
    };

    let emittedResult: unknown;
    let completed = false;

    service.transcribe(PROBLEM_ID, mockFile).subscribe({
      next: (r) => { emittedResult = r; },
      complete: () => { completed = true; },
    });

    // Step 1: POST to upload-url
    const uploadUrlReq = controller.expectOne(`${API_BASE}/problems/${PROBLEM_ID}/upload-url`);
    expect(uploadUrlReq.request.method).toBe('POST');
    uploadUrlReq.flush({ uploadUrl: UPLOAD_URL, objectKey: OBJECT_KEY });

    // Step 2: PUT to S3 (external URL — no auth header expected)
    const s3Req = controller.expectOne(UPLOAD_URL);
    expect(s3Req.request.method).toBe('PUT');
    s3Req.flush('');

    // Step 3: POST image submission to API
    const submissionReq = controller.expectOne(`${API_BASE}/problems/${PROBLEM_ID}/submissions`);
    expect(submissionReq.request.method).toBe('POST');
    expect(submissionReq.request.body).toEqual({ type: 'image', objectKey: OBJECT_KEY });
    submissionReq.flush({ submissionId: SUBMISSION_ID, transcriptionId: 'tx_001', status: 'pending' });

    // Step 4: SSE stream — emit transcription_ready
    const es = MockEventSource.instance;
    expect(es).toBeDefined();
    expect(es.url).toContain(PROBLEM_ID);
    expect(es.url).toContain(SUBMISSION_ID);

    es.emit('transcription_ready', expectedResult);

    expect(emittedResult).toEqual(expectedResult);
    expect(completed).toBeTrue();
  });

  it('should use the correct SSE URL with encoded userId', () => {
    const mockFile = new File(['img'], 'img.jpg', { type: 'image/jpeg' });

    service.transcribe(PROBLEM_ID, mockFile).subscribe({ error: () => {} });

    controller.expectOne(`${API_BASE}/problems/${PROBLEM_ID}/upload-url`).flush({
      uploadUrl: UPLOAD_URL,
      objectKey: OBJECT_KEY,
    });
    controller.expectOne(UPLOAD_URL).flush('');
    controller.expectOne(`${API_BASE}/problems/${PROBLEM_ID}/submissions`).flush({
      submissionId: SUBMISSION_ID,
      transcriptionId: 'tx_002',
      status: 'pending',
    });

    const es = MockEventSource.instance;
    expect(es.url).toContain(`/problems/${PROBLEM_ID}/submissions/${SUBMISSION_ID}/events`);
    expect(es.url).toContain('userId=user_01');

    // Resolve the observable to let afterEach controller.verify() pass
    es.emit('transcription_ready', { finalAnswer: { latex: 'y' }, steps: [] });
  });

  // ─── Error at upload-url step ────────────────────────────────────────────────

  it('should propagate an error when the upload-url POST fails', () => {
    const mockFile = new File(['img'], 'img.jpg', { type: 'image/jpeg' });
    let caughtError: unknown;

    service.transcribe(PROBLEM_ID, mockFile).subscribe({
      error: (e) => { caughtError = e; },
    });

    controller
      .expectOne(`${API_BASE}/problems/${PROBLEM_ID}/upload-url`)
      .flush('Not Found', { status: 404, statusText: 'Not Found' });

    expect(caughtError).toBeTruthy();
  });

  // ─── SSE onerror fires ───────────────────────────────────────────────────────

  it('should error the observable when SSE onerror fires (connection failure)', () => {
    const mockFile = new File(['img'], 'img.jpg', { type: 'image/jpeg' });
    let caughtError: unknown;

    service.transcribe(PROBLEM_ID, mockFile).subscribe({
      error: (e) => { caughtError = e; },
    });

    controller.expectOne(`${API_BASE}/problems/${PROBLEM_ID}/upload-url`).flush({
      uploadUrl: UPLOAD_URL,
      objectKey: OBJECT_KEY,
    });
    controller.expectOne(UPLOAD_URL).flush('');
    controller.expectOne(`${API_BASE}/problems/${PROBLEM_ID}/submissions`).flush({
      submissionId: SUBMISSION_ID,
      transcriptionId: 'tx_003',
      status: 'pending',
    });

    const es = MockEventSource.instance;
    // Trigger the connection-level error handler
    es.onerror!();

    expect(caughtError).toBeInstanceOf(Error);
    expect((caughtError as Error).message).toContain('SSE connection failed');
  });
});
