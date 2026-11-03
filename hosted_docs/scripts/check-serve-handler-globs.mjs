// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

import assert from 'node:assert/strict';
import {once} from 'node:events';
import {mkdtemp, mkdir, rm, writeFile} from 'node:fs/promises';
import {createServer} from 'node:http';
import {createRequire} from 'node:module';
import {tmpdir} from 'node:os';
import path from 'node:path';

const require = createRequire(import.meta.url);
const serve = require('serve-handler');
const requireFromServer = createRequire(require.resolve('serve-handler'));
const minimatch = requireFromServer('minimatch');
const requireFromAdapter = createRequire(requireFromServer.resolve('minimatch'));
const upstream = requireFromAdapter('minimatch-upstream');

assert.equal(typeof minimatch, 'function');
assert.equal(minimatch, upstream.minimatch);
assert.equal(requireFromAdapter('minimatch-upstream/package.json').version, '11.0.4');
assert.equal(minimatch('/assets/nested/app.js', '/assets/**/*.js'), true);
assert.equal(minimatch('/assets/app.css', '/assets/**/*.js'), false);
assert.equal(minimatch('/guide.html', '/*.{html,txt}'), true);

// Globstar/parent segments must respect the upstream amplification limit.
const bounded = new minimatch.Minimatch('**/../x/'.repeat(12) + 'end', {
  optimizationLevel: 2,
  braceExpandMax: 64,
});
assert.ok(bounded.globParts.length <= 64);

const root = await mkdtemp(path.join(tmpdir(), 'nemocua-serve-globs-'));
const server = createServer((request, response) => {
  serve(request, response, {
    public: root,
    cleanUrls: false,
    directoryListing: true,
    unlisted: ['**/*.secret'],
    headers: [{
      source: '**/*.{js,css}',
      headers: [{key: 'X-Glob-Match', value: 'asset'}],
    }],
  }).catch(error => {
    response.destroy(error);
  });
});

try {
  await mkdir(path.join(root, 'assets'));
  await writeFile(path.join(root, 'assets', 'app.js'), 'console.log("ok");');
  await writeFile(path.join(root, 'assets', 'app.css'), 'body {}');
  await writeFile(path.join(root, 'assets', 'config.secret'), 'unlisted');
  await writeFile(path.join(root, 'readme.txt'), 'readme');
  server.listen(0, '127.0.0.1');
  await once(server, 'listening');
  const base = `http://127.0.0.1:${server.address().port}`;
  const get = route => fetch(`${base}${route}`, {signal: AbortSignal.timeout(5000)});

  for (const file of ['app.js', 'app.css']) {
    const response = await get(`/assets/${file}`);
    assert.equal(response.status, 200);
    assert.equal(response.headers.get('x-glob-match'), 'asset');
    assert.equal(await response.text(), file === 'app.js' ? 'console.log("ok");' : 'body {}');
  }
  const text = await get('/readme.txt');
  assert.equal(text.status, 200);
  assert.equal(text.headers.get('x-glob-match'), null);
  assert.equal(await text.text(), 'readme');

  // "unlisted" controls directory listings, not access to individual files.
  const listing = await get('/assets/');
  assert.equal(listing.status, 200);
  const body = await listing.text();
  assert.ok(body.includes('app.js'));
  assert.ok(body.includes('app.css'));
  assert.ok(!body.includes('config.secret'));
  const missing = await get('/missing.txt');
  assert.equal(missing.status, 404);
  await missing.text();
} finally {
  if (server.listening) {
    const closed = new Promise((resolve, reject) => {
      server.close(error => error ? reject(error) : resolve());
    });
    server.closeAllConnections();
    await closed;
  }
  await rm(root, {recursive: true, force: true});
}

console.log('serve-handler uses patched minimatch for headers and directory listings.');
