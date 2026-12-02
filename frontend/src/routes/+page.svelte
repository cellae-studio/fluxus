<script lang="ts">
 import { onMount } from 'svelte';
 import { Events, Browser, Clipboard } from '@wailsio/runtime';
 import { DatabaseService } from '#lib/services/backend.js';
 import type { Feed, Article } from '#lib/services/backend.js';
 import logo from '#lib/assets/fluxus.svg';
 let feedInput: HTMLInputElement | undefined = $state();
 let feeds: Feed[] = $state([]);
 let articles: Article[] = $state([]);
 let selected = $state(0);
 let address = $state('');
 let busy = $state(false);
 let error = $state('');
 let active: Article | null = $state(null);
 async function load(id = selected) {
  selected = id; active = null;
  articles = (await DatabaseService.ListArticles(id)) ?? [];
 }
 onMount(() => Events.On('reader:menu', async ({ data }) => {
  const id = Number(data.id);
  const article = articles.find(item => item.id === id);
  const feed = feeds.find(item => item.id === id);
  try {
   switch (data.action) {
    case 'new-feed': feedInput?.focus(); break;
    case 'refresh-selected': await refresh(selected ? feeds.filter(f => f.id === selected) : feeds); break;
    case 'refresh-all': await refresh(feeds); break;
    case 'show-all': await choose(0); break;
    case 'back-to-list': active = null; break;
    case 'open-article': if (article) active = article; break;
    case 'open-url': if (article?.url) await Browser.OpenURL(article.url); break;
    case 'copy-article': if (article?.url) await Clipboard.SetText(article.url); break;
    case 'refresh-feed': if (feed) await add(feed.url); break;
    case 'copy-feed': if (feed) await Clipboard.SetText(feed.url); break;
   }
  } catch (e) { error = String(e); }
 }));
 onMount(() => { DatabaseService.ListFeeds().then(async result => { feeds = result ?? []; await load(); }).catch(e => error = String(e)); });
 async function add(url = address) {
  if (!url.trim() || busy) return;
  busy = true; error = '';
  try {
   const feed = await DatabaseService.AddFeed(url);
   feeds = (await DatabaseService.ListFeeds()) ?? []; address = ''; await load(feed.id);
  } catch (e) { error = String(e); } finally { busy = false; }
 }
 async function refresh(sources: Feed[]) {
  if (busy) return;
  busy = true; error = '';
  const failures: string[] = [];
  try {
   for (const feed of sources) {
    try { await DatabaseService.AddFeed(feed.url); }
    catch (e) { failures.push(`${feed.title}: ${String(e)}`); }
   }
   feeds = (await DatabaseService.ListFeeds()) ?? [];
   await load();
   error = failures.join('\n');
  } catch (e) { error = String(e); } finally { busy = false; }
 }
 async function choose(id: number) { error = ''; try { await load(id); } catch (e) { error = String(e); } }
</script>

<main class="min-h-screen bg-stone-50 text-slate-800">
 <header class="flex items-center gap-3 border-b bg-white px-7 pt-12 pb-5">
  <img src={logo} alt="" class="size-10 rounded-xl" />
  <div><h1 class="text-xl font-semibold tracking-tight">fluxus</h1><p class="text-xs text-slate-500">Okumaya yer aç.</p></div>
 </header>
 <div class="grid md:grid-cols-[240px_1fr]">
  <aside class="border-r bg-white p-5 md:min-h-[calc(100vh-125px)]">
   <h2 class="mb-4 text-xs font-semibold uppercase tracking-widest text-slate-400">Kaynaklar</h2>
   <button class="mb-2 w-full rounded-lg px-3 py-2 text-left hover:bg-stone-100" class:bg-stone-100={selected===0} onclick={() => choose(0)}>Tüm haberler</button>
   {#each feeds as feed (feed.id)}
    <button style={`--custom-contextmenu: feed; --custom-contextmenu-data: ${feed.id}`} class="mb-1 w-full truncate rounded-lg px-3 py-2 text-left text-sm hover:bg-stone-100" class:bg-stone-100={selected===feed.id} onclick={() => choose(feed.id)}>{feed.title}</button>
   {/each}
   <form class="mt-6 border-t pt-5" onsubmit={(event) => { event.preventDefault(); add(); }}>
    <label for="feed-url" class="mb-2 block text-sm font-medium">RSS / Atom adresi</label>
    <input bind:this={feedInput} id="feed-url" type="url" required bind:value={address} placeholder="https://…/feed.xml" class="w-full rounded-lg border border-stone-300 bg-white px-3 py-2 text-sm" disabled={busy} />
    <button class="mt-2 w-full rounded-lg bg-[#355f8d] px-4 py-2 text-sm font-medium text-white disabled:opacity-50" disabled={busy}>{busy ? 'İndiriliyor…' : 'Kaynak ekle'}</button>
   </form>
  </aside>
  <section class="min-w-0 p-6 md:p-8">
   {#if error}<p role="alert" class="mb-5 rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-800">{error}</p>{/if}
   <div class="mb-6 flex items-center justify-between gap-4">
    <h2 class="text-xl font-semibold">{feeds.find(f => f.id===selected)?.title ?? 'Tüm haberler'}</h2>
    {#if selected}<button class="rounded-lg border bg-white px-3 py-2 text-sm disabled:opacity-50" disabled={busy} onclick={() => add(feeds.find(f => f.id===selected)?.url ?? '')}>Yenile</button>{/if}
   </div>
   {#if active}
    <article style={`--custom-contextmenu: article; --custom-contextmenu-data: ${active.id}`} class="mx-auto max-w-3xl rounded-xl border bg-white p-6">
     <button class="mb-5 text-sm text-[#355f8d]" onclick={() => active=null}>← Haberlere dön</button>
     <h3 class="mb-3 text-2xl font-semibold">{active.title}</h3>
     <p class="mb-5 text-xs text-slate-500">{active.published}</p>
     <p class="whitespace-pre-wrap break-words leading-relaxed text-slate-600">{active.summary.replace(/<[^>]*>/g, ' ').trim() || 'Bu haber için özet bulunmuyor.'}</p>
     {#if active.url}<a class="mt-6 inline-block text-sm font-medium text-[#355f8d] underline" href={active.url} target="_blank" rel="noopener noreferrer">Kaynağında oku ↗</a>{/if}
    </article>
   {:else if articles.length}
    <div class="space-y-3">{#each articles as article (article.id)}
     <button style={`--custom-contextmenu: article; --custom-contextmenu-data: ${article.id}`} class="block w-full rounded-xl border border-stone-200 bg-white p-5 text-left transition hover:border-slate-400" onclick={() => active=article}>
      <p class="mb-2 text-xs text-slate-400">{feeds.find(f => f.id===article.feedId)?.title} · {article.published}</p>
      <h3 class="font-semibold leading-snug">{article.title}</h3>
     </button>
    {/each}</div>
   {:else}<div class="rounded-xl border border-dashed border-stone-300 p-12 text-center"><h3 class="mb-2 font-medium">Henüz haber yok</h3><p class="text-sm text-slate-500">Bir RSS veya Atom adresi ekleyerek okumaya başlayın.</p></div>{/if}
  </section>
 </div>
</main>
