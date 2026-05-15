package lambda

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"

	"github.com/grontis/gmath-api/internal/domain"
)

// SubprocessGraderClient implements GraderClient by invoking handler.py via subprocess.
// Go spawns a Python process per submission, pipes JSON to stdin, and reads JSON from stdout.
//
// IMPORTANT: cmd.Dir is set to the directory containing handler.py so that Python can
// resolve "from grader.symbolic import ..." correctly. Without this, Python inherits the
// Go process cwd (gmath.api/) and the relative package imports fail with ModuleNotFoundError.
//
// The default GRADER_HANDLER_PATH assumes the API is run from gmath.api/:
//
//	go run ./cmd/api/main.go
//
// If run from a different directory, set GRADER_HANDLER_PATH explicitly.
type SubprocessGraderClient struct {
	pythonBin   string
	handlerPath string
}

// NewSubprocessGraderClient creates a SubprocessGraderClient.
func NewSubprocessGraderClient(pythonBin, handlerPath string) *SubprocessGraderClient {
	return &SubprocessGraderClient{pythonBin: pythonBin, handlerPath: handlerPath}
}

// Grade marshals req to JSON, pipes it to handler.py via stdin, reads stdout, and unmarshals the result.
func (c *SubprocessGraderClient) Grade(ctx context.Context, req domain.GradeRequest) (*domain.GradeResult, error) {
	payload, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("subprocess grader: marshal request: %w", err)
	}

	cmd := exec.CommandContext(ctx, c.pythonBin, c.handlerPath)
	// Run Python from the grader-fast directory so "from grader.symbolic import ..." resolves.
	cmd.Dir = filepath.Dir(c.handlerPath)
	cmd.Stdin = bytes.NewReader(payload)

	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("subprocess grader: python execution failed: %w", err)
	}

	var result domain.GradeResult
	if err := json.Unmarshal(out, &result); err != nil {
		return nil, fmt.Errorf("subprocess grader: decode response: %w", err)
	}
	if result.Error != nil {
		return nil, fmt.Errorf("subprocess grader: grader error: %s", *result.Error)
	}
	return &result, nil
}
