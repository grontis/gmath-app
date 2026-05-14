import { Block } from './block.model';

export type Verdict = 'correct' | 'incorrect' | 'partiallyCorrect' | 'ungradeable';

export interface GradingDiagnostics {
  graderUsed: string;
  processingMs: number;
  model: string | null;
  costUsd: number;
}

export interface GradeResult {
  submissionId: string;
  verdict: Verdict;
  score: number;
  feedback: {
    summary: string;
    blocks: Block[];
  };
  diagnostics: GradingDiagnostics;
  error: string | null;
}
