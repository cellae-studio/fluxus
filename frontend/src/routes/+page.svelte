<script lang="ts">
 import { onMount, tick } from 'svelte';
 import { richArticle } from '#lib/reader/rich.js';
 import RichReader from '#lib/components/RichReader.svelte';
 import { enter } from '#lib/motion/enter.js';
 import { suggestedSources } from '#lib/data/sources.js';
 import SubscriptionTools from '#lib/components/SubscriptionTools.svelte';
 import CollectionsPanel from '#lib/components/CollectionsPanel.svelte';
 import ArticleNotebook from '#lib/components/ArticleNotebook.svelte';
 import type { Collection } from '../../bindings/fluxus/internal/services';
 import PaneDivider from '#lib/components/PaneDivider.svelte';
 import MediaLibrary from '#lib/components/MediaLibrary.svelte';
 import MediaPlayer from '#lib/components/MediaPlayer.svelte';
 import ReaderTools from '#lib/components/ReaderTools.svelte';
 import { readingPosition } from '#lib/reader/position.js';
 import { readerSession } from '#lib/reader/session.js';
 import CommandPalette from '#lib/components/CommandPalette.svelte';
 import Discover from '#lib/components/Discover.svelte';
 import Dashboard from '#lib/components/Dashboard.svelte';
 import ThemeSelect from '#lib/components/ThemeSelect.svelte';
 import SplashScreen from '#lib/components/SplashScreen.svelte';
 onMount(()=>{void reloadCollections().catch(cause=>error=String(cause));});
 let startupReady = $state(false);
 let splashFinished = $state(false);
 import { Events, Browser, Clipboard } from '@wailsio/runtime';
 import { DatabaseService } from '#lib/services/backend.js';
 import type { Feed, Article, ReaderStats, SavedView, DiscoveredSource } from '#lib/services/backend.js';
 import logo from '#lib/assets/fluxus.svg';
 let viewportWidth=$state(1000);
 let readerVisible=$state(true);
 let sourceWidth=$state(190),listWidth=$state(300),showSources=$state(true);
 function savePanes(){try{localStorage.setItem('fluxus-panes',JSON.stringify({sourceWidth,listWidth,showSources,readerVisible}));}catch{}}
 onMount(()=>{try{const panes=JSON.parse(localStorage.getItem('fluxus-panes')??'{}');if(Number.isFinite(panes.sourceWidth))sourceWidth=Math.max(160,Math.min(320,panes.sourceWidth));if(Number.isFinite(panes.listWidth))listWidth=Math.max(250,Math.min(480,panes.listWidth));if(typeof panes.showSources==='boolean')showSources=panes.showSources;if(typeof panes.readerVisible==='boolean')readerVisible=panes.readerVisible;}catch{}});
 let collections:Collection[]=$state([]),collectionId=$state(0),quotes:string[]=$state([]);
 function collectionContext(){const sequence=loadSequence,location=view,article=active?.id;return ()=>sequence===loadSequence&&location===view&&article===active?.id;}
 async function reloadCollections(current:()=>boolean=()=>true){const groups=(await DatabaseService.ListCollections(0))??[];if(!current())return;collections=groups;if(collectionId&&!collections.some(c=>c.id===collectionId))collectionId=0;}
 let libraryRevision=0;
 async function notebookChanged(current:()=>boolean=collectionContext()){
  const previous=collectionId;await reloadCollections(current);
  if(!current()||view!=='reader'||(!previous&&!collectionId))return;
  const revision=++libraryRevision;
  const items=await DatabaseService.LibraryCollection(selected,categoryFilter,libraryMode,searchQuery,0,deduplicate,contentKind,collectionId);
  if(current()&&revision===libraryRevision){articles=items??[];hasMore=articles.length===100;}
 }
 async function chooseCollection(id:number){collectionId=id;selected=0;categoryFilter=null;libraryMode='all';searchQuery='';await changeLibrary();}
 let contentKind=$state('all');
 let compact=$state(false);
 function saveLayout(){try{localStorage.setItem('fluxus-layout',JSON.stringify({kind:contentKind,compact}));}catch{}}
 async function selectContent(kind:string){contentKind=kind;if(kind!=='all')compact=false;saveLayout();await changeLibrary();}
 onMount(()=>{try{const layout=JSON.parse(localStorage.getItem('fluxus-layout')??'{}');if(['all','article','image','video','audio'].includes(layout.kind))contentKind=layout.kind;compact=layout.compact===true;}catch{}});
 let deduplicate=$state(true);
 let discoveredSources:DiscoveredSource[]=$state([]);
 onMount(()=>{try{deduplicate=localStorage.getItem('fluxus-deduplicate')!=='false';}catch{}});
 async function setDeduplicate(){try{localStorage.setItem('fluxus-deduplicate',String(deduplicate));}catch{};await changeLibrary();}
 async function applyView(spec:SavedView){libraryMode=spec.mode;searchQuery=spec.query;categoryFilter=spec.category;deduplicate=spec.deduplicate;contentKind=spec.kind||'all';collectionId=spec.collectionId||0;view='reader';await load(spec.feedId);}
 async function afterRestore(){++loadSequence;collectionId=0;quotes=[];readingQueue=[];selected=0;categoryFilter=null;libraryMode='all';contentKind='all';searchQuery='';active=null;await syncSubscriptions();}
 async function beforeRestore(){const drain=readerSession.suspend();++loadSequence;active=null;readingQueue=[];loadingContent=false;await drain;return ()=>readerSession.resume();}
 let readerSize = $state(17);
 let readerWidth = $state(760);
 let loadingContent = $state(false);
 let fullText = $state(true);
 function saveReader() { try { localStorage.setItem('fluxus-reader',JSON.stringify({size:readerSize,width:readerWidth})); } catch {} }
 onMount(() => { try {const stored=JSON.parse(localStorage.getItem('fluxus-reader') ?? '{}'); if([15,17,19,21].includes(stored.size)) readerSize=stored.size; if([600,760,920].includes(stored.width)) readerWidth=stored.width; } catch {} });
 async function loadFullText() {
  const session=readerSession.capture();
  if(!readerSession.current(session) || !active || loadingContent) return;
  if(active.contentText) { fullText=!fullText; return; }
  const article=active; loadingContent=true; error='';
  try {
   const markup=await DatabaseService.FetchArticlePage(article.id);
   if(!readerSession.current(session)) return;
   const content=richArticle(markup,article.url,true);
   await readerSession.write(session,()=>DatabaseService.SaveArticleRichContent(article.id,content.text,content.markup));
   if(!readerSession.current(session)) return;
   await patchArticle(article.id,{contentText:content.text,contentMarkup:content.markup}); if(active?.id===article.id) fullText=true;
  } catch(e) { if(readerSession.current(session)&&active?.id===article.id) error=String(e); } finally {if(readerSession.current(session)) loadingContent=false;}
 }
 let libraryMode = $state('all');
 let searchQuery = $state('');
 let refreshMinutes = $state(15);
 let paging = $state(false);
 let hasMore = $state(false);
 async function changeLibrary() { view='reader'; error=''; try { await load(); } catch(e){ error=String(e); } }
 async function nextPage() {
  if(paging) return;
  paging=true;
  const sequence=loadSequence, revision=libraryRevision, feed=selected, category=categoryFilter, mode=libraryMode, query=searchQuery, kind=contentKind, collection=collectionId, previousView=view;
  const current=()=>sequence===loadSequence && revision===libraryRevision && feed===selected && category===categoryFilter && mode===libraryMode && query===searchQuery && kind===contentKind && collection===collectionId && previousView===view;
  try {
   const more=(await DatabaseService.LibraryCollection(feed,category,mode,query,articles.length,deduplicate,kind,collection)) ?? [];
   if(current()) { articles=[...articles,...more]; hasMore=more.length===100; }
  } catch(e){if(current()) error=String(e);} finally{paging=false;}
 }
 async function setRead(article: Article, read: boolean) { const session=readerSession.capture();try { await readerSession.write(session,()=>DatabaseService.SetArticleRead(article.id,read)); if(readerSession.current(session)) await patchArticle(article.id,{isRead:read}); } catch(e){if(readerSession.current(session))error=String(e);} }
 async function setSaved(article: Article) { const session=readerSession.capture();try { const saved=!article.saved; await readerSession.write(session,()=>DatabaseService.SetArticleSaved(article.id,saved)); if(readerSession.current(session)) await patchArticle(article.id,{saved}); } catch(e){if(readerSession.current(session))error=String(e);} }
 async function patchArticle(id:number,patch:Partial<Article>) {
  const key=([active,...articles,...latest,...readingQueue].find(a=>a?.id===id))?.canonicalKey;
  const matches=(a:Article)=>a.id===id||!!key&&a.canonicalKey===key;
  articles=articles.map(a=>matches(a)?{...a,...patch}:a);latest=latest.map(a=>matches(a)?{...a,...patch}:a); if(active&&matches(active)) active={...active,...patch};
  readingQueue=readingQueue.map(a=>matches(a)?{...a,...patch}:a);
  if(libraryMode==='unread' || libraryMode==='saved') {
   articles=articles.filter(a=>libraryMode==='unread' ? !a.isRead : a.saved);
   // Restart filtered paging: membership changes move the database OFFSET.
   await load(selected,true);
  }
 }
 async function markRead() { const session=readerSession.capture();try { await readerSession.write(session,()=>collectionId?DatabaseService.MarkCollectionRead(collectionId):DatabaseService.MarkLibraryRead(selected,categoryFilter)); if(readerSession.current(session)) await load(); } catch(e){if(readerSession.current(session))error=String(e);} }
 onMount(() => {
  try { const stored=Number(localStorage.getItem('fluxus-refresh-minutes') ?? 15); if([0,5,15,30,60].includes(stored)) refreshMinutes=stored; } catch {}
  let last=Date.now();
  const timer=setInterval(()=> { if(refreshMinutes && !busy && feeds.length && Date.now()-last>=refreshMinutes*60000) { last=Date.now(); void refresh(feeds.filter(f=>!f.paused&&(!f.nextRetry||Number.isNaN(Date.parse(f.nextRetry))||Date.parse(f.nextRetry)<=Date.now()))); } },15000);
  return ()=>clearInterval(timer);
 });
 function saveRefresh() { try { localStorage.setItem('fluxus-refresh-minutes',String(refreshMinutes)); } catch {} }
 let categoryFilter: string | null = $state(null);
 let newCategory = $state('');
 let categoryDialog: HTMLDialogElement | undefined = $state();
 let editingFeed = $state(0);
 let editingCategory = $state('');
 let savingCategory = $state(false);
 let categoryError = $state('');
 async function filterCategory() { selected=0; error=''; try { await load(0); } catch(e) { error=String(e); } }
 function editCategories() { categoryError=''; editingFeed=feeds[0]?.id ?? 0; editingCategory=feeds[0]?.category ?? ''; editingTitle=feeds[0]?.title ?? ''; categoryDialog?.showModal(); }
 async function saveCategory() {
  savingCategory=true; categoryError='';
  try {
   await DatabaseService.UpdateFeedDetails(editingFeed,editingTitle,editingCategory);
   feeds=(await DatabaseService.ListFeeds()) ?? [];
   if(categoryFilter && !feeds.some(f => f.category === categoryFilter)) categoryFilter=null;
   await load(); categoryDialog?.close();
  } catch(e) { categoryError=String(e); } finally { savingCategory=false; }
 }
 let githubKind = $state('releases');
 let githubBranch = $state('main');
 let editingTitle = $state('');
 async function syncSubscriptions() {
  await reloadCollections();
  feeds=(await DatabaseService.ListFeeds()) ?? [];
  if(selected && !feeds.some(f=>f.id===selected)) selected=0;
  if(categoryFilter && !feeds.some(f=>f.category===categoryFilter)) categoryFilter=null;
  await load();
 }
 let sourceMode: 'suggested' | 'address' = $state('suggested');
 let addDialog: HTMLDialogElement | undefined = $state();
 function openAdd() { discoveredSources=[]; error = ''; newCategory=categoryFilter ?? ''; addDialog?.showModal(); }
 let feedInput: HTMLInputElement | undefined = $state();
 let feeds: Feed[] = $state([]);
 let articles: Article[] = $state([]);
 let view: 'dashboard' | 'reader' | 'discover' = $state('dashboard');
 let latest: Article[] = $state([]);
 let stats: ReaderStats = $state({ totalArticles: 0, feedCounts: [] });
 let selected = $state(0);
 let address = $state('');
 const githubAddress = $derived((/^(https?:\/\/)?github\.com\//i.test(address.trim()) || /^[A-Za-z0-9_-]+\/[A-Za-z0-9_.-]+$/.test(address.trim())) && !/\.atom(?:[?#]|$)/.test(address.trim()) && !address.trim().startsWith('r/'));
 let busy = $state(false);
 let error = $state('');
 let active: Article | null = $state(null);
 let readingQueue: Article[] = [];
 async function goHome() {
  const sequence=++loadSequence, scope=categoryFilter;
  view='dashboard';collectionId=0;active=null;quotes=[];readingQueue=[];error='';
  const current=()=>sequence===loadSequence&&scope===categoryFilter&&view==='dashboard';
  try{
   const [items,counts]=await Promise.all([scope===null?DatabaseService.ListArticles(0):DatabaseService.ListCategoryArticles(scope),DatabaseService.Stats()]);
   if(current()){latest=items??[];stats=counts;}
  }catch(cause){if(current())error=String(cause);}
 }
 function goDiscover(){++loadSequence;view='discover';active=null;readingQueue=[];error='';}
 async function followSource(url:string,category:string){
  if(busy)return;busy=true;
  try{
   await DatabaseService.AddFeedWithCategory(url,category);
   feeds=(await DatabaseService.ListFeeds())??[];
   const sequence=loadSequence, scope=categoryFilter;
   const [items,counts]=await Promise.all([scope===null?DatabaseService.ListArticles(0):DatabaseService.ListCategoryArticles(scope),DatabaseService.Stats()]);
   if(sequence===loadSequence&&scope===categoryFilter){latest=items??[];stats=counts;}
  }finally{busy=false;}
 }
 function backToList() { active=null; readingQueue=[]; }
 async function moveArticle(delta:number) {
  if(view==='discover')return;
  const queue=active && readingQueue.length?readingQueue:(view==='dashboard'?latest:articles);
  if(!queue.length)return;
  const current=active?queue.findIndex(a=>a.id===active?.id):-1;
  const index=current<0?0:Math.max(0,Math.min(queue.length-1,current+delta));
  readingQueue=queue;await openArticle(queue[index],true);
 }
 async function focusSearch(){view='reader';error='';try {await load();await tick();document.getElementById('library-search')?.focus();} catch(e){error=String(e);}}
 async function openMode(mode:string){libraryMode=mode;selected=0;await changeLibrary();}
 const commands=$derived.by(()=>[
  {id:'discover',label:'Discover feeds',run:goDiscover},
  {id:'home',label:'Go to Reading desk',run:goHome},
  {id:'library',label:'Open all articles',run:()=>openMode('all')},
  {id:'unread',label:'Unread articles',run:()=>openMode('unread')},
  {id:'history',label:'Reading history',run:()=>openMode('history')},
  {id:'tools',label:'Saved views, notifications, feed health, and backup',run:()=>document.getElementById('workspace-tools-trigger')?.click()},
  {id:'saved',label:'Read later list',run:()=>openMode('saved')},
  {id:'search',label:'Search library',shortcut:'/',run:focusSearch},
  {id:'next',label:'Next article',shortcut:'J',run:()=>moveArticle(1)},
  {id:'previous',label:'Previous article',shortcut:'K',run:()=>moveArticle(-1)},
  {id:'save',label:active?.saved?'Remove from Read later':'Save to Read later',shortcut:'S',disabled:!active,run:()=>active?setSaved(active):undefined},
  {id:'read',label:active?.isRead?'Mark article as unread':'Mark article as read',shortcut:'M',disabled:!active,run:()=>active?setRead(active,!active.isRead):undefined},
  {id:'add',label:'Add feed',disabled:busy,run:openAdd},
  {id:'refresh',label:'Refresh all feeds',disabled:busy,run:()=>refresh(feeds)}
 ]);
 onMount(()=>{
  const keydown=(event:KeyboardEvent)=>{
   const target=event.target as HTMLElement;
   if(event.defaultPrevented||event.repeat||event.metaKey||event.ctrlKey||event.altKey||document.querySelector('dialog[open]')||target.closest('input,textarea,select,[contenteditable=true]'))return;
   const key=event.key.toLowerCase();
   if(!['j','k','s','m','/'].includes(key))return;
   event.preventDefault();
   if(key==='j')void moveArticle(1);else if(key==='k')void moveArticle(-1);else if(key==='s'&&active)void setSaved(active);else if(key==='m'&&active)void setRead(active,!active.isRead);else if(key==='/')void focusSearch();
  };
  window.addEventListener('keydown',keydown);return()=>window.removeEventListener('keydown',keydown);
 });
 const categories = $derived([...new Set(feeds.map(f => f.category).filter(Boolean))].sort((a,b) => a.localeCompare(b,'en')));
 const visibleFeeds = $derived(categoryFilter === null ? feeds : feeds.filter(f => f.category === categoryFilter));
 const visibleStats = $derived({ totalArticles: (stats.feedCounts ?? []).filter(c => visibleFeeds.some(f => f.id === c.feedId)).reduce((total,c) => total+c.count,0), feedCounts: (stats.feedCounts ?? []).filter(c => visibleFeeds.some(f => f.id === c.feedId)) });
 const currentView=$derived.by(()=>({id:0,name:'',feedId:selected,category:categoryFilter,mode:libraryMode,query:searchQuery,deduplicate,kind:contentKind,collectionId}));
 let loadSequence = 0;
 async function load(id = selected, preserveArticle = false, preserveQueue = false) {
  const sequence=++loadSequence;
  selected = id; if(!preserveArticle) active = null;
  if(!preserveArticle && !preserveQueue) readingQueue=[];
  const [items, all, counts] = await Promise.all([DatabaseService.LibraryCollection(id,categoryFilter,libraryMode,searchQuery,0,deduplicate,contentKind,collectionId), categoryFilter === null ? DatabaseService.ListArticles(0) : DatabaseService.ListCategoryArticles(categoryFilter), DatabaseService.Stats()]);
  if(sequence!==loadSequence) return;
  articles = items ?? []; hasMore=articles.length===100; latest = all ?? []; stats = counts;
  readingQueue=readingQueue.map(a=>articles.find(item=>item.id===a.id) ?? latest.find(item=>item.id===a.id) ?? a);
  if(preserveArticle && active) active=articles.find(a=>a.id===active?.id) ?? latest.find(a=>a.id===active?.id) ?? active;
 }
 onMount(() => Events.On('reader:menu', async ({ data }) => {
  const id = Number(data.id);
  const article = [...articles, ...latest].find(item => item.id === id);
  const feed = feeds.find(item => item.id === id);
  try {
   switch (data.action) {
    case 'new-feed': openAdd(); break;
    case 'refresh-selected': await refresh(selected ? feeds.filter(f => f.id === selected) : feeds); break;
    case 'refresh-all': await refresh(feeds); break;
    case 'show-all': await choose(0); break;
    case 'back-to-list': view = 'reader'; backToList(); break;
    case 'open-article': if (article) await openArticle(article); break;
    case 'open-url': if (article?.url) await Browser.OpenURL(article.url); break;
    case 'copy-article': if (article?.url) await Clipboard.SetText(article.url); break;
    case 'refresh-feed': if (feed) await add(feed.url); break;
    case 'copy-feed': if (feed) await Clipboard.SetText(feed.url); break;
   }
  } catch (e) { error = String(e); }
 }));
 onMount(() => {
  let disposed = false;
  const timeout = setTimeout(() => {
   if (!disposed && !startupReady) {
    error = 'Initial data could not be loaded yet. Try reopening the app.';
    startupReady = true;
   }
  }, 8000);
  DatabaseService.ListFeeds().then(async result => {
   if (disposed) return;
   feeds = result ?? []; await load();
  }).catch(e => { if (!disposed) error = String(e); }).finally(() => {
   clearTimeout(timeout);
   if (!disposed) startupReady = true;
  });
  return () => { disposed = true; clearTimeout(timeout); };
 });
 async function add(url = address, categorized = false, resolved=false) {
  if (!url.trim() || busy) return;
  busy = true; error = '';
  try {
   if(categorized&&!resolved&&!(githubAddress&&url===address)){
    const candidates=(await DatabaseService.DiscoverSources(url))??[];
    if(candidates.length!==1){discoveredSources=candidates;return;}
    url=candidates[0].url;
   }
   const feed = categorized ? (githubAddress && url===address ? await DatabaseService.AddGitHubRepository(url,githubKind,githubBranch,newCategory) : await DatabaseService.AddFeedWithCategory(url,newCategory)) : await DatabaseService.AddFeed(url);
   feeds = (await DatabaseService.ListFeeds()) ?? []; address = ''; categoryFilter=null; view = 'reader'; await load(feed.id); addDialog?.close();
  } catch (e) { error = String(e); } finally { busy = false; }
 }
 async function refresh(sources: Feed[]) {
  if (busy) return;
  busy = true; error = '';
  const failures: string[] = [];
  const sequence=loadSequence, previousView=view, previousArticle=active?.id;
  const feed=selected, category=categoryFilter, mode=libraryMode, query=searchQuery;
  try {
   for (const feed of sources) {
    try { await DatabaseService.AddFeed(feed.url); }
    catch (e) { failures.push(`${feed.title}: ${String(e)}`); }
   }
   feeds = (await DatabaseService.ListFeeds()) ?? [];
   if(sequence===loadSequence && previousView===view && previousArticle===active?.id && feed===selected && category===categoryFilter && mode===libraryMode && query===searchQuery) await load(selected,true);
   try{await DatabaseService.FlushNotifications();}catch(e){failures.push('Notification: '+String(e));}
   error = failures.join('\n');
  } catch (e) { error = String(e); } finally { busy = false; }
 }
 async function choose(id: number) { collectionId=0; if(id) categoryFilter=null; view = 'reader'; error = ''; try { await load(id); } catch (e) { error = String(e); } }
 async function openArticle(article: Article, keepQueue=false) {
  const session=readerSession.capture();if(!readerSession.current(session))return;readerVisible=true;
  if(!keepQueue) readingQueue=[...(view==='dashboard'?latest:articles)];
  let opening=++loadSequence;const readerFeed=view==='reader'?selected:0;if(view==='dashboard'){collectionId=0;searchQuery='';libraryMode='all';contentKind='all';}view='reader';error='';active=null;quotes=[];selected=readerFeed;
  try{
   const current=await readerSession.write(session,()=>DatabaseService.OpenArticle(article.id));
   if(!current||!readerSession.current(session)||opening!==loadSequence)return;
   const pending=load(readerFeed,false,true);opening=loadSequence;await pending;
   if(readerSession.current(session)&&opening===loadSequence&&view==='reader'){active=current;readingQueue=readingQueue.map(a=>a.id===current.id?current:a);}
  }catch(e){if(readerSession.current(session)&&opening===loadSequence)error=String(e);}
 }
</script>

<svelte:window bind:innerWidth={viewportWidth}/>
<SplashScreen ready={startupReady} oncomplete={() => splashFinished = true} />
<div inert={!splashFinished} aria-busy={!startupReady}>
<main class="min-h-screen bg-canvas text-ink">
 <header class="app-header">
  <button class="brand-link" onclick={goHome} aria-label="Fluxus home"><img src={logo} alt="" width="32" height="32" /><span>fluxus</span></button>
  <nav aria-label="Primary navigation"><button class:current={view==='dashboard'} onclick={goHome}>Reading desk</button><button class:current={view==='reader'} onclick={() => choose(0)}>Library <span>{stats.totalArticles}</span></button><button class:current={view==='discover'} onclick={goDiscover}>Discover</button></nav>
  <div class="header-actions"><CommandPalette {commands} onerror={(cause)=>error=String(cause)} /><button class="new-source" aria-label="Add feed" onclick={openAdd}><span aria-hidden="true">＋</span> <span class="add-label">Add feed</span></button><ThemeSelect /></div>
 </header>
 <div class="app-body" class:reader-layout={view==='reader'} class:sources-hidden={!showSources} style={`--source-width:${sourceWidth}px;--list-width:${listWidth}px`}>
  {#if view==='reader'&&showSources}
  <aside class="reader-sidebar">
   <button class="overview-link" onclick={goHome}>← Reading desk</button>
   <h2>Feeds</h2>
   <button class="feed-nav" class:active-feed={selected===0} onclick={() => choose(0)}>All articles <span>{stats.totalArticles}</span></button>
   {#each feeds as feed (feed.id)}
    <button style={`--custom-contextmenu: feed; --custom-contextmenu-data: ${feed.id}`} class="feed-nav" class:active-feed={selected===feed.id} onclick={() => choose(feed.id)}><span class="truncate">{feed.title}<small class="block text-xs text-muted" title={feed.lastError || feed.lastChecked}>{feed.lastError ? 'Refresh error' : feed.lastChecked ? 'Checked: ' + new Date(feed.lastChecked).toLocaleTimeString('en-US',{hour:'2-digit',minute:'2-digit'}) : 'Not checked yet'}</small></span></button>
   {/each}
   <button class="overview-link" onclick={openAdd}>＋ Add feed</button>
   <CollectionsPanel {collections} selected={collectionId} locked={busy} onbusy={(value)=>busy=value} onchoose={chooseCollection} onchange={notebookChanged} context={collectionContext}/>
  </aside>
  <div class="source-divider"><PaneDivider bind:value={sourceWidth} min={160} max={Math.max(160,Math.min(320,viewportWidth-listWidth-410))} label="Resize feed sidebar" oncommit={savePanes}/></div>
  {/if}
  <section class="workspace">
   {#if view!=='discover'}<details class="workspace-options"><summary>Filter & organize</summary>
   <div class="category-toolbar">
    <label for="library-mode">Show</label><select id="library-mode" bind:value={libraryMode} onchange={changeLibrary}><option value="all">All articles</option><option value="unread">Unread</option><option value="saved">Read later</option><option value="history">History</option></select>
    <label for="auto-refresh">Refresh</label><select id="auto-refresh" bind:value={refreshMinutes} onchange={saveRefresh}><option value={0}>Manual</option><option value={5}>5 minutes</option><option value={15}>15 minutes</option><option value={30}>30 minutes</option><option value={60}>1 hour</option></select>
    <label>Collection<select bind:value={collectionId} onchange={changeLibrary}><option value={0}>All collections</option>{#each collections as collection}<option value={collection.id}>{collection.name}</option>{/each}</select></label>
    <label for="category-filter">Category</label>
    <select id="category-filter" bind:value={categoryFilter} onchange={filterCategory}>
     <option value={null}>All categories</option><option value="">Uncategorized</option>
     {#each categories as category}<option value={category}>{category}</option>{/each}
    </select>
    <button disabled={!feeds.length || busy} onclick={editCategories}>Edit feed</button>
    <label class="dedupe-control"><input type="checkbox" bind:checked={deduplicate} onchange={setDeduplicate}/> Merge duplicates</label>
    <ReaderTools {feeds} {currentView} locked={busy} onbusy={(value)=>busy=value} onsync={syncSubscriptions} onapply={applyView} {beforeRestore} onrestore={afterRestore} />
    <SubscriptionTools {feeds} onsync={syncSubscriptions} onbusy={(value)=>busy=value} locked={busy} />
   </div>
   </details>
   <div class="content-views" role="group" aria-label="Content view">{#if view==='reader'}<button aria-pressed={readerVisible} onclick={()=>{readerVisible=!readerVisible;savePanes();}}>Reader</button>{/if}{#if view==='reader'}<button aria-label="Toggle feed sidebar" aria-pressed={showSources} onclick={()=>{showSources=!showSources;savePanes();}}>☰</button>{/if}{#each [{id:'all',label:'All'},{id:'article',label:'Articles'},{id:'image',label:'Pictures'},{id:'video',label:'Videos'},{id:'audio',label:'Podcasts'}] as item}<button class:chosen={contentKind===item.id} aria-pressed={contentKind===item.id} onclick={()=>selectContent(item.id)}>{item.label}</button>{/each}<label><input type="checkbox" bind:checked={compact} onchange={saveLayout}/> Compact list</label></div>
   {/if}
   {#if error}<p role="alert" class="mb-5 rounded-lg border border-danger-line bg-danger-surface p-3 text-sm text-danger">{error}</p>{/if}
   {#key `${view}-${selected}`}
   <div class="view-stage" use:enter={splashFinished}>
   {#if view==='discover'}
    <Discover {feeds} {busy} onfollow={followSource}/>
   {:else if view==='dashboard'}
    <Dashboard feeds={visibleFeeds} articles={latest} stats={visibleStats} {busy} onfeed={choose} onarticle={(article)=>openArticle(article)} onadd={openAdd} onrefresh={() => refresh(feeds)} onall={() => choose(0)} />
   {:else}
   <div class="reader-split" class:reader-collapsed={!readerVisible}>
    <div class="library-pane">
   <form class="library-search" onsubmit={(event)=>{event.preventDefault(); changeLibrary();}}><input id="library-search" type="search" maxlength="500" bind:value={searchQuery} placeholder="Search library" aria-label="Search titles, summaries, and saved full text" /><button>Search</button></form>
   <div class="mb-6 flex items-center justify-between gap-4">
    <h2 class="text-xl font-semibold">{collections.find(c=>c.id===collectionId)?.name??feeds.find(f => f.id===selected)?.title ?? (categoryFilter === null ? 'All articles' : categoryFilter || 'Uncategorized')}</h2>
    {#if selected}<button class="rounded-lg border bg-surface px-3 py-2 text-sm disabled:opacity-50" disabled={busy} onclick={() => add(feeds.find(f => f.id===selected)?.url ?? '')}>Refresh</button>{/if}
   </div>
   {#if articles.length}
    <button class="mb-4 text-sm text-accent" onclick={markRead}>{collectionId?'Mark collection as read':selected ? 'Mark feed as read' : categoryFilter !== null ? 'Mark category as read' : 'Mark all as read'}</button>
    <MediaLibrary {articles} {feeds} kind={contentKind} compact={readerVisible?(contentKind==='all'||contentKind==='article'):compact} activeId={active?.id??0} onopen={(article)=>openArticle(article)} />
    {#if hasMore}<button class="mt-5 text-sm text-accent" disabled={paging} onclick={nextPage}>{paging ? 'Loading…' : 'Load more articles'}</button>{/if}
   {:else}<div class="rounded-xl border border-dashed border-line p-12 text-center"><h3 class="mb-2 font-medium">No articles yet</h3><p class="text-sm text-muted">Add an RSS or Atom feed URL to fetch articles.</p></div>   {/if}
    </div>
    {#if readerVisible}<div class="list-divider"><PaneDivider bind:value={listWidth} min={250} max={Math.max(250,Math.min(480,viewportWidth-(showSources?sourceWidth:0)-410))} label="Resize article list" oncommit={savePanes}/></div>
    <aside class="reader-pane" data-reader-scroll aria-label="Article reader">
     {#if active}{#key active.id}
    <details class="reader-preferences"><summary>Reading options</summary><div class="reader-settings"><button disabled={loadingContent} onclick={loadFullText}>{loadingContent ? 'Fetching article…' : active.contentText && fullText ? 'Show summary' : active.contentText ? 'Show full text' : 'Fetch full text'}</button><label>Font size <select bind:value={readerSize} onchange={saveReader}>{#each [15,17,19,21] as size}<option value={size}>{size}px</option>{/each}</select></label><label>Width <select bind:value={readerWidth} onchange={saveReader}>{#each [{value:600,label:'Narrow'},{value:760,label:'Medium'},{value:920,label:'Wide'}] as opt}<option value={opt.value}>{opt.label}</option>{/each}</select></label></div>
    </details>
    <div class="mb-4 flex flex-wrap gap-4 text-sm text-accent"><button onclick={() => active && setRead(active,!active.isRead)}>{active.isRead ? 'Mark as unread' : 'Mark as read'}</button><button onclick={() => active && setSaved(active)}>{active.saved ? 'Remove from Read later' : 'Read later'}</button></div>
    <article use:readingPosition={{id:active.id,progress:active.progress}} style={`--custom-contextmenu: article; --custom-contextmenu-data: ${active.id}; --reader-size:${readerSize}px; max-width:min(100%,${readerWidth}px)`} class="reading-article">
     <button class="mb-5 text-sm text-accent" onclick={backToList}>← Back to articles</button>
     <h3 class="mb-3 text-2xl font-semibold">{active.title}</h3>
     <p class="mb-5 text-xs text-muted">{active.author ? active.author+' · ' : ''}{active.published}{active.duration ? ' · '+active.duration : ''}</p>
     <MediaPlayer article={active} />
     <RichReader markup={fullText&&active.contentText?active.contentMarkup:active.summary} text={fullText?active.contentText:''} base={active.url} {quotes}/>
     {#if active.url}<a class="mt-6 inline-block text-sm font-medium text-accent underline" href={active.url} target="_blank" rel="noopener noreferrer">Read at source ↗</a>{/if}
     <ArticleNotebook catalog={collections} articleId={active.id} locked={busy} onbusy={(value)=>busy=value} onchange={notebookChanged} context={collectionContext} onquotes={(value)=>quotes=value}/>
    </article>
     {/key}{:else}<div class="reader-empty"><span aria-hidden="true">◫</span><h2>Select something to read</h2><p>Your list stays here while you read.<br />Use J and K to move between entries.</p></div>{/if}
    </aside>{/if}
   </div>
   {/if}
   </div>
   {/key}
  </section>
 </div>
</main>

</div>

<dialog bind:this={addDialog} class="add-dialog">
 <div class="dialog-heading"><h2>Add feed</h2><button type="button" onclick={() => addDialog?.close()} aria-label="Close dialog">×</button></div>
 <p>Pick a suggested feed or enter a site, feed, or GitHub repository URL.</p>
 <label for="new-category">Category (optional)</label>
 <input id="new-category" list="category-names" maxlength="80" bind:value={newCategory} placeholder="e.g. Tech" disabled={busy} />
 <div class="source-modes" role="group" aria-label="Add feed method">
  <button aria-pressed={sourceMode==='suggested'} onclick={() => sourceMode='suggested'}>Suggested feeds</button>
  <button aria-pressed={sourceMode==='address'} onclick={() => sourceMode='address'}>URL / GitHub</button>
 </div>
 {#if sourceMode==='suggested'}
  <div class="suggestions">
   {#each suggestedSources as suggestion (suggestion.url)}
    {@const exists = feeds.some(f => f.url.toLowerCase()===suggestion.url.toLowerCase())}
    <button class="suggestion" disabled={busy || exists} onclick={() => add(suggestion.url,true)} aria-label={`${suggestion.name}: ${exists ? 'Added' : 'Add feed'}`}>
     <span class="suggestion-mark" aria-hidden="true">{suggestion.mark}</span><span class="suggestion-name"><strong>{suggestion.name}</strong><span>{suggestion.description}</span></span><span class="suggestion-action">{exists ? 'Added' : busy ? '…' : '＋'}</span>
    </button>
   {/each}
  </div>
  {#if error}<p role="alert" class="text-danger">{error}</p>{/if}
 {:else}
 <form onsubmit={(event) => { event.preventDefault(); add(address,true); }}>
  <label for="feed-url">Site, RSS/Atom, YouTube, Medium, or GitHub URL</label>
  <input bind:this={feedInput} id="feed-url" oninput={()=>discoveredSources=[]} type="text" required bind:value={address} placeholder="https://example.com or owner/repo" autocomplete="off" spellcheck="false" disabled={busy} />
  {#if githubAddress}<div class="github-options"><label for="github-kind">GitHub tracking</label><select id="github-kind" bind:value={githubKind} disabled={busy}><option value="releases">Releases</option><option value="commits">Commits</option><option value="tags">Tags</option></select>{#if githubKind==='commits'}<label for="github-branch">Branch name</label><input id="github-branch" bind:value={githubBranch} placeholder="main" required disabled={busy} />{/if}</div>{/if}
  <p class="address-help">For GitHub, enter a repo such as <button type="button" onclick={() => address='wailsapp/wails'}>wailsapp/wails</button> to track releases, commits, or tags. Public repositories are supported.</p>
  {#if error}<p role="alert" class="text-danger">{error}</p>{/if}
  {#if discoveredSources.length}<fieldset class="discovered"><legend>Select a feed</legend>{#each discoveredSources as source}<button type="button" disabled={busy} onclick={()=>add(source.url,true,true)}>{source.title}<small>{source.url}</small></button>{/each}</fieldset>{/if}
  <button class="dialog-submit" disabled={busy}>{busy ? 'Fetching…' : 'Add feed'}</button>
 </form>
 {/if}
</dialog>

<datalist id="category-names">{#each categories as category}<option value={category}></option>{/each}</datalist>
<dialog bind:this={categoryDialog} class="add-dialog">
 <div class="dialog-heading"><h2>Edit feed</h2><button type="button" onclick={() => categoryDialog?.close()} aria-label="Close dialog">×</button></div>
 <p>Choose a category or type a new name. Leave blank to mark the feed as uncategorized.</p>
 <form onsubmit={(event) => { event.preventDefault(); saveCategory(); }}>
  <label for="editing-feed">Feed</label>
  <select id="editing-feed" bind:value={editingFeed} disabled={savingCategory} onchange={() => { const feed=feeds.find(f=>f.id===editingFeed); editingCategory=feed?.category ?? ''; editingTitle=feed?.title ?? ''; }}>
   {#each feeds as feed (feed.id)}<option value={feed.id}>{feed.title}</option>{/each}
  </select>
  <label for="editing-title">Display title</label><input id="editing-title" maxlength="160" bind:value={editingTitle} disabled={savingCategory} placeholder="Leave blank to use the feed's own title" />
  <label for="editing-category">Category</label><input id="editing-category" maxlength="80" list="category-names" bind:value={editingCategory} disabled={savingCategory} />
  {#if categoryError}<p role="alert" class="text-danger">{categoryError}</p>{/if}
  <button class="dialog-submit" disabled={savingCategory || !editingFeed}>{savingCategory ? 'Saving…' : 'Save'}</button>
 </form>
</dialog>

<style>
 .workspace-options{margin-bottom:18px;}.workspace-options>summary{font-size:11px;color:var(--muted);cursor:pointer;padding:5px 0;}.workspace-options .category-toolbar{padding:16px 0;border-bottom:1px solid var(--line);margin-bottom:8px;}
 .source-divider{height:100%;}.reader-layout .workspace{padding:18px 20px 0;display:flex;flex-direction:column;min-height:0;}.reader-layout .content-views{margin-bottom:14px;gap:1px;}.reader-layout .content-views button{padding:7px 9px;font-size:11px;}.reader-layout .content-views label{display:none;}
 .reader-layout .view-stage{flex:1;min-height:0;}.reader-split.reader-collapsed{grid-template-columns:minmax(0,1fr);}.reader-split{height:100%;min-height:0;display:grid;grid-template-columns:var(--list-width) 6px minmax(0,1fr);}.library-pane{overflow:auto;min-width:0;padding:4px 16px 30px 0;}.library-pane .library-search{gap:8px;}.library-pane h2{font-size:15px;}.reader-pane{overflow:auto;min-width:0;padding:4px 18px 30px;scrollbar-gutter:stable;}.reader-empty{display:grid;place-content:center;text-align:center;min-height:300px;height:80%;color:var(--muted);}.reader-empty>span{font-size:36px;color:var(--accent);opacity:.4;margin-bottom:18px;}.reader-empty h2{font-size:16px;font-weight:500;color:var(--ink);}.reader-empty p{font-size:12px;line-height:1.8;margin-top:12px;}.reader-preferences{margin-bottom:14px;font-size:11px;color:var(--muted);}.reader-preferences summary{cursor:pointer;}.reader-preferences .reader-settings{margin:14px 0;gap:12px;}.reader-pane .reading-article{border:0;padding:0;background:transparent;}.reader-pane .reading-article h3{font-size:clamp(24px,2.7vw,36px);}

 .content-views{display:flex;align-items:center;gap:8px;flex-wrap:wrap;margin:0 0 26px;padding-bottom:16px;border-bottom:1px solid var(--line);}.content-views button{font-size:12px;padding:8px 14px;border-radius:8px;color:var(--muted);}.content-views button.chosen{background:var(--selected);color:var(--accent);}.content-views label{display:flex;gap:8px;align-items:center;margin-left:auto;font-size:11px;color:var(--muted);}.content-views input{border-radius:4px;background:var(--surface);color:var(--accent);border-color:var(--line);}

 .discovered{margin-top:18px;border:1px solid var(--line);border-radius:8px;padding:12px;}.discovered legend{font-size:12px;color:var(--muted);}.discovered button{display:block;text-align:left;width:100%;padding:10px;font-size:12px;color:var(--accent);}.discovered small{display:block;color:var(--muted);font-size:10px;overflow-wrap:anywhere;margin-top:5px;}.dedupe-control{display:flex;gap:7px;align-items:center;}.dedupe-control input{border-radius:4px;background:var(--surface);color:var(--accent);border-color:var(--line);}

 .github-options { margin:18px 0; } .github-options select { margin-bottom:10px; } #editing-title { margin-bottom:18px; }
 .library-search { display:flex; gap:12px; margin-bottom:24px; } .library-search input { flex:1; min-width:0; border:1px solid var(--line); background:var(--surface); color:var(--ink); border-radius:8px; padding:10px 12px; font-size:13px; } .library-search button { color:var(--accent); font-size:13px; }
 .reader-settings { display:flex; gap:18px; align-items:center; flex-wrap:wrap; margin-bottom:20px; color:var(--muted); font-size:12px; } .reader-settings button { color:var(--accent); } .reader-settings select { margin-left:8px; padding:5px 25px 5px 8px; background:var(--surface); color:var(--ink); border:1px solid var(--line); border-radius:6px; font-size:12px; }

 .category-toolbar { display:flex; gap:12px; align-items:center; flex-wrap:wrap; margin-bottom:24px; font-size:12px; color:var(--muted); }
 .category-toolbar select,.add-dialog select { background:var(--surface); color:var(--ink); border:1px solid var(--line); border-radius:8px; padding:8px 30px 8px 12px; font-size:12px; max-width:100%; }
 .category-toolbar button { margin-left:auto; color:var(--accent); } .category-toolbar button:disabled { opacity:.4; }
 .add-dialog select { width:100%; margin-bottom:18px; }
 .source-modes { margin-top:20px !important; }

 .source-modes { display:flex; gap:4px; padding:4px; border:1px solid var(--line); background:var(--canvas); border-radius:10px; margin:0 0 20px; }
 .source-modes button { flex:1; padding:8px; font-size:12px; border-radius:7px; color:var(--muted); }
 .source-modes button[aria-pressed='true'] { background:var(--surface); color:var(--ink); box-shadow:0 1px 4px var(--shadow); }
 .suggestion { display:flex; align-items:center; width:100%; gap:12px; padding:14px 4px; border-bottom:1px solid var(--line); text-align:left; }
 .suggestion:last-child { border:0; } .suggestion:hover:not(:disabled) { background:var(--hover); } .suggestion:disabled { opacity:.5; }
 .suggestion-mark { display:grid; place-items:center; width:36px; height:36px; border-radius:10px; background:var(--selected); color:var(--accent); font-size:12px; font-weight:600; }
 .suggestion-name { flex:1; min-width:0; } .suggestion-name strong { display:block; font-size:13px; font-weight:500; } .suggestion-name>span { display:block; font-size:11px; color:var(--muted); margin-top:4px; }
 .suggestion-action { font-size:12px; color:var(--accent); }
 .add-dialog { max-height:calc(100dvh - 40px); overflow:auto; }
 .address-help button { color:var(--accent); text-decoration:underline; }

 .reading-article { max-width:760px; margin:auto; padding:36px; border:1px solid var(--line); border-radius:6px 24px 6px 6px; background:var(--surface); }
 .reading-article h3 { font-family:Georgia,'Times New Roman',serif; font-size:clamp(28px,3vw,40px); line-height:1.2; font-weight:400; letter-spacing:-.035em; }
 @media(max-width:640px) { .reading-article { padding:24px; } }

 .app-header { display:flex; align-items:center; gap:48px; padding:46px 40px 18px; border-bottom:1px solid var(--line); }
 .brand-link { display:flex; align-items:center; gap:10px; } .brand-link img { border-radius:9px; } .brand-link>span { font-size:25px; letter-spacing:-.065em; font-weight:600; }
 nav { display:flex; gap:28px; align-self:stretch; align-items:center; } nav button { position:relative; font-size:12px; color:var(--muted); padding:8px 0; } nav button.current { color:var(--ink); } nav button.current::after { content:''; position:absolute; height:2px; bottom:-19px; background:var(--accent); left:0; right:0; } nav button>span { margin-left:6px; padding:2px 5px; background:var(--selected); border-radius:4px; font-size:10px; }
 .header-actions { margin-left:auto; display:flex; align-items:center; gap:22px; } .new-source { display:flex; align-items:center; gap:7px; font-size:12px; white-space:nowrap; } .new-source>span:first-child { font-size:20px; color:var(--accent); }
 .app-body { max-width:1440px; margin:auto; } .workspace { min-width:0; padding:36px 40px 60px; } .reader-layout { display:grid; grid-template-columns:220px minmax(0,1fr); }
 .reader-sidebar { padding:30px 20px; border-right:1px solid var(--line); min-height:calc(100vh - 100px); } .reader-sidebar h2 { font-size:10px; color:var(--muted); letter-spacing:.12em; text-transform:uppercase; margin:26px 10px 14px; }
 .overview-link { padding:10px; font-size:12px; color:var(--accent); } .feed-nav { display:flex; justify-content:space-between; gap:10px; width:100%; padding:10px; border-radius:8px; font-size:12px; text-align:left; } .feed-nav>span:last-child { color:var(--muted); } .feed-nav:hover { background:var(--hover); } .active-feed { background:var(--selected); }
 .add-dialog { width:min(460px,calc(100vw - 32px)); margin:auto; padding:28px; border:1px solid var(--line); border-radius:18px; background:var(--surface); color:var(--ink); box-shadow:0 24px 80px #0003; } .add-dialog::backdrop { background:#101b2b80; backdrop-filter:blur(6px); } .dialog-heading { display:flex; justify-content:space-between; align-items:center; } .dialog-heading h2 { font-size:20px; letter-spacing:-.03em; font-weight:500; } .dialog-heading button { font-size:24px; color:var(--muted); padding:0 4px; } .add-dialog p { font-size:12px; line-height:1.7; color:var(--muted); margin:12px 0 24px; } .add-dialog label { display:block; font-size:12px; margin-bottom:8px; } .add-dialog input { width:100%; padding:12px; border:1px solid var(--line); background:var(--canvas); color:var(--ink); border-radius:8px; font-size:13px; } .dialog-submit { width:100%; padding:12px; margin-top:20px; background:var(--accent); color:var(--on-accent); border-radius:8px; font-size:13px; font-weight:500; } .dialog-submit:disabled { opacity:.5; } .add-dialog p.text-danger { color:var(--danger); }
 @media(max-width:900px) { .app-header { gap:28px; padding-left:24px; padding-right:24px; } .header-actions { gap:14px; } .workspace { padding:28px 24px 48px; } .add-label { display:none; } }
 @media(max-width:640px) { .app-header { flex-wrap:wrap; gap:18px; padding:42px 20px 16px; } nav { order:3; width:100%; gap:24px; } nav button.current::after { bottom:-17px; } .header-actions { gap:10px; } .reader-layout { grid-template-columns:1fr; } .reader-sidebar { min-height:0; border-right:0; border-bottom:1px solid var(--line); } .workspace { padding:24px 20px 40px; } }

 @media(min-width:961px){.app-body.reader-layout{grid-template-columns:var(--source-width) 6px minmax(0,1fr);height:calc(100dvh - 103px);max-width:none;}.reader-layout.sources-hidden{grid-template-columns:minmax(0,1fr);}.reader-sidebar{overflow:auto;min-height:0;height:100%;padding:20px 14px;}.app-header{padding-top:42px;}}
 @media(max-width:960px){.reader-layout{display:flex;flex-direction:column;height:calc(100dvh - 103px);}.reader-layout .reader-sidebar{display:block;height:auto;max-height:160px;min-height:0;overflow:auto;border-bottom:1px solid var(--line);padding:12px 20px;}.source-divider{display:none;}.reader-layout .workspace{flex:1;min-height:0;}.reader-split{grid-template-columns:minmax(230px,40%) 6px minmax(0,1fr);}.list-divider{visibility:hidden;}}
 @media(max-width:640px){.reader-layout{height:auto;}.reader-split{display:block;}.list-divider{display:none;}.reader-pane{padding:20px 0;overflow:visible;}.reader-split:has(.reading-article) .library-pane{display:none;}.reader-split:not(:has(.reading-article)) .reader-pane{display:none;}.library-pane{padding-right:0;}}
</style>
