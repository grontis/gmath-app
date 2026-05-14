import { TestBed } from '@angular/core/testing';
import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { HttpGraderService } from './http-grader.service';
import { GradeSubmission } from './grader.service';
import { GradeResult } from '../shared/models/grade-result.model';

const API_BASE = 'http://localhost:8080';
const PROBLEM_ID = 'prob_power_rule_01';

const MOCK_GRADE_RESULT: GradeResult = {
  submissionId: 'sub_001',
  verdict: 'correct',
  score: 1.0,
  feedback: { summary: 'Well done', blocks: [] },
  diagnostics: { graderUsed: 'symbolic', processingMs: 42, model: null, costUsd: 0 },
  error: null,
};

describe('HttpGraderService', () => {
  let service: HttpGraderService;
  let controller: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        HttpGraderService,
        provideHttpClient(),
        provideHttpClientTesting(),
      ],
    });
    service = TestBed.inject(HttpGraderService);
    controller = TestBed.inject(HttpTestingController);
  });

  afterEach(() => {
    controller.verify();
  });

  it('should be created', () => {
    expect(service).toBeTruthy();
  });

  it('should POST symbolic submission with correct body shape', () => {
    const submission: GradeSubmission = { type: 'symbolic', value: '3x^2 + 2' };

    service.grade(PROBLEM_ID, submission).subscribe();

    const req = controller.expectOne(`${API_BASE}/problems/${PROBLEM_ID}/submissions`);
    expect(req.request.method).toBe('POST');
    expect(req.request.body).toEqual({ type: 'symbolic', value: '3x^2 + 2' });
    req.flush(MOCK_GRADE_RESULT);
  });

  it('should POST numeric submission with correct body shape', () => {
    const submission: GradeSubmission = { type: 'numeric', value: 42 };

    service.grade(PROBLEM_ID, submission).subscribe();

    const req = controller.expectOne(`${API_BASE}/problems/${PROBLEM_ID}/submissions`);
    expect(req.request.method).toBe('POST');
    expect(req.request.body).toEqual({ type: 'numeric', value: 42 });
    req.flush(MOCK_GRADE_RESULT);
  });

  it('should POST multipleChoice submission with correct body shape', () => {
    const submission: GradeSubmission = { type: 'multipleChoice', selectedIds: ['choice_a', 'choice_c'] };

    service.grade(PROBLEM_ID, submission).subscribe();

    const req = controller.expectOne(`${API_BASE}/problems/${PROBLEM_ID}/submissions`);
    expect(req.request.method).toBe('POST');
    expect(req.request.body).toEqual({ type: 'multipleChoice', selectedIds: ['choice_a', 'choice_c'] });
    req.flush(MOCK_GRADE_RESULT);
  });

  it('should POST freeform submission with correct body shape', () => {
    const submission: GradeSubmission = { type: 'freeform', text: 'The derivative is 3x^2.' };

    service.grade(PROBLEM_ID, submission).subscribe();

    const req = controller.expectOne(`${API_BASE}/problems/${PROBLEM_ID}/submissions`);
    expect(req.request.method).toBe('POST');
    expect(req.request.body).toEqual({ type: 'freeform', text: 'The derivative is 3x^2.' });
    req.flush(MOCK_GRADE_RESULT);
  });

  it('should emit the GradeResult returned by the API', () => {
    const submission: GradeSubmission = { type: 'symbolic', value: 'x' };
    let result: GradeResult | undefined;

    service.grade(PROBLEM_ID, submission).subscribe({ next: (r) => { result = r; } });

    const req = controller.expectOne(`${API_BASE}/problems/${PROBLEM_ID}/submissions`);
    req.flush(MOCK_GRADE_RESULT);

    expect(result).toEqual(MOCK_GRADE_RESULT);
  });

  it('should use the correct problemId in the URL', () => {
    const otherId = 'prob_numeric_example_01';
    const submission: GradeSubmission = { type: 'numeric', value: 7 };

    service.grade(otherId, submission).subscribe();

    const req = controller.expectOne(`${API_BASE}/problems/${otherId}/submissions`);
    expect(req.request.url).toContain(otherId);
    req.flush(MOCK_GRADE_RESULT);
  });
});
