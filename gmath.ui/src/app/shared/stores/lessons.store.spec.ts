import { TestBed } from '@angular/core/testing';
import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { LessonsStore } from './lessons.store';
import { MOCK_LESSONS } from '../mock-data/lessons.mock';
import { Lesson } from '../models/lesson.model';

const API_BASE = 'http://localhost:8080';

describe('LessonsStore', () => {
  let store: InstanceType<typeof LessonsStore>;
  let controller: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
      ],
    });
    store = TestBed.inject(LessonsStore);
    controller = TestBed.inject(HttpTestingController);
  });

  afterEach(() => {
    controller.verify();
  });

  it('should start with loading true before HTTP response arrives', () => {
    expect(store.loading()).toBe(true);
    controller.expectOne(`${API_BASE}/lessons`).flush({ lessons: [] });
  });

  it('should populate lessons signal after HTTP response', () => {
    controller.expectOne(`${API_BASE}/lessons`).flush({ lessons: MOCK_LESSONS });
    expect(store.lessons()).toEqual(MOCK_LESSONS);
  });

  it('should have loading false after successful HTTP response', () => {
    controller.expectOne(`${API_BASE}/lessons`).flush({ lessons: MOCK_LESSONS });
    expect(store.loading()).toBe(false);
  });

  it('should have no error after successful HTTP response', () => {
    controller.expectOne(`${API_BASE}/lessons`).flush({ lessons: MOCK_LESSONS });
    expect(store.error()).toBeNull();
  });

  it('should set error "Not found" on 404 response', () => {
    controller
      .expectOne(`${API_BASE}/lessons`)
      .flush('Not Found', { status: 404, statusText: 'Not Found' });
    expect(store.error()).toBe('Not found');
    expect(store.loading()).toBe(false);
  });

  it('should set generic error message on non-404 error response', () => {
    controller
      .expectOne(`${API_BASE}/lessons`)
      .flush('Server Error', { status: 500, statusText: 'Internal Server Error' });
    expect(store.error()).toBe('Failed to load lessons');
    expect(store.loading()).toBe(false);
  });

  it('should set selectedLessonId and update selectedLesson computed when selectLesson is called', () => {
    controller.expectOne(`${API_BASE}/lessons`).flush({ lessons: MOCK_LESSONS });
    const targetId = MOCK_LESSONS[0].id;
    store.selectLesson(targetId);
    expect(store.selectedLessonId()).toBe(targetId);
    expect(store.selectedLesson()?.id).toBe(targetId);
  });

  it('should return null for selectedLesson when an unknown ID is selected', () => {
    controller.expectOne(`${API_BASE}/lessons`).flush({ lessons: MOCK_LESSONS });
    store.selectLesson('nonexistent_lesson_id');
    expect(store.selectedLesson()).toBeNull();
  });

  it('should return null for selectedLesson when no lesson is selected', () => {
    controller.expectOne(`${API_BASE}/lessons`).flush({ lessons: MOCK_LESSONS });
    expect(store.selectedLessonId()).toBeNull();
    expect(store.selectedLesson()).toBeNull();
  });

  it('should match MOCK_LESSONS length after HTTP response', () => {
    controller.expectOne(`${API_BASE}/lessons`).flush({ lessons: MOCK_LESSONS });
    expect(store.lessons().length).toBe(MOCK_LESSONS.length);
  });

  it('should fire a GET request to /lessons on init', () => {
    const req = controller.expectOne(`${API_BASE}/lessons`);
    expect(req.request.method).toBe('GET');
    req.flush({ lessons: [] });
  });

  it('should reload lessons when loadLessons is called manually after initial load', () => {
    // Respond to the onInit call
    controller.expectOne(`${API_BASE}/lessons`).flush({ lessons: [] });
    expect(store.lessons().length).toBe(0);

    // Manually reload
    store.loadLessons();
    const lessons: Lesson[] = [
      {
        id: 'lesson_01',
        schemaVersion: '1.0',
        kind: 'lesson',
        metadata: {
          title: 'Test Lesson',
          topic: 'math',
          difficulty: 1,
          prerequisites: [],
          estimatedMinutes: 10,
          tags: [],
        },
        blocks: [],
      },
    ];
    controller.expectOne(`${API_BASE}/lessons`).flush({ lessons });
    expect(store.lessons().length).toBe(1);
  });
});
