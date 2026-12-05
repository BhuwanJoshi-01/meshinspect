// Browser smoke test for the milestone 2 flow: register, upload, analyse,
// inspect. Uses the headless chromium already on this machine (no download).
//
// Run with the stack up (make up, make api-dev, worker) and:
//   pnpm --filter @meshinspect/web e2e

import { existsSync } from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { chromium } from 'playwright-core';

const BASE_URL = process.env.MI_E2E_BASE_URL ?? 'http://localhost:5173';
const MESH_PATH =
  process.env.MI_E2E_MESH ??
  path.resolve(import.meta.dirname, '../../../examples/meshes/open-cube.stl');

const candidates = [
  path.join(
    os.homedir(),
    '.cache/ms-playwright/chromium_headless_shell-1255/chrome-headless-shell-linux64/chrome-headless-shell',
  ),
  path.join(
    os.homedir(),
    '.cache/ms-playwright/chromium_headless_shell-1228/chrome-headless-shell-linux64/chrome-headless-shell',
  ),
];
const executablePath = candidates.find((candidate) => existsSync(candidate));
if (executablePath === undefined) {
  console.error('no headless chromium found in ~/.cache/ms-playwright');
  process.exit(1);
}

if (!existsSync(MESH_PATH)) {
  console.error(`example mesh missing: ${MESH_PATH}`);
  process.exit(1);
}

const browser = await chromium.launch({
  executablePath,
  args: ['--no-sandbox', '--enable-unsafe-swiftshader'],
});

try {
  const page = await browser.newPage();
  page.on('pageerror', (err) => console.error('page error:', err.message));

  await page.goto(BASE_URL, { waitUntil: 'networkidle' });

  // register a fresh account (the form opens in login mode)
  const email = `e2e-${Date.now()}@meshinspect.test`;
  await page.click('button:has-text("Need an account? Register")');
  await page.fill('input[type=email]', email);
  await page.fill('input[type=password]', 'testpassword123');
  await page.click('button[type=submit]');
  await page.waitForSelector('h1:has-text("Workspace")', { timeout: 15000 });
  console.log('ok: registered and workspace loaded');

  // upload the open cube; the hidden file input is inside the dropzone
  await page.locator('input[type=file]').setInputFiles(MESH_PATH);
  await page.waitForSelector('td:has-text("open-cube.stl")', { timeout: 15000 });
  console.log('ok: mesh row appeared');

  // the job runs on the engine; status should reach "1 issue"
  await page.waitForSelector('td:has-text("1 issue")', { timeout: 30000 });
  console.log('ok: analysis reported 1 issue');

  // open the inspector and check the engine statistics panel
  await page.locator('tr:has-text("open-cube.stl")').locator('button:has-text("Inspect")').click();
  await page.waitForSelector('text=Engine statistics', { timeout: 15000 });
  await page.waitForSelector('dd:text-is("no")', { timeout: 15000 }); // watertight = no
  console.log('ok: inspector shows engine statistics (watertight: no)');

  // click the diagnostic issue: highlights draw and the camera tweens
  await page.locator('button:has-text("Mesh is not watertight")').click();
  await page.waitForTimeout(800);
  console.log('ok: issue selected and camera focused');

  // the viewport must have rendered geometry (canvas present, no load error)
  const canvasCount = await page.locator('canvas').count();
  if (canvasCount === 0) throw new Error('no canvas in the viewport');
  const errorBanner = await page.locator('text=Could not load mesh').count();
  if (errorBanner > 0) throw new Error('viewport reported a load error');
  console.log('ok: viewport rendered without errors');

  const shotPath = process.env.MI_E2E_SHOT;
  if (shotPath !== undefined) {
    await page.screenshot({ path: shotPath, fullPage: false });
    console.log(`ok: screenshot written to ${shotPath}`);
  }

  console.log('SMOKE PASS');
} finally {
  await browser.close();
}
