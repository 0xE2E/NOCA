// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

import assert from 'node:assert/strict';
import {createRequire} from 'node:module';

const require = createRequire(import.meta.url);

const checkHost = uri => {
  assert.equal(uri.parse('//%41.com').host, 'a.com');
  assert.equal(uri.parse('//A.com').host, 'a.com');
  assert.equal(uri.normalize('//%41.com'), '//a.com');
  assert.equal(uri.equal('//%41.com', '//a.com'), true);
};

checkHost(require('fast-uri'));

for (const loader of ['file-loader', 'null-loader', 'url-loader']) {
  const requireFromLoader = createRequire(require.resolve(`${loader}/package.json`));
  checkHost(requireFromLoader('uri-js'));
}

console.log('fast-uri and its uri-js aliases normalize encoded host case.');
