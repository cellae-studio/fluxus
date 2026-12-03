<script lang="ts">
 import type { Feed, Article, ReaderStats } from '#lib/services/backend.js';
 let { feeds, articles, stats, busy, onfeed, onarticle, onadd, onrefresh, onall }: {
  feeds: Feed[]; articles: Article[]; stats: ReaderStats; busy: boolean;
  onfeed: (id: number) => void; onarticle: (article: Article) => void;
  onadd: () => void; onrefresh: () => void; onall: () => void;
 } = $props();
 let query = $state('');
 const filtered = $derived(articles.filter(a => `${a.title} ${feeds.find(f => f.id===a.feedId)?.title ?? ''}`.toLowerCase().includes(query.toLowerCase())));
 const featured = $derived(filtered[0]);
 const ranked = $derived(feeds.map(f => ({...f, count:stats.feedCounts?.find(c => c.feedId===f.id)?.count ?? 0})).sort((a,b) => b.count-a.count));
 function source(id: number) { return feeds.find(f => f.id===id)?.title ?? 'Feed'; }
 function summary(text: string) { return text.replace(/<[^>]*>/g,' ').replace(/&nbsp;/g,' ').replace(/&amp;/g,'&').replace(/\s+/g,' ').trim(); }
 function host(address: string) { try { return new URL(address).hostname.replace(/^www\./,''); } catch { return address; } }
 function date(value: string) { const d=new Date(value); return Number.isNaN(d.getTime()) ? '' : new Intl.DateTimeFormat('en-US',{day:'numeric',month:'short'}).format(d); }
</script>

<div class="dashboard">
 <div class="intro">
  <div><p class="edition">FLUXUS / READING DESK</p><h2>What are you reading today?</h2></div>
  <div class="intro-actions"><span class="library-count">{stats.totalArticles.toLocaleString('en-US')} {stats.totalArticles === 1 ? 'article' : 'articles'} · {feeds.length} {feeds.length === 1 ? 'feed' : 'feeds'}</span><button class="refresh" aria-label="Refresh all feeds" aria-busy={busy} disabled={busy || !feeds.length} onclick={onrefresh}><svg class:spinning={busy} width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" aria-hidden="true"><path d="M20 7v5h-5M4 17v-5h5"/><path d="M6 7a7 7 0 0 1 12-1l2 3M4 15l2 3a7 7 0 0 0 12-1"/></svg></button></div>
 </div>
 <div class="desk-grid">
  <div class="main-column">
   {#if featured}
    <button class="feature panel" style={`--custom-contextmenu: article; --custom-contextmenu-data: ${featured.id}`} onclick={() => onarticle(featured)}>
     <span class="feature-top"><span class="source-label">{source(featured.feedId)}</span><span>LATEST</span></span>
     <h3>{featured.title}</h3>
     {#if summary(featured.summary)}<p>{summary(featured.summary)}</p>{/if}
     <span class="feature-bottom"><span>{date(featured.published)}</span><span class="read-link">Read article <span aria-hidden="true">↗</span></span></span>
    </button>
   {:else if !query}
    <section class="welcome panel"><span class="edition">GETTING STARTED</span><h3>Add your first<br />feed here.</h3><p>Add a site's RSS or Atom URL.<br />Articles stay on this device.</p><button class="primary" onclick={onadd}>Add feed <span aria-hidden="true">＋</span></button><div class="paper-stack" aria-hidden="true"><div></div><div></div><div><span>fluxus</span><i></i><i></i><i></i></div></div></section>
   {/if}
   <section class="stories panel">
    <div class="section-heading"><h3>Reading list <span>{filtered.length}</span></h3><button onclick={onall}>All articles <span aria-hidden="true">↗</span></button></div>
    <label class="search"><svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" aria-hidden="true"><circle cx="10.5" cy="10.5" r="6.5"/><path d="m16 16 4 4"/></svg><input type="search" bind:value={query} placeholder="Search titles or feeds" aria-label="Search titles or feeds in the latest 500 articles" /></label>
    {#if query}<p class="search-note">Searching across the latest {articles.length} saved articles.</p>{/if}
    <div class="story-grid">
     {#each filtered.slice(1,7) as article (article.id)}
      <button class="story" style={`--custom-contextmenu: article; --custom-contextmenu-data: ${article.id}`} onclick={() => onarticle(article)}>
       <span class="story-meta"><span>{source(article.feedId)}</span><span>{date(article.published)}</span></span>
       <h4>{article.title}</h4><p>{summary(article.summary) || 'No summary available.'}</p><span class="story-open" aria-hidden="true">↗</span>
      </button>
     {:else}<p class="list-empty">{query ? (featured ? 'The only matching article is shown above.' : 'No articles match your search.') : featured ? 'More articles will appear here as they arrive.' : 'Articles will appear here once you add a feed.'}</p>{/each}
    </div>
   </section>
  </div>
  <aside class="sources panel">
   <div class="section-heading"><h3>Feeds <span>{feeds.length}</span></h3><button aria-label="Add feed" onclick={onadd}>＋</button></div>
   <div class="source-list">{#each ranked.slice(0,8) as feed (feed.id)}
    <button class="source" style={`--custom-contextmenu: feed; --custom-contextmenu-data: ${feed.id}`} onclick={() => onfeed(feed.id)}><span class="monogram" aria-hidden="true">{feed.title.charAt(0).toUpperCase()}</span><span class="source-name"><strong>{feed.title}</strong><span>{host(feed.url)}</span></span><span class="source-count">{feed.count}</span></button>
   {:else}<p class="source-empty">No feeds yet.</p>{/each}</div>
   {#if feeds.length>8}<p class="search-note">Top 8 feeds by article count</p>{/if}
   <button class="source-add" onclick={onadd}>Add new feed <span aria-hidden="true">＋</span></button>
   <div class="library-note"><svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.3" aria-hidden="true"><rect x="4" y="3" width="16" height="13" rx="2"/><path d="M8 21h8m-4-5v5"/></svg><p>Local library<span>{stats.totalArticles.toLocaleString('en-US')} {stats.totalArticles === 1 ? 'article' : 'articles'} saved on this device.</span></p></div>
  </aside>
 </div>
</div>

<style>
 .dashboard { max-width:1280px; margin:auto; container-type:inline-size; }
 button { cursor:pointer; } button:disabled { cursor:wait; opacity:.45; }
 .intro { display:flex; justify-content:space-between; align-items:end; gap:24px; margin:8px 0 36px; }
 .edition { color:var(--muted); font-size:10px; font-weight:600; letter-spacing:.17em; }
 h2 { margin-top:12px; font-size:clamp(28px,4vw,46px); font-weight:500; letter-spacing:-.055em; line-height:1.15; }
 .intro-actions { display:flex; gap:18px; align-items:center; padding-bottom:4px; }
 .library-count { font-size:12px; color:var(--muted); white-space:nowrap; }
 .refresh { width:38px; height:38px; display:grid; place-items:center; border:1px solid var(--line); border-radius:50%; }
 .refresh:hover { background:var(--surface); } .spinning { animation:spin 1s linear infinite; }
 .desk-grid { display:grid; grid-template-columns:minmax(0,1fr) 280px; gap:36px; align-items:start; }
 .main-column { min-width:0; } .feature { display:flex; flex-direction:column; width:100%; text-align:left; min-height:370px; padding:32px 36px; background:var(--selected); border:1px solid color-mix(in srgb,var(--accent) 18%,transparent); border-radius:6px 30px 6px 6px; transition:background-color 200ms,box-shadow 200ms; }
 .feature:hover { box-shadow:0 12px 34px -24px var(--shadow); background:color-mix(in srgb,var(--selected) 85%,var(--surface)); }
 .feature-top { display:flex; justify-content:space-between; align-items:center; gap:16px; font-size:9px; letter-spacing:.1em; color:var(--muted); }
 .source-label { font-size:11px; font-weight:600; letter-spacing:0; color:var(--accent); }
 .feature h3 { font-family:Georgia,'Times New Roman',serif; font-size:clamp(26px,3.2vw,39px); letter-spacing:-.035em; line-height:1.2; margin:28px 0 20px; max-width:680px; overflow-wrap:anywhere; }
 .feature p { font-size:13px; line-height:1.8; color:var(--muted); max-width:580px; display:-webkit-box; -webkit-line-clamp:3; line-clamp:3; -webkit-box-orient:vertical; overflow:hidden; }
 .feature-bottom { display:flex; align-items:center; justify-content:space-between; gap:16px; width:100%; margin-top:auto; padding-top:28px; font-size:11px; color:var(--muted); }
 .read-link { font-weight:600; color:var(--accent); display:flex; align-items:center; gap:24px; } .read-link>span { font-size:24px; transition:translate 180ms; } .feature:hover .read-link>span { translate:2px -2px; }
 .section-heading { display:flex; justify-content:space-between; align-items:center; gap:16px; padding-bottom:20px; border-bottom:1px solid var(--line); }
 .section-heading h3 { font-size:14px; font-weight:600; letter-spacing:-.02em; } .section-heading h3 span { margin-left:6px; color:var(--muted); font-size:11px; font-weight:400; }
 .section-heading button { font-size:11px; color:var(--accent); } .stories { margin-top:36px; }
 .search { display:flex; align-items:center; gap:12px; color:var(--muted); margin:18px 0 6px; padding:10px 14px; background:color-mix(in srgb,var(--surface) 60%,transparent); border:1px solid var(--line); border-radius:8px; }
 .search input { width:100%; min-width:0; border:0; padding:0; background:transparent; font-size:12px; color:var(--ink); box-shadow:none; } .search:focus-within { border-color:var(--accent); } .search input:focus { outline:none; box-shadow:none; }
 .story-grid { display:grid; grid-template-columns:1fr 1fr; column-gap:28px; }
 .story { position:relative; text-align:left; padding:24px 0 30px; border-bottom:1px solid var(--line); min-width:0; }
 .story-meta { display:flex; justify-content:space-between; gap:12px; font-size:10px; color:var(--muted); } .story-meta>span:first-child { color:var(--accent); overflow:hidden; text-overflow:ellipsis; white-space:nowrap; }
 .story h4 { font-family:Georgia,'Times New Roman',serif; font-size:20px; line-height:1.35; letter-spacing:-.025em; margin:12px 0; display:-webkit-box; -webkit-line-clamp:3; line-clamp:3; -webkit-box-orient:vertical; overflow:hidden; transition:color 180ms; } .story:hover h4 { color:var(--accent); }
 .story p { font-size:12px; line-height:1.7; color:var(--muted); display:-webkit-box; -webkit-line-clamp:2; line-clamp:2; -webkit-box-orient:vertical; overflow:hidden; padding-right:20px; } .story-open { position:absolute; bottom:14px; right:0; font-size:19px; color:var(--accent); opacity:0; translate:-4px 4px; transition:opacity 180ms,translate 180ms; } .story:hover .story-open,.story:focus-visible .story-open { opacity:1; translate:0 0; }
 .source { display:flex; width:100%; text-align:left; align-items:center; gap:12px; padding:17px 0; border-bottom:1px solid var(--line); } .monogram { flex-shrink:0; display:grid; place-items:center; width:36px; height:36px; border:1px solid var(--line); border-radius:12px; font-family:Georgia,serif; font-size:18px; color:var(--accent); transition:background 160ms; } .source:hover .monogram { background:var(--selected); }
 .source-name { min-width:0; flex:1; } .source-name strong { display:block; font-size:12px; font-weight:500; overflow:hidden; white-space:nowrap; text-overflow:ellipsis; } .source-name>span { display:block; font-size:10px; color:var(--muted); margin-top:4px; overflow:hidden; white-space:nowrap; text-overflow:ellipsis; } .source-count { color:var(--muted); font-size:11px; font-variant-numeric:tabular-nums; }
 .source-add { display:flex; justify-content:space-between; align-items:center; width:100%; padding:16px 0; font-size:12px; color:var(--accent); }
 .library-note { display:flex; gap:12px; align-items:start; margin-top:30px; padding-top:24px; border-top:1px solid var(--line); color:var(--muted); } .library-note p { font-size:11px; } .library-note span { display:block; font-size:10px; line-height:1.6; margin-top:5px; }
 .list-empty { grid-column:1/-1; padding:30px 0; font-size:13px; color:var(--muted); } .source-empty,.search-note { padding:16px 0; color:var(--muted); font-size:11px; }
 .welcome { position:relative; overflow:hidden; min-height:370px; border:1px solid var(--line); padding:36px; border-radius:6px 30px 6px 6px; background:var(--surface); } .welcome h3 { position:relative; z-index:1; font-family:Georgia,serif; font-size:40px; line-height:1.15; letter-spacing:-.04em; margin:26px 0 18px; } .welcome p { position:relative; z-index:1; color:var(--muted); font-size:12px; line-height:1.8; } .primary { position:relative; z-index:1; margin-top:24px; padding:12px 18px; border-radius:8px; display:inline-flex; gap:30px; align-items:center; font-size:12px; font-weight:500; background:var(--accent); color:var(--on-accent); }
 .paper-stack { position:absolute; right:-20px; bottom:-50px; width:220px; height:260px; rotate:12deg; opacity:.7; pointer-events:none; } .paper-stack div { position:absolute; inset:0; border:1px solid var(--line); background:var(--canvas); border-radius:8px; rotate:-8deg; } .paper-stack div:nth-child(2) { rotate:0deg; translate:12px 0; } .paper-stack div:nth-child(3) { rotate:8deg; translate:24px 0; padding:28px; } .paper-stack span { font-size:32px; font-weight:600; letter-spacing:-.07em; color:var(--accent); } .paper-stack i { display:block; height:1px; background:var(--line); margin-top:24px; }
 @keyframes spin { to { transform:rotate(360deg); } }
 @container(max-width:900px) { .desk-grid { grid-template-columns:minmax(0,1fr) 230px; gap:24px; } .feature,.welcome { padding:28px; } .intro { align-items:start; } .library-count { display:none; } }
 @container(max-width:680px) { .desk-grid { grid-template-columns:1fr; } .sources { border-top:1px solid var(--line); padding-top:24px; } .feature { min-height:320px; } .story-grid { gap:20px; } .paper-stack { opacity:.3; } }
 @container(max-width:420px) { .story-grid { grid-template-columns:1fr; } .welcome h3 { font-size:32px; } .feature-top { flex-wrap:wrap; } }
 @media(prefers-reduced-motion:reduce) { .spinning { animation:none; } .feature,.read-link>span,.story h4,.story-open,.monogram { transition:none; } }
</style>
