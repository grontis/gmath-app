import { fakeAsync, tick } from '@angular/core/testing';
import { MockTranscriptionService } from './mock-transcription.service';
import { TranscriptionResult } from '../models/transcription.model';

describe('MockTranscriptionService', () => {
  it('should create with default delay', () => {
    const service = new MockTranscriptionService();
    expect(service).toBeTruthy();
    expect(service.delayMs).toBe(2500);
  });

  it('should emit MOCK_TRANSCRIPTION_RESULT and complete after default 2500ms delay', fakeAsync(() => {
    const service = new MockTranscriptionService();
    let emitted: TranscriptionResult | undefined;
    let completed = false;

    service.transcribe('prob_test_01', new File([], 'test.png')).subscribe({
      next: (result) => { emitted = result; },
      complete: () => { completed = true; },
    });

    // Should not emit before the delay
    tick(2499);
    expect(emitted).toBeUndefined();

    tick(1); // total: 2500ms
    expect(emitted).toBeDefined();
    expect(completed).toBe(true);
  }));

  it('should emit a TranscriptionResult with the expected shape', fakeAsync(() => {
    const service = new MockTranscriptionService();
    service.delayMs = 100;
    let result: TranscriptionResult | undefined;

    service.transcribe('prob_test_01', new File([], 'hw.jpg')).subscribe({
      next: (r) => { result = r; },
    });

    tick(100);

    expect(result).toBeDefined();
    expect(result!.transcriptionId).toBeTruthy();
    expect(result!.finalAnswer).toBeDefined();
    expect(typeof result!.finalAnswer.latex).toBe('string');
    expect(typeof result!.finalAnswer.confidence).toBe('number');
    expect(Array.isArray(result!.steps)).toBe(true);
    expect(result!.diagnostics).toBeDefined();
    expect('error' in result!).toBe(true);
  }));

  it('should emit finalAnswer.latex of "3x^2 + 2" (MOCK_TRANSCRIPTION_RESULT)', fakeAsync(() => {
    const service = new MockTranscriptionService();
    service.delayMs = 0;
    let result: TranscriptionResult | undefined;

    service.transcribe('prob_test_01', new File([], 'test.png')).subscribe({
      next: (r) => { result = r; },
    });

    tick(0);
    expect(result!.finalAnswer.latex).toBe('3x^2 + 2');
  }));

  it('should respect a custom delay set via the delayMs field', fakeAsync(() => {
    const service = new MockTranscriptionService();
    service.delayMs = 500;
    let emitted = false;

    service.transcribe('prob_test_01', new File([], 'img.png')).subscribe({
      next: () => { emitted = true; },
    });

    tick(499);
    expect(emitted).toBe(false);

    tick(1); // total 500ms
    expect(emitted).toBe(true);
  }));

  it('should ignore the problemId parameter (mock always returns same result)', fakeAsync(() => {
    const service = new MockTranscriptionService();
    service.delayMs = 0;
    let result: TranscriptionResult | undefined;

    service.transcribe('any_problem_id', new File([], 'img.png')).subscribe({
      next: (r) => { result = r; },
    });

    tick(0);
    expect(result).toBeDefined();
    expect(result!.finalAnswer.latex).toBe('3x^2 + 2');
  }));
});
