export interface ProseBlock {
  type: 'prose';
  markdown: string;
}

export interface MathBlock {
  type: 'math';
  latex: string;
  display: 'inline' | 'block';
}

export interface ExampleBlock {
  type: 'example';
  title: string;
  blocks: Block[];
}

export interface ExerciseRefBlock {
  type: 'exerciseRef';
  problemId: string;
}

export interface ImageBlock {
  type: 'image';
  url: string;
  alt: string;
  caption?: string;
}

export interface CalloutBlock {
  type: 'callout';
  kind: 'info' | 'warning' | 'tip';
  blocks: Block[];
}

export type Block =
  | ProseBlock
  | MathBlock
  | ExampleBlock
  | ExerciseRefBlock
  | ImageBlock
  | CalloutBlock;
