import { TestBed } from '@angular/core/testing';
import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ProblemsStore } from './problems.store';
import { MOCK_PROBLEMS } from '../mock-data/problems.mock';

const API_BASE = 'http://localhost:8080';
const KNOWN_ID = 'prob_power_rule_01';
const MOCK_PROBLEM = MOCK_PROBLEMS[KNOWN_ID];

describe('ProblemsStore', () => {
  let store: InstanceType<typeof ProblemsStore>;
  let controller: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
      ],
    });
    store = TestBed.inject(ProblemsStore);
    controller = TestBed.inject(HttpTestingController);
  });

  afterEach(() => {
    controller.verify();
  });

  it('should start with empty problems, loading, and error records', () => {
    expect(store.problems()).toEqual({});
    expect(store.loading()).toEqual({});
    expect(store.error()).toEqual({});
  });

  it('should fire a GET request to /problems/{id} when loadProblem is called', () => {
    store.loadProblem(KNOWN_ID);
    const req = controller.expectOne(`${API_BASE}/problems/${KNOWN_ID}`);
    expect(req.request.method).toBe('GET');
    req.flush(MOCK_PROBLEM);
  });

  it('should populate the problems signal for a known problem ID after HTTP response', () => {
    store.loadProblem(KNOWN_ID);
    controller.expectOne(`${API_BASE}/problems/${KNOWN_ID}`).flush(MOCK_PROBLEM);
    const problem = store.problems()[KNOWN_ID];
    expect(problem).toBeDefined();
    expect(problem.id).toBe(KNOWN_ID);
  });

  it('should set loading to false after loading a known problem', () => {
    store.loadProblem(KNOWN_ID);
    controller.expectOne(`${API_BASE}/problems/${KNOWN_ID}`).flush(MOCK_PROBLEM);
    expect(store.loading()[KNOWN_ID]).toBe(false);
  });

  it('should leave error null after loading a known problem', () => {
    store.loadProblem(KNOWN_ID);
    controller.expectOne(`${API_BASE}/problems/${KNOWN_ID}`).flush(MOCK_PROBLEM);
    expect(store.error()[KNOWN_ID]).toBeNull();
  });

  it('should set error containing problem ID on 404 response', () => {
    store.loadProblem('nonexistent_id');
    controller
      .expectOne(`${API_BASE}/problems/nonexistent_id`)
      .flush('Not Found', { status: 404, statusText: 'Not Found' });
    const err = store.error()['nonexistent_id'];
    expect(err).toBeTruthy();
    expect(err).toContain('nonexistent_id');
  });

  it('should set loading to false after a 404 error', () => {
    store.loadProblem('nonexistent_id');
    controller
      .expectOne(`${API_BASE}/problems/nonexistent_id`)
      .flush('Not Found', { status: 404, statusText: 'Not Found' });
    expect(store.loading()['nonexistent_id']).toBe(false);
  });

  it('should set error on non-404 error response', () => {
    store.loadProblem(KNOWN_ID);
    controller
      .expectOne(`${API_BASE}/problems/${KNOWN_ID}`)
      .flush('Server Error', { status: 500, statusText: 'Internal Server Error' });
    expect(store.error()[KNOWN_ID]).toBeTruthy();
    expect(store.loading()[KNOWN_ID]).toBe(false);
  });

  it('should not re-load a problem already in the cache (no-op)', () => {
    // First load — populates cache
    store.loadProblem(KNOWN_ID);
    controller.expectOne(`${API_BASE}/problems/${KNOWN_ID}`).flush(MOCK_PROBLEM);
    const firstProblem = store.problems()[KNOWN_ID];

    // Second call — should be a no-op, no new HTTP request
    store.loadProblem(KNOWN_ID);
    controller.expectNone(`${API_BASE}/problems/${KNOWN_ID}`);

    // Problem still there, unchanged
    expect(store.problems()[KNOWN_ID]).toBe(firstProblem);
    expect(store.loading()[KNOWN_ID]).toBe(false);
  });

  it('should handle loading multiple distinct problems independently', () => {
    const otherId = 'prob_numeric_example_01';
    const otherMock = MOCK_PROBLEMS[otherId];

    store.loadProblem(KNOWN_ID);
    store.loadProblem(otherId);

    controller.expectOne(`${API_BASE}/problems/${KNOWN_ID}`).flush(MOCK_PROBLEM);
    controller.expectOne(`${API_BASE}/problems/${otherId}`).flush(otherMock);

    expect(store.problems()[KNOWN_ID]).toBeDefined();
    expect(store.problems()[otherId]).toBeDefined();
  });
});
