// submission_resend_origin_probe.cjs
// Finds which layer resends a new-row save whose connection closes after the server read it (#194).
// Real Chromium and Firefox against a private loopback server: no application, database or network.
// Compares the page's own fetch calls, the browser's DevTools requests and the saves the server received.
//
// Run: FILTEREST_TEST_BROWSER_OUTPUT=/absolute/new/dir node app/testing/browser/submission_resend_origin_probe.cjs
// The proof is <output>/proof.json; Chromium's network log for each run sits beside it.
// A save that reaches the server more often than the page called fetch was resent by the
// browser itself. The probe fails only if a resend changed the bytes of the save (it must
// carry the same attempt id) or if the page sent more than one save.
/* global Buffer, URL, console, process, setTimeout, window -- Node script; window only inside page.evaluate */
process.umask(0o077);
const fs = require('node:fs');
const path = require('node:path');
const net = require('node:net');
const http2 = require('node:http2');
const crypto = require('node:crypto');
const { execFileSync } = require('node:child_process');
const { chromium, firefox } = require('playwright');

const output = process.env.FILTEREST_TEST_BROWSER_OUTPUT;
if (!output || !path.isAbsolute(output)) throw Error('private absolute output required');
fs.mkdirSync(output, { recursive: false, mode: 0o700 });

const SAVE_PATH = '/api/add-row-multipart?dataset=probe';
const ATTEMPT_ID = '6f0c1e52-6d0b-4d55-9a3e-2f3c5b8a7d11';
// One save as the add-row form sends it: JSON fields, the attempt id and a picture.
const PAGE = `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>probe</title></head><body>
<script>
window.__fetchCalls = 0;
const realFetch = window.fetch.bind(window);
window.fetch = (...args) => { window.__fetchCalls++; return realFetch(...args); };
window.saveOnce = async () => {
  const form = new FormData();
  form.append('jsonPayload', JSON.stringify({ otsikko: 'probe' }));
  form.append('submission_attempt_id', '${ATTEMPT_ID}');
  form.append('file_child_0', new Blob([new Uint8Array([137, 80, 78, 71, 13, 10, 26, 10, 1, 2, 3])], { type: 'image/png' }), 'kuva.png');
  try {
    const response = await fetch('${SAVE_PATH}', { method: 'POST', body: form, credentials: 'include' });
    return { status: response.status };
  } catch (error) {
    return { error: String(error) };
  }
};
</script></body></html>`;

const sha = (bytes) => crypto.createHash('sha256').update(bytes).digest('hex');
// The multipart boundary is random per body; compare everything else.
const withoutBoundary = (contentType, body) => {
  const boundary = /boundary=([^;]+)/.exec(contentType || '')?.[1] || '';
  return sha(boundary ? body.toString('latin1').split(boundary).join('') : body);
};
const attemptIn = (body) => /name="submission_attempt_id"\r\n\r\n([0-9a-f-]{36})/.exec(body.toString('latin1'))?.[1] || null;

// HTTP/1.1 with full control of every connection. keepAlive=false answers every
// response with "Connection: close", as Codex's final raw-close runs did.
function startHttp1({ keepAlive, lose }) {
  const saves = [];
  let connections = 0;
  const server = net.createServer((socket) => {
    const connection = ++connections;
    let index = 0;
    let buffer = Buffer.alloc(0);
    socket.on('error', () => {});
    socket.on('data', (chunk) => {
      buffer = Buffer.concat([buffer, chunk]);
      for (;;) {
        const end = buffer.indexOf('\r\n\r\n');
        if (end < 0) return;
        const head = buffer.subarray(0, end).toString('latin1');
        const length = Number(/\r\ncontent-length:\s*(\d+)/i.exec(head)?.[1] || 0);
        if (buffer.length < end + 4 + length) return;
        const body = buffer.subarray(end + 4, end + 4 + length);
        buffer = buffer.subarray(end + 4 + length);
        const [method, target] = head.split(' ');
        const requestIndex = ++index;
        if (method === 'POST' && target === SAVE_PATH) {
          const contentType = /\r\ncontent-type:\s*([^\r]+)/i.exec(head)?.[1];
          const save = { connection, requestIndex, attempt: attemptIn(body), bytes: sha(body), content: withoutBoundary(contentType, body) };
          saves.push(save);
          if (lose(saves.length)) {
            // The whole save was read; the process dies before any answer byte.
            save.answer = 'connection closed without an answer';
            socket.destroy();
            return;
          }
          save.answer = 201;
          respond(socket, 201, 'application/json', '{"message":"ok"}');
        } else if (method === 'GET' && target === '/') {
          respond(socket, 200, 'text/html; charset=utf-8', PAGE);
        } else {
          respond(socket, 404, 'text/plain', 'not found');
        }
        if (!keepAlive) {
          socket.end();
          return;
        }
      }
    });
  });
  function respond(socket, status, type, text) {
    const body = Buffer.from(text);
    socket.write(`HTTP/1.1 ${status} X\r\nContent-Type: ${type}\r\nContent-Length: ${body.length}\r\n` +
      `Connection: ${keepAlive ? 'keep-alive' : 'close'}\r\n\r\n`);
    socket.write(body);
  }
  return new Promise((resolve) => server.listen(0, '127.0.0.1', () => resolve({
    origin: `http://127.0.0.1:${server.address().port}`, saves, connections: () => connections,
    close: () => new Promise((done) => { server.close(() => done()); setTimeout(done, 500); }),
  })));
}

// HTTP/2 over TLS, as browsers reach a production site through nginx. A throwaway
// self-signed certificate is made in the private output directory for this run only.
function startHttp2({ lose }) {
  const keyFile = path.join(output, 'probe-only-key.pem');
  const certFile = path.join(output, 'probe-only-cert.pem');
  if (!fs.existsSync(certFile)) {
    execFileSync('openssl', ['req', '-x509', '-newkey', 'ec', '-pkeyopt', 'ec_paramgen_curve:prime256v1', '-nodes',
      '-subj', '/CN=127.0.0.1', '-addext', 'subjectAltName=IP:127.0.0.1', '-days', '1',
      '-keyout', keyFile, '-out', certFile], { stdio: 'ignore' });
  }
  const saves = [];
  let sessions = 0;
  const server = http2.createSecureServer({ key: fs.readFileSync(keyFile), cert: fs.readFileSync(certFile) });
  server.on('session', (session) => { session.probeId = ++sessions; session.probeIndex = 0; });
  server.on('stream', (stream, headers) => {
    const session = stream.session;
    const requestIndex = ++session.probeIndex;
    const chunks = [];
    stream.on('data', (chunk) => chunks.push(chunk));
    stream.on('error', () => {});
    stream.on('end', () => {
      if (headers[':method'] === 'POST' && headers[':path'] === SAVE_PATH) {
        const body = Buffer.concat(chunks);
        const save = { connection: session.probeId, requestIndex, attempt: attemptIn(body), bytes: sha(body), content: withoutBoundary(headers['content-type'], body) };
        saves.push(save);
        if (lose(saves.length)) {
          save.answer = 'connection closed without an answer';
          session.destroy();
          return;
        }
        save.answer = 201;
        stream.respond({ ':status': 201, 'content-type': 'application/json' });
        stream.end('{"message":"ok"}');
      } else if (headers[':path'] === '/') {
        stream.respond({ ':status': 200, 'content-type': 'text/html; charset=utf-8' });
        stream.end(PAGE);
      } else {
        stream.respond({ ':status': 404 });
        stream.end();
      }
    });
  });
  return new Promise((resolve) => server.listen(0, '127.0.0.1', () => resolve({
    origin: `https://127.0.0.1:${server.address().port}`, saves, connections: () => sessions,
    close: () => new Promise((done) => { server.close(() => done()); setTimeout(done, 500); }),
  })));
}

async function run(browserName, transport, losePolicy) {
  const lose = losePolicy === 'first' ? (n) => n === 1 : () => true;
  const server = transport === 'h2' ? await startHttp2({ lose })
    : await startHttp1({ keepAlive: transport === 'http1-keepalive', lose });
  const label = `${browserName}-${transport}-lose-${losePolicy}`;
  const netLog = path.join(output, `netlog-${label}.json`);
  const engine = browserName === 'chromium' ? chromium : firefox;
  // FILTEREST_TEST_CHROMIUM_PATH selects an installed Chromium, such as the system
  // one Codex's raw-close run used; no browser is downloaded.
  const chromiumPath = browserName === 'chromium' ? process.env.FILTEREST_TEST_CHROMIUM_PATH : undefined;
  const browser = await engine.launch({
    headless: true,
    ...(chromiumPath ? { executablePath: chromiumPath } : {}),
    args: browserName === 'chromium' ? ['--no-sandbox', `--log-net-log=${netLog}`, '--net-log-capture-mode=Default'] : [],
  });
  const record = { label, browser: browserName, version: browser.version(), transport, losePolicy };
  try {
    const context = await browser.newContext({ ignoreHTTPSErrors: transport === 'h2' });
    // Only the probe's own loopback origin is reachable.
    await context.route('**/*', (route) => (new URL(route.request().url()).origin === server.origin ? route.continue() : route.abort()));
    const page = await context.newPage();
    let devtoolsSaves = 0;
    page.on('request', (request) => { if (request.method() === 'POST' && request.url().endsWith(SAVE_PATH)) devtoolsSaves++; });
    await page.goto(server.origin + '/');
    record.pageResult = await page.evaluate(() => window.saveOnce());
    await page.waitForTimeout(1500);
    record.pageFetchCalls = await page.evaluate(() => window.__fetchCalls);
    record.devtoolsRequests = devtoolsSaves;
    await context.close();
  } finally {
    await browser.close();
    await server.close();
  }
  record.serverSaves = server.saves;
  record.serverConnections = server.connections();
  record.browserResends = server.saves.length - record.pageFetchCalls;
  if (browserName === 'chromium' && fs.existsSync(netLog)) record.chromiumRestartsAfterError = countRestarts(netLog);
  return record;
}

// Chromium writes HTTP_TRANSACTION_RESTART_AFTER_ERROR when its network stack
// sends a request again after a connection error; the page never sees that event.
function countRestarts(file) {
  let text = fs.readFileSync(file, 'utf8').trim();
  if (!text.endsWith('}')) text = text.replace(/,\s*$/, '') + ']}';
  try {
    const log = JSON.parse(text);
    const id = log.constants?.logEventTypes?.HTTP_TRANSACTION_RESTART_AFTER_ERROR;
    return (log.events || []).filter((event) => event.type === id && event.phase !== 2).length;
  } catch {
    return 'unreadable';
  }
}

(async () => {
  const report = { kind: 'submission-resend-origin', attemptId: ATTEMPT_ID, runs: [], failures: [] };
  for (const browserName of ['chromium', 'firefox']) {
    for (const transport of ['http1-keepalive', 'http1-close', 'h2']) {
      for (const losePolicy of ['first', 'every']) {
        let record;
        try {
          record = await run(browserName, transport, losePolicy);
        } catch (error) {
          record = { label: `${browserName}-${transport}-lose-${losePolicy}`, error: String(error) };
          report.failures.push(`${record.label}: ${record.error}`);
        }
        report.runs.push(record);
        if (record.serverSaves) {
          if (record.pageFetchCalls !== 1) report.failures.push(`${record.label}: the page called fetch ${record.pageFetchCalls} times`);
          const first = record.serverSaves[0];
          for (const save of record.serverSaves) {
            if (save.attempt !== ATTEMPT_ID || save.content !== first.content) report.failures.push(`${record.label}: a resend changed the save`);
          }
          // Whether the browser resent the very same bytes, multipart boundary included.
          record.resendsByteIdentical = record.serverSaves.every((save) => save.bytes === first.bytes);
        }
        console.log(JSON.stringify({ label: record.label, page: record.pageResult, pageFetchCalls: record.pageFetchCalls,
          devtoolsRequests: record.devtoolsRequests, serverSaves: record.serverSaves?.length,
          connections: record.serverSaves?.map((save) => `${save.connection}/${save.requestIndex}`),
          byteIdentical: record.resendsByteIdentical, chromiumRestartsAfterError: record.chromiumRestartsAfterError, error: record.error }));
      }
    }
  }
  fs.writeFileSync(path.join(output, 'proof.json'), JSON.stringify(report, null, 2), { mode: 0o600 });
  if (report.failures.length) {
    console.error(report.failures.join('\n'));
    process.exit(1);
  }
})();
