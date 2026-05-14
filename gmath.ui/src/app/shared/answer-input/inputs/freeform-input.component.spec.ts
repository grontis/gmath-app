import { ComponentFixture, TestBed } from '@angular/core/testing';
import { FreeformInputComponent } from './freeform-input.component';
import { Answer } from '../../models/problem.model';
import { GradeSubmission } from '../../../core/grader.service';

describe('FreeformInputComponent', () => {
  let fixture: ComponentFixture<FreeformInputComponent>;
  let component: FreeformInputComponent;

  // No FreeformAnswer type — use a cast
  const mockAnswer = { type: 'freeform' } as unknown as Answer;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [FreeformInputComponent],
    }).compileComponents();

    fixture = TestBed.createComponent(FreeformInputComponent);
    component = fixture.componentInstance;
    component.answer = mockAnswer;
    component.onValueChange = jasmine.createSpy('onValueChange');
    fixture.detectChanges();
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });

  it('should render a textarea', () => {
    const compiled = fixture.nativeElement as HTMLElement;
    const textarea = compiled.querySelector('.freeform-input');
    expect(textarea).toBeTruthy();
    expect(textarea?.tagName).toBe('TEXTAREA');
  });

  it('should call onValueChange with freeform submission when text is entered', () => {
    const mockEvent = { target: { value: 'This is my answer.' } } as unknown as Event;
    component.onInput(mockEvent);

    expect(component.onValueChange).toHaveBeenCalledWith({
      type: 'freeform',
      text: 'This is my answer.',
    } as GradeSubmission);
  });

  it('should call onValueChange with null when textarea is cleared', () => {
    const mockEvent = { target: { value: '' } } as unknown as Event;
    component.onInput(mockEvent);

    expect(component.onValueChange).toHaveBeenCalledWith(null);
  });

  it('should call onValueChange with the exact text from the textarea', () => {
    const mockEvent = { target: { value: 'multi-line\nanswer here' } } as unknown as Event;
    component.onInput(mockEvent);

    expect(component.onValueChange).toHaveBeenCalledWith({
      type: 'freeform',
      text: 'multi-line\nanswer here',
    } as GradeSubmission);
  });

  it('should render textarea with rows="4"', () => {
    const compiled = fixture.nativeElement as HTMLElement;
    const textarea = compiled.querySelector('textarea');
    expect(textarea?.getAttribute('rows')).toBe('4');
  });
});
