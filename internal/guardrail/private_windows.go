// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package guardrail

import "github.com/NVIDIA/NOCA/internal/winprivate"

func secureDirectory(path string) error { return winprivate.RestrictDirectory(path) }

func secureCreatedFile(path string) error { return winprivate.RestrictFile(path) }
