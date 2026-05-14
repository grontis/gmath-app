import { Block } from './block.model';

export interface SymbolicAnswer {
  type: 'symbolic';
  expected: string;
  variables: string[];
  tolerance: { kind: 'symbolic_equivalence' };
}

export interface NumericAnswer {
  type: 'numeric';
  expected: number;
  unit?: string;
  tolerance: { kind: 'absolute' | 'relative'; value: number };
}

export interface MultipleChoiceAnswer {
  type: 'multipleChoice';
  choices: Array<{ id: string; text: string }>;
  correctIds: string[];
}

export type Answer = SymbolicAnswer | NumericAnswer | MultipleChoiceAnswer;

export interface Hint {
  level: number;
  blocks: Block[];
}

export interface ProblemMetadata {
  topic: string;
  difficulty: number;
  tags: string[];
}

export interface Problem {
  id: string;
  schemaVersion: string;
  kind: 'problem';
  metadata: ProblemMetadata;
  prompt: Block[];
  answer: Answer;
  hints: Hint[];
  solution: { blocks: Block[] };
}
