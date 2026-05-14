import { ComponentFixture, TestBed } from '@angular/core/testing';
import { Component, Input } from '@angular/core';
import { provideRouter } from '@angular/router';
import { ActivatedRoute } from '@angular/router';
import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { LessonDetailComponent } from './lesson-detail.component';
import { BlockRendererComponent } from '../../shared/block-renderer/block-renderer.component';
import { MOCK_LESSONS } from '../../shared/mock-data/lessons.mock';
import { Block } from '../../shared/models/block.model';

const API_BASE = 'http://localhost:8080';

// Stub for BlockRendererComponent to avoid full rendering chain in unit tests
@Component({
  selector: 'app-block-renderer',
  template: '<div class="block-renderer-stub"></div>',
})
class BlockRendererStub {
  @Input() block!: Block;
  @Input() context: Record<string, unknown> = {};
}

describe('LessonDetailComponent', () => {
  let fixture: ComponentFixture<LessonDetailComponent>;
  let component: LessonDetailComponent;
  let controller: HttpTestingController;

  async function createWithId(id: string): Promise<void> {
    await TestBed.configureTestingModule({
      imports: [LessonDetailComponent],
      providers: [
        provideRouter([]),
        provideHttpClient(),
        provideHttpClientTesting(),
        {
          provide: ActivatedRoute,
          useValue: { snapshot: { paramMap: { get: () => id } } },
        },
      ],
    })
      .overrideComponent(LessonDetailComponent, {
        remove: { imports: [BlockRendererComponent] },
        add: { imports: [BlockRendererStub] },
      })
      .compileComponents();

    // Inject after compile (module not yet instantiated until first inject/createComponent)
    fixture = TestBed.createComponent(LessonDetailComponent);
    component = fixture.componentInstance;
    controller = TestBed.inject(HttpTestingController);

    // Flush the GET /lessons triggered by LessonsStore.onInit
    controller.expectOne(`${API_BASE}/lessons`).flush({ lessons: MOCK_LESSONS });
    // Run ngOnInit (calls store.selectLesson + progressStore.load)
    fixture.detectChanges();
    // Flush the GET /progress/{id} triggered by ProgressStore.load() in ngOnInit
    controller
      .expectOne(`${API_BASE}/progress/${id}`)
      .flush('Not Found', { status: 404, statusText: 'Not Found' });
  }

  afterEach(() => {
    if (controller) {
      controller.verify();
    }
    TestBed.resetTestingModule();
  });

  it('should create', async () => {
    await createWithId('lesson_derivatives_intro');
    expect(component).toBeTruthy();
  });

  it('should find the lesson from LessonsStore when a valid id is provided', async () => {
    await createWithId('lesson_derivatives_intro');
    expect(component.lesson).toBeDefined();
    expect(component.lesson?.id).toBe('lesson_derivatives_intro');
  });

  it('should set lesson to null for an unknown id', async () => {
    await createWithId('unknown_lesson_id');
    expect(component.lesson).toBeNull();
  });

  it('should render app-block-renderer for each block in the mock lesson', async () => {
    await createWithId('lesson_derivatives_intro');

    const compiled = fixture.nativeElement as HTMLElement;
    const blockRenderers = compiled.querySelectorAll('app-block-renderer');
    const sampleLesson = MOCK_LESSONS.find((l) => l.id === 'lesson_derivatives_intro');
    expect(blockRenderers.length).toBe(sampleLesson?.blocks.length ?? 0);
  });

  it('should render lesson title in h1', async () => {
    await createWithId('lesson_derivatives_intro');

    const compiled = fixture.nativeElement as HTMLElement;
    const h1 = compiled.querySelector('h1');
    expect(h1?.textContent).toContain('Introduction to Derivatives');
  });

  it('should show not-found message for unknown lesson', async () => {
    await createWithId('does_not_exist');

    const compiled = fixture.nativeElement as HTMLElement;
    expect(compiled.textContent).toContain('Lesson not found');
  });
});
