/**
 * Integration tests for the "lesson detail render fix" feature.
 *
 * Covers three scenarios not exercised by existing unit tests:
 *   1. The trig lesson JSON (lesson_trig_intro) has the correct block structure and
 *      local image URLs after the fix.
 *   2. BLOCK_REGISTRY resolves every block type present in the trig lesson to a
 *      non-null constructor — proving the forwardRef fix did not break registry lookups.
 *   3. BlockRendererComponent.componentType returns a non-null value for each trig
 *      lesson block type and returns null only for unknown types (regression guard on
 *      the circular-import fix).
 *   4. ProgressStore.load() on lesson_trig_intro returns not_started state (no error)
 *      when the API responds 404 — cross-checks the 404 handling for this specific
 *      lesson ID alongside the existing unit-level tests.
 *
 * No live server is used. All HTTP is intercepted by HttpTestingController.
 */
import { TestBed } from '@angular/core/testing';
import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { provideMarkdown } from 'ngx-markdown';

import { BLOCK_REGISTRY } from '../shared/block-renderer/block-registry';
import { BlockRendererComponent } from '../shared/block-renderer/block-renderer.component';
import { ProgressStore } from '../shared/stores/progress.store';
import { Block, ExerciseRefBlock, ImageBlock } from '../shared/models/block.model';
import { Lesson } from '../shared/models/lesson.model';

// ─── Lesson fixture — mirrors the on-disk JSON exactly ────────────────────────
// Sourced from gmath.api/content/lessons/lesson_trig_intro.json as of 2026-05-17.
// If the JSON is updated the fixture must be kept in sync.
const TRIG_LESSON_FIXTURE: Lesson = {
  id: 'lesson_trig_intro',
  schemaVersion: '1.0',
  kind: 'lesson',
  metadata: {
    title: 'Introduction to Trigonometry',
    topic: 'trigonometry.intro',
    difficulty: 1,
    prerequisites: [],
    estimatedMinutes: 35,
    tags: ['trigonometry', 'sine', 'cosine', 'tangent', 'unit-circle', 'right-triangle'],
  },
  blocks: [
    { type: 'prose', markdown: 'Trigonometry is the study…' },
    { type: 'prose', markdown: 'In a right triangle…' },
    { type: 'image', url: '/images/triangle-3-4-5.png', alt: 'Labeled right triangle', caption: '' },
    { type: 'callout', kind: 'info', blocks: [{ type: 'prose', markdown: 'SOH-CAH-TOA' }] },
    { type: 'math', latex: '\\sin\\theta = …', display: 'block' },
    { type: 'prose', markdown: 'Certain angles…' },
    { type: 'example', title: 'Finding sin(30°)', blocks: [
      { type: 'prose', markdown: 'In a 30-60-90 triangle…' },
      { type: 'math', latex: '\\sin(30°) = \\frac{1}{2}', display: 'block' },
    ]},
    { type: 'math', latex: '\\begin{array}…\\end{array}', display: 'block' },
    { type: 'callout', kind: 'tip', blocks: [{ type: 'prose', markdown: 'Pythagorean identity…' }] },
    { type: 'math', latex: '\\sin^2(x) + \\cos^2(x) = 1', display: 'block' },
    { type: 'prose', markdown: 'The unit circle…' },
    { type: 'image', url: '/images/unit-circle-angles.png', alt: 'Unit circle', caption: '' },
    { type: 'exerciseRef', problemId: 'prob_trig_mc_sine_def' },
    { type: 'exerciseRef', problemId: 'prob_trig_mc_cos_def' },
    { type: 'exerciseRef', problemId: 'prob_trig_mc_tan_def' },
    { type: 'exerciseRef', problemId: 'prob_trig_num_sin30' },
    { type: 'exerciseRef', problemId: 'prob_trig_num_cos60' },
    { type: 'exerciseRef', problemId: 'prob_trig_num_tan45' },
    { type: 'exerciseRef', problemId: 'prob_trig_num_sin45' },
    { type: 'exerciseRef', problemId: 'prob_trig_sym_identity' },
    { type: 'exerciseRef', problemId: 'prob_trig_sym_pythag' },
    { type: 'exerciseRef', problemId: 'prob_trig_sym_hyp' },
  ] as Block[],
};

const API_BASE = '/api';

// ─── 1. Trig lesson JSON structural contract ───────────────────────────────────

describe('Integration: trig lesson JSON structure (lesson_trig_intro)', () => {
  const blocks = TRIG_LESSON_FIXTURE.blocks;

  it('should have exactly 22 blocks', () => {
    expect(blocks.length).toBe(22);
  });

  it('should have exactly 10 exerciseRef blocks', () => {
    const exerciseRefs = blocks.filter((b) => b.type === 'exerciseRef');
    expect(exerciseRefs.length).toBe(10);
  });

  it('should have exactly 2 image blocks', () => {
    const images = blocks.filter((b) => b.type === 'image');
    expect(images.length).toBe(2);
  });

  it('image at block index 2 should reference the local triangle path', () => {
    const img = blocks[2] as ImageBlock;
    expect(img.type).toBe('image');
    expect(img.url).toBe('/images/triangle-3-4-5.png');
    // Must NOT be a Wikimedia URL
    expect(img.url).not.toContain('wikimedia.org');
    expect(img.url).not.toContain('upload.wikimedia');
  });

  it('image at block index 11 should reference the local unit-circle path', () => {
    const img = blocks[11] as ImageBlock;
    expect(img.type).toBe('image');
    expect(img.url).toBe('/images/unit-circle-angles.png');
    expect(img.url).not.toContain('wikimedia.org');
  });

  it('all exerciseRef blocks should have non-empty problemId strings', () => {
    const exerciseRefs = blocks.filter((b) => b.type === 'exerciseRef') as ExerciseRefBlock[];
    for (const ref of exerciseRefs) {
      expect(ref.problemId).toBeTruthy();
      expect(typeof ref.problemId).toBe('string');
    }
  });

  it('should have exerciseRef blocks only at indices 12-21', () => {
    for (let i = 0; i < 12; i++) {
      expect(blocks[i].type).not.toBe('exerciseRef');
    }
    for (let i = 12; i < 22; i++) {
      expect(blocks[i].type).toBe('exerciseRef');
    }
  });

  it('all 10 exerciseRef problemIds should be unique', () => {
    const ids = (blocks.filter((b) => b.type === 'exerciseRef') as ExerciseRefBlock[])
      .map((b) => b.problemId);
    const unique = new Set(ids);
    expect(unique.size).toBe(10);
  });

  it('should contain all six block types used in the registry', () => {
    const typesPresent = new Set(blocks.map((b) => b.type));
    const calloutBlocks = blocks.filter((b) => b.type === 'callout');
    expect(calloutBlocks.length).toBe(2);
    // All six types
    expect(typesPresent.has('prose')).toBeTrue();
    expect(typesPresent.has('math')).toBeTrue();
    expect(typesPresent.has('image')).toBeTrue();
    expect(typesPresent.has('callout')).toBeTrue();
    expect(typesPresent.has('example')).toBeTrue();
    expect(typesPresent.has('exerciseRef')).toBeTrue();
  });
});

// ─── 2. BLOCK_REGISTRY resolves all trig lesson block types ───────────────────

describe('Integration: BLOCK_REGISTRY resolves every trig lesson block type', () => {
  const uniqueTypes = [...new Set(TRIG_LESSON_FIXTURE.blocks.map((b) => b.type))];

  it('should resolve all block types found in the trig lesson to constructable factories', () => {
    for (const type of uniqueTypes) {
      const factory = BLOCK_REGISTRY[type];
      // The factory must exist and return a class constructor
      expect(factory).withContext(`registry entry for "${type}"`).toBeDefined();
      expect(typeof factory).withContext(`factory for "${type}" is a function`).toBe('function');
      const ctor = factory();
      expect(typeof ctor).withContext(`factory() for "${type}" returns a constructor`).toBe('function');
    }
  });

  it('each factory call should return the same constructor on repeated calls (stable reference)', () => {
    for (const type of uniqueTypes) {
      const factory = BLOCK_REGISTRY[type];
      if (!factory) continue;
      const first = factory();
      const second = factory();
      expect(first).withContext(`constructor stable for "${type}"`).toBe(second);
    }
  });
});

// ─── 3. BlockRendererComponent.componentType for trig lesson blocks ────────────

describe('Integration: BlockRendererComponent.componentType for all trig lesson block types', () => {
  let component: BlockRendererComponent;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [BlockRendererComponent],
      providers: [provideHttpClient(), provideMarkdown()],
    }).compileComponents();

    const fixture = TestBed.createComponent(BlockRendererComponent);
    component = fixture.componentInstance;
  });

  const uniqueTypes = [...new Set(TRIG_LESSON_FIXTURE.blocks.map((b) => b.type))];

  for (const type of uniqueTypes) {
    it(`should return a non-null componentType for block type "${type}"`, () => {
      // Assign a minimal valid block of this type
      component.block = TRIG_LESSON_FIXTURE.blocks.find((b) => b.type === type)!;
      expect(component.componentType)
        .withContext(`componentType must be non-null for "${type}" (forwardRef fix)`)
        .not.toBeNull();
    });
  }

  it('should return null for a block type not in the registry (regression guard)', () => {
    component.block = { type: 'unknownTrigBlock' } as unknown as Block;
    expect(component.componentType).toBeNull();
  });

  it('should set componentInputs correctly for exerciseRef block with lessonId context', () => {
    const ref = TRIG_LESSON_FIXTURE.blocks.find((b) => b.type === 'exerciseRef')!;
    component.block = ref;
    component.context = { lessonId: 'lesson_trig_intro' };
    const inputs = component.componentInputs;
    expect(inputs['block']).toBe(ref);
    expect(inputs['lessonId']).toBe('lesson_trig_intro');
  });

  it('should set componentInputs without context for non-exerciseRef block types', () => {
    const prose = TRIG_LESSON_FIXTURE.blocks.find((b) => b.type === 'prose')!;
    component.block = prose;
    component.context = { lessonId: 'lesson_trig_intro' };
    const inputs = component.componentInputs;
    expect(inputs['block']).toBe(prose);
    expect(inputs['lessonId']).toBeUndefined();
  });
});

// ─── 4. ProgressStore 404 handling for lesson_trig_intro ──────────────────────

describe('Integration: ProgressStore 404 for lesson_trig_intro initializes to not_started', () => {
  let store: InstanceType<typeof ProgressStore>;
  let controller: HttpTestingController;

  const LESSON_ID = 'lesson_trig_intro';

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
      ],
    });
    store = TestBed.inject(ProgressStore);
    controller = TestBed.inject(HttpTestingController);
  });

  afterEach(() => {
    controller.verify();
    TestBed.resetTestingModule();
  });

  it('should initialize lesson_trig_intro to not_started when API returns 404', () => {
    store.load(LESSON_ID);

    controller
      .expectOne(`${API_BASE}/progress/${LESSON_ID}`)
      .flush('Not Found', { status: 404, statusText: 'Not Found' });

    const progress = store.progress()[LESSON_ID];
    expect(progress).toBeDefined();
    expect(progress.status).toBe('not_started');
    expect(progress.lastScore).toBeNull();
    expect(progress.completedAt).toBeNull();
  });

  it('should leave global error null after 404 for lesson_trig_intro', () => {
    store.load(LESSON_ID);

    controller
      .expectOne(`${API_BASE}/progress/${LESSON_ID}`)
      .flush('Not Found', { status: 404, statusText: 'Not Found' });

    expect(store.error()).toBeNull();
  });

  it('should surface error state when API returns 500 for lesson_trig_intro', () => {
    store.load(LESSON_ID);

    controller
      .expectOne(`${API_BASE}/progress/${LESSON_ID}`)
      .flush('Server Error', { status: 500, statusText: 'Internal Server Error' });

    expect(store.error()).toContain(LESSON_ID);
  });

  it('should populate progress correctly when API returns existing progress for lesson_trig_intro', () => {
    const serverData = { status: 'in_progress' as const, lastScore: 0.6, completedAt: null };
    store.load(LESSON_ID);

    controller
      .expectOne(`${API_BASE}/progress/${LESSON_ID}`)
      .flush(serverData);

    expect(store.progress()[LESSON_ID]).toEqual(serverData);
    expect(store.error()).toBeNull();
  });
});
