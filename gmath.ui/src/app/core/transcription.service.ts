import { InjectionToken } from '@angular/core';
import { Observable } from 'rxjs';
import { TranscriptionResult } from '../shared/models/transcription.model';

export interface TranscriptionService {
  transcribe(problemId: string, file: File): Observable<TranscriptionResult>;
}

export const TRANSCRIPTION_SERVICE_TOKEN = new InjectionToken<TranscriptionService>('TranscriptionService');
