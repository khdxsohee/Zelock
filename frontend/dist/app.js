const el = (id) => document.getElementById(id);
const api = () => window.go.main.App;

const state = {
  mode: "lock", items: [], busy: false,
  outDir: "", keyfile: "", lastOut: "", caps: false, strength: null
};

const PHASE = {
  scan: "Scanning", encrypt: "Encrypting", verify: "Verifying",
  shred: "Shredding", decrypt: "Decrypting", locked: "Locked",
  unlocked: "Unlocked", checked: "Checked", salvaged: "Salvaged",
  skip: "Skipped", warn: "Warning"
};

const LABEL = { lock: "Lock", unlock: "Unlock", check: "Check", salvage: "Salvage" };
const VERB = { lock: "Locked", unlock: "Unlocked", check: "Checked", salvage: "Salvaged" };

function fmtSize(n) {
  if (n < 1024) return n + " B";
  const u = ["KB", "MB", "GB", "TB"];
  let i = -1;
  do { n /= 1024; i++; } while (n >= 1024 && i < u.length - 1);
  return (n < 10 ? n.toFixed(1) : Math.round(n)) + " " + u[i];
}

function setStatus(text, kind) {
  const s = el("status");
  s.textContent = text;
  s.className = kind || "";
  s.title = text;
}

function paintHint() {
  const h = el("hint");
  if (state.caps) {
    h.textContent = "Caps Lock is on";
    h.className = "hint warn";
    return;
  }
  h.textContent = (state.strength && state.strength.hint) || "";
  h.className = "hint";
}

function paintMatch() {
  const a = el("pw").value, b = el("pw2").value;
  el("pw2").className = !b ? "" : (a === b ? "match" : "mismatch");
}

function failedCount() {
  return state.items.filter(i => i.state === "failed").length;
}

function render() {
  const list = el("list");
  list.textContent = "";
  let sum = 0;
  state.items.forEach((it, i) => {
    sum += it.size;
    const row = document.createElement("li");
    row.className = "row " + (it.state || "queued");

    const dot = document.createElement("span");
    dot.className = "dot " + (it.state || "");
    dot.title = it.msg || it.state || "queued";

    const name = document.createElement("span");
    name.className = "name";
    name.textContent = it.name;
    name.title = it.msg ? it.path + "\n" + it.msg : it.path;

    const size = document.createElement("span");
    size.className = "size";
    size.textContent = it.isDir ? it.files + " files · " + fmtSize(it.size) : fmtSize(it.size);

    const x = document.createElement("button");
    x.className = "x";
    x.textContent = "×";
    x.title = "Remove";
    x.onclick = () => { if (!state.busy) { state.items.splice(i, 1); render(); } };

    row.append(dot, name, size, x);
    list.append(row);
  });

  el("total").textContent = state.items.length
    ? state.items.length + (state.items.length === 1 ? " item · " : " items · ") + fmtSize(sum)
    : "";
  el("clear").classList.toggle("hidden", !state.items.length || state.busy);
  const f = failedCount();
  el("retry").classList.toggle("hidden", !f || state.busy);
  el("retry").textContent = "Retry failed (" + f + ")";

  const canCombine = state.items.length > 1;
  el("combine").disabled = state.busy || !canCombine;
  if (!canCombine) {
    el("combine").checked = false;
    el("bundleName").classList.add("hidden");
  }
  updateRun();
}

function updateRun() {
  const pw = el("pw").value;
  let ok = state.items.length > 0 && pw.length > 0;
  if (state.mode === "lock") {
    ok = ok && pw.length >= 8 && pw === el("pw2").value;
    if (el("combine").checked) ok = ok && el("bundleName").value.trim().length > 0;
  }
  el("run").disabled = state.busy || !ok;
}

function setMode(mode) {
  if (state.busy) return;
  state.mode = mode;
  state.items = [];
  const isLock = mode === "lock";

  el("tabLock").classList.toggle("active", isLock);
  el("tabUnlock").classList.toggle("active", mode === "unlock");
  el("tabCheck").classList.toggle("active", mode === "check");
  el("tabSalvage").classList.toggle("active", mode === "salvage");
  el("confirmRow").classList.toggle("hidden", !isLock);
  el("optRow").classList.toggle("hidden", !isLock);
  el("combineRow").classList.toggle("hidden", !isLock);
  el("outRow").classList.toggle("hidden", mode === "check");
  el("pickFolder").classList.toggle("hidden", !isLock);
  el("sep").classList.toggle("hidden", !isLock);
  el("dropText").textContent = isLock ? "Drop files or folders" : "Drop .zelock files";
  el("run").textContent = LABEL[mode];
  el("pw2").value = "";
  el("bar").style.width = "0";
  el("show").classList.add("hidden");
  paintMatch();
  setStatus("Ready");
  render();
}

function setBusy(on) {
  state.busy = on;
  el("cancel").classList.toggle("hidden", !on);
  if (on) el("show").classList.add("hidden");
  ["pw", "pw2", "shred", "compress", "combine", "bundleName", "pickFiles", "pickFolder",
   "pickOut", "resetOut", "pickKey", "clearKey", "menu",
   "tabLock", "tabUnlock", "tabCheck", "tabSalvage"].forEach(id => { el(id).disabled = on; });
  el("drop").classList.remove("over");
  render();
}

async function addPaths(paths) {
  if (state.busy || !paths || !paths.length) return;
  const known = new Set(state.items.map(i => i.path));
  const fresh = paths.filter(p => !known.has(p));
  if (!fresh.length) return;
  try {
    const info = await api().Inspect(fresh);
    info.forEach(it => {
      if (state.mode !== "lock" && (it.isDir || !it.path.toLowerCase().endsWith(".zelock"))) return;
      it.state = "queued";
      it.msg = "";
      state.items.push(it);
    });
    render();
  } catch (e) {
    setStatus(String(e), "bad");
  }
}

let strengthTimer = null;
function refreshStrength() {
  clearTimeout(strengthTimer);
  strengthTimer = setTimeout(async () => {
    const r = await api().CheckPassword(el("pw").value);
    state.strength = r;
    const widths = [12, 30, 55, 80, 100];
    const fill = el("meterFill");
    fill.style.width = r.label ? widths[r.score] + "%" : "0";
    fill.className = r.label ? "m" + r.score : "";
    el("meterLabel").textContent = r.label || "";
    paintHint();
    updateRun();
  }, 120);
}

function clearSecrets() {
  el("pw").value = "";
  el("pw2").value = "";
  el("meterFill").style.width = "0";
  el("meterFill").className = "";
  el("meterLabel").textContent = "";
  state.strength = null;
  paintHint();
  paintMatch();
}

async function run() {
  if (state.busy || el("run").disabled) return;
  setBusy(true);
  el("bar").style.width = "0";
  setStatus("Working");
  state.items.forEach(i => { i.state = "queued"; i.msg = ""; });
  render();

  const opts = {
    shred: el("shred").checked,
    outDir: state.outDir,
    combine: el("combine").checked,
    name: el("bundleName").value.trim(),
    compress: el("compress").checked,
    keyfile: state.keyfile
  };
  try {
    const paths = state.items.map(i => i.path);
    const pw = el("pw").value;
    let res;
    if (state.mode === "lock") res = await api().Lock(paths, pw, el("pw2").value, opts);
    else if (state.mode === "unlock") res = await api().Unlock(paths, pw, opts);
    else if (state.mode === "check") res = await api().Check(paths, pw, opts);
    else res = await api().Salvage(paths, pw, opts);

    const ok = res.ok || [];
    const failed = res.failed || [];
    const skipped = res.skipped || [];
    const notes = res.notes || [];
    el("bar").style.width = "100%";
    clearSecrets();

    state.lastOut = state.mode === "check" ? "" : (ok.length ? ok[ok.length - 1] : "");
    el("show").classList.toggle("hidden", !state.lastOut);

    const noun = state.mode === "lock" ? "item" : "container";
    const count = ok.length + (ok.length === 1 ? " " + noun : " " + noun + "s");

    if (failed.length) {
      setStatus(ok.length + " done, " + failed.length + " failed: " + failed[0].error, "bad");
    } else if (notes.length) {
      setStatus(notes[0], "warn");
    } else if (skipped.length) {
      setStatus(VERB[state.mode] + " " + count + " · " + skipped.length + " files skipped, originals kept", "warn");
    } else {
      setStatus(VERB[state.mode] + " " + count, "ok");
    }
  } catch (e) {
    const msg = String(e);
    const cancelled = msg.includes("context canceled");
    el("bar").style.width = "0";
    clearSecrets();
    state.items.forEach(i => { if (i.state === "working" || i.state === "queued") { i.state = ""; i.msg = ""; } });
    setStatus(cancelled ? "Cancelled" : msg, cancelled ? "warn" : "bad");
  } finally {
    setBusy(false);
  }
}

function retryFailed() {
  if (state.busy) return;
  state.items = state.items.filter(i => i.state === "failed");
  state.items.forEach(i => { i.state = "queued"; i.msg = ""; });
  render();
  setStatus("Retry needs the password again");
  el("pw").focus();
}

async function drainPending() {
  try {
    const req = await api().Pending();
    if (req.mode && req.mode !== state.mode) setMode(req.mode);
    if (req.paths && req.paths.length) await addPaths(req.paths);
    if (req.paths && req.paths.length) el("pw").focus();
  } catch (e) {
    setStatus(String(e), "bad");
  }
}

async function refreshMenu() {
  const on = await api().MenuInstalled();
  el("menu").textContent = on ? "Remove from Explorer menu" : "Add to Explorer menu";
  el("menu").dataset.on = on ? "1" : "";
}

function bind() {
  el("tabLock").onclick = () => setMode("lock");
  el("tabUnlock").onclick = () => setMode("unlock");
  el("tabCheck").onclick = () => setMode("check");
  el("tabSalvage").onclick = () => setMode("salvage");
  el("run").onclick = run;
  el("cancel").onclick = () => api().Cancel();
  el("retry").onclick = retryFailed;
  el("clear").onclick = () => { if (!state.busy) { state.items = []; render(); setStatus("Ready"); } };
  el("show").onclick = () => api().Reveal(state.lastOut).catch(e => setStatus(String(e), "bad"));

  el("menu").onclick = async () => {
    try {
      if (el("menu").dataset.on) await api().RemoveMenu();
      else await api().InstallMenu();
      await refreshMenu();
      setStatus(el("menu").dataset.on ? "Explorer menu added" : "Explorer menu removed", "ok");
    } catch (e) {
      setStatus(String(e), "bad");
    }
  };

  el("pickFiles").onclick = async () => addPaths(await api().PickFiles(state.mode));
  el("pickFolder").onclick = async () => {
    const p = await api().PickFolder();
    if (p) addPaths([p]);
  };
  el("pickOut").onclick = async () => {
    const p = await api().PickFolder();
    if (!p) return;
    state.outDir = p;
    el("outPath").textContent = p;
    el("outPath").title = p;
    el("resetOut").classList.remove("hidden");
  };
  el("resetOut").onclick = () => {
    state.outDir = "";
    el("outPath").textContent = "Same folder";
    el("outPath").title = "";
    el("resetOut").classList.add("hidden");
  };
  el("pickKey").onclick = async () => {
    const p = await api().PickKeyfile();
    if (!p) return;
    state.keyfile = p;
    el("keyPath").textContent = p;
    el("keyPath").title = p;
    el("clearKey").classList.remove("hidden");
  };
  el("clearKey").onclick = () => {
    state.keyfile = "";
    el("keyPath").textContent = "None";
    el("keyPath").title = "";
    el("clearKey").classList.add("hidden");
  };
  el("combine").onchange = () => {
    el("bundleName").classList.toggle("hidden", !el("combine").checked);
    updateRun();
  };
  el("bundleName").addEventListener("input", updateRun);

  el("togglePw").onclick = () => {
    const shown = el("pw").type === "text";
    el("pw").type = shown ? "password" : "text";
    el("togglePw").textContent = shown ? "Show" : "Hide";
  };

  el("pw").addEventListener("input", () => { refreshStrength(); paintMatch(); updateRun(); });
  el("pw2").addEventListener("input", () => { paintMatch(); updateRun(); });

  [el("pw"), el("pw2")].forEach(input => {
    input.addEventListener("keydown", e => {
      if (e.key === "Enter") run();
      if (e.getModifierState) { state.caps = e.getModifierState("CapsLock"); paintHint(); }
    });
    input.addEventListener("keyup", e => {
      if (e.getModifierState) { state.caps = e.getModifierState("CapsLock"); paintHint(); }
    });
    input.addEventListener("blur", () => { state.caps = false; paintHint(); });
  });

  document.addEventListener("keydown", e => {
    if (e.key === "Escape" && state.busy) api().Cancel();
    if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "o") {
      e.preventDefault();
      if (!state.busy) el("pickFiles").click();
    }
  });

  window.runtime.EventsOn("job:progress", p => {
    el("bar").style.width = (p.percent || 0).toFixed(1) + "%";
    if (p.phase === "warn") { setStatus(p.file, "warn"); return; }
    if (p.phase === "skip") { setStatus("Skipped " + p.file, "warn"); return; }
    setStatus((PHASE[p.phase] || p.phase) + " " + p.index + "/" + p.total + " · " + p.file);
  });

  window.runtime.EventsOn("job:item", s => {
    const apply = (it) => { it.state = s.state; it.msg = s.message || ""; };
    if (s.index < 0) state.items.forEach(apply);
    else if (state.items[s.index]) apply(state.items[s.index]);
    render();
  });

  window.runtime.EventsOn("app:open", drainPending);
  window.runtime.OnFileDrop((x, y, paths) => addPaths(paths), true);

  const drop = el("drop");
  drop.addEventListener("dragover", e => { e.preventDefault(); drop.classList.add("over"); });
  drop.addEventListener("dragleave", () => drop.classList.remove("over"));
  drop.addEventListener("drop", e => { e.preventDefault(); drop.classList.remove("over"); });

  setStatus("Ready");
  render();
  refreshMenu();
  drainPending();
}

(function wait() {
  if (window.go && window.go.main && window.go.main.App && window.runtime) return bind();
  setTimeout(wait, 25);
})();