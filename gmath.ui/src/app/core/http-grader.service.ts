import { Injectable, inject } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';
import { environment } from '../../environments/environment';
import { GraderService, GradeSubmission } from './grader.service';
import { GradeResult } from '../shared/models/grade-result.model';

@Injectable({ providedIn: 'root' })
export class HttpGraderService implements GraderService {
  private http = inject(HttpClient);

  grade(problemId: string, submission: GradeSubmission): Observable<GradeResult> {
    const body = submissionToInput(submission);
    return this.http.post<GradeResult>(
      `${environment.apiBaseUrl}/problems/${problemId}/submissions`,
      body,
    );
  }
}

function submissionToInput(submission: GradeSubmission): Record<string, unknown> {
  switch (submission.type) {
    case 'symbolic':       return { type: 'symbolic', value: submission.value };
    case 'numeric':        return { type: 'numeric', value: submission.value };
    case 'multipleChoice': return { type: 'multipleChoice', selectedIds: submission.selectedIds };
    case 'freeform':       return { type: 'freeform', text: submission.text };
    default: {
      const _exhaustive: never = submission;
      throw new Error(`Unhandled submission type: ${(_exhaustive as { type: string }).type}`);
    }
  }
}
