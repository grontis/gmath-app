import { TestBed, fakeAsync, tick } from '@angular/core/testing';
import { of, Subject, throwError } from 'rxjs';
import { SubmissionStore } from './submission.store';
import { GRADER_SERVICE_TOKEN } from '../../core/grader.service';
import { TRANSCRIPTION_SERVICE_TOKEN } from '../../core/transcription.service';
import { mockGradeResult } from '../mock-data/grade-result.mock';
import { MOCK_TRANSCRIPTION_RESULT } from '../mock-data/transcription.mock';
import { GradeResult } from '../models/grade-result.model';

const PROBLEM_ID = 'prob_test_01';

describe('SubmissionStore', () => {
  let store: InstanceType<typeof SubmissionStore>;

  function setupStore(graderImpl: object, transcriptionImpl: object): void {
    TestBed.configureTestingModule({
      providers: [
        { provide: GRADER_SERVICE_TOKEN, useValue: graderImpl },
        { provide: TRANSCRIPTION_SERVICE_TOKEN, useValue: transcriptionImpl },
      ],
    });
    store = TestBed.inject(SubmissionStore);
  }

  function defaultTranscription() {
    return { transcribe: () => of(MOCK_TRANSCRIPTION_RESULT) };
  }

  afterEach(() => {
    TestBed.resetTestingModule();
  });

  // ─── initSubmission ─────────────────────────────────────────────────────────

  describe('initSubmission', () => {
    beforeEach(() => {
      setupStore({ grade: () => of(mockGradeResult(true)) }, defaultTranscription());
    });

    it('should start with empty submissions map', () => {
      expect(store.submissions()).toEqual({});
    });

    it('should set status to idle after initSubmission', () => {
      store.initSubmission(PROBLEM_ID);
      expect(store.submissions()[PROBLEM_ID].status).toBe('idle');
    });

    it('should initialize transcription, verdict, and feedback to null', () => {
      store.initSubmission(PROBLEM_ID);
      const sub = store.submissions()[PROBLEM_ID];
      expect(sub.transcription).toBeNull();
      expect(sub.verdict).toBeNull();
      expect(sub.feedback).toBeNull();
    });

    it('should be a no-op if initSubmission is called after submission has been initialized', () => {
      // first init
      store.initSubmission(PROBLEM_ID);
      // Manually reach grading state via synchronous grader
      store.submitAnswer(PROBLEM_ID, { type: 'symbolic', value: 'x' });
      // status is now 'graded' (synchronous of())
      const statusAfterSubmit = store.submissions()[PROBLEM_ID].status;
      // second init call should be a no-op — already initialized
      store.initSubmission(PROBLEM_ID);
      expect(store.submissions()[PROBLEM_ID].status).toBe(statusAfterSubmit);
    });
  });

  // ─── Non-image path: initSubmission → submitAnswer → graded ─────────────────

  describe('submitAnswer — non-image path', () => {
    it('should transition through grading to graded with a delayed grader observable', fakeAsync(() => {
      // Use a controlled Subject so we can observe the intermediate grading state
      const graderSubject = new Subject<GradeResult>();
      setupStore({ grade: () => graderSubject.asObservable() }, defaultTranscription());

      store.initSubmission(PROBLEM_ID);
      store.submitAnswer(PROBLEM_ID, { type: 'symbolic', value: '3x^2 + 2' });

      // Before grader emits — should be 'grading'
      expect(store.submissions()[PROBLEM_ID].status).toBe('grading');

      // Grader emits result
      graderSubject.next(mockGradeResult(true));
      graderSubject.complete();
      tick(0);

      expect(store.submissions()[PROBLEM_ID].status).toBe('graded');
    }));

    it('should populate verdict after graded transition', fakeAsync(() => {
      const graderSubject = new Subject<GradeResult>();
      setupStore({ grade: () => graderSubject.asObservable() }, defaultTranscription());

      store.initSubmission(PROBLEM_ID);
      store.submitAnswer(PROBLEM_ID, { type: 'symbolic', value: '3x^2 + 2' });
      graderSubject.next(mockGradeResult(true));
      graderSubject.complete();
      tick(0);

      expect(store.submissions()[PROBLEM_ID].verdict).toBe('correct');
    }));

    it('should populate feedback blocks after graded transition', fakeAsync(() => {
      const graderSubject = new Subject<GradeResult>();
      setupStore({ grade: () => graderSubject.asObservable() }, defaultTranscription());

      store.initSubmission(PROBLEM_ID);
      store.submitAnswer(PROBLEM_ID, { type: 'symbolic', value: '3x^2 + 2' });
      graderSubject.next(mockGradeResult(true));
      graderSubject.complete();
      tick(0);

      expect(Array.isArray(store.submissions()[PROBLEM_ID].feedback)).toBe(true);
      expect(store.submissions()[PROBLEM_ID].feedback!.length).toBeGreaterThan(0);
    }));

    it('should clear verdict and feedback when transitioning to grading on re-submit', fakeAsync(() => {
      const graderSubject = new Subject<GradeResult>();
      setupStore({ grade: () => graderSubject.asObservable() }, defaultTranscription());

      store.initSubmission(PROBLEM_ID);
      store.submitAnswer(PROBLEM_ID, { type: 'symbolic', value: 'x' });
      // grading state — verdict and feedback are cleared
      expect(store.submissions()[PROBLEM_ID].verdict).toBeNull();
      expect(store.submissions()[PROBLEM_ID].feedback).toBeNull();
      graderSubject.next(mockGradeResult(true));
      graderSubject.complete();
      tick(0);
    }));

    it('should transition to error when grader emits an error', () => {
      setupStore(
        { grade: () => throwError(() => new Error('grader failure')) },
        defaultTranscription(),
      );
      store.initSubmission(PROBLEM_ID);
      store.submitAnswer(PROBLEM_ID, { type: 'symbolic', value: 'x' });
      // throwError is synchronous — status should be 'error' immediately
      expect(store.submissions()[PROBLEM_ID].status).toBe('error');
    });
  });

  // ─── Double-submit guard ─────────────────────────────────────────────────────

  describe('double-submit guard', () => {
    it('should be a no-op if submitAnswer is called while already grading', fakeAsync(() => {
      const graderSubject = new Subject<GradeResult>();
      setupStore({ grade: () => graderSubject.asObservable() }, defaultTranscription());

      store.initSubmission(PROBLEM_ID);
      store.submitAnswer(PROBLEM_ID, { type: 'symbolic', value: 'x' });
      // status is now 'grading' — second call should be a no-op
      store.submitAnswer(PROBLEM_ID, { type: 'symbolic', value: 'y' });
      expect(store.submissions()[PROBLEM_ID].status).toBe('grading');

      graderSubject.next(mockGradeResult(true));
      graderSubject.complete();
      tick(0);
    }));
  });

  // ─── Image path ─────────────────────────────────────────────────────────────

  describe('uploadImage — image transcription path', () => {
    it('should transition to awaiting_transcription synchronously when uploadImage is called', () => {
      // Use a Subject so transcription doesn't complete synchronously
      const transcriptionSubject = new Subject<typeof MOCK_TRANSCRIPTION_RESULT>();
      setupStore(
        { grade: () => of(mockGradeResult(true)) },
        { transcribe: () => transcriptionSubject.asObservable() },
      );

      store.initSubmission(PROBLEM_ID);
      store.uploadImage(PROBLEM_ID, new File([], 'img.png'));
      expect(store.submissions()[PROBLEM_ID].status).toBe('awaiting_transcription');

      transcriptionSubject.complete();
    });

    it('should transition to transcription_ready after the transcription observable emits', () => {
      const transcriptionSubject = new Subject<typeof MOCK_TRANSCRIPTION_RESULT>();
      setupStore(
        { grade: () => of(mockGradeResult(true)) },
        { transcribe: () => transcriptionSubject.asObservable() },
      );

      store.initSubmission(PROBLEM_ID);
      store.uploadImage(PROBLEM_ID, new File([], 'img.png'));
      transcriptionSubject.next(MOCK_TRANSCRIPTION_RESULT);
      transcriptionSubject.complete();

      expect(store.submissions()[PROBLEM_ID].status).toBe('transcription_ready');
    });

    it('should populate transcription data after transcription_ready', () => {
      const transcriptionSubject = new Subject<typeof MOCK_TRANSCRIPTION_RESULT>();
      setupStore(
        { grade: () => of(mockGradeResult(true)) },
        { transcribe: () => transcriptionSubject.asObservable() },
      );

      store.initSubmission(PROBLEM_ID);
      store.uploadImage(PROBLEM_ID, new File([], 'img.png'));
      transcriptionSubject.next(MOCK_TRANSCRIPTION_RESULT);
      transcriptionSubject.complete();

      expect(store.submissions()[PROBLEM_ID].transcription?.finalAnswer.latex).toBe('3x^2 + 2');
    });

    it('should transition to error when transcription observable emits an error', () => {
      setupStore(
        { grade: () => of(mockGradeResult(true)) },
        { transcribe: () => throwError(() => new Error('transcription failure')) },
      );

      store.initSubmission(PROBLEM_ID);
      store.uploadImage(PROBLEM_ID, new File([], 'img.png'));
      expect(store.submissions()[PROBLEM_ID].status).toBe('error');
    });

    it('should transition from transcription_ready to grading when confirmTranscription is called', () => {
      // Use Subject for grader so we can see the intermediate grading state
      const graderSubject = new Subject<GradeResult>();
      const transcriptionSubject = new Subject<typeof MOCK_TRANSCRIPTION_RESULT>();
      setupStore(
        { grade: () => graderSubject.asObservable() },
        { transcribe: () => transcriptionSubject.asObservable() },
      );

      store.initSubmission(PROBLEM_ID);
      store.uploadImage(PROBLEM_ID, new File([], 'img.png'));
      transcriptionSubject.next(MOCK_TRANSCRIPTION_RESULT);
      transcriptionSubject.complete();
      // now transcription_ready

      store.confirmTranscription(PROBLEM_ID, '3x^2 + 2');
      expect(store.submissions()[PROBLEM_ID].status).toBe('grading');

      graderSubject.next(mockGradeResult(true));
      graderSubject.complete();
    });

    it('should transition to graded after confirmTranscription grader emits', () => {
      const graderSubject = new Subject<GradeResult>();
      const transcriptionSubject = new Subject<typeof MOCK_TRANSCRIPTION_RESULT>();
      setupStore(
        { grade: () => graderSubject.asObservable() },
        { transcribe: () => transcriptionSubject.asObservable() },
      );

      store.initSubmission(PROBLEM_ID);
      store.uploadImage(PROBLEM_ID, new File([], 'img.png'));
      transcriptionSubject.next(MOCK_TRANSCRIPTION_RESULT);
      transcriptionSubject.complete();

      store.confirmTranscription(PROBLEM_ID, '3x^2 + 2');
      graderSubject.next(mockGradeResult(true));
      graderSubject.complete();

      expect(store.submissions()[PROBLEM_ID].status).toBe('graded');
    });

    it('should be a no-op if confirmTranscription is called while status is idle', () => {
      setupStore(
        { grade: () => of(mockGradeResult(true)) },
        defaultTranscription(),
      );
      store.initSubmission(PROBLEM_ID);
      // status is 'idle' — guard should fire
      store.confirmTranscription(PROBLEM_ID, 'x');
      expect(store.submissions()[PROBLEM_ID].status).toBe('idle');
    });
  });

  // ─── resetSubmission ─────────────────────────────────────────────────────────

  describe('resetSubmission', () => {
    it('should reset submission to idle and clear all fields', () => {
      setupStore({ grade: () => of(mockGradeResult(true)) }, defaultTranscription());
      store.initSubmission(PROBLEM_ID);
      // Synchronous grader — goes straight to graded
      store.submitAnswer(PROBLEM_ID, { type: 'symbolic', value: 'x' });
      store.resetSubmission(PROBLEM_ID);
      const sub = store.submissions()[PROBLEM_ID];
      expect(sub.status).toBe('idle');
      expect(sub.verdict).toBeNull();
      expect(sub.feedback).toBeNull();
      expect(sub.transcription).toBeNull();
    });
  });
});
