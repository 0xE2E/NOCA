// Curated teaching diagrams. Runtime behavior is never executed by the explorer.
export const scopes = ['system', 'cli', 'agent', 'services', 'inference', 'mcp'];
function nodesFor(data) {
  const modules = Object.fromEntries(data.modules.map(m => [m.id, m]));
  return (id, x, y, extra = {}) => {
    const m = modules[extra.module || id];
    if (!m) throw new Error(`Unknown component: ${id}`);
    return { id, module: m.id, name: m.name, sub: m.summary, repo: m.repo,
      kind: m.status === 'current' ? '' : m.status, x, y, w: 224, h: 80, ...extra };
  };
}
function edge(a, b, label = '', extra = {}) { return { id: `${a}-${b}`, a, b, label, ...extra }; }
function group(id, name, sub, x, y, w, h, scope) { return { id, name, sub, x, y, w, h, scope }; }
export function architecture(scope, data) {
  const n = nodesFor(data);
  if (scope === 'system') return {
    title: 'System', groups: [
      group('host', 'OPERATOR HOST', 'CLI · control & trust', 30, 30, 300, 820, 'cli'),
      group('sandbox', 'AGENT SANDBOX', 'Native agent', 435, 30, 340, 820, 'agent'),
      group('target', 'TARGET MACHINE', 'HTTPS services', 880, 30, 300, 820, 'services')],
    nodes: [n('cli',68,130), n('gateway',68,285), n('router',68,440), n('guardrail',68,595), n('broker',68,750),
      n('harness',493,130), n('loop',493,285), n('tools',493,440), n('store',493,595), n('mcp',493,750),
      n('computer',918,210), n('browser',918,440), n('terminal',918,670)],
    edges: [edge('cli','gateway','lifecycle'), edge('gateway','harness','sandbox exec'), edge('harness','loop','schedule steps'),
      edge('harness','store','persist / restore',{side:'right'}), edge('loop','tools','authorized call'),
      edge('loop','router','inference.local',{kind:'inference'}), edge('router','guardrail','optional input check',{kind:'inference'}),
      edge('tools','computer','HTTPS'), edge('tools','browser','HTTPS'), edge('tools','terminal','HTTPS'),
      edge('tools','mcp','configured MCP',{side:'right'}), edge('mcp','broker','host relay · approval')]
  };
  if (scope === 'cli') return {
    title: 'CLI', groups: [group('cli-boundary','OPERATOR HOST','Go / Cobra · native runtime dispatch',10,20,1140,880)],
    nodes: [n('ux',60,110), n('cli',440,110), n('router',820,110), n('launcher',60,320), n('gateway',440,320), n('vm',820,320),
      n('legacy',60,530), n('signature',440,530), n('sandbox',820,530), n('registry',60,750), n('mcp_registry',440,750), n('relay',820,750)],
    edges: [edge('ux','cli','operator'), edge('cli','launcher','task control'), edge('cli','gateway','lifecycle'), edge('cli','router','aliases'),
      edge('cli','vm','target setup'), edge('launcher','legacy','compatibility',{kind:'legacy'}), edge('signature','gateway','verified digest'),
      edge('vm','sandbox','HTTPS + CA'), edge('registry','sandbox','link metadata'), edge('mcp_registry','relay','host-authenticated routes'), edge('mcp_registry','sandbox','sync policy')]
  };
  if (scope === 'agent') return {
    title: 'Native agent', groups: [group('runtime','TASK CONTROL','Durable native runtime',10,20,300,900),
      group('execution','PLAN & EXECUTE','Async steps · resource exclusion',370,20,680,660),
      group('transports','TOOLS & TRANSPORT','Native Full + Lite',370,720,680,200)],
    nodes: [n('entry',48,110),n('harness',48,300),n('store',48,490),n('feedback',48,760),
      n('planner',420,110),n('executor',760,110),n('llm',420,300),n('loop',760,300),n('observe',420,490),n('approval',760,490),
      n('lite',420,800),n('http',760,800)],
    edges: [edge('entry','harness','dispatch'),edge('harness','store','checkpoint'),edge('store','feedback','pending input'),
      edge('harness','planner','request plan'),edge('planner','executor','dependencies'),edge('executor','loop','async step'),
      edge('loop','llm','model request',{kind:'inference'}),edge('loop','observe','observations'),edge('loop','approval','deferred call'),
      edge('approval','http','approved + resumed'),edge('lite','http','allowlisted request')]
  };
  if (scope === 'services') return {
    title: 'Target services', groups: [group('services','TARGET MACHINE','Bearer admission · CA-verified HTTPS',15,20,1100,690)],
    nodes: [n('auth',450,110),n('computer',70,300),n('browser',450,300),n('terminal',830,300),n('interaction',70,540),n('platform',450,540)],
    edges: [edge('auth','computer','HTTPS :8000'),edge('auth','browser','HTTPS :8001'),edge('auth','terminal','HTTPS :8002'),
      edge('computer','interaction','observe → state_id → act'),edge('interaction','platform','capability dispatch')]
  };
  if (scope === 'inference') return {
    title: 'Inference and input checks', groups: [group('infer-agent','AGENT SANDBOX','Model request',15,20,280,640),
      group('infer-host','OPERATOR HOST','Router + optional Guardrails service',350,20,300,640),group('upstream','EXTERNAL PROVIDERS','Separate endpoints & credentials',710,20,300,640)],
    nodes: [n('llm',43,130),n('gateway',388,130),n('router',388,300),n('guardrail',388,470),n('provider',748,300),n('safety_model',748,470)],
    edges: [edge('llm','gateway','inference.local',{kind:'inference'}),edge('gateway','router','X-Model-Id',{kind:'inference'}),
      edge('router','guardrail','if enabled · user text',{kind:'inference'}),edge('guardrail','safety_model','direct safety endpoint',{kind:'inference'}),
      edge('router','provider','disabled or passed only',{kind:'inference'})]
  };
  if (scope === 'mcp') return {
    title: 'MCP discovery and host authorization', groups: [group('mcp-host','OPERATOR HOST','Credentials · approvals · audit',15,20,680,710),
      group('mcp-agent','AGENT SANDBOX','Discovery · signed runtime requests',750,20,300,710),group('mcp-external','EXTERNAL SERVER','Configured MCP endpoint',1110,20,300,710)],
    nodes: [n('mcp_registry',55,120),n('cli',425,120),n('broker',425,350),n('relay',425,580),n('registry',55,580),
      n('mcp',790,120),n('approval',790,350),n('store',790,580),n('mcp_server',1150,580)],
    edges: [edge('mcp_registry','mcp','credential-free routes'),edge('cli','broker','approve / deny'),edge('mcp','approval','proposed tool call'),
      edge('approval','broker','canonical proposal'),edge('approval','store','pending request'),edge('broker','relay','approved exact call'),
      edge('relay','mcp_server','SDK + host credentials'),edge('relay','registry','host audit ledger')]
  };
  const m = data.modules.find(m => m.id === scope.replace('module:', ''));
  if (!m) throw new Error(`Unknown scope: ${scope}`);
  // Focused connection views stay within their actual ownership boundaries.
  if (!m.files.length) {
    const home = m.id === 'mcp' ? 'mcp'
      : ['provider','safety_model','llm'].includes(m.id) ? 'inference'
      : m.id === 'mcp_server' ? 'mcp' : m.repo;
    let base = architecture(home, data);
    // Tool dispatch is shared by the system view, not duplicated in the agent map.
    if (m.id === 'tools') base = architecture('system', data);
    const ids = new Set([m.id]);
    base.edges.forEach(e => { if (e.a === m.id) ids.add(e.b); if (e.b === m.id) ids.add(e.a); });
    const nodes = base.nodes.filter(n => ids.has(n.id));
    const groups = base.groups.filter(g => nodes.some(n => n.x>=g.x && n.x<g.x+g.w && n.y>=g.y && n.y<g.y+g.h));
    return {title:m.name,groups,nodes,edges:base.edges.filter(e => ids.has(e.a)&&ids.has(e.b))};
  }
  const left = m.files.slice(0,Math.ceil(m.files.length/2)), right = m.files.slice(left.length);
  const height = Math.max(500, Math.max(left.length,right.length)*155+130);
  const g = {title:m.name, groups:[group('files','PUBLIC CLI SOURCE',m.status === 'legacy' ? 'Compatibility implementation' : 'Pinned implementation files',10,20,1140,height)],nodes:[n(m.id,445,height/2-40)],edges:[]};
  for (const [col,list] of [[0,left],[1,right]]) list.forEach((file,i) => {
    const id=`file-${col}-${i}`;
    g.nodes.push(n(id,col?815:60,115+i*155,{module:m.id,name:file.split('/').pop(),sub:file.split('/').slice(0,-1).join('/'),source:`cli:${file}`,kind:'file',symbols:null}));
    g.edges.push(edge(m.id,id,'',{kind:'contains'}));
  });
  return g;
}
export function traceGraph(flow, data) {
  const n = nodesFor(data), cols = Math.min(flow.steps.length,4);
  const g = {title:flow.name,groups:[],nodes:[],edges:[]};
  flow.steps.forEach(([id,label],i) => {
    const row=Math.floor(i/cols),col=row%2?cols-1-i%cols:i%cols;
    const owner={cli:'HOST',agent:'SANDBOX',services:'TARGET',external:'EXTERNAL'}[data.modules.find(m=>m.id===id).repo];
    g.nodes.push(n(`step-${i}`,40+col*295,95+row*210,{module:id,sub:label,step:i,owner}));
    if(i) g.edges.push(edge(`step-${i-1}`,`step-${i}`,`${i}`,{kind:'trace'}));
  });
  return g;
}
export const features = {
  viewer:{name:'Evidence timeline',sub:'proposed · unified run view',module:'observe',attach:'result',repo:'agent'},
  adapter:{name:'Capability explorer',sub:'proposed · inspect target support',module:'interaction',attach:'tools',repo:'agent'},
  doctor:{name:'Compatibility doctor',sub:'proposed · preflight summary',module:'launcher',attach:'cli',repo:'cli'},
};
export function playgroundGraph(mode, service, extensions, data, options = {}) {
  const n = nodesFor(data), full = mode === 'full', mcp = full && service === 'mcp_server';
  const {guardrail = 'off', decision = 'pending', resumed = false} = options;
  const gate = mcp ? 'broker' : 'approval';
  const result = (x,y) => n('result',x,y,{module:full?'store':'lite',name:full?'Task state & evidence':'Lite session record',sub:full?'observations · events':'lite.sqlite3 · requests'});
  const resume = (x,y) => n('resume',x,y,{module:'launcher',name:'Resume task',sub:'task start · no --query'});
  let nodes, groups, path;
  const gates = [];
  if (mcp) {
    groups = [group('lab-host','OPERATOR HOST','Commands · credentials · approval ledger',15,30,600,850),
      group('lab-agent','AGENT SANDBOX','Native task + MCP discovery',665,30,300,850),
      group('lab-external','EXTERNAL PROVIDERS','Models and MCP server',1015,30,300,850)];
    nodes = [n('cli',50,120),n('gateway',350,120),n('router',50,310),n('broker',350,500),n('relay',350,690),resume(50,690),
      n('harness',703,120),n('loop',703,310),n('mcp',703,500),result(703,780),n('provider',1053,120),n('mcp_server',1053,690)];
  } else {
    groups = [group('lab-host','OPERATOR HOST','Control & trust',15,30,300,900),
      group('lab-agent','AGENT SANDBOX',full?'Native Full runtime':'Native Lite commands',355,30,680,900),
      group('lab-target','TARGET MACHINE','Verified HTTPS',1075,470,300,460)];
    nodes = [n('cli',50,120),n('gateway',50,290),n(service,1110,600),result(760,800)];
    if (full) {
      nodes.push(n('harness',390,120),n('loop',760,120),n('router',50,470),n('provider',1110,120),
        n('approval',390,470),n('tools',760,600),resume(50,800));
      groups.push(group('lab-external','EXTERNAL PROVIDERS','Configured endpoints',1075,30,300,380));
    } else nodes.push(n('lite',390,290),n('http',760,290));
  }
  if (full) {
    path = ['cli','gateway','harness','loop','router'];
    if (guardrail !== 'off') {
      nodes.push(n('guardrail',50,mcp?500:635),n('safety_model',mcp?1053:1110,310));
      path.push('guardrail','safety_model','guardrail','router');
      if (guardrail === 'blocked') gates.push({node:'guardrail',occurrence:'last',status:'blocked',message:'403 · input blocked; inference not forwarded'});
      if (guardrail === 'unavailable') gates.push({node:'guardrail',status:'unavailable',message:'503 · check unavailable; inference not forwarded'});
    }
    path.push('provider','loop');
    if (mcp) path.push('mcp');
    path.push(gate,'resume');
    if (decision === 'pending') gates.push({node:gate,status:'pending',message:mcp?'Waiting for host approval of this MCP call':'Waiting for a tool approval decision'});
    else if (!resumed) gates.push({node:'resume',status:'paused',message:'Decision saved · resume to continue'});
    if (decision === 'denied' && resumed) {
      path.push('result');
      gates.push({node:'result',status:'denied',message:'Denied call skipped · task may continue with other work'});
    } else path.push(mcp?'relay':'tools',service,'result');
  } else path = ['cli','gateway','lite','http',service,'result'];
  const edges = path.slice(1).map((b,i) => {
    const a = path[i];
    const returningCheck = a === 'safety_model' && b === 'guardrail';
    const checkPassed = a === 'guardrail' && b === 'router';
    const label = returningCheck ? 'check result' : checkPassed ? 'passed'
      : b === 'resume' ? 'saved decision' : b === service ? (mcp ? 'authorized MCP call' : 'HTTPS')
      : b === 'guardrail' ? 'user text' : b === 'safety_model' ? 'direct check'
      : b === 'provider' ? 'forward' : a === 'provider' ? 'model response' : b === gate ? 'approval required' : '';
    const kind = ['router','guardrail','safety_model','provider'].includes(a) || ['router','guardrail','safety_model','provider'].includes(b) ? 'inference' : 'service';
    return edge(a,b,label,{kind,side:returningCheck?'response':checkPassed?'left':a==='provider'?'response':undefined});
  });
  extensions.forEach((id,i) => {
    const f = features[id]; if (!f) return;
    nodes.push(n(`ext-${id}`,55+i*430,1040,{...f,kind:'proposal'}));
    const attach = nodes.some(n=>n.id===f.attach) ? f.attach : mcp?'mcp':'http';
    edges.push(edge(attach,`ext-${id}`,'proposed integration',{kind:'proposal'}));
  });
  if (extensions.length) groups.push(group('extensions','YOUR EXTENSIONS','Hypothetical connections',15,970,1360,195));
  return {title:'Playground',nodes,edges,groups,path,gates};
}
// Earliest failure or decision wins. Unreached nodes never acquire execution status.
export function simulate(graph, disabled = []) {
  const {path,gates=[]}=graph, down=new Set(disabled);
  const stops=gates.map(g=>({...g,index:g.occurrence==='last'?path.lastIndexOf(g.node):path.indexOf(g.node)})).filter(g=>g.index>=0);
  path.forEach((id,index)=>{if(down.has(id))stops.push({node:id,index,status:'disconnected',message:'Disconnected component stops this illustrated path'});});
  stops.sort((a,b)=>a.index-b.index || (a.status==='disconnected'?-1:1));
  const first=stops[0],stopIndex=first?.index??-1;
  const reached=[...new Set(first?path.slice(0,stopIndex):path)];
  return {blocked:first?.node??null,stopIndex,reached,waiting:[...new Set(first?path.slice(stopIndex+1).filter(id=>!reached.includes(id)&&!down.has(id)):[])],
    success:!first,status:first?.status??'success',message:first?.message??'Illustrated path complete · inspect returned evidence'};
}
export function bounds(g) {
  const boxes = [...g.groups, ...g.nodes];
  return { x: Math.min(...boxes.map(n => n.x)) - 30, y: Math.min(...boxes.map(n => n.y)) - 35,
    w: Math.max(...boxes.map(n => n.x + n.w)) - Math.min(...boxes.map(n => n.x)) + 60,
    h: Math.max(...boxes.map(n => n.y + n.h)) - Math.min(...boxes.map(n => n.y)) + 90 };
}
export function connection(a, b, side) {
  let sx, sy, ex, ey, d, lx, ly;
  const dx = b.x - a.x, dy = b.y - a.y;
  if (side === 'response') {
    sx = a.x + a.w; sy = a.y + a.h * .8; ex = b.x; ey = b.y + b.h * .8;
    const mid = (sx + ex) / 2;
    d = `M ${sx} ${sy} C ${mid} ${sy}, ${mid} ${ey}, ${ex} ${ey}`; lx = mid; ly = (sy + ey) / 2;
  } else if (side === 'right') {
    sx = a.x + a.w; sy = a.y + a.h / 2; ex = b.x + b.w; ey = b.y + b.h / 2;
    const bend = Math.max(a.x + a.w, b.x + b.w) + 42;
    d = `M ${sx} ${sy} C ${bend} ${sy}, ${bend} ${ey}, ${ex} ${ey}`; lx = bend; ly = (sy + ey) / 2;
  } else if (side === 'left') {
    sx = a.x; sy = a.y + a.h / 2; ex = b.x; ey = b.y + b.h / 2;
    const bend = Math.min(a.x, b.x) - 28;
    d = `M ${sx} ${sy} C ${bend} ${sy}, ${bend} ${ey}, ${ex} ${ey}`; lx = bend; ly = (sy + ey) / 2;
  } else if (Math.abs(dx) < 50) {
    sx = a.x + a.w / 2; sy = a.y + (dy >= 0 ? a.h : 0); ex = b.x + b.w / 2; ey = b.y + (dy >= 0 ? 0 : b.h);
    const mid = (sy + ey) / 2;
    d = `M ${sx} ${sy} C ${sx} ${mid}, ${ex} ${mid}, ${ex} ${ey}`; lx = (sx + ex) / 2; ly = mid;
  } else {
    sx = a.x + (dx > 0 ? a.w : 0); sy = a.y + a.h / 2; ex = b.x + (dx > 0 ? 0 : b.w); ey = b.y + b.h / 2;
    const mid = (sx + ex) / 2;
    d = `M ${sx} ${sy} C ${mid} ${sy}, ${mid} ${ey}, ${ex} ${ey}`; lx = mid; ly = (sy + ey) / 2;
  }
  return { d, lx, ly };
}
