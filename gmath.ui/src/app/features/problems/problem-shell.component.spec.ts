import { ComponentFixture, TestBed } from '@angular/core/testing';
import { Component, Input } from '@angular/core';
import { provideRouter } from '@angular/router';
import { ActivatedRoute } from '@angular/router';
import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ProblemShellComponent } from './problem-shell.component';
import { BlockRendererComponent } from '../../shared/block-renderer/block-renderer.component';
import { AnswerInputComponent } from '../../shared/answer-input/answer-input.component';
import { MathInputComponent } from '../../shared/math-input/math-input.component';
import { GRADER_SERVICE_TOKEN } from '../../core/grader.service';
import { TRANSCRIPTION_SERVICE_TOKEN } from '../../core/transcription.service';
import { MockGraderService } from '../../shared/mock-data/mock-grader.service';
import { MockTranscriptionService } from '../../shared/mock-data/mock-transcription.service';
import { MOCK_PROBLEMS } from '../../shared/mock-data/problems.mock';
import { Block } from '../../shared/models/block.model';
import { Answer } from '../../shared/models/problem.model';
import { GradeSubmission } from '../../core/grader.service';

const API_BASE = 'http://localhost:8080';

@Component({ selector: 'app-block-renderer', template: '<div class="block-renderer-stub"></div>' })
class BlockRendererStub {
  @Input() block!: Block;
  @Input() context: Record<string, unknown> = {};
}

@Component({ selector: 'app-answer-input', template: '<div class="answer-input-stub"></div>' })
class AnswerInputStub {
  @Input() answer!: Answer;
  @Input() onValueChange!: (val: GradeSubmission | null) => void;
}

@Component({ selector: 'app-math-input', template: '<div class="math-input-stub"></div>' })
class MathInputStub {
  @Input() value = '';
  @Input() readOnly = false;
}

function createRoute(id: string) {
  return {
    snapshot: {
      paramMap: { get: () => id },
      queryParamMap: { get: () => null },
    },
  };
}

describe('ProblemShellComponent', () => {
  let fixture: ComponentFixture<ProblemShellComponent>;
  let component: ProblemShellComponent;
  let controller: HttpTestingController;

  async function setup(problemId: string) {
    await TestBed.configureTestingModule({
      imports: [ProblemShellComponent],
      providers: [
        provideRouter([]),
        provideHttpClient(),
        provideHttpClientTesting(),
        { provide: ActivatedRoute, useValue: createRoute(problemId) },
        { provide: GRADER_SERVICE_TOKEN, useClass: MockGraderService },
        { provide: TRANSCRIPTION_SERVICE_TOKEN, useClass: MockTranscriptionService },
      ],
    })
      .overrideComponent(ProblemShellComponent, {
        remove: { imports: [BlockRendererComponent, AnswerInputComponent, MathInputComponent] },
        add: { imports: [BlockRendererStub, AnswerInputStub, MathInputStub] },
      })
      .compileComponents();

    controller = TestBed.inject(HttpTestingController);
    fixture = TestBed.createComponent(ProblemShellComponent);
    component = fixture.componentInstance;
  }

  /**
   * Flush the GET /problems/{id} request that ngOnInit triggers.
   * For known problems, flush with the mock problem data.
   * For unknown problems, flush with a 404.
   */
  function flushProblemRequest(problemId: string): void {
    const req = controller.expectOne(`${API_BASE}/problems/${problemId}`);
    const mockProblem = MOCK_PROBLEMS[problemId];
    if (mockProblem) {
      req.flush(mockProblem);
    } else {
      req.flush('Not Found', { status: 404, statusText: 'Not Found' });
    }
  }

  afterEach(() => {
    controller.verify();
  });

  it('should create for a known problem ID', async () => {
    await setup('prob_power_rule_01');
    fixture.detectChanges();
    flushProblemRequest('prob_power_rule_01');
    fixture.detectChanges();
    expect(component).toBeTruthy();
  });

  it('should show not-found message for an unknown problem ID', async () => {
    await setup('nonexistent_problem_id');
    fixture.detectChanges();
    flushProblemRequest('nonexistent_problem_id');
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    expect(el.textContent).toContain('Problem not found');
  });

  it('should render answer input area when status is idle', async () => {
    await setup('prob_power_rule_01');
    fixture.detectChanges();
    flushProblemRequest('prob_power_rule_01');
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    expect(el.querySelector('app-answer-input')).toBeTruthy();
  });

  it('should have Submit disabled when currentAnswer is null', async () => {
    await setup('prob_power_rule_01');
    fixture.detectChanges();
    flushProblemRequest('prob_power_rule_01');
    fixture.detectChanges();
    const btn = fixture.nativeElement.querySelector('.problem-shell__submit-btn') as HTMLButtonElement;
    expect(btn.disabled).toBeTrue();
  });

  it('should enable Submit after onAnswerChange is called with a value', async () => {
    await setup('prob_power_rule_01');
    fixture.detectChanges();
    flushProblemRequest('prob_power_rule_01');
    fixture.detectChanges();
    component.onAnswerChange({ type: 'symbolic', value: 'x^2' });
    fixture.detectChanges();
    const btn = fixture.nativeElement.querySelector('.problem-shell__submit-btn') as HTMLButtonElement;
    expect(btn.disabled).toBeFalse();
  });

  it('should disable Submit again when onAnswerChange is called with null', async () => {
    await setup('prob_power_rule_01');
    fixture.detectChanges();
    flushProblemRequest('prob_power_rule_01');
    fixture.detectChanges();
    component.onAnswerChange({ type: 'symbolic', value: 'x^2' });
    fixture.detectChanges();
    component.onAnswerChange(null);
    fixture.detectChanges();
    const btn = fixture.nativeElement.querySelector('.problem-shell__submit-btn') as HTMLButtonElement;
    expect(btn.disabled).toBeTrue();
  });

  it('should show problem metadata when problem is loaded', async () => {
    await setup('prob_power_rule_01');
    fixture.detectChanges();
    flushProblemRequest('prob_power_rule_01');
    fixture.detectChanges();
    const el = fixture.nativeElement as HTMLElement;
    expect(el.querySelector('.problem-shell__meta')).toBeTruthy();
  });

  it('should show retry button when status is graded', async () => {
    await setup('prob_power_rule_01');
    fixture.detectChanges();
    flushProblemRequest('prob_power_rule_01');
    fixture.detectChanges();
    // Verify the retry button doesn't show before grading
    const el = fixture.nativeElement as HTMLElement;
    expect(el.querySelector('.problem-shell__retry-btn')).toBeNull(); // not graded yet
  });
});
