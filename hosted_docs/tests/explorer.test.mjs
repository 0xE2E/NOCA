import {execFileSync} from 'node:child_process';
import {fileURLToPath} from 'node:url';
import test from 'node:test';
import assert from 'node:assert/strict';
import {readFile, readdir, stat} from 'node:fs/promises';

const root = new URL('../static/explorer/', import.meta.url);
const read = file => readFile(new URL(file, root), 'utf8');
const data = JSON.parse(await read('knowledge.json'));
const graph = await import('data:text/javascript;base64,' + Buffer.from(await read('graph.js')).toString('base64'));
const keys = (object, allowed) => assert.deepEqual(Object.keys(object).sort(), [...allowed].sort());
const publicPath = /^(cmd|internal|docs)\/[a-zA-Z0-9_./-]+$/;

test('only the public browser asset allowlist ships', async () => {
  const files = await readdir(root);
  assert.deepEqual(files.sort(), ['app.js', 'graph.js', 'index.html', 'knowledge.json', 'style.css']);
  for (const file of files) {
    assert.doesNotMatch(await read(file), /gitlab-master|inference-api\.nvidia\.com|\/Users\/|\/private\/tmp|main-cli|main-ax/);
  }
});

test('public data contains only architecture and public CLI source links', () => {
  keys(data, ['distribution', 'date', 'repos', 'modules', 'flows', 'sources']);
  assert.equal(data.distribution, 'public');
  assert.match(data.date, /^\d{4}-\d{2}-\d{2}$/);
  keys(data.repos, ['cli', 'agent', 'services', 'external']);
  keys(data.repos.cli, ['name', 'branch', 'commit', 'url']);
  assert.match(data.repos.cli.commit, /^[a-f0-9]{40}$/);
  assert.equal(data.repos.cli.url, 'https://github.com/NVIDIA/NemoCUA');
  for (const repo of ['agent', 'services', 'external']) keys(data.repos[repo], ['name']);
  for (const m of data.modules) {
    keys(m, ['id', 'name', 'repo', 'summary', 'files', 'status', 'detail']);
    assert.ok(Object.hasOwn(data.repos, m.repo));
    assert.ok(['current','legacy','unverified'].includes(m.status));
    assert.ok(m.detail.length > 0);
    if (m.repo !== 'cli') assert.deepEqual(m.files, [], 'Internal files must be omitted');
    for (const file of m.files) assert.ok(data.sources['cli:' + file]);
  }
  for (const [id, source] of Object.entries(data.sources)) {
    keys(source, ['repo', 'path', 'url']);
    assert.equal(source.repo, 'cli');
    assert.equal(id, 'cli:' + source.path);
    assert.match(source.path, publicPath);
    assert.ok(!source.path.includes('..'));
    assert.equal(source.url, `${data.repos.cli.url}/blob/${data.repos.cli.commit}/${source.path}`);
  }
  for (const flow of data.flows) {
    keys(flow, ['id', 'name', 'steps']);
    for (const step of flow.steps) {
      assert.equal(step.length, 2);
      assert.ok(step.every(value => typeof value === 'string'));
    }
  }
});

test('every public drill-down and trace has connected, resolvable nodes', () => {
  const components = new Set(data.modules.map(m => m.id));
  assert.equal(components.size, data.modules.length);
  const check = g => {
    assert.ok(g.nodes.length > 0);
    const ids = new Set(g.nodes.map(n => n.id));
    assert.equal(ids.size, g.nodes.length);
    for (const n of g.nodes) {
      assert.ok(components.has(n.module));
      if (n.source) assert.ok(data.sources[n.source]);
      assert.ok(Number.isFinite(n.x) && Number.isFinite(n.y));
    }
    for (const e of g.edges) assert.ok(ids.has(e.a) && ids.has(e.b));
  };
  for (const scope of [...graph.scopes, ...data.modules.map(m => 'module:' + m.id)]) {
    check(graph.architecture(scope, data));
  }
  for (const m of data.modules.filter(m => !m.files.length)) {
    const g = graph.architecture('module:' + m.id, data);
    assert.ok(g.nodes.some(n => n.id === m.id));
    assert.ok(g.edges.length > 0, m.id + ' should show component connections');
    assert.ok(g.nodes.every(n => !n.source));
  }
  for (const flow of data.flows) check(graph.traceGraph(flow, data));
});

test('README and documentation use the same non-scripted SVG preview', async () => {
  const preview = await readFile(new URL('../../docs/architecture-explorer.svg', import.meta.url), 'utf8');
  assert.equal(preview, await readFile(new URL('../static/img/architecture-explorer.svg', import.meta.url), 'utf8'));
  assert.match(preview, /<svg/);
  assert.doesNotMatch(preview, /<script|<foreignObject|\son\w+=/i);
  execFileSync(process.execPath, [fileURLToPath(new URL('../scripts/render-explorer-preview.mjs', import.meta.url)), '--check']);
});


test('every public source path exists in this checkout', async () => {
  for (const source of Object.values(data.sources)) {
    assert.ok((await stat(new URL('../../' + source.path, import.meta.url))).isFile(), source.path);
  }
});

const scenario = (options = {}, service = 'computer', mode = 'full', extensions = []) =>
  graph.playgroundGraph(mode, service, extensions, data, options);

test('native maps distinguish task state, Lite state, compatibility and service transport', () => {
  const modules = Object.fromEntries(data.modules.map(m => [m.id,m]));
  assert.match(modules.entry.summary, /python3 -m nemocua_agent/);
  assert.match(modules.store.summary, /tasks.sqlite3/);
  assert.match(modules.lite.summary, /lite.sqlite3/);
  assert.equal(modules.legacy.status, 'legacy');
  assert.ok(!graph.architecture('system',data).nodes.some(n=>n.id==='legacy'));
  assert.ok(graph.architecture('cli',data).edges.some(e=>e.a==='launcher'&&e.b==='legacy'&&e.kind==='legacy'));
  assert.match(modules.executor.detail, /asynchronous tasks/);
  for (const id of ['computer','browser','terminal']) assert.match(modules[id].summary, /HTTPS :800[012]/);
  assert.equal(modules.interaction.status, 'current');
  const provision = data.flows.find(f=>f.id==='link').steps.map(s=>s[0]);
  assert.ok(provision.indexOf('signature') < provision.indexOf('gateway'));
});

test('all playground paths, gates, extension edges and host boundaries resolve', () => {
  for (const service of ['computer','browser','terminal','mcp_server']) {
    for (const guardrail of ['off','passed','blocked','unavailable']) {
      const g = scenario({guardrail},service,'full',Object.keys(graph.features));
      const ids = new Set(g.nodes.map(n=>n.id));
      assert.equal(ids.size,g.nodes.length);
      for (const id of g.path) assert.ok(ids.has(id),id);
      for (const e of g.edges) assert.ok(ids.has(e.a)&&ids.has(e.b));
      for (const gate of g.gates) assert.ok(g.path.includes(gate.node));
      const host = g.groups.find(g=>g.id==='lab-host');
      for (const n of g.nodes.filter(n=>n.repo==='cli'&&n.kind!=='proposal')) {
        assert.ok(n.x>=host.x&&n.y>=host.y&&n.x+n.w<=host.x+host.w&&n.y+n.h<=host.y+host.h, n.name+' must remain on the host');
      }
    }
  }
});

test('approval does not execute a call until explicit resume; denial never dispatches it', () => {
  for (const service of ['computer','browser','terminal','mcp_server']) {
    let g=scenario({},service),r=graph.simulate(g);
    assert.equal(r.status,'pending');
    assert.ok(!r.reached.includes(service));
    for (const decision of ['approved','denied']) {
      g=scenario({decision},service); r=graph.simulate(g);
      assert.equal(r.status,'paused');
      assert.ok(!r.reached.includes(service));
      g=scenario({decision,resumed:true},service); r=graph.simulate(g);
      assert.equal(r.success,decision==='approved');
      assert.equal(r.reached.includes(service),decision==='approved');
      if (decision==='denied') {
        assert.equal(r.status,'denied');
        assert.ok(!g.path.includes(service));
      }
    }
  }
  assert.equal(graph.simulate(scenario({},'mcp_server')).blocked,'broker');
});

test('guardrails stop inference on block or outage; disabled and passed checks can forward', () => {
  for (const guardrail of ['off','passed','blocked','unavailable']) {
    const g=scenario({guardrail,decision:'approved',resumed:true});
    const r=graph.simulate(g), forwards=['off','passed'].includes(guardrail);
    assert.equal(r.reached.includes('provider'),forwards);
    assert.equal(r.reached.includes('computer'),forwards);
    assert.equal(g.nodes.some(n=>n.id==='guardrail'),guardrail!=='off');
    if (guardrail==='blocked') {
      assert.match(r.message,/403/);
      assert.ok(r.reached.includes('safety_model'));
    }
    if (guardrail==='unavailable') {
      assert.match(r.message,/503/);
      assert.ok(!r.reached.includes('safety_model'));
    }
  }
});

test('Lite stays independent of inference and autonomous approvals', () => {
  for (const service of ['computer','browser','terminal']) {
    const g=scenario({guardrail:'blocked',decision:'denied'},service,'lite',Object.keys(graph.features));
    const r=graph.simulate(g,['router','guardrail','broker','approval']);
    assert.equal(r.success,true);
    assert.ok(r.reached.includes(service));
    for (const id of ['router','guardrail','broker','approval','loop','harness']) assert.ok(!g.nodes.some(n=>n.id===id));
    const ids = new Set(g.nodes.map(n=>n.id));
    for (const e of g.edges) assert.ok(ids.has(e.a)&&ids.has(e.b));
  }
});

test('the earliest outage wins and later decisions cannot bypass it', () => {
  const g=scenario({guardrail:'passed',decision:'approved',resumed:true});
  const r=graph.simulate(g,['gateway','computer']);
  assert.equal(r.blocked,'gateway');
  assert.deepEqual(r.reached,['cli']);
  assert.ok(!r.reached.includes('provider'));
  const pending=graph.simulate(scenario({},'mcp_server'),['mcp_server']);
  assert.equal(pending.status,'pending');
  assert.equal(pending.blocked,'broker');
});
