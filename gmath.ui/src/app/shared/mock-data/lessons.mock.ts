import { Lesson } from '../models/lesson.model';

export const MOCK_LESSONS: Lesson[] = [
  {
    id: 'lesson_derivatives_intro',
    schemaVersion: '1.0',
    kind: 'lesson',
    metadata: {
      title: 'Introduction to Derivatives',
      topic: 'calculus.derivatives',
      difficulty: 2,
      prerequisites: ['lesson_limits'],
      estimatedMinutes: 30,
      tags: ['derivatives', 'calculus'],
    },
    blocks: [
      {
        type: 'prose',
        markdown:
          'A **derivative** measures how a function changes as its input changes. Formally, the derivative of $f$ at $x$ is:\n\n> The instantaneous rate of change of $f$ with respect to $x$.',
      },
      {
        type: 'math',
        latex: '\\frac{d}{dx}f(x) = \\lim_{h \\to 0} \\frac{f(x+h) - f(x)}{h}',
        display: 'block',
      },
      {
        type: 'callout',
        kind: 'info',
        blocks: [
          {
            type: 'prose',
            markdown:
              'The **power rule** is one of the most useful differentiation rules: if $f(x) = x^n$, then $f\'(x) = n x^{n-1}$.',
          },
        ],
      },
      {
        type: 'example',
        title: 'Power Rule — Step by Step',
        blocks: [
          {
            type: 'prose',
            markdown: 'Find the derivative of $f(x) = x^3 + 2x$.',
          },
          {
            type: 'prose',
            markdown: 'Apply the power rule to each term:',
          },
          {
            type: 'math',
            latex: 'f\'(x) = 3x^2 + 2',
            display: 'block',
          },
        ],
      },
      {
        type: 'image',
        url: 'https://upload.wikimedia.org/wikipedia/commons/thumb/0/0f/Tangent_to_a_curve.svg/320px-Tangent_to_a_curve.svg.png',
        alt: 'Tangent line to a curve illustrating the concept of a derivative',
        caption: 'The derivative at a point equals the slope of the tangent line.',
      },
      {
        type: 'callout',
        kind: 'warning',
        blocks: [
          {
            type: 'prose',
            markdown:
              'Do not confuse the derivative $f\'(x)$ with the average rate of change $\\frac{\\Delta f}{\\Delta x}$ over an interval.',
          },
        ],
      },
      {
        type: 'exerciseRef',
        problemId: 'prob_power_rule_01',
      },
    ],
  },
];
