import { GradeResult } from '../models/grade-result.model';

export function mockGradeResult(correct: boolean): GradeResult {
  return {
    submissionId: 'sub_mock_01',
    verdict: correct ? 'correct' : 'incorrect',
    score: correct ? 1.0 : 0.0,
    feedback: {
      summary: correct ? 'Correct.' : 'Not quite — review the power rule.',
      blocks: [
        {
          type: 'prose',
          markdown: correct
            ? 'Nice — power rule applied cleanly.'
            : 'Remember: the power rule gives $f\'(x) = n x^{n-1}$.',
        },
      ],
    },
    diagnostics: {
      graderUsed: 'symbolic_v1',
      processingMs: 84,
      model: null,
      costUsd: 0,
    },
    error: null,
  };
}
