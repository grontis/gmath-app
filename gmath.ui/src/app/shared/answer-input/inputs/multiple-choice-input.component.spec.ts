import { ComponentFixture, TestBed } from '@angular/core/testing';
import { MultipleChoiceInputComponent } from './multiple-choice-input.component';
import { MultipleChoiceAnswer } from '../../models/problem.model';
import { GradeSubmission } from '../../../core/grader.service';

describe('MultipleChoiceInputComponent', () => {
  let fixture: ComponentFixture<MultipleChoiceInputComponent>;
  let component: MultipleChoiceInputComponent;

  const mockAnswer: MultipleChoiceAnswer = {
    type: 'multipleChoice',
    choices: [
      { id: 'choice-a', text: 'Option A' },
      { id: 'choice-b', text: 'Option B' },
      { id: 'choice-c', text: 'Option C' },
    ],
    correctIds: ['choice-b'],
  };

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [MultipleChoiceInputComponent],
    }).compileComponents();

    fixture = TestBed.createComponent(MultipleChoiceInputComponent);
    component = fixture.componentInstance;
    component.answer = mockAnswer;
    component.onValueChange = jasmine.createSpy('onValueChange');
    fixture.detectChanges();
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });

  it('should render all choices as buttons', () => {
    const compiled = fixture.nativeElement as HTMLElement;
    const buttons = compiled.querySelectorAll('.mc-input__choice');
    expect(buttons.length).toBe(3);
  });

  it('should render choice text in each button', () => {
    const compiled = fixture.nativeElement as HTMLElement;
    const buttons = compiled.querySelectorAll('.mc-input__choice');
    expect(buttons[0].textContent?.trim()).toBe('Option A');
    expect(buttons[1].textContent?.trim()).toBe('Option B');
    expect(buttons[2].textContent?.trim()).toBe('Option C');
  });

  it('should call onValueChange with correct multipleChoice submission when a choice is clicked', () => {
    component.select('choice-a');

    expect(component.onValueChange).toHaveBeenCalledWith({
      type: 'multipleChoice',
      selectedIds: ['choice-a'],
    } as GradeSubmission);
  });

  it('should update selectedId signal when a choice is selected', () => {
    component.select('choice-b');

    expect(component.selectedId()).toBe('choice-b');
  });

  it('should apply mc-input__choice--selected class to the selected button', () => {
    component.select('choice-a');
    fixture.detectChanges();

    const compiled = fixture.nativeElement as HTMLElement;
    const buttons = compiled.querySelectorAll('.mc-input__choice');
    expect(buttons[0].classList.contains('mc-input__choice--selected')).toBeTrue();
    expect(buttons[1].classList.contains('mc-input__choice--selected')).toBeFalse();
  });

  it('should update selected class when a different choice is clicked', () => {
    component.select('choice-a');
    fixture.detectChanges();

    component.select('choice-c');
    fixture.detectChanges();

    const compiled = fixture.nativeElement as HTMLElement;
    const buttons = compiled.querySelectorAll('.mc-input__choice');
    expect(buttons[0].classList.contains('mc-input__choice--selected')).toBeFalse();
    expect(buttons[2].classList.contains('mc-input__choice--selected')).toBeTrue();
  });

  it('should have no selected button initially', () => {
    expect(component.selectedId()).toBeNull();
    const compiled = fixture.nativeElement as HTMLElement;
    const selected = compiled.querySelectorAll('.mc-input__choice--selected');
    expect(selected.length).toBe(0);
  });

  it('should render zero choices gracefully when choices array is empty', () => {
    component.answer = { ...mockAnswer, choices: [] };
    fixture.detectChanges();

    const compiled = fixture.nativeElement as HTMLElement;
    const buttons = compiled.querySelectorAll('.mc-input__choice');
    expect(buttons.length).toBe(0);
  });
});
