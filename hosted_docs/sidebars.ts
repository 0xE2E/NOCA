// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

const sidebars = {
  docs: [
    {type: 'category', label: 'Start here', items: [
      'overview', 'quickstart/requirements', 'quickstart/access',
      'quickstart/installation', 'quickstart/index', 'docs/lite',
    ]},
    {type: 'category', label: 'Understand NeMoCUA', items: [
      'architecture/index', 'how-it-works/index',
      {type: 'category', label: 'Agent', items: [
        'how-it-works/agent/index', 'how-it-works/agent/planning-and-completion',
        'how-it-works/agent/state-and-recovery', 'how-it-works/agent/context-compaction',
        'how-it-works/agent/limits-retries-and-audit', 'how-it-works/agent/lite-mode',
      ]},
      'docs/lifecycles',
    ]},
    {type: 'category', label: 'Operate', items: [
      'docs/gateway', 'docs/vm-byovm', 'docs/managed',
      'cua-task-management/index', 'docs/inference', 'docs/tui', 'docs/codex',
    ]},
    {type: 'category', label: 'Integrate', items: [
      'docs/agent-skills', 'docs/mcp', 'docs/transfers', 'docs/credentials',
    ]},
    {type: 'category', label: 'Reference and recovery', link: {type: 'doc', id: 'docs/index'}, items: [
      'docs/cli-reference', 'docs/configuration', 'docs/actions',
      'docs/local-state', 'docs/diagnostics',
    ]},
    'docs/maintaining',
  ],
};

export default sidebars;
