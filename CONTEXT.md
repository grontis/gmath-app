# Math Learning Platform

A web-based platform where students work through authored lessons and submit answers to math problems — including answers written by hand and photographed.

## Language

**Lesson**:
A structured document composed of ordered **Blocks** — the primary unit of content a student reads.
_Avoid_: module, unit, chapter

**Problem**:
A self-contained exercise with a prompt, an expected answer, and a grader. Can be embedded inside a **Lesson** or accessed standalone.
_Avoid_: exercise, question, task

**Block**:
A single typed content unit within a **Lesson** or **Problem** prompt, identified by a `type` discriminator (`prose`, `math`, `example`, `exerciseRef`, `image`, `callout`). The atomic extension point of the content schema.
_Avoid_: widget, element, component (use "component" only for Angular UI components)

**Submission**:
A student's answer attempt for a single **Problem**, with a lifecycle status, an optional transcription, and a **Verdict**.
_Avoid_: answer, response, attempt

**Verdict**:
The coarse grading outcome of a **Submission**: `correct`, `incorrect`, `partiallyCorrect`, or `ungradeable`. Distinct from a grader **Error**.
_Avoid_: result, grade, score (use "score" for the float 0–1, "verdict" for the enum)

**Transcription**:
The text (LaTeX) extracted from a student's handwritten image by the vision LLM, presented to the student for verification before grading.
_Avoid_: OCR result, extraction

**Transcription Verification**:
The UX step where a student reviews and optionally corrects the **Transcription** before it is submitted for grading.
_Avoid_: confirmation step, review step

**Fast Grader**:
The Lambda function that grades symbolic, numeric, and multiple-choice **Submissions** synchronously using SymPy. Sub-200ms target. Scores are binary: `1.0` (correct) or `0.0` (incorrect). Free-form grading is out of scope until a separate LLM-judged grader is designed.
_Avoid_: grader, auto-grader (too vague)

**Submission Value**:
The AsciiMath-format string extracted from the student's input (via MathLive's `getValue('ascii-math')`) at submission time. This is what the **Fast Grader** parses — never raw LaTeX.
_Avoid_: submission input, answer string

**Display Value**:
The LaTeX string retained alongside a **Submission Value** for rendering the student's answer back to them in **Feedback**. Never sent to the grader.
_Avoid_: render value, latex value

**Symbolic Equivalence**:
The default grading strategy for `symbolic` answer types. Two expressions are considered equivalent when `expand(simplify(student − expected)) == 0`. Handles polynomial and rational function equivalence. Trigonometric identity equivalence (`sin²x + cos²x = 1`) requires the separate `trig_equivalence` tolerance kind.
_Avoid_: symbolic equality, math equivalence

**Image Transcriber**:
The Lambda function that converts a handwritten image into a **Transcription** using a vision LLM. Invoked asynchronously via SQS.
_Avoid_: OCR service, vision service

**Feedback**:
Structured content returned by the **Fast Grader** alongside a **Verdict**, rendered using the same **Block** schema as lessons.
_Avoid_: response, explanation, commentary

**Score**:
A float in `[0.0, 1.0]` representing the graded value of a **Submission**. Used by the gradebook. Distinct from **Verdict** (the coarse enum).
_Avoid_: grade, result (use "verdict" for the enum, "score" for the float)

**Connection Registry**:
The Go API's in-process map of `submissionId → SSE writer`. Used to route async **Transcription** results from the **Callback Endpoint** to the waiting client. Scoped to a single Go process; replaced by an external store if Go scales horizontally.
_Avoid_: channel map, subscriber map

**Callback Endpoint**:
The internal Go HTTP route (`POST /internal/transcriptions/:id/result`) that the **Image Transcriber** Lambda POSTs results to on completion. Protected by a shared secret header. Not reachable by students.
_Avoid_: webhook, result endpoint

## Relationships

- A **Lesson** contains one or more **Blocks**; an `exerciseRef` **Block** embeds a **Problem**
- A **Problem** has exactly one answer type, which determines which grader path is used
- A **Submission** belongs to one **Problem** and one student; it produces one **Verdict** (or an error)
- A **Transcription** belongs to one **Submission**; it is an intermediate artifact, not the final answer
- **Feedback** belongs to one **Submission** and is only present when a **Verdict** has been issued

## Example dialogue

> **Dev:** "When a student submits an image, do we grade it directly?"
> **Domain expert:** "No — we run the **Image Transcriber** first to produce a **Transcription**, the student verifies it in **Transcription Verification**, and only then does it go to the **Fast Grader** as a symbolic **Submission**. The grader never sees the image."

> **Dev:** "What if the grader returns an error?"
> **Domain expert:** "An **Error** means the grader itself failed — timeout, bad input. That's retried. A **Verdict** of `incorrect` is a valid outcome, not an error. Never retry a verdict."

## Flagged ambiguities

- "grade" was used to mean both the act of grading and the result — resolved: "grade" is the verb; **Verdict** + **Score** are the nouns.
- "exercise" and "problem" were used interchangeably — resolved: **Problem** is the canonical term.
