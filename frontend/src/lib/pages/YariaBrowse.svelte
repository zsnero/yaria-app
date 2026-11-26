<script lang="ts">
  import { onMount } from 'svelte';
  import { api } from '../api/wails';
  import { navigate } from '../stores/app';
  import Spinner from '../components/Spinner.svelte';
  import Skeleton from '../components/Skeleton.svelte';

  let query = $state('');
  let input = $state('');
  let loading = $state(false);
  let loadingMore = $state(false);
  let error = $state('');
  let results = $state<any[]>([]);
  let hasMore = $state(true);
  let sentinel: HTMLDivElement | undefined = $state();

  const PAGE = 24;
  const MAX = 120;

  onMount(() => {
    const params = new URLSearchParams((window.location.hash.split('?')[1] || ''));
    query = (params.get('q') || '').trim();
    input = query;
    if (query) search(query, PAGE, false);
  });

  $effect(() => {
    if (!sentinel) return;
    const obs = new IntersectionObserver((entries) => {
      if (entries[0]?.isIntersecting) loadMore();
    }, { rootMargin: '600px 0px' });
    obs.observe(sentinel);
    return () => obs.disconnect();
  });

  async function search(q: string, limit: number, append: boolean) {
    const term = q.trim();
    if (!term) return;
    if (append) loadingMore = true;
    else { loading = true; error = ''; results = []; hasMore = true; }
    try {
      const res = await api.browse.searchYouTube(term, limit);
      if (res?.error) {
        error = res.error;
        if (!append) results = [];
        hasMore = false;
      } else {
        const next = Array.isArray(res?.results) ? res.results : [];
        const prevLen = results.length;
        results = next;
        if (next.length <= prevLen || next.length >= MAX) hasMore = false;
      }
    } catch (e: any) {
      error = e?.message || 'Search failed';
      if (!append) results = [];
      hasMore = false;
    } finally {
      loading = false;
      loadingMore = false;
    }
  }

  function submitSearch() {
    const term = input.trim();
    if (!term) return;
    query = term;
    navigate('#/yaria/browse?q=' + encodeURIComponent(term));
    search(term, PAGE, false);
  }

  function loadMore() {
    if (loading || loadingMore || !hasMore || !query) return;
    const nextLimit = Math.min(results.length + PAGE, MAX);
    if (nextLimit <= results.length) { hasMore = false; return; }
    search(query, nextLimit, true);
  }

  function play(item: any) {
    const u = item?.url;
    if (!u) return;
    const q = new URLSearchParams();
    q.set('youtube', u);
    q.set('title', item?.title || '');
    if (item?.thumbnail) q.set('poster', item.thumbnail);
    navigate('#/play?' + q.toString());
  }

  function download(item: any) {
    const u = item?.url;
    if (!u) return;
    const q = new URLSearchParams();
    q.set('url', u);
    navigate('#/yaria?' + q.toString());
  }

  function fmtDuration(s: number): string {
    if (!s || !isFinite(s) || s <= 0) return '';
    const sec = Math.floor(s);
    const h = Math.floor(sec / 3600);
    const m = Math.floor((sec % 3600) / 60);
    const ss = sec % 60;
    return h > 0 ? `${h}:${String(m).padStart(2, '0')}:${String(ss).padStart(2, '0')}` : `${m}:${String(ss).padStart(2, '0')}`;
  }
</script>

<div class="browse-page">
  <div class="browse-top">
    <button class="btn btn-ghost btn-sm" onclick={() => navigate('#/yaria')}>Back</button>
    <div class="browse-heading">
      <div class="search-row">
        <input
          class="search-input"
          type="text"
          placeholder="Search Videos..."
          bind:value={input}
          onkeydown={(e) => e.key === 'Enter' && submitSearch()}
        />
        <button class="btn btn-primary btn-sm" onclick={submitSearch} disabled={loading || !input.trim()}>Search</button>
      </div>
      {#if query}<p class="browse-q">Results for "{query}"</p>{/if}
    </div>
  </div>

  {#if loading}
    <div class="browse-loading"><Spinner size={36} /><span>Searching videos...</span></div>
    <div class="grid">
      {#each Array(8) as _}
        <div class="card-skel"><Skeleton variant="card" width="100%" height="180px" /></div>
      {/each}
    </div>
  {:else if error && results.length === 0}
    <div class="empty">Search failed: {error}</div>
  {:else if results.length === 0}
    <div class="empty">No results found.</div>
  {:else}
    <div class="grid">
      {#each results as item (item.id || item.url)}
        <div class="card">
          <button class="thumb" onclick={() => play(item)} title="Play">
            {#if item.thumbnail}
              <img src={item.thumbnail} alt="" loading="lazy" onerror={(e) => { (e.currentTarget as HTMLImageElement).style.display='none'; }} />
            {/if}
            <span class="play">▶</span>
            {#if item.duration}<span class="dur">{fmtDuration(item.duration)}</span>{/if}
          </button>
          <div class="body">
            <button class="title" onclick={() => play(item)} title={item.title}>{item.title}</button>
            <div class="meta">{item.uploader || 'YouTube'}</div>
            <div class="actions">
              <button class="btn btn-primary btn-sm" onclick={() => play(item)}>Play</button>
              <button class="btn btn-ghost btn-sm" onclick={() => download(item)}>Download</button>
            </div>
          </div>
        </div>
      {/each}
    </div>
    <div class="sentinel" bind:this={sentinel}></div>
    {#if loadingMore}
      <div class="browse-loading more"><Spinner size={28} /><span>Loading more...</span></div>
    {:else if !hasMore && results.length > 0}
      <div class="end-msg">No more results</div>
    {/if}
  {/if}
</div>

<style lang="scss">
  @use '../styles/variables' as *;
  .browse-page { max-width: 1200px; margin: 0 auto; padding: 24px 20px 40px; }
  .browse-top { display:flex; align-items:flex-start; gap:16px; margin-bottom:20px; }
  .browse-heading { flex:1; min-width:0; }
  .search-row { display:flex; gap:10px; max-width:720px; }
  .search-input { flex:1; padding:10px 14px; background:rgba(255,255,255,0.03); border:1px solid $border-glass; border-radius:$radius-sm; color:$text; font-size:14px; outline:none; }
  .search-input:focus { border-color: rgba($accent, 0.35); }
  .browse-q { margin:8px 0 0; color:$text-dim; font-size:13px; }
  .browse-loading { display:flex; align-items:center; gap:10px; color:$text-dim; margin-bottom:16px; }
  .browse-loading.more { justify-content:center; margin:18px 0 0; }
  .grid { display:grid; grid-template-columns: repeat(auto-fill, minmax(260px, 1fr)); gap:16px; }
  .card, .card-skel { background: rgba(255,255,255,0.03); border:1px solid $border-glass; border-radius:14px; overflow:hidden; }
  .thumb { position:relative; display:block; width:100%; aspect-ratio:16/9; background:rgba(0,0,0,0.35); border:0; padding:0; cursor:pointer; }
  .thumb img { width:100%; height:100%; object-fit:cover; display:block; }
  .play { position:absolute; inset:0; display:flex; align-items:center; justify-content:center; font-size:28px; color:#fff; opacity:0; background:rgba(0,0,0,0.15); transition:.15s; }
  .thumb:hover .play, .thumb:focus-visible .play { opacity:1; background:rgba(0,0,0,0.35); }
  .dur { position:absolute; right:8px; bottom:8px; background:rgba(0,0,0,.75); color:#fff; font-size:11px; padding:2px 6px; border-radius:6px; }
  .body { padding:12px; display:flex; flex-direction:column; gap:6px; }
  .title { text-align:left; background:none; border:0; padding:0; color:$text; font-size:14px; font-weight:600; line-height:1.3; cursor:pointer; display:-webkit-box; -webkit-line-clamp:2; -webkit-box-orient:vertical; overflow:hidden; }
  .title:hover { color:$accent; }
  .meta { font-size:12px; color:$text-dim; }
  .actions { display:flex; gap:8px; margin-top:4px; }
  .empty, .end-msg { color:$text-dim; padding:40px 0; text-align:center; }
  .end-msg { padding:20px 0 0; font-size:13px; }
  .sentinel { height: 1px; }
</style>
