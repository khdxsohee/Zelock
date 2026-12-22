const el = (id) => document.getElementById(id);
const api = () => window.go.main.App;

const state = { mode: "lock", items: [], busy: false };

const PHASE = {
  scan: "Scanning", encrypt: "Encrypting", verify: "Verifying",
  shred: "Shredding", decrypt: "Decrypting", locked: "Locked",
  unlocked: "Unlocked", warn: "Warning"
};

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
}

function render() {
  const list = el("list");
  list.textContent = "";
  state.items.forEach((it, i) => {
    const row = document.createElement("li");
    row.className = "row";

    const name = document.createElement("span");
    name.className = "name";
    name.textContent = it.name;
    name.title = it.path;

    const size = document.createElement("span");
    size.className = "size";
    size.textContent = it.isDir ? it.files + " files · " + fmtSize(it.size) : fmtSize(it.size);

    const x = document.createElement("button");
    x.className = "x";
    x.textContent = "×";
    x.title = "Remove";
    x.onclick = () => { if (!state.busy) { state.items.splice(i, 1); render(); } };

    row.append(name, size, x);
    list.append(row);
  });
  updateRun();
}

function updateRun() {
  const pw = el("pw").value;
  const ok = state.items.length > 0 && pw.length > 0 &&
    (state.mode === "unlock" || (pw.length >= 8 && pw === el("pw2").value));
  el("run").disabled = state.busy || !ok;
}

function setMode(mode) {
  if (state.busy) return;
  state.mode = mode;
  state.items = [];
  el("tabLock").classList.toggle("active", mode === "lock");
  el("tabUnlock").classList.toggle("active", mode === "unlock");
  el("confirmRow").classList.toggle("hidden", mode !== "lock");
  el("shredRow").classList.toggle("hidden", mode !== "lock");
  el("pickFolder").classList.toggle("hidden", mode !== "lock");
  el("sep").classList.toggle("hidden", mode !== "lock");
  el("run").textContent = mode === "lock" ? "Lock" : "Unlock";
  el("pw2").value = "";
  el("bar").style.width = "0";
  setStatus("Ready");
  render();
}

function setBusy(on) {
  state.busy = on;
  el("cancel").classList.toggle("hidden", !on);
  ["pw", "pw2", "shred", "pickFiles", "pickFolder", "tabLock", "tabUnlock"].forEach(id => {
    el(id).disabled = on;
  });
  el("drop").classList.toggle("over", false);
  updateRun();
}

async function addPaths(paths) {
  if (state.busy || !paths || !paths.length) return;
  const known = new Set(state.items.map(i => i.path));
  const fresh = paths.filter(p => !known.has(p));
  if (!fresh.length) return;
  try {
    const info = await api().Inspect(fresh);
    info.forEach(it => {
      if (state.mode === "unlock" && !it.path.toLowerCase().endsWith(".zelock")) return;
      if (state.mode === "unlock" && it.isDir) return;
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
    const fill = el("meterFill");
    const widths = [12, 30, 55, 80, 100];
    fill.style.width = r.label ? widths[r.score] + "%" : "0";
    fill.className = r.label ? "m" + r.score : "";
    el("meterLabel").textContent = r.label;
    el("hint").textContent = r.hint || "";
    updateRun();
  }, 120);
}

function resetAfterJob() {
  el("pw").value = "";
  el("pw2").value = "";
  el("meterFill").style.width = "0";
  el("meterFill").className = "";
  el("meterLabel").textContent = "";
  el("hint").textContent = "";
  state.items = [];
  render();
}

async function run() {
  if (state.busy || el("run").disabled) return;
  setBusy(true);
  el("bar").style.width = "0";
  setStatus("Working");
  try {
    const paths = state.items.map(i => i.path);
    const res = state.mode === "lock"
      ? await api().Lock(paths, el("pw").value, el("pw2").value, { shred: el("shred").checked })
      : await api().Unlock(paths, el("pw").value);

    const done = (res.ok || []).length;
    const failed = res.failed || [];
    el("bar").style.width = "100%";

    if (failed.length) {
      setStatus(done + " done, " + failed.length + " failed: " + failed[0].error, "bad");
    } else {
      setStatus((state.mode === "lock" ? "Locked " : "Unlocked ") + done + (done === 1 ? " item" : " items"), "ok");
      resetAfterJob();
    }
  } catch (e) {
    const msg = String(e);
    el("bar").style.width = "0";
    setStatus(msg.includes("context canceled") ? "Cancelled" : msg, msg.includes("context canceled") ? "warn" : "bad");
  } finally {
    setBusy(false);
  }
}

function bind() {
  el("tabLock").onclick = () => setMode("lock");
  el("tabUnlock").onclick = () => setMode("unlock");
  el("run").onclick = run;
  el("cancel").onclick = () => api().Cancel();

  el("pickFiles").onclick = async () => {
    const paths = await api().PickFiles(state.mode);
    addPaths(paths);
  };
  el("pickFolder").onclick = async () => {
    const path = await api().PickFolder();
    if (path) addPaths([path]);
  };

  el("togglePw").onclick = () => {
    const shown = el("pw").type === "text";
    el("pw").type = shown ? "password" : "text";
    el("togglePw").textContent = shown ? "Show" : "Hide";
  };

  el("pw").addEventListener("input", () => { refreshStrength(); updateRun(); });
  el("pw2").addEventListener("input", updateRun);
  [el("pw"), el("pw2")].forEach(input => {
    input.addEventListener("keydown", e => { if (e.key === "Enter") run(); });
  });

  window.runtime.EventsOn("job:progress", p => {
    el("bar").style.width = (p.percent || 0).toFixed(1) + "%";
    const label = PHASE[p.phase] || p.phase;
    if (p.phase === "warn") { setStatus(p.file, "warn"); return; }
    setStatus(label + " " + p.index + "/" + p.total + " · " + p.file);
  });

  window.runtime.OnFileDrop((x, y, paths) => addPaths(paths), true);

  const drop = el("drop");
  drop.addEventListener("dragover", e => { e.preventDefault(); drop.classList.add("over"); });
  drop.addEventListener("dragleave", () => drop.classList.remove("over"));
  drop.addEventListener("drop", e => { e.preventDefault(); drop.classList.remove("over"); });

  setStatus("Ready");
  updateRun();
}

// Wails injects window.go and window.runtime shortly after load.
(function wait() {
  if (window.go && window.go.main && window.go.main.App && window.runtime) return bind();
  setTimeout(wait, 25);
})();