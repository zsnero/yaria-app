<script lang="ts">
  import { onMount } from 'svelte';
  import { api } from '../api/wails';
  import { navigate } from '../stores/app';
  import ServerControl from '../components/ServerControl.svelte';
  import Spinner from '../components/Spinner.svelte';

  type ServerStatus = {
    running: boolean;
    port: number;
    url?: string;
    pinProtected?: boolean;
    uptime?: number;
    autoStart?: boolean;
  };

  type DlnaStatus = {
    running: boolean;
    port?: number;
    deviceName?: string;
  };

  type ActiveStream = {
    id?: string;
    ip: string;
    userAgent?: string;
    deviceName?: string;
    title: string;
    startedAt?: string;
    bytesSent?: number;
  };

  type Device = {
    ip: string;
    userAgent?: string;
    deviceName?: string;
    lastSeen?: string;
    active?: boolean;
  };

  type Activity = {
    time: string;
    type: string;
    message: string;
  };

  let loading = $state(true);
  let error = $state('');

  let status = $state<ServerStatus | null>(null);
  let dlna = $state<DlnaStatus | null>(null);
  let streams = $state<ActiveStream[]>([]);
  let devices = $state<Device[]>([]);
  let activity = $state<Activity[]>([]);
  let libraries = $state<{ folders?: any[]; totalCount?: number } | null>(null);
  let qrDataUrl = $state('');
  let qrError = $state('');

  let busyServer = $state(false);
  let busyDlna = $state(false);
  let serverError = $state('');
  let dlnaError = $state('');
  let copied = $state(false);
  let copyTimer: ReturnType<typeof setTimeout> | null = null;
  let pollTimer: ReturnType<typeof setInterval> | null = null;
  let uptimeTimer: ReturnType<typeof setInterval> | null = null;
  let unsubs: Array<() => void> = [];

  function formatBytes(bytes = 0): string {
    if (!bytes || bytes < 0) return '0 B';
    const units = ['B', 'KB', 'MB', 'GB', 'TB'];
    let v = bytes;
    let i = 0;
    while (v >= 1024 && i < units.length - 1) { v /= 1024; i++; }
    return `${v >= 10 || i === 0 ? v.toFixed(0) : v.toFixed(1)} ${units[i]}`;
  }

  function formatUptime(seconds = 0): string {
    const s = Math.max(0, Math.floor(seconds));
    const h = Math.floor(s / 3600);
    const m = Math.floor((s % 3600) / 60);
    const sec = s % 60;
    if (h > 0) return `${h}h ${m}m ${sec}s`;
    if (m > 0) return `${m}m ${sec}s`;
    return `${sec}s`;
  }

  function formatTime(ts?: string): string {
    if (!ts) return '—';
    const d = new Date(ts);
    if (Number.isNaN(d.getTime())) return ts;
    return d.toLocaleString();
  }

  async function loadQR() {
    qrError = '';
    if (!status?.running) {
      qrDataUrl = '';
      return;
    }
    try {
      const res = await api.mediaServer.getServerQRCode();
      if (res?.error) {
        qrError = res.error;
        qrDataUrl = '';
      } else {
        qrDataUrl = res?.dataUrl || '';
      }
    } catch (e: any) {
      qrError = e?.message || 'Failed to generate QR code';
      qrDataUrl = '';
    }
  }

  async function refreshAll() {
    try {
      const [s, d, st, dev, act, libs] = await Promise.all([
        api.mediaServer.status(),
        api.dlna.status(),
        api.mediaServer.getActiveStreams().catch(() => []),
        api.mediaServer.getConnectedDevices().catch(() => []),
        api.mediaServer.getActivityLog().catch(() => []),
        api.mediaServer.getSharedLibraries().catch(() => null),
      ]);
      status = s;
      dlna = d;
      streams = Array.isArray(st) ? st : [];
      devices = Array.isArray(dev) ? dev : [];
      activity = Array.isArray(act) ? act : [];
      libraries = libs;
      error = '';
      await loadQR();
    } catch (e: any) {
      error = e?.message || 'Failed to load Media Server status';
    } finally {
      loading = false;
    }
  }

  async function refreshStatusOnly() {
    try {
      const [s, d] = await Promise.all([api.mediaServer.status(), api.dlna.status()]);
      status = s;
      dlna = d;
    } catch { /* polling fallback */ }
  }

  function setupEvents() {
    unsubs.push(api.events.on('mediaserver:status', (data: any) => {
      if (data && typeof data === 'object') status = data;
      if (status?.running) loadQR(); else qrDataUrl = '';
    }));
    unsubs.push(api.events.on('mediaserver:streams', (data: any) => {
      if (Array.isArray(data)) streams = data;
    }));
    unsubs.push(api.events.on('mediaserver:devices', (data: any) => {
      if (Array.isArray(data)) devices = data;
    }));
    unsubs.push(api.events.on('mediaserver:activity', (data: any) => {
      if (Array.isArray(data)) activity = data;
    }));
  }

  async function toggleServer() {
    serverError = '';
    busyServer = true;
    try {
      const res = status?.running ? await api.mediaServer.stop() : await api.mediaServer.start();
      if (res?.error) serverError = res.error;
      await refreshAll();
    } catch (e: any) {
      serverError = e?.message || 'Failed to update server';
    } finally {
      busyServer = false;
    }
  }

  async function toggleDlna() {
    dlnaError = '';
    busyDlna = true;
    try {
      const res = dlna?.running ? await api.dlna.stop() : await api.dlna.start();
      if (res?.error) dlnaError = res.error;
      const d = await api.dlna.status();
      dlna = d;
    } catch (e: any) {
      dlnaError = e?.message || 'Failed to update DLNA';
    } finally {
      busyDlna = false;
    }
  }

  async function copyUrl() {
    const url = status?.url;
    if (!url) return;
    try {
      await navigator.clipboard.writeText(url);
      copied = true;
      if (copyTimer) clearTimeout(copyTimer);
      copyTimer = setTimeout(() => copied = false, 1500);
    } catch {
      serverError = 'Failed to copy URL';
    }
  }

  function goSettings() {
    navigate('#/settings');
  }

  onMount(() => {
    setupEvents();
    refreshAll();
    pollTimer = setInterval(async () => {
      if (document.hidden) return;
      await refreshStatusOnly();
      if (status?.running) {
        try {
          const [st, dev, act] = await Promise.all([
            api.mediaServer.getActiveStreams(),
            api.mediaServer.getConnectedDevices(),
            api.mediaServer.getActivityLog(),
          ]);
          if (Array.isArray(st)) streams = st;
          if (Array.isArray(dev)) devices = dev;
          if (Array.isArray(act)) activity = act;
        } catch { /* ignore */ }
      }
    }, 3000);
    uptimeTimer = setInterval(() => {
      if (status?.running && typeof status.uptime === 'number') {
        status = { ...status, uptime: status.uptime + 1 };
      }
    }, 1000);

    return () => {
      unsubs.forEach(fn => fn());
      unsubs = [];
      if (pollTimer) clearInterval(pollTimer);
      if (uptimeTimer) clearInterval(uptimeTimer);
      if (copyTimer) clearTimeout(copyTimer);
    };
  });
</script>

<div class="ms-page">
  <div class="ms-header">
    <div>
      <h1>Media Server</h1>
      <p class="subtitle">Monitor your LAN media server, DLNA, active streams, and devices.</p>
    </div>
  </div>

  {#if loading}
    <div class="loading-screen"><Spinner size={34} message="Loading Media Server..." /></div>
  {:else if error}
    <div class="ms-card error-card">
      <div class="card-title">Unable to load Media Server</div>
      <div class="err-text">{error}</div>
      <button class="btn btn-primary btn-sm" onclick={refreshAll}>Retry</button>
    </div>
  {:else}
    <div class="ms-grid">
      <section class="ms-card">
        <div class="card-head">
          <div>
            <div class="card-title">Server Status</div>
            <div class="card-desc">LAN web server for phones, tablets, and browsers.</div>
          </div>
          <span class="status-badge" class:running={status?.running} class:stopped={!status?.running}>
            {status?.running ? 'RUNNING' : 'STOPPED'}
          </span>
        </div>

        <div class="status-grid">
          <div class="kv"><span class="k">Uptime</span><span class="v">{status?.running ? formatUptime(status?.uptime || 0) : '—'}</span></div>
          <div class="kv"><span class="k">Port</span><span class="v">{status?.port || '—'}</span></div>
          <div class="kv"><span class="k">PIN</span><span class="v">{status?.pinProtected ? 'Protected' : 'Not protected'}</span></div>
          <div class="kv"><span class="k">Auto-start</span><span class="v">{status?.autoStart ? 'Enabled' : 'Disabled'}</span></div>
        </div>

        <div class="url-row">
          <div class="url-box" title={status?.url || ''}>{status?.url || 'Server stopped'}</div>
          <button class="btn btn-ghost btn-sm" onclick={copyUrl} disabled={!status?.running || !status?.url}>{copied ? 'Copied' : 'Copy'}</button>
        </div>

        <div class="actions-row">
          <ServerControl running={!!status?.running} busy={busyServer} onStart={toggleServer} onStop={toggleServer} />
          {#if serverError}<span class="err-text">{serverError}</span>{/if}
        </div>

        {#if status?.running}
          <div class="qr-wrap">
            {#if qrDataUrl}
              <img src={qrDataUrl} alt="Media Server QR code" class="qr" />
              <div class="qr-caption">Scan to open on your phone</div>
            {:else if qrError}
              <div class="err-text">{qrError}</div>
            {/if}
          </div>
        {/if}
      </section>

      <section class="ms-card">
        <div class="card-head">
          <div>
            <div class="card-title">DLNA / UPnP</div>
            <div class="card-desc">Advertise your media library to DLNA devices.</div>
          </div>
          <span class="status-badge" class:running={dlna?.running} class:stopped={!dlna?.running}>
            {dlna?.running ? 'RUNNING' : 'STOPPED'}
          </span>
        </div>

        <div class="status-grid single">
          <div class="kv"><span class="k">Device name</span><span class="v">{dlna?.deviceName || 'Yaria Media Server'}</span></div>
          <div class="kv"><span class="k">Port</span><span class="v">{dlna?.running ? dlna?.port || '—' : '—'}</span></div>
        </div>

        <div class="actions-row">
          <ServerControl running={!!dlna?.running} busy={busyDlna} startLabel="Start DLNA" stopLabel="Stop DLNA" onStart={toggleDlna} onStop={toggleDlna} />
          {#if dlnaError}<span class="err-text">{dlnaError}</span>{/if}
        </div>
      </section>

      <section class="ms-card">
        <div class="card-head"><div><div class="card-title">Now Playing</div><div class="card-desc">Active streams on your LAN.</div></div><span class="count-pill">{streams.length}</span></div>
        {#if streams.length === 0}
          <div class="empty">No active streams.</div>
        {:else}
          <div class="list">
            {#each streams as st}
              <div class="list-item">
                <div class="list-main">
                  <div class="item-title">{st.title || 'Unknown media'}</div>
                  <div class="item-meta">{st.deviceName || 'Unknown device'} · {st.ip}</div>
                  <div class="item-meta">Started {formatTime(st.startedAt)}{typeof st.bytesSent === 'number' ? ` · ${formatBytes(st.bytesSent)} served` : ''}</div>
                </div>
              </div>
            {/each}
          </div>
        {/if}
      </section>

      <section class="ms-card">
        <div class="card-head"><div><div class="card-title">Connected Devices</div><div class="card-desc">Devices that recently accessed the server.</div></div><span class="count-pill">{devices.length}</span></div>
        {#if devices.length === 0}
          <div class="empty">No devices yet. Start the server and scan the QR code from your phone.</div>
        {:else}
          <div class="list">
            {#each devices as dev}
              <div class="list-item">
                <div class="list-main">
                  <div class="item-title">{dev.deviceName || 'Unknown device'} {#if dev.active}<span class="active-dot" title="Active now"></span>{/if}</div>
                  <div class="item-meta">{dev.ip}</div>
                  <div class="item-meta">{dev.userAgent || 'Unknown user agent'}</div>
                  <div class="item-meta">Last seen {formatTime(dev.lastSeen)}</div>
                </div>
              </div>
            {/each}
          </div>
        {/if}
      </section>

      <section class="ms-card">
        <div class="card-head"><div><div class="card-title">Shared Libraries</div><div class="card-desc">Folders exposed by the LAN server.</div></div></div>
        <div class="list">
          {#each (libraries?.folders || []) as folder}
            <div class="list-item">
              <div class="list-main">
                <div class="item-title">{folder.name} <span class="muted-count">({folder.count ?? 0} items)</span></div>
                {#if folder.paths?.length}
                  {#each folder.paths as p}
                    <div class="item-meta path">{p}</div>
                  {/each}
                {:else}
                  <div class="item-meta">No folders configured.</div>
                {/if}
              </div>
            </div>
          {/each}
        </div>
        <button class="btn btn-ghost btn-sm settings-link" onclick={goSettings}>Manage in Settings</button>
      </section>

      <section class="ms-card">
        <div class="card-head"><div><div class="card-title">Recent Activity</div><div class="card-desc">Latest server and playback events.</div></div><span class="count-pill">{activity.length}</span></div>
        {#if activity.length === 0}
          <div class="empty">No activity yet.</div>
        {:else}
          <div class="activity-list">
            {#each activity as ev}
              <div class="activity-item">
                <span class="activity-time">{formatTime(ev.time)}</span>
                <span class="activity-msg">{ev.message}</span>
              </div>
            {/each}
          </div>
        {/if}
      </section>
    </div>
  {/if}
</div>

<style lang="scss">
  @use '../styles/variables' as *;

  .ms-page {
    animation: pageIn 0.3s ease-out;
    padding: 24px;
    max-width: 1200px;
    margin: 0 auto;
  }

  .ms-header {
    margin-bottom: 20px;
    h1 { font-size: 28px; font-weight: 700; margin: 0 0 4px; color: $text; }
    .subtitle { color: $text-dim; font-size: 13px; margin: 0; }
  }

  .loading-screen {
    @include flex-center;
    min-height: 220px;
  }

  .ms-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 16px;
  }

  .ms-card {
    @include glass;
    border-radius: $radius;
    padding: 18px;
    min-width: 0;
  }

  .error-card { display: flex; flex-direction: column; gap: 10px; }

  .card-head {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 12px;
    margin-bottom: 14px;
  }

  .card-title { font-size: 16px; font-weight: 650; color: $text; }
  .card-desc { font-size: 12px; color: $text-muted; margin-top: 3px; }

  .status-badge {
    font-size: 11px;
    font-weight: 700;
    padding: 4px 10px;
    border-radius: 99px;
    letter-spacing: 0.3px;
    white-space: nowrap;
    &.running { background: rgba($green, 0.16); color: $green; border: 1px solid rgba($green, 0.25); }
    &.stopped { background: rgba(255,255,255,0.04); color: $text-muted; border: 1px solid rgba(255,255,255,0.08); }
  }

  .count-pill {
    font-size: 11px;
    color: $text-dim;
    background: rgba(255,255,255,0.04);
    border: 1px solid rgba(255,255,255,0.06);
    padding: 2px 8px;
    border-radius: 99px;
  }

  .status-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 10px;
    margin-bottom: 14px;
    &.single { grid-template-columns: 1fr 1fr; }
  }

  .kv {
    background: rgba(255,255,255,0.02);
    border: 1px solid rgba(255,255,255,0.04);
    border-radius: $radius-sm;
    padding: 10px 12px;
    .k { display:block; font-size:11px; color: $text-muted; margin-bottom: 4px; }
    .v { display:block; font-size:13px; color: $text; font-weight: 500; word-break: break-word; }
  }

  .url-row { display: flex; gap: 8px; align-items: center; margin-bottom: 14px; }
  .url-box {
    flex: 1; min-width: 0;
    padding: 9px 12px;
    font-size: 13px;
    color: $text-dim;
    background: rgba(255,255,255,0.02);
    border: 1px solid rgba(255,255,255,0.05);
    border-radius: 8px;
    @include truncate;
  }

  .actions-row { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; }
  .err-text { color: $red; font-size: 12px; }

  .qr-wrap { margin-top: 14px; display: flex; flex-direction: column; align-items: flex-start; gap: 8px; }
  .qr { width: 140px; height: 140px; border-radius: 10px; background: #fff; padding: 6px; }
  .qr-caption { font-size: 12px; color: $text-muted; }

  .list, .activity-list { display: flex; flex-direction: column; gap: 8px; }
  .list-item {
    padding: 10px 0;
    border-bottom: 1px solid rgba(255,255,255,0.04);
    &:last-child { border-bottom: none; padding-bottom: 0; }
  }
  .item-title { font-size: 13px; color: $text; font-weight: 550; display: flex; align-items: center; gap: 6px; }
  .item-meta { font-size: 12px; color: $text-muted; margin-top: 2px; word-break: break-word; }
  .item-meta.path { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size: 11px; }
  .muted-count { color: $text-muted; font-weight: 500; }
  .active-dot { width: 7px; height: 7px; border-radius: 50%; background: $green; box-shadow: 0 0 0 3px rgba($green, 0.12); display: inline-block; }
  .empty { font-size: 13px; color: $text-muted; padding: 8px 0; }
  .settings-link { margin-top: 12px; }

  .activity-item {
    display: grid;
    grid-template-columns: 170px 1fr;
    gap: 10px;
    padding: 8px 0;
    border-bottom: 1px solid rgba(255,255,255,0.04);
    &:last-child { border-bottom: none; padding-bottom: 0; }
  }
  .activity-time { font-size: 11px; color: $text-muted; white-space: nowrap; }
  .activity-msg { font-size: 12px; color: $text-dim; word-break: break-word; }

  @keyframes pageIn {
    from { opacity: 0; transform: translateY(4px); }
    to { opacity: 1; transform: translateY(0); }
  }

  @media (max-width: 980px) {
    .ms-grid { grid-template-columns: 1fr; }
  }
  @media (max-width: 640px) {
    .ms-page { padding: 16px; }
    .status-grid, .status-grid.single { grid-template-columns: 1fr; }
    .activity-item { grid-template-columns: 1fr; gap: 2px; }
    .url-row { flex-direction: column; align-items: stretch; }
  }
</style>
