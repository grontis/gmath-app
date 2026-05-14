import { Injectable } from '@angular/core';
import { Observable, timer, map } from 'rxjs';
import { TranscriptionService } from '../../core/transcription.service';
import { TranscriptionResult } from '../models/transcription.model';
import { MOCK_TRANSCRIPTION_RESULT } from './transcription.mock';

// Default delay for the mock transcription (2500ms simulates async vision LLM processing)
const DEFAULT_DELAY_MS = 2500;

@Injectable()
export class MockTranscriptionService implements TranscriptionService {
  // Configurable delay for tests — set this field directly on the instance
  delayMs: number = DEFAULT_DELAY_MS;

  transcribe(_problemId: string, _file: File): Observable<TranscriptionResult> {
    // Simulate async transcription delay; emits MOCK_TRANSCRIPTION_RESULT and completes
    return timer(this.delayMs).pipe(map(() => MOCK_TRANSCRIPTION_RESULT));
  }
}
