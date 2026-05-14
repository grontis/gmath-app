import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideHttpClient } from '@angular/common/http';
import { provideMarkdown } from 'ngx-markdown';
import { BlockRendererComponent } from './block-renderer.component';
import { BLOCK_REGISTRY } from './block-registry';
import { ProseBlock } from '../models/block.model';

describe('BlockRendererComponent', () => {
  let fixture: ComponentFixture<BlockRendererComponent>;
  let component: BlockRendererComponent;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [BlockRendererComponent],
      providers: [provideHttpClient(), provideMarkdown()],
    }).compileComponents();

    fixture = TestBed.createComponent(BlockRendererComponent);
    component = fixture.componentInstance;
  });

  it('should create', () => {
    const block: ProseBlock = { type: 'prose', markdown: 'Hello' };
    component.block = block;
    fixture.detectChanges();
    expect(component).toBeTruthy();
  });

  it('should resolve a known block type to a non-null component from the registry', () => {
    const block: ProseBlock = { type: 'prose', markdown: 'Test' };
    component.block = block;
    fixture.detectChanges();

    const resolved = BLOCK_REGISTRY[block.type];
    expect(resolved).toBeTruthy();
  });

  it('should return null componentType for an unknown block type', () => {
    // Cast to bypass type safety — simulates a runtime unknown block
    component.block = { type: 'unknownBlockType' } as unknown as ProseBlock;
    expect(component.componentType).toBeNull();
  });

  it('should render unknown-block-warning in dev mode for unrecognized type', () => {
    component.block = { type: 'unknownBlockType' } as unknown as ProseBlock;
    fixture.detectChanges();

    const compiled = fixture.nativeElement as HTMLElement;
    // In test environment isDevMode() returns true
    const warning = compiled.querySelector('.unknown-block-warning');
    expect(warning).toBeTruthy();
    expect(warning?.textContent).toContain('Unknown block');
    expect(warning?.textContent).toContain('unknownBlockType');
  });

  it('should not render unknown-block-warning for a known type', () => {
    const block: ProseBlock = { type: 'prose', markdown: 'Test markdown' };
    component.block = block;
    fixture.detectChanges();

    const compiled = fixture.nativeElement as HTMLElement;
    const warning = compiled.querySelector('.unknown-block-warning');
    expect(warning).toBeNull();
  });

  describe('context input', () => {
    it('should default context to empty object', () => {
      const block: ProseBlock = { type: 'prose', markdown: 'Test' };
      component.block = block;
      // Check the default without detectChanges
      expect(component.context).toEqual({});
    });

    it('should include only block in componentInputs for non-context-aware block types (e.g. prose)', () => {
      const block: ProseBlock = { type: 'prose', markdown: 'Test' };
      component.block = block;
      component.context = { lessonId: 'lesson-xyz' };

      const inputs = component.componentInputs;
      expect(inputs['block']).toBe(block);
      // prose is not context-aware; context is NOT merged to avoid NG0303 in Angular 20
      expect(inputs['lessonId']).toBeUndefined();
    });

    it('should merge context into componentInputs for exerciseRef blocks', () => {
      // Cast to ExerciseRefBlock shape since that's what BlockRenderer expects
      const block = { type: 'exerciseRef', problemId: 'prob-001' } as unknown as ProseBlock;
      component.block = block;
      component.context = { lessonId: 'lesson-xyz' };

      const inputs = component.componentInputs;
      expect(inputs['block']).toBe(block);
      expect(inputs['lessonId']).toBe('lesson-xyz');
    });

    it('should include only block when context is empty for exerciseRef', () => {
      const block = { type: 'exerciseRef', problemId: 'prob-001' } as unknown as ProseBlock;
      component.block = block;
      component.context = {};

      const inputs = component.componentInputs;
      expect(inputs['block']).toBe(block);
      expect(Object.keys(inputs)).toEqual(['block']);
    });
  });
});
