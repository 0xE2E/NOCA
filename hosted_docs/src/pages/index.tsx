// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

import React from 'react';
import Layout from '@theme/Layout';
import Link from '@docusaurus/Link';

export default function Home(): React.ReactElement {
  return (
    <Layout title="NeMoCUA CLI" description="Install, configure, and operate agents connected to desktop, browser, and terminal controllers.">
      <main className="heroPage">
        <section className="heroTop">
          <div className="heroShell">
            <span className="eyebrow">NeMoCUA CLI documentation</span>
            <h1 className="heroTitle">Run your first desktop task.</h1>
            <p className="heroSubtitle">
              Prepare a target, link an OpenShell agent sandbox, configure inference,
              and verify the task result. Start with an autonomous agent or let
              your local coding agent choose each action through Lite.
            </p>
            <div className="heroActions">
              <Link className="primaryButton" to="/docs/quickstart">First autonomous task</Link>
              <Link className="secondaryButton" to="/docs/docs/lite">First Lite session</Link>
              <Link className="secondaryButton" to="/docs/overview">Overview</Link>
            </div>
          </div>
        </section>
        <section className="sectionBand">
          <div className="heroShell">
            <h2 className="sectionTitle">Prepare, operate, verify.</h2>
            <p className="sectionSubtitle">
              The operator host runs the CLI, gateway, and router. The sandbox runs
              the agent. The linked target supplies the desktop, browser, and terminal.
            </p>
            <div className="grid3">
              <article className="docCard">
                <h3>Before you start</h3>
                <p>Check the host platform, target session, Docker, and signing tools.</p>
                <ul>
                  <li><Link to="/docs/quickstart/requirements">Platform requirements</Link></li>
                  <li><Link to="/docs/quickstart/access">Artifact access and authentication</Link></li>
                  <li><Link to="/docs/quickstart/installation">Install and verify</Link></li>
                </ul>
              </article>
              <article className="docCard">
                <h3>Run and inspect</h3>
                <p>Manage resources and distinguish task launch from completed results.</p>
                <ul>
                  <li><Link to="/docs/docs/managed">Agent sandboxes and runtimes</Link></li>
                  <li><Link to="/docs/cua-task-management">Tasks and approvals</Link></li>
                  <li><Link to="/docs/docs/inference">Inference configuration</Link></li>
                </ul>
              </article>
              <article className="docCard">
                <h3>Integrate and recover</h3>
                <p>Find command options, connect tools, and diagnose the failing boundary.</p>
                <ul>
                  <li><Link to="/docs/docs/cli-reference">CLI reference</Link></li>
                  <li><Link to="/docs/docs/mcp">MCP and the host relay</Link></li>
                  <li><Link to="/docs/docs/diagnostics">Diagnostics and recovery</Link></li>
                </ul>
              </article>
            </div>
            <p>
              Source and release artifacts: <a href="https://github.com/NVIDIA/NemoCUA">NVIDIA/NemoCUA</a>.
              CLI, image-registry, controller, and model access have separate credentials and versions.
            </p>
          </div>
        </section>
      </main>
    </Layout>
  );
}
