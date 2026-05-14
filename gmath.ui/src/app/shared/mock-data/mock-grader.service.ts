import { Injectable } from '@angular/core';
import { Observable, timer, map } from 'rxjs';
import { GraderService, GradeSubmission } from '../../core/grader.service';
import { GradeResult } from '../models/grade-result.model';
import { mockGradeResult } from './grade-result.mock';

@Injectable()
export class MockGraderService implements GraderService {
  grade(_problemId: string, _submission: GradeSubmission): Observable<GradeResult> {
    // Simulate ~150ms server delay; always returns a correct result (real grader wired in Phase D)
    return timer(150).pipe(map(() => mockGradeResult(true)));
  }
}
