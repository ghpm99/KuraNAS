const test = require('node:test');
const assert = require('node:assert/strict');
const path = require('node:path');
const { pathToFileURL } = require('node:url');

const moduleUrl = pathToFileURL(
  path.join(path.resolve(__dirname, '..'), 'src/background/server-error-message.js')
).href;

const whitelistBlockBody =
  '{"error":"Acesso negado: o IP 172.21.13.211 não está na lista de dispositivos permitidos","ip":"172.21.13.211"}';

test('extractServerErrorMessage reads the translated error of the whitelist block', async () => {
  const { extractServerErrorMessage } = await import(moduleUrl);

  assert.equal(
    extractServerErrorMessage(whitelistBlockBody),
    'Acesso negado: o IP 172.21.13.211 não está na lista de dispositivos permitidos'
  );
});

test('extractServerErrorMessage returns null for bodies without a usable error', async () => {
  const { extractServerErrorMessage } = await import(moduleUrl);

  for (const bodyText of ['', null, '<html>Forbidden</html>', '{"ip":"10.0.0.2"}', '{"error":"  "}', '{"error":42}', 'null']) {
    assert.equal(extractServerErrorMessage(bodyText), null, String(bodyText));
  }
});

test('describeFailedResponse prefers the server message and falls back to the caller description', async () => {
  const { describeFailedResponse } = await import(moduleUrl);
  const describeRaw = (body) => `fallback: ${body}`;

  assert.equal(
    await describeFailedResponse({ status: 403, text: async () => whitelistBlockBody }, describeRaw),
    'Acesso negado: o IP 172.21.13.211 não está na lista de dispositivos permitidos'
  );
  assert.equal(
    await describeFailedResponse({ status: 502, text: async () => 'Bad Gateway' }, describeRaw),
    'fallback: Bad Gateway'
  );
  assert.equal(
    await describeFailedResponse({ status: 403, json: async () => ({ error: 'bloqueado', ip: '1.2.3.4' }) }, describeRaw),
    'bloqueado'
  );
  assert.equal(
    await describeFailedResponse({ status: 500, text: async () => { throw new Error('stream'); } }, describeRaw),
    'fallback: '
  );
  assert.equal(await describeFailedResponse({ status: 500 }, describeRaw), 'fallback: ');
});
