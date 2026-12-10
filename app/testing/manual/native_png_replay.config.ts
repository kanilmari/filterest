// native_png_replay.config.ts
// Uses the public Playwright suite with owned native fixture provisioning first.
// The ordinary authentication, projects, assertions and global teardown stay intact.
import config from '../../playwright.config';
import * as path from 'node:path';

const app = path.resolve(__dirname, '../..');
export default {
  ...config,
  testDir: path.join(app, 'testing/e2e'),
  globalSetup: path.join(__dirname, 'native_png_replay_setup.ts'),
  globalTeardown: path.join(app, 'testing/e2e/global-teardown.ts'),
};
