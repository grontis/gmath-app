import { Injectable, inject } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable, switchMap } from 'rxjs';
import { environment } from '../../environments/environment';
import { AUTH_SERVICE_TOKEN } from './auth.service';
import { TranscriptionService } from './transcription.service';
import { TranscriptionResult } from '../shared/models/transcription.model';

interface UploadUrlResponse { uploadUrl: string; objectKey: string; }
interface ImageSubmissionResponse { submissionId: string; transcriptionId: string; status: string; }

@Injectable({ providedIn: 'root' })
export class HttpTranscriptionService implements TranscriptionService {
  private http = inject(HttpClient);
  private auth = inject(AUTH_SERVICE_TOKEN);

  transcribe(problemId: string, file: File): Observable<TranscriptionResult> {
    return this.http
      .post<UploadUrlResponse>(`${environment.apiBaseUrl}/problems/${problemId}/upload-url`, {})
      .pipe(
        switchMap(({ uploadUrl, objectKey }) =>
          this.http.put(uploadUrl, file, {
            headers: { 'Content-Type': file.type },
            responseType: 'text',
          }).pipe(
            switchMap(() =>
              this.http.post<ImageSubmissionResponse>(
                `${environment.apiBaseUrl}/problems/${problemId}/submissions`,
                { type: 'image', objectKey },
              ).pipe(
                switchMap(({ submissionId }) =>
                  this.openSseStream(problemId, submissionId),
                ),
              ),
            ),
          ),
        ),
      );
  }

  private openSseStream(problemId: string, submissionId: string): Observable<TranscriptionResult> {
    const userId = this.auth.currentUser()?.userId ?? '';
    const url = `${environment.apiBaseUrl}/problems/${problemId}/submissions/${submissionId}/events?userId=${encodeURIComponent(userId)}`;
    return new Observable(observer => {
      const es = new EventSource(url);

      const timeoutId = setTimeout(() => {
        observer.error(new Error('Transcription timed out'));
        es.close();
      }, 60_000);

      es.addEventListener('transcription_ready', (e) => {
        clearTimeout(timeoutId);
        observer.next(JSON.parse((e as MessageEvent).data) as TranscriptionResult);
        observer.complete();
        es.close();
      });

      // Named 'error' event sent by the server — carries JSON data
      es.addEventListener('error', (e) => {
        clearTimeout(timeoutId);
        try {
          observer.error(JSON.parse((e as MessageEvent).data));
        } catch {
          observer.error(new Error('Server error during transcription'));
        }
        es.close();
      });

      // Connection-level failure (network drop, server 5xx before SSE headers)
      es.onerror = () => {
        clearTimeout(timeoutId);
        observer.error(new Error('SSE connection failed'));
        es.close();
      };

      return () => {
        clearTimeout(timeoutId);
        es.close();
      };
    });
  }
}
