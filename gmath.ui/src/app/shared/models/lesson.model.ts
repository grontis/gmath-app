import { Block } from './block.model';

export interface LessonMetadata {
  title: string;
  topic: string;
  difficulty: number;
  prerequisites: string[];
  estimatedMinutes: number;
  tags: string[];
}

export interface Lesson {
  id: string;
  schemaVersion: string;
  kind: 'lesson';
  metadata: LessonMetadata;
  blocks: Block[];
}
