import { TestBed } from '@angular/core/testing';
import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ProgressStore, LessonProgress } from './progress.store';

const API_BASE = 'http://localhost:8080';

describe('ProgressStore', () => {
  let store: InstanceType<typeof ProgressStore>;
  let controller: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
      ],
    });
    store = TestBed.inject(ProgressStore);
    controller = TestBed.inject(HttpTestingController);
  });

  afterEach(() => {
    controller.verify();
  });

  it('should start with empty progress record and null error', () => {
    expect(store.progress()).toEqual({});
    expect(store.error()).toBeNull();
  });

  it('should record completed status when score is 1.0', () => {
    store.recordVerdict('lesson_01', 'prob_01', 1.0);
    // Flush the PUT request that recordVerdict triggers
    const req = controller.expectOne(`${API_BASE}/progress/lesson_01`);
    expect(req.request.method).toBe('PUT');
    req.flush({ status: 'completed', lastScore: 1.0, completedAt: new Date().toISOString() });

    const progress = store.progress()['lesson_01'];
    expect(progress).toBeDefined();
    expect(progress.status).toBe('completed');
    expect(progress.lastScore).toBe(1.0);
    expect(progress.completedAt).toBeTruthy();
  });

  it('should record in_progress status when score is less than 1.0', () => {
    store.recordVerdict('lesson_01', 'prob_01', 0.0);
    const req = controller.expectOne(`${API_BASE}/progress/lesson_01`);
    req.flush({ status: 'in_progress', lastScore: 0.0, completedAt: null });

    const progress = store.progress()['lesson_01'];
    expect(progress.status).toBe('in_progress');
    expect(progress.lastScore).toBe(0.0);
    expect(progress.completedAt).toBeNull();
  });

  it('should record in_progress for a partial score of 0.5', () => {
    store.recordVerdict('lesson_01', 'prob_01', 0.5);
    controller.expectOne(`${API_BASE}/progress/lesson_01`).flush({ status: 'in_progress', lastScore: 0.5, completedAt: null });
    expect(store.progress()['lesson_01'].status).toBe('in_progress');
  });

  it('should be a no-op when lessonId is null', () => {
    store.recordVerdict(null, 'prob_01', 1.0);
    controller.expectNone(`${API_BASE}/progress/lesson_01`);
    expect(store.progress()).toEqual({});
  });

  it('should update existing lesson progress on subsequent verdicts', () => {
    store.recordVerdict('lesson_01', 'prob_01', 0.0);
    controller.expectOne(`${API_BASE}/progress/lesson_01`).flush({ status: 'in_progress', lastScore: 0.0, completedAt: null });
    expect(store.progress()['lesson_01'].status).toBe('in_progress');

    store.recordVerdict('lesson_01', 'prob_02', 1.0);
    controller.expectOne(`${API_BASE}/progress/lesson_01`).flush({ status: 'completed', lastScore: 1.0, completedAt: new Date().toISOString() });
    expect(store.progress()['lesson_01'].status).toBe('completed');
    expect(store.progress()['lesson_01'].lastScore).toBe(1.0);
  });

  it('should track multiple lessons independently', () => {
    store.recordVerdict('lesson_01', 'prob_01', 1.0);
    controller.expectOne(`${API_BASE}/progress/lesson_01`).flush({ status: 'completed', lastScore: 1.0, completedAt: new Date().toISOString() });

    store.recordVerdict('lesson_02', 'prob_02', 0.0);
    controller.expectOne(`${API_BASE}/progress/lesson_02`).flush({ status: 'in_progress', lastScore: 0.0, completedAt: null });

    expect(store.progress()['lesson_01'].status).toBe('completed');
    expect(store.progress()['lesson_02'].status).toBe('in_progress');
  });

  // ─── load() method ─────────────────────────────────────────────────────────

  describe('load()', () => {
    it('should fire a GET request to /progress/{lessonId}', () => {
      store.load('lesson_01');
      const req = controller.expectOne(`${API_BASE}/progress/lesson_01`);
      expect(req.request.method).toBe('GET');
      req.flush({ status: 'in_progress', lastScore: 0.5, completedAt: null });
    });

    it('should populate progress after successful GET', () => {
      const serverData: LessonProgress = { status: 'in_progress', lastScore: 0.75, completedAt: null };
      store.load('lesson_01');
      controller.expectOne(`${API_BASE}/progress/lesson_01`).flush(serverData);
      expect(store.progress()['lesson_01']).toEqual(serverData);
    });

    it('should initialize to not_started on 404', () => {
      store.load('lesson_01');
      controller
        .expectOne(`${API_BASE}/progress/lesson_01`)
        .flush('Not Found', { status: 404, statusText: 'Not Found' });
      expect(store.progress()['lesson_01']).toEqual({
        status: 'not_started',
        lastScore: null,
        completedAt: null,
      });
      expect(store.error()).toBeNull();
    });

    it('should set error state on non-404 error', () => {
      store.load('lesson_01');
      controller
        .expectOne(`${API_BASE}/progress/lesson_01`)
        .flush('Server Error', { status: 500, statusText: 'Internal Server Error' });
      expect(store.error()).toBeTruthy();
    });
  });

  // ─── update() method ───────────────────────────────────────────────────────

  describe('update()', () => {
    it('should fire a PUT request to /progress/{lessonId} with correct body', () => {
      const data: LessonProgress = { status: 'completed', lastScore: 1.0, completedAt: '2026-05-09T00:00:00.000Z' };
      store.update('lesson_01', data);
      const req = controller.expectOne(`${API_BASE}/progress/lesson_01`);
      expect(req.request.method).toBe('PUT');
      expect(req.request.body).toEqual({
        status: 'completed',
        lastScore: 1.0,
        completedAt: '2026-05-09T00:00:00.000Z',
      });
      req.flush(data);
    });

    it('should omit completedAt from the request body when it is null', () => {
      const data: LessonProgress = { status: 'in_progress', lastScore: 0.5, completedAt: null };
      store.update('lesson_01', data);
      const req = controller.expectOne(`${API_BASE}/progress/lesson_01`);
      expect(Object.prototype.hasOwnProperty.call(req.request.body, 'completedAt')).toBeFalse();
      req.flush(data);
    });

    it('should set error state when PUT fails', () => {
      const data: LessonProgress = { status: 'in_progress', lastScore: 0.5, completedAt: null };
      store.update('lesson_01', data);
      controller
        .expectOne(`${API_BASE}/progress/lesson_01`)
        .flush('Server Error', { status: 500, statusText: 'Internal Server Error' });
      expect(store.error()).toBeTruthy();
    });
  });
});
