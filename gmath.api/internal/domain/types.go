package domain

import "encoding/json"

// Block is an opaque JSON value; the type discriminator ("prose", "math", etc.)
// is consumed by the Angular renderer. Go passes blocks through unchanged.
type Block = json.RawMessage

// Answer is an opaque JSON value; the discriminator is consumed by the grader Lambda.
type Answer = json.RawMessage

type LessonMetadata struct {
	Title            string   `json:"title"`
	Topic            string   `json:"topic"`
	Difficulty       int      `json:"difficulty"`
	Prerequisites    []string `json:"prerequisites"`
	EstimatedMinutes int      `json:"estimatedMinutes"`
	Tags             []string `json:"tags"`
}

type Lesson struct {
	ID            string         `json:"id"`
	SchemaVersion string         `json:"schemaVersion"`
	Kind          string         `json:"kind"` // always "lesson"
	Metadata      LessonMetadata `json:"metadata"`
	Blocks        []Block        `json:"blocks"`
}

type ProblemMetadata struct {
	Topic      string   `json:"topic"`
	Difficulty int      `json:"difficulty"`
	Tags       []string `json:"tags"`
}

type Hint struct {
	Level  int     `json:"level"`
	Blocks []Block `json:"blocks"`
}

type Problem struct {
	ID            string          `json:"id"`
	SchemaVersion string          `json:"schemaVersion"`
	Kind          string          `json:"kind"` // always "problem"
	Metadata      ProblemMetadata `json:"metadata"`
	Prompt        []Block         `json:"prompt"`
	Answer        Answer          `json:"answer"`
	Hints         []Hint          `json:"hints"`
	Solution      struct {
		Blocks []Block `json:"blocks"`
	} `json:"solution"`
}

// SubmissionInput is the request body the client sends to POST /problems/{id}/submissions.
// Only type + the relevant value field are populated.
type SubmissionInput struct {
	Type        string          `json:"type"`                  // "symbolic" | "numeric" | "multipleChoice" | "freeform" | "image"
	Value       json.RawMessage `json:"value,omitempty"`       // symbolic string or numeric float
	SelectedIDs []string        `json:"selectedIds,omitempty"` // multipleChoice
	Text        string          `json:"text,omitempty"`        // freeform
	ObjectKey   string          `json:"objectKey,omitempty"`   // image submissions: S3 object key
}

// Submission is the full record stored in DynamoDB and returned from SubmissionsRepo.
type Submission struct {
	ID              string               `json:"id"`          // "sub_" + random hex
	UserID          string               `json:"userId"`
	ProblemID       string               `json:"problemId"`
	CreatedAt       string               `json:"createdAt"` // RFC3339 UTC
	Input           SubmissionInput      `json:"submission"` // what the student submitted
	Verdict         string               `json:"verdict"`
	Score           float64              `json:"score"`
	Feedback        *Feedback            `json:"feedback,omitempty"`
	Diagnostics     *Diagnostics         `json:"diagnostics,omitempty"`
	// Phase C fields — only set for image submissions.
	TranscriptionID string               `json:"transcriptionId,omitempty"` // "txn_" + random hex
	ObjectKey       string               `json:"objectKey,omitempty"`       // S3 object key for the image
	Status          string               `json:"status,omitempty"`          // "awaiting_transcription" | "transcription_complete"
	Transcription   *TranscriptionResult `json:"transcription,omitempty"`   // set after callback fires
}

// SubmissionUpdate is used to patch an existing Submissions row (e.g., after async grading).
type SubmissionUpdate struct {
	Verdict     string       `json:"verdict"`
	Score       float64      `json:"score"`
	Feedback    *Feedback    `json:"feedback,omitempty"`
	Diagnostics *Diagnostics `json:"diagnostics,omitempty"`
}

// AnswerConfig is the parsed form of Problem.Answer (domain.Answer is json.RawMessage;
// this struct is used when Go needs to inspect the answer config).
// Only fields needed by Phase B are present.
type AnswerConfig struct {
	Type      string          `json:"type"`
	Expected  json.RawMessage `json:"expected"`
	Variables []string        `json:"variables,omitempty"`
	Tolerance json.RawMessage `json:"tolerance,omitempty"`
}

// GradeRequest is the payload sent to the grader-fast Lambda.
type GradeRequest struct {
	SubmissionID  string          `json:"submissionId"`
	SchemaVersion string          `json:"schemaVersion"`
	Problem       GradeProblem    `json:"problem"`
	Submission    SubmissionInput `json:"submission"`
	Options       GradeOptions    `json:"options"`
}

// GradeProblem carries the problem identity and answer config for the Lambda.
type GradeProblem struct {
	ID     string `json:"id"`
	Answer Answer `json:"answer"` // raw JSON from DynamoDB — passed through unchanged
}

// GradeOptions controls grader behavior.
type GradeOptions struct {
	PartialCredit bool   `json:"partialCredit"`
	FeedbackLevel string `json:"feedbackLevel"` // "detailed"
}

// GradeResult is the response from the grader-fast Lambda and the HTTP response body
// for POST /problems/{id}/submissions.
type GradeResult struct {
	SubmissionID string       `json:"submissionId"`
	Verdict      string       `json:"verdict"`  // "correct" | "incorrect" | "partiallyCorrect" | "ungradeable"
	Score        float64      `json:"score"`
	Feedback     *Feedback    `json:"feedback"`
	Diagnostics  *Diagnostics `json:"diagnostics"`
	Error        *string      `json:"error"` // non-null only for Lambda/grader failures
}

// Feedback is the grader's qualitative response to a submission.
type Feedback struct {
	Summary string  `json:"summary"`
	Blocks  []Block `json:"blocks"`
}

// FeedbackBlock is an alias for Block; used in feedback context.
type FeedbackBlock = Block

// Diagnostics carries grader telemetry.
type Diagnostics struct {
	GraderUsed   string  `json:"graderUsed"`
	ProcessingMs int64   `json:"processingMs"`
	Model        *string `json:"model"`
	CostUSD      float64 `json:"costUsd"`
}

// Progress tracks a user's progress through a lesson.
type Progress struct {
	UserID      string  `json:"userId"`
	LessonID    string  `json:"lessonId"`
	Status      string  `json:"status"`
	LastScore   float64 `json:"lastScore"`
	CompletedAt string  `json:"completedAt,omitempty"`
}

// --- Phase C: Image Submission Path ---

// ImageSubmissionInput is the client request body for image submissions.
// Sent as: { "type": "image", "objectKey": "uploads/sub_abc123.jpg" }
type ImageSubmissionInput struct {
	Type      string `json:"type"`      // always "image"
	ObjectKey string `json:"objectKey"` // the S3 object key returned by /upload-url
}

// TranscribeRequest is the SQS message payload sent to the transcriber-image Lambda.
// UserID and SubmissionID are pass-through fields — the Lambda echoes them back
// in TranscriptionResult so Go can locate the DynamoDB row without a GSI.
type TranscribeRequest struct {
	TranscriptionID string            `json:"transcriptionId"`
	SchemaVersion   string            `json:"schemaVersion"`
	ImageURL        string            `json:"imageUrl"`     // s3://bucket/key
	Problem         TranscribeProblem `json:"problem"`
	Options         TranscribeOptions `json:"options"`
	SubmissionID    string            `json:"submissionId"` // echoed back by Lambda
	UserID          string            `json:"userId"`       // echoed back by Lambda
}

// TranscribeProblem carries the problem identity and prompt blocks for transcriber context.
type TranscribeProblem struct {
	ID     string  `json:"id"`
	Prompt []Block `json:"prompt"`
}

// TranscribeOptions controls transcriber behavior.
type TranscribeOptions struct {
	ExtractSteps bool `json:"extractSteps"`
}

// TranscriptionResult is the Lambda callback request body POSTed to
// POST /internal/transcriptions/{id}/result.
// SubmissionID and UserID are echoed back from TranscribeRequest by the Lambda —
// Go uses them to locate the DynamoDB row (PK=userId, SK contains submissionId)
// without requiring a GSI on transcriptionId.
type TranscriptionResult struct {
	TranscriptionID string                `json:"transcriptionId"`
	SubmissionID    string                `json:"submissionId"` // echoed from TranscribeRequest
	UserID          string                `json:"userId"`       // echoed from TranscribeRequest
	FinalAnswer     TranscribedAnswer     `json:"finalAnswer"`
	Steps           []TranscribedStep     `json:"steps"`
	Diagnostics     TranscribeDiagnostics `json:"diagnostics"`
	Error           *string               `json:"error"` // non-nil on transcription failure
}

// TranscribedAnswer is the primary output of the transcriber Lambda.
type TranscribedAnswer struct {
	Latex      string  `json:"latex"`
	Confidence float64 `json:"confidence"`
}

// TranscribedStep is a single extracted step from the student's work.
type TranscribedStep struct {
	Latex string `json:"latex"`
}

// TranscribeDiagnostics carries transcriber telemetry.
type TranscribeDiagnostics struct {
	Model        string  `json:"model"`
	ProcessingMs int64   `json:"processingMs"`
	CostUSD      float64 `json:"costUsd"`
}

// UploadURLResponse is the response body for POST /problems/{id}/upload-url.
type UploadURLResponse struct {
	UploadURL string `json:"uploadUrl"`
	ObjectKey string `json:"objectKey"`
}

// ImageSubmissionResponse is the response body for POST /problems/{id}/submissions
// when type is "image". Unlike GradeResult, it returns immediately without a verdict.
type ImageSubmissionResponse struct {
	SubmissionID    string `json:"submissionId"`
	TranscriptionID string `json:"transcriptionId"`
	Status          string `json:"status"` // always "awaiting_transcription"
}
