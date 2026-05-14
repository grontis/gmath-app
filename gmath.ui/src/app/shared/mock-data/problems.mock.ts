import { Problem } from '../models/problem.model';

export const MOCK_PROBLEMS: Record<string, Problem> = {
  prob_power_rule_01: {
    id: 'prob_power_rule_01',
    schemaVersion: '1.0',
    kind: 'problem',
    metadata: {
      topic: 'calculus.derivatives',
      difficulty: 2,
      tags: ['derivatives', 'power-rule'],
    },
    prompt: [
      {
        type: 'prose',
        markdown: 'Find the derivative of',
      },
      {
        type: 'math',
        latex: 'f(x) = x^3 + 2x',
        display: 'block',
      },
    ],
    answer: {
      type: 'symbolic',
      expected: '3*x**2 + 2',
      variables: ['x'],
      tolerance: { kind: 'symbolic_equivalence' },
    },
    hints: [
      {
        level: 1,
        blocks: [
          {
            type: 'prose',
            markdown: 'Apply the power rule to each term separately.',
          },
        ],
      },
      {
        level: 2,
        blocks: [
          {
            type: 'prose',
            markdown: 'The power rule says: if $f(x) = x^n$, then $f\'(x) = n x^{n-1}$.',
          },
          {
            type: 'math',
            latex: '\\frac{d}{dx} x^3 = 3x^2',
            display: 'block',
          },
        ],
      },
    ],
    solution: {
      blocks: [
        {
          type: 'prose',
          markdown: 'Apply the power rule to each term:',
        },
        {
          type: 'math',
          latex: 'f\'(x) = \\frac{d}{dx}(x^3) + \\frac{d}{dx}(2x) = 3x^2 + 2',
          display: 'block',
        },
      ],
    },
  },

  prob_numeric_example_01: {
    id: 'prob_numeric_example_01',
    schemaVersion: '1.0',
    kind: 'problem',
    metadata: {
      topic: 'calculus.derivatives',
      difficulty: 1,
      tags: ['derivatives', 'evaluation'],
    },
    prompt: [
      {
        type: 'prose',
        markdown: 'Given $f(x) = x^2$, evaluate $f\'(3)$.',
      },
    ],
    answer: {
      type: 'numeric',
      expected: 6,
      tolerance: { kind: 'absolute', value: 0.01 },
    },
    hints: [
      {
        level: 1,
        blocks: [
          {
            type: 'prose',
            markdown: 'First find $f\'(x)$ using the power rule, then substitute $x = 3$.',
          },
        ],
      },
    ],
    solution: {
      blocks: [
        {
          type: 'prose',
          markdown: 'By the power rule, $f\'(x) = 2x$. Substituting $x = 3$:',
        },
        {
          type: 'math',
          latex: "f'(3) = 2 \\cdot 3 = 6",
          display: 'block',
        },
      ],
    },
  },
};
