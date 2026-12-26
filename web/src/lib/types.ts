// Shapes of the JSON API (internal/web).

export interface AppInfo {
  version: string;
  desktop: boolean;
  warning?: string;
  os: string;
  canPickFolder: boolean;
  canOpenTerminal: boolean;
}

export interface Git {
  isRepo: boolean;
  branch?: string;
  hasUpstream: boolean;
  ahead: number;
  behind: number;
  changed: number;
}

export interface Project {
  name: string;
  dir: string;
  git: Git;
  gitError?: string;
  /** null when docker is unavailable */
  containers: { running: number; total: number } | null;
  pending: number;
  pendingError?: string;
}

export interface OnceStep {
  id: string;
  description?: string;
  cmd: string;
  pending: boolean;
}

export interface Command {
  name: string;
  description?: string;
  cmd: string;
  aliases: string[];
  dependsOn: string[];
  once: OnceStep[];
}

export interface ProjectDetail {
  name: string;
  dir: string;
  commands: Command[];
  hasInfo: boolean;
}

/** A command of any project, for searching. */
export interface ProjectCommand {
  project: string;
  name: string;
  description?: string;
  aliases: string[];
}

export interface Favourite {
  project: string;
  command: string;
}

export type RunStatus = 'running' | 'succeeded' | 'failed' | 'cancelled';

export interface Run {
  id: string;
  project: string;
  command: string;
  args: string[];
  status: RunStatus;
  error?: string;
  startedAt: string;
  endedAt?: string;
}

export interface InfoItem {
  name: string;
  description?: string;
  output: string;
  error?: string;
}

export interface GraphEdge {
  from: string;
  fromCommand: string;
  to: string;
  toCommand: string;
}

export interface Graph {
  projects: string[];
  edges: GraphEdge[];
  errors: Record<string, string>;
}
