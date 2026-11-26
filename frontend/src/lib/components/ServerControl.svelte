<script lang="ts">
  let {
    running = false,
    busy = false,
    startLabel = 'Start Server',
    stopLabel = 'Stop Server',
    onStart,
    onStop,
  }: {
    running?: boolean;
    busy?: boolean;
    startLabel?: string;
    stopLabel?: string;
    onStart: () => void | Promise<void>;
    onStop: () => void | Promise<void>;
  } = $props();
</script>

{#if running}
  <button class="server-toggle stop" disabled={busy} onclick={onStop}>
    {busy ? 'Stopping...' : stopLabel}
  </button>
{:else}
  <button class="server-toggle start" disabled={busy} onclick={onStart}>
    {busy ? 'Starting...' : startLabel}
  </button>
{/if}

<style lang="scss">
  @use '../styles/variables' as *;

  .server-toggle {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    min-width: 132px;
    padding: 8px 16px;
    border-radius: 8px;
    font-size: 13px;
    font-weight: 600;
    cursor: pointer;
    transition: all 0.2s ease;
    border: 1px solid transparent;

    &:disabled {
      opacity: 0.6;
      cursor: not-allowed;
    }
  }

  .server-toggle.start {
    background: $accent;
    color: #fff;
    border-color: rgba(139, 108, 239, 0.45);
    box-shadow: 0 4px 14px rgba(139, 108, 239, 0.25);

    &:hover:not(:disabled) {
      background: $accent-hover;
    }
  }

  .server-toggle.stop {
    background: transparent;
    color: $red;
    border-color: rgba(248, 113, 113, 0.45);

    &:hover:not(:disabled) {
      background: rgba(248, 113, 113, 0.08);
      border-color: rgba(248, 113, 113, 0.65);
    }
  }
</style>
