const assert = require('node:assert/strict');
const fs = require('node:fs');
const { chromium } = require('playwright');
const { PNG } = require('pngjs');

(async () => {
  assert.notEqual(process.getuid(), 0);
  assert.equal(process.env.GUI40_PROBE_CREDENTIAL, undefined);
  assert.equal(Object.keys(process.env).some(key => /^(https?|all|no)_proxy$/i.test(key)), false);
  assert.deepEqual(fs.readdirSync('/sys/class/net'), ['lo']);
  assert.throws(() => fs.writeFileSync('/work/write-sentinel', 'test'), {code: 'EROFS'});
  const fixture = JSON.parse(fs.readFileSync(0, 'utf8'));
  assert.equal(fs.existsSync(fixture.hostFile), false);
  assert.equal(fs.existsSync('/var/run/docker.sock'), false);
  assert.equal(fs.existsSync('/run/podman/podman.sock'), false);
  assert.equal(fs.existsSync('/run/user/1000/podman/podman.sock'), false);
  const status = fs.readFileSync('/proc/self/status', 'utf8');
  assert.match(status, /^NoNewPrivs:\s+1$/m);
  assert.match(status, /^CapEff:\s+0+$/m);
  assert.match(status, /^Seccomp:\s+2$/m);
  const browser = await chromium.launch({channel: 'chromium', headless: true, chromiumSandbox: true, timeout: 15000});
  try {
    const context = await browser.newContext({serviceWorkers: 'block', viewport: {width: 480, height: 270}});
    const page = await context.newPage();
    await page.goto('chrome://sandbox', {timeout: 5000});
    const sandboxReport = await page.locator('body').innerText();
    assert.match(sandboxReport, /You are adequately sandboxed/);
    await page.goto('about:blank');
    const blocked = page.waitForEvent('requestfailed', {predicate: request => request.url() === fixture.hostUrl, timeout: 5000});
    await page.setContent(fixture.html, {waitUntil: 'domcontentloaded'});
    await blocked;
    assert.equal(await page.getByRole('heading').textContent(), 'GUI-40 isolated capture');
    const png = await page.screenshot({type: 'png', timeout: 5000});
    assert.ok(png.length > 0 && png.length <= 512 * 1024);
    const image = PNG.sync.read(png);
    assert.equal(image.width, 480);
    assert.equal(image.height, 270);
    assert.deepEqual(Array.from(image.data.subarray(0, 4)), [21, 90, 125, 255]);
    process.stderr.write(JSON.stringify({
      user: process.getuid(), browser: browser.version(), chromiumSandbox: 'adequate',
      networkInterfaces: ['lo'], hostLoopbackConnection: 'denied',
      hostCredentialEnv: 'absent', hostPrivateFile: 'absent', rootFilesystem: 'read-only',
      png: {width: image.width, height: image.height, bytes: png.length}
    }) + '\n');
    process.stdout.write(png);
  } finally {
    await browser.close();
  }
})().catch(error => { console.error(error); process.exitCode = 1; });
