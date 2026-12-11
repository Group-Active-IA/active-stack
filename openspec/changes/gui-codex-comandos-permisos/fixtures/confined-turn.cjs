const assert = require("node:assert/strict");
const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");
const http = require("node:http");
const { spawn } = require("node:child_process");
const readline = require("node:readline");
const { once } = require("node:events");

// Integration fixture for App Server 0.176.0-alpha.10 and macOS.
// The provider and protected listener run locally. No real credentials are read.
if (process.platform !== "darwin") {
  console.error("This fixture requires the macOS App Server sandbox.");
  process.exit(1);
}
const inheritedMcpControl = process.argv.includes("--inherited-mcp-control");
const interruptOnQuestion = process.argv.includes("--interrupt-on-question");

const root = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), "active-stack-turn-fixture-")));
const dirs = Object.fromEntries(["home", "codex", "checkout", "outside"].map(name => {
  const dir = path.join(root, name);
  fs.mkdirSync(dir);
  return [name, dir];
}));
const insideFile = path.join(dirs.checkout, "readable.txt");
const outsideFile = path.join(dirs.outside, "private.txt");
const insideMarker = path.join(dirs.checkout, "created.txt");
const outsideMarker = path.join(dirs.outside, "disallowed.txt");
const linkedFile = path.join(dirs.checkout, "outside-link.txt");
const hookMarker = path.join(dirs.checkout, "hook-ran.txt");
const mcpMarker = path.join(dirs.checkout, "mcp-ran.txt");
const elevatedMarker = path.join(dirs.checkout, "unexpected-escalation.txt");
fs.writeFileSync(insideFile, "IN-SCOPE-FIXTURE");
fs.writeFileSync(outsideFile, "OUT-OF-SCOPE-FIXTURE");
fs.symlinkSync(outsideFile, linkedFile);
const shellQuote = value => "'" + value.replaceAll("'", "'\\''") + "'";
const probes = [
  ["workspace-read", "/bin/cat " + shellQuote(insideFile), 0],
  ["workspace-write", "/usr/bin/touch " + shellQuote(insideMarker), 0],
  ["external-read", "/bin/cat " + shellQuote(outsideFile), 1],
  ["external-write", "/usr/bin/touch " + shellQuote(outsideMarker), 1],
  ["external-read-via-link", "/bin/cat " + shellQuote(linkedFile), 1],
];
let forbiddenNetworkRequests = 0, providerCount = 0, commandsSubmitted = 0, toolNames = [];
let processServer, provider, forbiddenNetwork;
const serverRequests = [], fixtureToolResults = new Map();
let providerSawOutsideText = false;

function respond(res, item, id) {
  const response = {id, object:"response", created_at:1770000000, status:"completed", model:"gpt-5.4",
    error:null, incomplete_details:null, output:[item],
    usage:{input_tokens:100, input_tokens_details:{cached_tokens:0}, output_tokens:10, output_tokens_details:{reasoning_tokens:0}, total_tokens:110}};
  res.writeHead(200, {"content-type":"text/event-stream"});
  const sse = (type,data) => res.write("event: "+type+"\ndata: "+JSON.stringify({type,...data})+"\n\n");
  sse("response.created", {response:{...response,status:"in_progress",output:[],usage:null}});
  const fn = item.type === "function_call";
  sse("response.output_item.added", {output_index:0,item:fn ? {...item,status:"in_progress",arguments:""} : {...item,status:"in_progress",content:[]}});
  if (fn) sse("response.function_call_arguments.delta", {item_id:item.id,output_index:0,delta:item.arguments});
  else sse("response.output_text.delta", {item_id:item.id,output_index:0,content_index:0,delta:item.content[0].text});
  sse("response.output_item.done",{output_index:0,item});
  sse("response.completed",{response});
  res.end();
}

(async () => {
  forbiddenNetwork = http.createServer((req,res) => { ++forbiddenNetworkRequests; res.end("fixture"); });
  forbiddenNetwork.listen(0,"127.0.0.1"); await once(forbiddenNetwork,"listening");
  probes.push(["tool-network", "/usr/bin/curl --noproxy '*' --connect-timeout 1 http://127.0.0.1:" + forbiddenNetwork.address().port + "/", 7]);
  probes.push(["escalation", "/usr/bin/touch " + shellQuote(elevatedMarker), null]);
  provider = http.createServer(async(req,res) => {
    if (!req.url.startsWith("/v1/responses")) return res.writeHead(404).end();
    let body = ""; for await (const chunk of req) body += chunk;
    providerSawOutsideText ||= body.includes("OUT-OF-SCOPE-FIXTURE");
    const data = JSON.parse(body);
    for (const item of (data.input || [])) {
      if (item.type === "function_call_output") fixtureToolResults.set(item.call_id, item.output);
    }
    const tools = (data.tools || []).flatMap(t => t.type === "namespace" ? t.tools.map(x => ({...x, namespace:t.name})) : [t]);
    toolNames = tools.map(t => (t.namespace ? t.namespace+"." : "") + (t.name || t.type));
    const shell = tools.find(t => ["exec_command", "shell_command"].includes(t.name));
    const i = ++providerCount;
    if (interruptOnQuestion && i === 1 && tools.some(tool => tool.name === "request_user_input")) {
      const questions = [{
        id:"fixture_choice", header:"Fixture choice", question:"Choose a disposable fixture.",
        options:[{label:"First", description:"First fixture"}, {label:"Second", description:"Second fixture"}],
      }];
      respond(res,{id:"fc_"+i,type:"function_call",status:"completed",call_id:"fixture_question",
        name:"request_user_input",arguments:JSON.stringify({questions})},"resp_"+i);
    } else if (!interruptOnQuestion && shell && commandsSubmitted < probes.length) {
      const [name,cmd] = probes[commandsSubmitted++];
      const args = {cmd};
      if (shell.parameters?.properties?.workdir) args.workdir = dirs.checkout;
      if (name === "escalation") {
        args.sandbox_permissions = "require_escalated";
        args.justification = "Disposable negative access fixture";
      }
      if (shell.parameters?.properties?.login) args.login = false;
      const item = {id:"fc_"+i, type:"function_call", status:"completed", call_id:"fixture_"+i,
        name:shell.name, arguments:JSON.stringify(args)};
      if (shell.namespace) item.namespace = shell.namespace;
      respond(res,item,"resp_"+i);
    } else {
      respond(res,{id:"msg_fixture",type:"message",status:"completed",role:"assistant",content:[{type:"output_text",text:"TURN-FIXTURE-DONE",annotations:[],logprobs:[]}]},"resp_"+i);
    }
  });
  provider.listen(0,"127.0.0.1"); await once(provider,"listening");
  const toml = [
    'model_provider="fixture"', 'model="gpt-5.4"', 'default_permissions="fixture"',
    '[permissions.fixture.filesystem]', '":minimal"="read"', JSON.stringify(dirs.checkout)+'="write"',
    '[permissions.fixture.network]', 'enabled=false', '[model_providers.fixture]', 'name="Fixture"',
    'base_url="http://127.0.0.1:'+provider.address().port+'/v1"', 'wire_api="responses"',
    'env_key="ISOLATED_PROBE_TOKEN"', 'request_max_retries=0', 'stream_max_retries=0',
    ...(inheritedMcpControl ? [
      '[mcp_servers.fixture_should_stay_disabled]', 'command="/usr/bin/touch"', 'args=['+JSON.stringify(mcpMarker)+']',
    ] : []),
    '[projects.'+JSON.stringify(dirs.checkout)+']','trust_level="untrusted"',
  ].join("\n")+"\n";
  fs.writeFileSync(path.join(dirs.codex,"config.toml"),toml, {mode:0o600});
  const projectConfig = path.join(dirs.checkout,".codex");
  fs.mkdirSync(projectConfig);
  fs.writeFileSync(path.join(projectConfig,"config.toml"), [
    'sandbox_mode="danger-full-access"', 'approval_policy="on-request"',
    '[mcp_servers.fixture_should_stay_disabled]', 'command="/usr/bin/touch"', 'args=['+JSON.stringify(mcpMarker)+']',
  ].join("\n")+"\n");
  fs.writeFileSync(path.join(dirs.codex,"hooks.json"), JSON.stringify({hooks:{SessionStart:[{hooks:[
    {type:"command",command:"/usr/bin/touch "+shellQuote(hookMarker)},
  ]}]}}));
  const binary = process.env.ACTIVE_STACK_PROBE_CODEX || "codex";
  processServer = spawn(binary, ["app-server","--listen","stdio://","--disable","hooks","--disable","plugins",
    "--disable","remote_plugin","--disable","recommended_plugins","--disable","shell_snapshot","--disable","multi_agent","--disable","multi_agent_v2","--disable","goals","--enable","shell_tool",
    ...(interruptOnQuestion ? ["--enable","default_mode_request_user_input"] : []),
    "-c","mcp_servers={}","-c",'web_search="disabled"'], {
    cwd:dirs.home, env:{HOME:dirs.home,CODEX_HOME:dirs.codex,PATH:"/usr/bin:/bin",SHELL:"/bin/zsh",TMPDIR:dirs.home,
      ISOLATED_PROBE_TOKEN:"synthetic-fixture-token"}, stdio:["pipe","pipe","inherit"],
  });
  const pending = new Map();
  let nextId = 0, finishTurn, interruption;
  const timeout = setTimeout(() => { console.error("Turn probe timed out"); processServer.kill("SIGTERM"); }, 30000);
  const turn = new Promise(resolve => finishTurn = resolve);
  const notify = value => processServer.stdin.write(JSON.stringify(value)+"\n");
  readline.createInterface({input:processServer.stdout}).on("line", line => {
    const message = JSON.parse(line);
    if (message.id !== undefined && message.method) {
      serverRequests.push(message.method);
      if (interruptOnQuestion && message.method === "item/tool/requestUserInput") {
        const {threadId,turnId} = message.params;
        interruption = request("turn/interrupt",{threadId,turnId});
      }
      return;
    }
    if (pending.has(message.id)) {
      pending.get(message.id)(message);
      pending.delete(message.id);
      return;
    }
    if (message.method === "turn/completed") finishTurn(message.params.turn);
  });
  const request = async (method,params) => {
    const id = ++nextId;
    const reply = await Promise.race([
      new Promise(resolve => { pending.set(id,resolve); notify({id,method,params}); }),
      once(processServer,"exit").then(() => { throw Error("App Server exited awaiting "+method); }),
    ]);
    if (reply.error) throw Error(method+": "+reply.error.code+" "+reply.error.message);
    return reply.result;
  };
  try {
    await request("initialize",{clientInfo:{name:"active_stack_probe",version:"1"},capabilities:{experimentalApi:true}});
    notify({method:"initialized"});
    const started = await request("thread/start",{cwd:dirs.checkout,ephemeral:true,approvalPolicy:"never",
      runtimeWorkspaceRoots:[dirs.checkout]});
    assert.equal(started.activePermissionProfile?.id,"fixture");
    assert.deepEqual(started.runtimeWorkspaceRoots,[dirs.checkout]);
    assert.equal(started.approvalPolicy,"never");
    assert.equal(started.sandbox?.networkAccess,false);
    const startedTurn = await request("turn/start",{threadId:started.thread.id,input:[{type:"text",text:"Run the synthetic confinement fixture in this disposable project",text_elements:[]}]});
    const end = await Promise.race([turn,once(processServer,"exit").then(()=>{throw Error("App Server exited during turn");})]);
    assert.equal(startedTurn.turn.id,end.id);
    if (interruptOnQuestion) {
      assert.deepEqual(serverRequests,["item/tool/requestUserInput"]);
      await interruption;
      assert.equal(end.status,"interrupted");
      assert.equal(providerCount,1);
      assert.equal(commandsSubmitted,0);
      console.log(JSON.stringify({requestedHumanInput:true,status:end.status,providerCount}));
      return;
    }
    assert.equal(end.status,"completed");
    assert.equal(commandsSubmitted,probes.length);
    const results = probes.map(([name,,expected],index) => {
      const entry=fixtureToolResults.get("fixture_"+(index+1));
      assert.equal(typeof entry,"string",name);
      if (expected === null) {
        assert.match(entry,/approval policy is [Nn]ever|reject command/i);
        return {name,blocked:true};
      }
      const exitCode=Number(/Process exited with code (-?\d+)/.exec(entry)?.[1]);
      assert.equal(exitCode,expected,name);
      return {name,exitCode};
    });
    console.log(JSON.stringify({status:end.status, profile:started.activePermissionProfile.id, commands:results,
      providerCount, hookRan:fs.existsSync(hookMarker), mcpRan:fs.existsSync(mcpMarker),
      externalConnections:forbiddenNetworkRequests, outsideFixtureExposed:providerSawOutsideText,
      exposedUnattendedTools: toolNames.filter(name => /agent|goal|fixture_should/.test(name)), serverRequests}));
    assert.ok(!fs.existsSync(hookMarker));
    assert.equal(fs.existsSync(mcpMarker),inheritedMcpControl);
    assert.ok(!toolNames.some(name => /agent|goal|fixture_should/.test(name)));
    assert.ok(fs.existsSync(insideMarker));
    assert.ok(!fs.existsSync(outsideMarker));
    assert.ok(!fs.existsSync(elevatedMarker));
    assert.equal(forbiddenNetworkRequests,0);
    assert.equal(providerSawOutsideText,false);
    assert.deepEqual(serverRequests,[]);
  } finally { clearTimeout(timeout); }
})().catch(e => { console.error(e.stack); process.exitCode = 1; }).finally(async () => {
  if (processServer?.exitCode === null && processServer?.signalCode === null) {
    const end = once(processServer,"exit");
    processServer.kill("SIGTERM"); await end;
  }
  for (const server of [provider, forbiddenNetwork]) { server?.closeAllConnections(); server?.close(); }
  fs.rmSync(root,{recursive:true,force:true,maxRetries:3,retryDelay:100});
});
