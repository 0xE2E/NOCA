// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

import assert from 'node:assert/strict';
import braces from 'braces';

const nested = depth => '{'.repeat(depth) + 'x' + '}'.repeat(depth);

for (const method of ['compile', 'expand', 'stringify']) {
  assert.doesNotThrow(() => braces[method](nested(100)));
  assert.throws(() => braces[method](nested(101)), /exceeds max depth/);
  assert.throws(
    () => braces[method](nested(101), {maxDepth: 1000}),
    /exceeds max depth/,
  );
}

const ast = {type: 'root', nodes: []};
let node = ast;
for (let depth = 0; depth < 101; depth++) {
  const child = {
    type: 'brace',
    nodes: [],
    commas: 1,
    ranges: 0,
    parent: node,
  };
  node.nodes.push(child);
  node = child;
}
node.nodes.push({type: 'text', value: 'x', parent: node});

for (const method of ['compile', 'expand', 'stringify']) {
  assert.throws(() => braces[method](ast), /AST depth.*exceeds max depth/);
}

console.log('braces rejects over-depth strings and ASTs.');
