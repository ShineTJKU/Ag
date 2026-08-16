// Console UI client: scenario buttons, custom request form, decision chain
// with per-sub-step evidence (KERI trust chain + chain governance links).
(() => {
  "use strict";

  const chainEl = document.getElementById("chain");
  const verdictEl = document.getElementById("verdict");
  const vehicleEl = document.getElementById("vehicle");
  const reqJsonEl = document.getElementById("reqjson");
  const toastEl = document.getElementById("toast");

  let scenarios = [];
  let currentScenarioId = "normal-ota";

  const GATES = [
    ["envelope", "Envelope 绑定"],
    ["keri", "KERI 信任链"],
    ["governance", "链上治理"],
    ["binding", "Gateway/Vehicle 绑定"],
    ["trust", "Trust / 信誉"],
    ["policy", "Runtime Policy"],
  ];

  function toast(msg) {
    toastEl.textContent = msg;
    toastEl.style.display = "block";
    setTimeout(() => { toastEl.style.display = "none"; }, 2600);
  }

  async function init() {
    try {
      const res = await fetch("/api/scenarios");
      scenarios = await res.json();
    } catch (e) { toast("无法加载场景：" + e); return; }
    const box = document.getElementById("scenarios");
    box.innerHTML = "";
    for (const s of scenarios) {
      const b = document.createElement("button");
      b.className = "scn";
      b.innerHTML = `<span>${s.name}</span><small>${s.description}</small>`;
      b.onclick = () => selectScenario(s);
      box.appendChild(b);
    }
    if (scenarios.length) selectScenario(scenarios[0]);
    fetchMeta();
  }

  function selectScenario(s) {
    currentScenarioId = s.id;
    document.querySelectorAll("button.scn").forEach((el, i) => {
      el.style.borderColor = scenarios[i] && scenarios[i].id === s.id ? "var(--blue)" : "var(--line)";
    });
  }

  async function fetchMeta() {
    try {
      const res = await fetch("/api/meta");
      const m = await res.json();
      document.getElementById("backend-tag").textContent = "backend: " + m.vehicle_backend;
      document.getElementById("source-tag").textContent = "source: " + m.truth_source;
    } catch (_) { /* meta optional */ }
  }

  function stepStateClass(st) {
    if (st === "PASS") return "pass";
    if (st === "BLOCKED") return "block";
    return "fail";
  }

  function stepLabel(step) {
    const map = {
      identity_resolution: "身份解析（AID 在 KEL 中）",
      kel_head: "KEL 头状态",
      fork_check: "分叉检测",
      sequence_match: "KERI sequence 比对",
      event_said: "KEL 头事件 SAID",
      key_state: "当前密钥状态",
      chain_reachability: "链可达性",
      chain_head_status: "链头治理状态",
      chain_sequence: "链上 sequence 交叉比对",
      chain_epoch: "链上 control_epoch 比对",
      chain_said: "链上 SAID 交叉比对",
      chain_receipt: "最终性回执",
    };
    return map[step] || step;
  }

  function renderGate(idx, gate, state) {
    const row = chainEl.children[idx] || null;
    if (!row) return;
    row.className = "gate " + state;
    const st = row.querySelector(".status");
    st.className = "status " + state;
    if (state === "active") {
      st.textContent = "校验中…";
      row.querySelector(".detail").textContent = "";
      return;
    }
    st.textContent = state === "pass" ? "PASS" : state === "fail" ? "FAIL" : "BLOCKED";
    row.querySelector(".detail").textContent =
      gate.detail + (gate.evidence ? "  [" + gate.evidence + "]" : "");

    // Sub-step evidence (KERI trust chain / chain governance).
    const stepsBox = row.querySelector(".steps");
    if (!stepsBox) return;
    stepsBox.innerHTML = "";
    if (!gate.steps || !gate.steps.length) return;
    for (const sp of gate.steps) {
      const srow = document.createElement("div");
      srow.className = "step " + stepStateClass(sp.status);
      const mark = sp.status === "PASS" ? "✓" : sp.status === "BLOCKED" ? "⊘" : "✕";
      let evidence = sp.evidence ? `<span class="ev">${sp.evidence}</span>` : "";
      srow.innerHTML =
        `<span class="mark">${mark}</span><span class="sname">${stepLabel(sp.step)}</span>` +
        `<span class="sdetail">${sp.detail}</span>${evidence}`;
      stepsBox.appendChild(srow);
    }
  }

  function renderVerdict(v) {
    const big = verdictEl.querySelector(".big");
    big.textContent = v.decision;
    big.className = "big " + (v.decision === "ALLOW" ? "allow" : v.decision === "DENY" ? "deny" : "block");
    verdictEl.querySelector(".reason").textContent = v.reason || "";
    verdictEl.querySelector(".meta").textContent =
      `source=${v.source}  decided_at=${new Date(v.decided_at).toLocaleTimeString()}`;
    verdictEl.style.display = "block";
  }

  function renderVehicle(exec) {
    if (!exec) return;
    vehicleEl.querySelector("pre").textContent = JSON.stringify(exec, null, 2);
    vehicleEl.style.display = "block";
  }

  function buildChainRows() {
    chainEl.innerHTML = "";
    for (let i = 0; i < GATES.length; i++) {
      const row = document.createElement("div");
      row.className = "gate";
      row.innerHTML = `<span class="idx">${i + 1}</span><span class="name">${GATES[i][1]}</span>
        <span class="status wait">等待</span><span class="detail"></span>
        <div class="steps"></div>`;
      chainEl.appendChild(row);
    }
  }

  async function run() {
    const body = {
      scenario_id: currentScenarioId,
      request: {
        gateway_id: document.getElementById("f-gw").value,
        vehicle_id: document.getElementById("f-veh").value,
        actor_identity_id: document.getElementById("f-actor").value,
        domain: document.getElementById("f-domain").value,
        action: document.getElementById("f-action").value,
        resource_id: document.getElementById("f-resource").value,
      },
    };
    // Custom state overrides (demo mode only).
    const ov = {};
    const keri = document.getElementById("f-keri").value;
    const chain = document.getElementById("f-chain").value;
    const trust = document.getElementById("f-trust").value;
    const bindgw = document.getElementById("f-bindgw").value;
    const keriSaid = document.getElementById("f-kerisaid").value;
    const chainReceipt = document.getElementById("f-receipt").value;
    if (keri) ov.keri_status = keri;
    if (chain) ov.chain_status = chain;
    if (trust !== "") ov.trust_score = Number(trust);
    if (bindgw) ov.expected_gateway_id = bindgw;
    if (keriSaid === "none") ov.keri_event_digest = "";
    if (chainReceipt) ov.chain_receipt = chainReceipt;
    if (Object.keys(ov).length) body.state_override = ov;
    reqJsonEl.textContent = JSON.stringify(body, null, 2);
    reqJsonEl.closest("details").open = true;

    buildChainRows();
    verdictEl.style.display = "none";
    vehicleEl.style.display = "none";

    const res = await fetch("/api/decide", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });
    if (!res.ok) {
      const err = await res.text();
      toast("请求失败: HTTP " + res.status + " " + err);
      return;
    }
    const v = await res.json();
    v.gates.forEach((g, i) => {
      const st = g.status === "PASS" ? "pass" : g.status === "BLOCKED" ? "block" : "fail";
      renderGate(i, g, st);
    });
    renderVerdict(v);
    if (v.execution) renderVehicle(v.execution);
  }

  document.getElementById("run-btn").addEventListener("click", run);
  init();
})();
