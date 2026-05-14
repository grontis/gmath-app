package inmem

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/grontis/gmath-api/internal/domain"
	"github.com/grontis/gmath-api/internal/repo"
)

// MemContentRepo is an in-memory implementation of repo.ContentRepo seeded with
// fixture data that matches the Angular mock data exactly.
type MemContentRepo struct {
	lessons  map[string]domain.Lesson
	problems map[string]domain.Problem
}

func NewMemContentRepo() *MemContentRepo {
	r := &MemContentRepo{
		lessons:  make(map[string]domain.Lesson),
		problems: make(map[string]domain.Problem),
	}
	r.seed()
	return r
}

func (r *MemContentRepo) GetLesson(ctx context.Context, id string) (*domain.Lesson, error) {
	l, ok := r.lessons[id]
	if !ok {
		return nil, fmt.Errorf("lesson %q: %w", id, repo.ErrNotFound)
	}
	return &l, nil
}

func (r *MemContentRepo) ListLessons(ctx context.Context) ([]domain.Lesson, error) {
	out := make([]domain.Lesson, 0, len(r.lessons))
	for _, l := range r.lessons {
		out = append(out, l)
	}
	return out, nil
}

func (r *MemContentRepo) GetProblem(ctx context.Context, id string) (*domain.Problem, error) {
	p, ok := r.problems[id]
	if !ok {
		return nil, fmt.Errorf("problem %q: %w", id, repo.ErrNotFound)
	}
	return &p, nil
}

// mustJSON marshals v to json.RawMessage. Panics on error — only call at startup
// with known-valid seed data.
func mustJSON(v any) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

func (r *MemContentRepo) seed() {
	// --- lesson_derivatives_intro ---
	lesson := domain.Lesson{
		ID:            "lesson_derivatives_intro",
		SchemaVersion: "1.0",
		Kind:          "lesson",
		Metadata: domain.LessonMetadata{
			Title:            "Introduction to Derivatives",
			Topic:            "calculus.derivatives",
			Difficulty:       2,
			Prerequisites:    []string{"lesson_limits"},
			EstimatedMinutes: 30,
			Tags:             []string{"derivatives", "calculus"},
		},
		Blocks: []domain.Block{
			mustJSON(map[string]any{"type": "prose", "markdown": "A **derivative** measures how a function changes as its input changes."}),
			mustJSON(map[string]any{"type": "math", "latex": `\frac{d}{dx}f(x) = \lim_{h \to 0} \frac{f(x+h) - f(x)}{h}`, "display": "block"}),
			mustJSON(map[string]any{"type": "callout", "kind": "info", "blocks": []any{
				map[string]any{"type": "prose", "markdown": "The **power rule**: if $f(x) = x^n$, then $f'(x) = n x^{n-1}$."},
			}}),
			mustJSON(map[string]any{"type": "example", "title": "Power Rule — Step by Step", "blocks": []any{
				map[string]any{"type": "prose", "markdown": "Find the derivative of $f(x) = x^3 + 2x$."},
				map[string]any{"type": "math", "latex": "f'(x) = 3x^2 + 2", "display": "block"},
			}}),
			mustJSON(map[string]any{
				"type":    "image",
				"url":     "https://upload.wikimedia.org/wikipedia/commons/thumb/0/0f/Tangent_to_a_curve.svg/320px-Tangent_to_a_curve.svg.png",
				"alt":     "Tangent line to a curve illustrating the concept of a derivative",
				"caption": "The derivative at a point equals the slope of the tangent line.",
			}),
			mustJSON(map[string]any{"type": "callout", "kind": "warning", "blocks": []any{
				map[string]any{"type": "prose", "markdown": "Do not confuse the derivative $f'(x)$ with the average rate of change."},
			}}),
			mustJSON(map[string]any{"type": "exerciseRef", "problemId": "prob_power_rule_01"}),
		},
	}
	r.lessons[lesson.ID] = lesson

	// --- prob_power_rule_01 ---
	p1 := domain.Problem{
		ID:            "prob_power_rule_01",
		SchemaVersion: "1.0",
		Kind:          "problem",
		Metadata:      domain.ProblemMetadata{Topic: "calculus.derivatives", Difficulty: 2, Tags: []string{"derivatives", "power-rule"}},
		Prompt: []domain.Block{
			mustJSON(map[string]any{"type": "prose", "markdown": "Find the derivative of"}),
			mustJSON(map[string]any{"type": "math", "latex": "f(x) = x^3 + 2x", "display": "block"}),
		},
		Answer: mustJSON(map[string]any{
			"type":      "symbolic",
			"expected":  "3x^2 + 2",
			"variables": []string{"x"},
			"tolerance": map[string]any{"kind": "symbolic_equivalence"},
		}),
		Hints: []domain.Hint{
			{Level: 1, Blocks: []domain.Block{mustJSON(map[string]any{"type": "prose", "markdown": "Apply the power rule to each term separately."})}},
			{Level: 2, Blocks: []domain.Block{
				mustJSON(map[string]any{"type": "prose", "markdown": "The power rule says: if $f(x) = x^n$, then $f'(x) = n x^{n-1}$."}),
				mustJSON(map[string]any{"type": "math", "latex": `\frac{d}{dx} x^3 = 3x^2`, "display": "block"}),
			}},
		},
	}
	p1.Solution.Blocks = []domain.Block{
		mustJSON(map[string]any{"type": "prose", "markdown": "Apply the power rule to each term:"}),
		mustJSON(map[string]any{"type": "math", "latex": `f'(x) = 3x^2 + 2`, "display": "block"}),
	}
	r.problems[p1.ID] = p1

	// --- prob_numeric_example_01 ---
	p2 := domain.Problem{
		ID:            "prob_numeric_example_01",
		SchemaVersion: "1.0",
		Kind:          "problem",
		Metadata:      domain.ProblemMetadata{Topic: "calculus.derivatives", Difficulty: 1, Tags: []string{"derivatives", "evaluation"}},
		Prompt: []domain.Block{
			mustJSON(map[string]any{"type": "prose", "markdown": "Given $f(x) = x^2$, evaluate $f'(3)$."}),
		},
		Answer: mustJSON(map[string]any{
			"type":      "numeric",
			"expected":  6,
			"tolerance": map[string]any{"kind": "absolute", "value": 0.01},
		}),
		Hints: []domain.Hint{
			{Level: 1, Blocks: []domain.Block{mustJSON(map[string]any{"type": "prose", "markdown": "First find $f'(x)$ using the power rule, then substitute $x = 3$."})}},
		},
	}
	p2.Solution.Blocks = []domain.Block{
		mustJSON(map[string]any{"type": "prose", "markdown": "By the power rule, $f'(x) = 2x$. Substituting $x = 3$:"}),
		mustJSON(map[string]any{"type": "math", "latex": `f'(3) = 2 \cdot 3 = 6`, "display": "block"}),
	}
	r.problems[p2.ID] = p2

	// --- prob_constant_rule_01 ---
	p3 := domain.Problem{
		ID:            "prob_constant_rule_01",
		SchemaVersion: "1.0",
		Kind:          "problem",
		Metadata:      domain.ProblemMetadata{Topic: "calculus.derivatives", Difficulty: 1, Tags: []string{"derivatives", "constant-rule"}},
		Prompt: []domain.Block{
			mustJSON(map[string]any{"type": "prose", "markdown": "Find the derivative of $f(x) = 5$."}),
		},
		Answer: mustJSON(map[string]any{
			"type":      "symbolic",
			"expected":  "0",
			"variables": []string{"x"},
			"tolerance": map[string]any{"kind": "symbolic_equivalence"},
		}),
	}
	p3.Solution.Blocks = []domain.Block{
		mustJSON(map[string]any{"type": "prose", "markdown": "The derivative of any constant is 0."}),
		mustJSON(map[string]any{"type": "math", "latex": `f'(x) = 0`, "display": "block"}),
	}
	r.problems[p3.ID] = p3

	// --- prob_numeric_pi_01 ---
	p4 := domain.Problem{
		ID:            "prob_numeric_pi_01",
		SchemaVersion: "1.0",
		Kind:          "problem",
		Metadata:      domain.ProblemMetadata{Topic: "calculus.derivatives", Difficulty: 1, Tags: []string{"numeric", "approximation"}},
		Prompt: []domain.Block{
			mustJSON(map[string]any{"type": "prose", "markdown": "Approximate $\\pi$ to 5 decimal places."}),
		},
		Answer: mustJSON(map[string]any{
			"type":      "numeric",
			"expected":  3.14159,
			"tolerance": map[string]any{"kind": "absolute", "value": 0.001},
		}),
	}
	p4.Solution.Blocks = []domain.Block{
		mustJSON(map[string]any{"type": "prose", "markdown": "$\\pi \\approx 3.14159$ to five decimal places."}),
	}
	r.problems[p4.ID] = p4

	// --- prob_mc_single_01 ---
	p5 := domain.Problem{
		ID:            "prob_mc_single_01",
		SchemaVersion: "1.0",
		Kind:          "problem",
		Metadata:      domain.ProblemMetadata{Topic: "calculus.derivatives", Difficulty: 1, Tags: []string{"multiple-choice", "power-rule"}},
		Prompt: []domain.Block{
			mustJSON(map[string]any{"type": "prose", "markdown": "Which rule gives the derivative of $x^n$?"}),
			mustJSON(map[string]any{
				"type": "multipleChoiceOptions",
				"choices": []any{
					map[string]any{"id": "choice_power_rule", "markdown": "Power rule"},
					map[string]any{"id": "choice_chain_rule", "markdown": "Chain rule"},
					map[string]any{"id": "choice_product_rule", "markdown": "Product rule"},
				},
			}),
		},
		Answer: mustJSON(map[string]any{
			"type":       "multipleChoice",
			"correctIds": []string{"choice_power_rule"},
		}),
	}
	p5.Solution.Blocks = []domain.Block{
		mustJSON(map[string]any{"type": "prose", "markdown": "The **power rule** states: if $f(x) = x^n$, then $f'(x) = n x^{n-1}$."}),
	}
	r.problems[p5.ID] = p5

	// --- prob_mc_multi_01 ---
	p6 := domain.Problem{
		ID:            "prob_mc_multi_01",
		SchemaVersion: "1.0",
		Kind:          "problem",
		Metadata:      domain.ProblemMetadata{Topic: "calculus.derivatives", Difficulty: 2, Tags: []string{"multiple-choice", "even-functions"}},
		Prompt: []domain.Block{
			mustJSON(map[string]any{"type": "prose", "markdown": "Which of the following are **even functions**? (Select all that apply.)"}),
			mustJSON(map[string]any{
				"type": "multipleChoiceOptions",
				"choices": []any{
					map[string]any{"id": "choice_x2", "markdown": "$x^2$"},
					map[string]any{"id": "choice_x3", "markdown": "$x^3$"},
					map[string]any{"id": "choice_cos_x", "markdown": "$\\cos(x)$"},
					map[string]any{"id": "choice_sin_x", "markdown": "$\\sin(x)$"},
				},
			}),
		},
		Answer: mustJSON(map[string]any{
			"type":       "multipleChoice",
			"correctIds": []string{"choice_x2", "choice_cos_x"},
		}),
	}
	p6.Solution.Blocks = []domain.Block{
		mustJSON(map[string]any{"type": "prose", "markdown": "$x^2$ and $\\cos(x)$ are even functions because $f(-x) = f(x)$ for both."}),
	}
	r.problems[p6.ID] = p6

	// --- prob_numeric_relative_01 ---
	p7 := domain.Problem{
		ID:            "prob_numeric_relative_01",
		SchemaVersion: "1.0",
		Kind:          "problem",
		Metadata:      domain.ProblemMetadata{Topic: "arithmetic.estimation", Difficulty: 1, Tags: []string{"numeric", "estimation"}},
		Prompt: []domain.Block{
			mustJSON(map[string]any{"type": "prose", "markdown": "A car travels 120 km. Estimate the distance to within 5%."}),
		},
		Answer: mustJSON(map[string]any{
			"type":      "numeric",
			"expected":  120.0,
			"tolerance": map[string]any{"kind": "relative", "value": 0.05},
		}),
		Hints: []domain.Hint{
			{Level: 1, Blocks: []domain.Block{mustJSON(map[string]any{"type": "prose", "markdown": "Your answer just needs to be within 5% of 120."})}},
		},
	}
	p7.Solution.Blocks = []domain.Block{
		mustJSON(map[string]any{"type": "prose", "markdown": "Any value between 114 and 126 is accepted."}),
	}
	r.problems[p7.ID] = p7
}
