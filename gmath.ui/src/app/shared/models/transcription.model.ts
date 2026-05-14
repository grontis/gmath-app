export interface TranscriptionDiagnostics {
  model: string;
  processingMs: number;
  costUsd: number;
}

export interface TranscriptionResult {
  transcriptionId: string;
  finalAnswer: {
    latex: string;
    confidence: number;
  };
  steps: Array<{ latex: string }>;
  diagnostics: TranscriptionDiagnostics;
  error: string | null;
}
