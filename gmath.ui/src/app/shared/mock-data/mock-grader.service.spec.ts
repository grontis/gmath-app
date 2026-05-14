import { fakeAsync, tick } from '@angular/core/testing';
import { MockGraderService } from './mock-grader.service';
import { GradeResult } from '../models/grade-result.model';

describe('MockGraderService', () => {
  let service: MockGraderService;

  beforeEach(() => {
    service = new MockGraderService();
  });

  it('should create', () => {
    expect(service).toBeTruthy();
  });

  it('should return an Observable that emits a GradeResult and completes after 150ms', fakeAsync(() => {
    let emitted: GradeResult | undefined;
    let completed = false;

    service.grade('prob_test', { type: 'symbolic', value: '3x^2 + 2' }).subscribe({
      next: (result) => { emitted = result; },
      complete: () => { completed = true; },
    });

    // Should not emit before delay
    expect(emitted).toBeUndefined();

    tick(150);

    expect(emitted).toBeDefined();
    expect(completed).toBe(true);
  }));

  it('should emit a GradeResult with the expected shape', fakeAsync(() => {
    let result: GradeResult | undefined;

    service.grade('prob_any', { type: 'numeric', value: 6 }).subscribe({
      next: (r) => { result = r; },
    });

    tick(150);

    expect(result).toBeDefined();
    expect(result!.submissionId).toBeTruthy();
    expect(result!.verdict).toBeTruthy();
    expect(typeof result!.score).toBe('number');
    expect(result!.feedback).toBeDefined();
    expect(Array.isArray(result!.feedback.blocks)).toBe(true);
    expect(result!.diagnostics).toBeDefined();
    expect('error' in result!).toBe(true);
  }));

  it('should return verdict "correct" (always-correct mock)', fakeAsync(() => {
    let result: GradeResult | undefined;
    service.grade('prob_test', { type: 'multipleChoice', selectedIds: ['choice_a'] }).subscribe({
      next: (r) => { result = r; },
    });
    tick(150);
    expect(result!.verdict).toBe('correct');
    expect(result!.score).toBe(1.0);
  }));
});
