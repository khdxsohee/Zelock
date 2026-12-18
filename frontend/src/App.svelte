<script lang="ts">
  import { onMount } from "svelte";
  import { OnFileDrop } from "../wailsjs/runtime/runtime"; 
  import {
    Lock,
    Unlock,
    Shred,
    SelectFile,
    SelectFolder,
    SelectZelock,
  } from "../wailsjs/go/main/App";

  let tab: "lock" | "unlock" | "shred" = "lock";
  let path = "";
  let password = "";
  let status = "";
  let busy = false;

  function score(pw: string): number {
    if (!pw) return 0;
    let s = 0;
    if (pw.length >= 8) s++;
    if (pw.length >= 12) s++;
    if (pw.length >= 16) s++;
    if (/[a-z]/.test(pw) && /[A-Z]/.test(pw)) s++;
    if (/\d/.test(pw)) s++;
    if (/[^A-Za-z0-9]/.test(pw)) s++;
    return Math.min(5, s);
  }

  $: strength = score(password);
  $: strengthLabel = strength <= 1 ? "Weak" : strength <= 3 ? "Good" : "Unbreakable";
  $: canRun = !busy && path !== "" && (tab === "shred" || password !== "");

  onMount(() => {
    OnFileDrop((x, y, paths) => {
      if (paths && paths.length > 0) {
        path = paths[0];
      }
    }, false);
  });

  async function pickFile() {
    try {
      status = "";
      let selected = "";
      if (tab === "unlock") {
        selected = await SelectZelock();
      } else {
        selected = await SelectFile();
      }
      if (selected) path = selected;
    } catch (e) {
      status = String(e);
    }
  }

  async function pickFolder() {
    try {
      status = "";
      const selected = await SelectFolder();
      if (selected) path = selected;
    } catch (e) {
      status = String(e);
    }
  }

  async function run() {
    if (!canRun) return;

    if (tab === "shred" && !window.confirm("Shred permanently?")) {
      return;
    }

    busy = true;
    status = "";

    try {
      if (tab === "lock") await Lock(path, password);
      else if (tab === "unlock") await Unlock(path, password);
      else if (tab === "shred") await Shred(path);

      path = "";
      password = "";
      status = "Done";
    } catch (e) {
      status = String(e);
    } finally {
      busy = false;
    }
  }
</script>

<main>
  <nav>
    <button class:active={tab === "lock"} on:click={() => (tab = "lock")}>Lock</button>
    <button class:active={tab === "unlock"} on:click={() => (tab = "unlock")}>Unlock</button>
    <button class:active={tab === "shred"} on:click={() => (tab = "shred")}>Shred</button>
  </nav>

  <section>
    <!-- Div ki jagah Button use kiya hai taake warning na aaye -->
    <button type="button" class="drop" on:click={pickFile}>
      {#if path}
        {path}
      {:else}
        Drop or click
      {/if}
    </button>

    {#if tab !== "unlock"}
      <div class="row">
        <button on:click={pickFolder}>Folder</button>
      </div>
    {/if}

    {#if tab !== "shred"}
      <input type="password" placeholder="Password" bind:value={password} />
    {/if}

    {#if tab === "lock"}
      <div class="meter">
        <div style="width:{strength * 20}%"></div>
      </div>
      <div class="small">{strengthLabel}</div>
    {/if}

    <button class="primary" disabled={!canRun} on:click={run}>
      {#if busy}
        Working...
      {:else if tab === "lock"}
        Lock
      {:else if tab === "unlock"}
        Unlock
      {:else}
        Shred
      {/if}
    </button>

    <div class="status">{status}</div>
  </section>
</main>

<style>
  :global(*, *::before, *::after) { box-sizing: border-box; }
  :global(body) { margin: 0; }

  main {
    height: 100vh;
    display: flex;
    flex-direction: column;
    gap: 12px;
    padding: 16px;
    background: #101216;
    color: #e8eaed;
    font-family: "Segoe UI", system-ui, sans-serif;
  }

  nav { display: flex; gap: 8px; }

  button {
    background: #1a1e24;
    border: 1px solid #2a3038;
    color: #e8eaed;
    border-radius: 10px;
    padding: 8px 10px;
    cursor: pointer;
    font-size: 13px;
    font-family: inherit;
  }

  button:hover { border-color: #3b82f6; }
  button.active { border-color: #3b82f6; color: #ffffff; }

  button.primary {
    background: #2563eb;
    border-color: #2563eb;
    color: #ffffff;
    width: 100%;
  }

  button.primary:disabled { opacity: 0.45; cursor: default; }

  section { display: flex; flex-direction: column; gap: 10px; }

  /* Button ke default styles ko reset kar ke dropzone banaya hai */
  button.drop {
    background: transparent;
    border: 1px dashed #39404a;
    border-radius: 12px;
    padding: 18px 12px;
    text-align: center;
    color: #9aa4b2;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-size: 13px;
    width: 100%;
    --wails-drop-target: drop;
    transition: border-color 0.2s, background 0.2s;
  }

  button.drop:global(.wails-drop-target-active) {
    border-color: #3b82f6;
    background: #1a1e24;
    color: #ffffff;
  }

  .row { display: flex; gap: 8px; }

  input {
    width: 100%;
    background: #151920;
    border: 1px solid #2a3038;
    color: #e8eaed;
    border-radius: 10px;
    padding: 9px 10px;
    outline: none;
    font-size: 13px;
  }

  input:focus { border-color: #3b82f6; }

  .meter {
    height: 4px;
    background: #1a1e24;
    border-radius: 999px;
    overflow: hidden;
  }

  .meter div {
    height: 100%;
    background: #2563eb;
    transition: width 0.15s;
  }

  .small { font-size: 12px; color: #8b93a1; }
  .status { font-size: 12px; color: #9aa4b2; min-height: 16px; overflow-wrap: anywhere; }
</style>