// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

const upstream = require('minimatch-upstream');

// serve-handler 6 expects require('minimatch') to be callable. Keep the
// current named exports available while using upstream's patched matcher.
module.exports = Object.assign(upstream.minimatch, upstream);
