// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

import assert from 'node:assert/strict';
import {spawnSync} from 'node:child_process';

// Each malformed image hung image-size 2.0.2. Run in a child so a regression
// fails within two seconds instead of hanging the CI job.
const payloads = new Map([
  [
    'HEIF',
    '00000010667479706176696600000000000000246d6574610000000000000008' +
      '69707270000000146970636f000000006973706500000000000000000000000000000000',
  ],
  ['ICNS', '69636e73000000106973333200000000'],
  ['JXL', '0000000c4a584c200000000000000010667479706a786c2000000000000000006a786c70'],
]);

const check = `
  const {imageSize} = require('image-size');
  if (typeof imageSize !== 'function') throw new TypeError('imageSize API missing');
  try {
    imageSize(Buffer.from(process.argv[1], 'hex'));
  } catch {
    // Rejecting a malformed image is an expected result.
  }
`;

for (const [name, hex] of payloads) {
  const result = spawnSync(process.execPath, ['-e', check, hex], {
    encoding: 'utf8',
    timeout: 2000,
  });
  assert.equal(result.error, undefined, `${name} parser timed out`);
  assert.equal(result.status, 0, `${name} parser failed: ${result.stderr}`);
}

console.log('image-size completes for malformed HEIF, ICNS, and JXL images.');
