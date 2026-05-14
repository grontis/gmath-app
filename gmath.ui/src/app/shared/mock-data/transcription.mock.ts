import { TranscriptionResult } from '../models/transcription.model';

export const MOCK_TRANSCRIPTION_RESULT: TranscriptionResult = {
  transcriptionId: 'txn_mock_01',
  finalAnswer: {
    latex: '3x^2 + 2',
    confidence: 0.92,
  },
  steps: [
    { latex: 'f(x) = x^3 + 2x' },
    { latex: "f'(x) = 3x^2 + 2" },
  ],
  diagnostics: {
    model: 'claude-opus-4-7',
    processingMs: 4820,
    costUsd: 0.018,
  },
  error: null,
};
