import { Block } from './block.model';
import { TranscriptionResult } from './transcription.model';
import { Verdict } from './grade-result.model';

export type SubmissionStatus =
  | 'idle'
  | 'pending'
  | 'awaiting_transcription'
  | 'transcription_ready'
  | 'grading'
  | 'graded'
  | 'error';

export interface SubmissionState {
  status: SubmissionStatus;
  transcription: TranscriptionResult | null;
  verdict: Verdict | null;
  feedback: Block[] | null;
}
