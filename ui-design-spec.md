# Math Learning Platform — UI Design Spec

**Status:** In progress  
**Companion doc:** `math-learning-platform-architecture.md`  
**Stack:** Angular 19 · Standalone Components · NgRx Signal Store · KaTeX · MathLive

---

## 1. Routing Structure

| Route | Component | Notes |
|---|---|---|
| `/` | `HomeComponent` | Clean landing page: brief platform intro, navigation into lessons, last-in-progress lesson if available. No stats or summaries. |
| `/lessons` | `LessonsListComponent` | Browse all lessons |
| `/lessons/:id` | `LessonDetailComponent` | Full lesson with embedded exercises |
| `/problems/:id` | `ProblemShellComponent` | Standalone problem (practice, direct link) |

---

## 2. Auth

- **Out of scope for this phase.** No login page, no route guards.
- `AuthService` interface defined and injected app-wide.
- `MockAuthService` implements the interface, returns a fixed student: `{ userId: "dev-user-01", name: "Dev Student" }`.
- Swap target: replace `MockAuthService` with a real implementation when backend auth is ready.

---

## 3. Angular Setup

- **Angular 19**, standalone components throughout (`ng new gmath-app --routing --style=css --standalone`).
- **NgRx Signal Store** for all shared state (lessons, problems, submissions, progress).
- No NgModules.

---

## 4. Block Renderer

### Design

Single `BlockRendererComponent` is the universal rendering primitive. All content — lesson bodies, problem prompts, hints, solutions, grader feedback — flows through it.

### Pattern: `NgComponentOutlet` + registry

```typescript
// block-registry.ts
export const BLOCK_REGISTRY: Record<string, Type<unknown>> = {
  prose:       ProseBlockComponent,
  math:        MathBlockComponent,
  example:     ExampleBlockComponent,
  exerciseRef: ExerciseRefBlockComponent,
  image:       ImageBlockComponent,
  callout:     CalloutBlockComponent,
};
```

`BlockRendererComponent` resolves `block.type` against the registry and renders via `NgComponentOutlet`. Unknown types render a visible dev-mode warning, are silently skipped in production.

### Recursion

`ExampleBlockComponent` (and any future container blocks) accept a `blocks[]` input and render a child `<app-block-renderer>` — naturally recursive, no special casing.

### Extension rule

Adding a new block type = create a standalone `XxxBlockComponent`, add one entry to `BLOCK_REGISTRY`. No other files change.

### Initial block types

| Type | Component | Notes |
|---|---|---|
| `prose` | `ProseBlockComponent` | Renders markdown via `ngx-markdown` |
| `math` | `MathBlockComponent` | KaTeX; `display: "inline" \| "block"` |
| `example` | `ExampleBlockComponent` | Titled container; recursive |
| `exerciseRef` | `ExerciseRefBlockComponent` | Loads + renders a `ProblemComponent` by ID |
| `image` | `ImageBlockComponent` | `<figure>` with caption |
| `callout` | `CalloutBlockComponent` | Info / warning / tip |

---

## 5. Math Libraries

| Purpose | Library | Notes |
|---|---|---|
| Display (read-only) | **KaTeX** | Fast, no runtime dependency on MathJax; used in `MathBlockComponent` and anywhere LaTeX is shown read-only |
| Input (student answer entry) | **MathLive** | Richer API, active maintenance, better a11y than MathQuill; used in `MathInputComponent` |

`MathInputComponent` is a standalone wrapper around MathLive, exposing a `ControlValueAccessor` so it integrates with Angular reactive forms.

---

## 6. Submission Flow (Fast Grader)

_Covers: symbolic, numeric, multiple choice, free-form answers_

1. Student enters answer via `MathInputComponent` (or appropriate input for the type).
2. `SubmissionStore` dispatches submission, sets status `pending`.
3. Mock service returns a grading result after a simulated delay.
4. `FeedbackComponent` renders the result using `BlockRendererComponent` (feedback blocks use the same schema).

---

## 7. Image Submission + Transcription Verification Flow

_The most complex UX path_

> **TODO (wire real API):** `TranscriptionService.transcribe` must be updated to accept `problemId`:
> ```typescript
> transcribe(problemId: string, file: File): Observable<TranscriptionResult>
> ```
> The real implementation is a multi-step pipeline: get pre-signed S3 URL → upload to S3 → POST submission → open SSE stream → emit on `transcription_ready`. `SubmissionStore.uploadImage` already has `problemId` but does not forward it. `MockTranscriptionService` ignores the new parameter — mock tests unaffected.

### Steps

1. Student uploads a photo via `ImageUploadComponent` (file picker + drag-and-drop).
2. Submission record created with status `awaiting_transcription`.
3. Mock transcription service fires after a simulated delay (2–4 s), returns `finalAnswer` (LaTeX) + optional `steps[]`.
4. `TranscriptionVerificationComponent` displays:
   - Editable MathLive field pre-filled with `finalAnswer` — student confirms or corrects.
   - Read-only `steps[]` panel: "Here's what we read from your work."
5. Student confirms → submission proceeds through the fast grader path (§6) with `type: "symbolic"`.

### UX treatment: inline state transition (not a modal)

`ProblemComponent` renders different sub-views based on `SubmissionState.status` in place — no overlay or modal. The verification UI occupies the same space as the answer input.

```
idle               → answer input area (or upload zone for image problems)
awaiting_trans.    → upload confirmation + spinner ("Reading your work...")
transcription_rdy  → editable MathLive field + read-only steps panel + Confirm button
grading            → spinner
graded             → feedback blocks
```

### Async delivery (mocked)

Real app uses WebSocket/SSE. Mock uses a `timer()` observable in a `MockTranscriptionService` that resolves after a configurable delay. The `SubmissionStore` updates state the same way regardless of source — the mock and real service share an interface.

### Full status lifecycle

`idle` → `pending` → `awaiting_transcription` → `transcription_ready` → `grading` → `graded` | `error`

(Non-image submissions skip `awaiting_transcription` and `transcription_ready`.)

---

## 8. NgRx Signal Store — Store Outline

| Store | Key state |
|---|---|
| `LessonsStore` | lessons list, selected lesson, loading state |
| `ProblemsStore` | problem cache (keyed by ID), loading state |
| `SubmissionStore` | `Record<problemId, SubmissionState>` — each problem's submission keyed by ID |
| `ProgressStore` | per-lesson progress for current user |

### `SubmissionState` shape (per problem)

```typescript
interface SubmissionState {
  status: 'idle' | 'pending' | 'awaiting_transcription'
        | 'transcription_ready' | 'grading' | 'graded' | 'error';
  transcription: TranscriptionResult | null;
  verdict: Verdict | null;
  feedback: FeedbackBlock[] | null;
}
```

All stores consume mock services implementing the same interfaces the real API services will satisfy.

---

## 9. Mock Data

Mock data mirrors the API contracts from `math-learning-platform-architecture.md` exactly. Stored as typed TypeScript constants in `src/app/mock-data/`.

### Lesson mock shape

```typescript
// mirrors Lesson document from spec §3
export const MOCK_LESSONS: Lesson[] = [ ... ];
```

### Problem mock shape

```typescript
// mirrors Problem document from spec §3
export const MOCK_PROBLEMS: Record<string, Problem> = { ... };
```

### Grading result mock shape

```typescript
// mirrors /grade response from spec §4
export const mockGradeResult = (correct: boolean): GradeResult => ({ ... });
```

### Transcription mock shape

```typescript
// mirrors /transcribe response from spec §4
export const mockTranscriptionResult: TranscriptionResult = { ... };
```

---

## 10. CSS Design Tokens

Minimal token layer in `src/styles/tokens.css`, imported globally. All component styles reference tokens — never raw values.

```css
:root {
  /* Colors */
  --color-primary: ...;
  --color-surface: ...;
  --color-surface-raised: ...;
  --color-text: ...;
  --color-text-muted: ...;
  --color-border: ...;
  --color-correct: ...;
  --color-incorrect: ...;
  --color-warning: ...;

  /* Spacing (4px base scale) */
  --space-1: 4px;
  --space-2: 8px;
  --space-3: 12px;
  --space-4: 16px;
  --space-6: 24px;
  --space-8: 32px;
  --space-12: 48px;

  /* Typography */
  --font-size-sm: 0.875rem;
  --font-size-base: 1rem;
  --font-size-lg: 1.125rem;
  --font-size-xl: 1.25rem;
  --font-size-2xl: 1.5rem;
  --font-family-base: system-ui, sans-serif;
  --font-family-mono: ui-monospace, monospace;
  --line-height-base: 1.6;
  --line-height-tight: 1.3;
}
```

Token set is intentionally small — expand as patterns emerge, not speculatively.

---

## 11. Block Renderer Behaviour

- **Unknown block type in dev mode:** renders a visible `[Unknown block: "type"]` placeholder via `isDevMode()`.
- **Unknown block type in production:** silently skipped — no broken UI exposed to students.

---

## 12. Project Structure

```
src/app/
  core/                   ← AuthService interface, MockAuthService, global types
  features/
    home/                 ← HomeComponent
    lessons/              ← LessonsListComponent, LessonDetailComponent
    problems/             ← ProblemShellComponent
  shared/
    block-renderer/       ← BlockRendererComponent + BLOCK_REGISTRY
      blocks/             ← ProseBlock, MathBlock, ExampleBlock, ExerciseRefBlock, ImageBlock, CalloutBlock
    answer-input/         ← AnswerInputComponent + ANSWER_INPUT_REGISTRY
      inputs/             ← SymbolicInput, NumericInput, MultipleChoiceInput
    math-input/           ← MathInputComponent (MathLive ControlValueAccessor wrapper)
    stores/               ← LessonsStore, ProblemsStore, SubmissionStore, ProgressStore
    models/               ← Lesson, Problem, Block, Submission, Verdict, etc.
    mock-data/            ← typed mock constants + MockGraderService, MockTranscriptionService
src/styles/
  tokens.css              ← CSS custom properties
  global.css              ← resets, base typography
```

---

## 13. API Integration Plan

_Deferred to implementation session. This section documents what changes are needed to wire the Angular UI to the Go API (`gmath.api/`). The mock layer stays in place during development and is replaced service-by-service._

### 13.1 Environment Config

Create `src/environments/environment.ts` (and `environment.prod.ts`) to hold the API base URL.

```typescript
// src/environments/environment.ts
export const environment = {
  production: false,
  apiBaseUrl: 'http://localhost:8080',
};
```

All HTTP services read `environment.apiBaseUrl` — no raw URL strings anywhere else. Wire into `angular.json` `fileReplacements` so the prod build swaps in the prod URL automatically.

### 13.2 HTTP Interceptor — `X-User-Id` Header

Every authenticated API request must carry `X-User-Id: <userId>`. Implement a functional `HttpInterceptorFn` that reads the current user from `AuthService` and attaches the header.

```typescript
// src/app/core/auth.interceptor.ts
export const authInterceptor: HttpInterceptorFn = (req, next) => {
  const auth = inject(AUTH_SERVICE_TOKEN);
  const user = auth.currentUser();          // signal — no subscription needed
  if (user) {
    req = req.clone({ setHeaders: { 'X-User-Id': user.userId } });
  }
  return next(req);
};
```

Register in `app.config.ts`:
```typescript
provideHttpClient(withInterceptors([authInterceptor]))
```

The SSE endpoint cannot use this interceptor (native `EventSource` does not support custom headers). Pass `userId` as a `?userId=` query parameter instead — see §13.6.

### 13.3 Phase A — Content Routes

**Target routes:** `GET /lessons`, `GET /lessons/{id}`, `GET /problems/{id}`

Replace the mock data constants in `LessonsStore` and `ProblemsStore` with `HttpClient` calls.

| Store method | API call | Notes |
|---|---|---|
| `LessonsStore.loadLessons()` | `GET /lessons` | Response: `{ lessons: Lesson[] }` |
| `LessonsStore.loadLesson(id)` | `GET /lessons/{id}` | Response: `Lesson` |
| `ProblemsStore.loadProblem(id)` | `GET /problems/{id}` | Response: `Problem` |

TypeScript models (`Lesson`, `Problem`, `Block`) already match the API response shapes — no mapping layer needed. `Block` is `json.RawMessage` on the API side (opaque passthrough), and `unknown` / `Record<string, unknown>` on the Angular side — both treat it as a type-safe pass-through to the block renderer.

Error handling: map HTTP 404 → `ErrNotFound` state in the store; all other errors → generic `error` state with the status code.

### 13.4 Phase B — Grading and Progress

**Target routes:** `POST /problems/{id}/submissions`, `GET /progress/{lessonId}`, `PUT /progress/{lessonId}`

#### GraderService

Create `HttpGraderService` implementing `GraderService`:

```typescript
grade(problemId: string, input: SubmissionInput): Observable<GradeResult> {
  return this.http.post<GradeResult>(
    `${environment.apiBaseUrl}/problems/${problemId}/submissions`,
    input,
  );
}
```

Request body matches `domain.SubmissionInput` (`type`, `answer`, `objectKey`). Response matches `domain.GradeResult` (`submissionId`, `verdict`, `score`, `feedback`, `diagnostics`).

Swap the DI token binding in `app.config.ts`:
```typescript
{ provide: GRADER_SERVICE_TOKEN, useClass: HttpGraderService }
```

#### ProgressStore

Replace the mock with `HttpClient` calls:

| Store method | API call |
|---|---|
| `ProgressStore.load(lessonId)` | `GET /progress/{lessonId}` |
| `ProgressStore.update(lessonId, data)` | `PUT /progress/{lessonId}` |

`PUT` body: `{ completedProblems: string[] }`. Response: `{ lessonId, userId, completedProblems, updatedAt }`.

### 13.5 Phase C — Image Submission and Transcription

**Target routes:** `POST /problems/{id}/upload-url`, `POST /problems/{id}/image-submissions`, SSE stream

Replace `MockTranscriptionService` with `HttpTranscriptionService`. The real pipeline is four sequential async steps:

```
1. GET pre-signed S3 URL  →  POST /problems/{id}/upload-url
                              Response: { uploadUrl, objectKey }

2. PUT image to S3        →  uploadUrl (direct browser → S3, no CORS issue
                              because the pre-signed URL handles auth)

3. Create submission      →  POST /problems/{id}/image-submissions
                              Body: { objectKey }
                              Response: { submissionId, transcriptionId, status }

4. Open SSE stream        →  GET /problems/{id}/submissions/{submissionId}/events
                              ?userId=<userId>
                              Events: transcription_ready | error
```

Update the `TranscriptionService` interface to accept `problemId` (the existing TODO in §7):

```typescript
transcribe(problemId: string, file: File): Observable<TranscriptionResult>
```

`SubmissionStore.uploadImage` already receives `problemId` but does not forward it — that call site must be updated when the real service is wired.

#### SSE Client

Use the native browser `EventSource` API (no library needed). Wrap it in an `Observable` factory:

```typescript
function transcriptionEvents(url: string): Observable<TranscriptionResult> {
  return new Observable(observer => {
    const es = new EventSource(url);
    es.addEventListener('transcription_ready', e => {
      observer.next(JSON.parse((e as MessageEvent).data));
      observer.complete();
      es.close();
    });
    es.addEventListener('error', e => {
      observer.error(JSON.parse((e as MessageEvent).data));
      es.close();
    });
    return () => es.close();   // teardown on unsubscribe
  });
}
```

The SSE URL includes `?userId=<userId>` because `EventSource` cannot send custom headers. Read the userId from `AuthService` at call time.

#### Error Handling

| Failure point | Behaviour |
|---|---|
| S3 upload fails | Set `SubmissionState.status = 'error'`; display retry prompt |
| `/image-submissions` returns non-2xx | Set `status = 'error'` |
| SSE `error` event received | Set `status = 'error'`; show message from event payload |
| SSE connection drops before event | `EventSource` auto-reconnects; set a timeout (e.g. 60 s) after which `status = 'error'` |

### 13.6 Integration Order

Implement in this order to keep the app functional at every step:

1. **environment.ts + HTTP interceptor** — no visible change; sets up the plumbing
2. **LessonsStore + ProblemsStore** — content loads from API; mock data files can be deleted
3. **GraderService + ProgressStore** — grading and progress persistence go live
4. **TranscriptionService + SSE** — image submission pipeline goes live; most complex step, implement last

### 13.7 CORS

The Go API already applies `middleware.CORS(cfg.AllowedOrigin)` on every response. For local development, `ALLOWED_ORIGIN=http://localhost:4200` must be set in the API's `.env`. The Angular dev server proxying (`proxy.conf.json`) is an alternative but is not required given CORS is already handled server-side.

### 13.8 Auth Stub

`MockAuthService` returns the fixed user `{ userId: "dev-user-01", name: "Dev Student" }`. This is sufficient for all integration work until real auth is implemented. The Go API validates only that `X-User-Id` is present and non-empty — any non-empty string is accepted. No JWT or token is needed yet.
