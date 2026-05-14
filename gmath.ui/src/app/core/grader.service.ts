import { InjectionToken } from '@angular/core';
import { Observable } from 'rxjs';
import { GradeResult } from '../shared/models/grade-result.model';

// Discriminated union matching the architecture spec §4 /grade payload
export type GradeSubmission =
  | { type: 'symbolic'; value: string }
  | { type: 'numeric'; value: number; unit?: string }
  | { type: 'multipleChoice'; selectedIds: string[] }
  | { type: 'freeform'; text: string };

export interface GraderService {
  grade(problemId: string, submission: GradeSubmission): Observable<GradeResult>;
}

export const GRADER_SERVICE_TOKEN = new InjectionToken<GraderService>('GraderService');
