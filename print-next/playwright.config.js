import {defineConfig} from '@playwright/test';
import {mkdtempSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
const databaseDirectory = mkdtempSync(join(tmpdir(), 'print-next-browser-'));
export default defineConfig({
  testDir: './browser', workers: 1, fullyParallel: false,
  use: {baseURL: 'http://localhost:8787', viewport: {width: 390, height: 844}, hasTouch: true},
  webServer: {
    command: 'go run ./browser/server', url: 'http://localhost:8787/login', reuseExistingServer: false,
    env: {HOUSEHOLD_PASSWORD: 'browser-test-password', SESSION_KEY: 'browser-test-signing-key', LISTEN_ADDRESS: '127.0.0.1:8787', DATABASE_PATH: join(databaseDirectory, 'queue.db')},
  },
});
