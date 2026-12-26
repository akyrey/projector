import { test as base } from '@playwright/test';
import { type ChildProcess, spawn } from 'node:child_process';
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { PORT } from '../playwright.config';

export interface Server {
  /** Holds the projects' folders. */
  dir: string;
  /** Writes a project folder with this .projector.yaml; returns its path. */
  folder(name: string, yaml?: string): string;
  /** Starts projector with these folders registered; returns the page's link. */
  start(projects: string[]): Promise<string>;
}

export const test = base.extend<{ server: Server }>({
  server: async ({}, use) => {
    const dir = mkdtempSync(join(tmpdir(), 'projector-e2e-'));
    let child: ChildProcess | undefined;
    const folder = (name: string, yaml = '') => {
      const path = join(dir, 'code', name);
      mkdirSync(path, { recursive: true });
      if (yaml) writeFileSync(join(path, '.projector.yaml'), yaml);
      return path;
    };
    const start = (projects: string[]) => {
      mkdirSync(join(dir, 'config', 'projector'), { recursive: true });
      const lines = projects.map((name) => `  ${name}:\n    path: ${join(dir, 'code', name)}\n`);
      writeFileSync(join(dir, 'config', 'projector', 'config.yaml'), projects.length ? `projects:\n${lines.join('')}` : '');
      child = spawn('../bin/projector', ['serve', '--addr', `127.0.0.1:${PORT}`], {
        env: { ...process.env, XDG_CONFIG_HOME: join(dir, 'config'), XDG_STATE_HOME: join(dir, 'state') },
      });
      return new Promise<string>((resolve, reject) => {
        child!.stdout!.on('data', (data: Buffer) => {
          const link = /http:\S+/.exec(data.toString());
          if (link) resolve(link[0]);
        });
        child!.stderr!.on('data', (data: Buffer) => reject(new Error(data.toString())));
        child!.on('exit', (code) => reject(new Error(`projector exited with ${code}`)));
      });
    };
    await use({ dir, folder, start });
    if (child && child.exitCode === null) {
      const exited = new Promise((resolve) => child!.once('exit', resolve));
      child.kill('SIGINT');
      await exited;
    }
    rmSync(dir, { recursive: true, force: true });
  },
});

export { expect } from '@playwright/test';
