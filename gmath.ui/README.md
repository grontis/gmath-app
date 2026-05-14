# gmath.ui

Angular SPA for the gmath math learning platform. Renders lessons, problems, and feedback using a block-based content schema.

## Running locally

```bash
npm install        # first time only
ng serve
```

Opens on `http://localhost:4200`. Requires the Go API running at `http://localhost:8080` — see `../docs/local-dev.md`.

## Running tests

```bash
npx ng test --watch=false --browsers=ChromeHeadless
```

## Building for production

```bash
ng build
```

Output goes to `dist/`. Set `environment.prod.ts → apiBaseUrl` to the deployed API URL before building.

## Key structure

```
src/app/
  core/
    auth.service.ts             ← mock auth (userId from local state)
    grader.service.ts           ← GraderService interface
    http-grader.service.ts      ← real HTTP implementation
    transcription.service.ts    ← TranscriptionService interface
    http-transcription.service.ts ← S3 upload + SSE implementation
  features/
    lessons/                    ← lesson list and detail pages
    problems/
      problem-shell.component.ts ← full submission + transcription verification flow
  shared/
    block-renderer/             ← renders Block[] using a registry of typed block components
    answer-input/               ← routes to symbolic / numeric / multipleChoice / freeform input
    math-input/                 ← MathLive wrapper (emits AsciiMath values)
    models/                     ← TypeScript types matching the Go domain schema
    stores/                     ← NgRx Signal stores for lessons, problems, submissions, progress
```
