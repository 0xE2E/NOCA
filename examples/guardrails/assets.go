// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package guardrailassets

import "embed"

// Files contains the Docker build recipe and Colang 1.0 input policy.
//
//go:embed Dockerfile nemocua-input/config.yml nemocua-input/prompts.yml
var Files embed.FS
