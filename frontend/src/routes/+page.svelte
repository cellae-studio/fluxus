<script lang="ts">
 import UpdateTools from '#lib/components/UpdateTools.svelte';
 import OfflineCleanupTools from '#lib/components/OfflineCleanupTools.svelte';
 import SiteWatchTools from '#lib/components/SiteWatchTools.svelte';
 import QuietHoursTools from '#lib/components/QuietHoursTools.svelte';
 import PDFTools from '#lib/components/PDFTools.svelte';
 import AuthorTools from '#lib/components/AuthorTools.svelte';
 import ReminderTools from '#lib/components/ReminderTools.svelte';
 import SourceInsights from '#lib/components/SourceInsights.svelte';
 import ResearchTools from '#lib/components/ResearchTools.svelte';
 import NewsletterTools from '#lib/components/NewsletterTools.svelte';
 import ReadAloud from '#lib/components/ReadAloud.svelte';
 import TopicTimeline from '#lib/components/TopicTimeline.svelte';
 import DailyBrief from '#lib/components/DailyBrief.svelte';
 import RevisionTools from '#lib/components/RevisionTools.svelte';
 import BrowserTools from '#lib/components/BrowserTools.svelte';
 import TranslationTools from '#lib/components/TranslationTools.svelte';
 import TopicTools from '#lib/components/TopicTools.svelte';
 import Coverage from '#lib/components/Coverage.svelte';
 import TranscriptTools from '#lib/components/TranscriptTools.svelte';
 import PodcastPlayer from '#lib/components/PodcastPlayer.svelte';
 import ExportTools from '#lib/components/ExportTools.svelte';
 import { onMount, tick } from 'svelte';
 import SyncTools from '#lib/components/SyncTools.svelte';
 import OfflineTools from '#lib/components/OfflineTools.svelte';
 import ReadingQueue from '#lib/components/ReadingQueue.svelte';
 import AutomationTools from '#lib/components/AutomationTools.svelte';
 import Icon from '#lib/components/Icon.svelte';
 import SourceAvatar from '#lib/components/SourceAvatar.svelte';
 import { shortDate } from '#lib/reader/presentation.js';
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
 import { mobileNavigation } from '#lib/components/mobileNavigation.js';
 import Discover from '#lib/components/Discover.svelte';
 import Dashboard from '#lib/components/Dashboard.svelte';
 import ThemeSelect from '#lib/components/ThemeSelect.svelte';
 import SplashScreen from '#lib/components/SplashScreen.svelte';
 onMount(()=>{void reloadCollections().catch(cause=>error=String(cause));});
 let browserUpdatePending=$state(false);
 onMount(()=>Events.On('reader:browser-update',()=>browserUpdatePending=true));
 $effect(()=>{if(browserUpdatePending&&!busy){browserUpdatePending=false;void reloadBrowserUpdate();}});
 async function reloadBrowserUpdate(){const token=readerSession.capture(),sequence=loadSequence;try{const sources=await DatabaseService.ListFeeds();if(!readerSession.current(token)||sequence!==loadSequence)return;feeds=sources??[];await load(selected,true,true);}catch(cause){if(readerSession.current(token))error=String(cause);}}
 let startupReady = $state(false);
 let splashFinished = $state(false);
 import { Events, Browser, Clipboard } from '@wailsio/runtime';
 import { DatabaseService } from '#lib/services/backend.js';
 import type { Feed, Article, ReaderStats, SavedView, DiscoveredSource } from '#lib/services/backend.js';
 import logo from '#lib/assets/fluxus.svg';
 let toolsMenu:HTMLDetailsElement|undefined=$state();

 function openSecondaryTool(id:string){if(toolsMenu){toolsMenu.open=false;toolsMenu.querySelector('summary')?.focus();}document.getElementById(id)?.click();}
 let viewportWidth=$state(1000);
 let mobileNavOpen=$state(false),filtersOpen=$state(false);
 const mobileNavActive=$derived(mobileNavOpen&&viewportWidth<=760);
 async function openPalette(){mobileNavOpen=false;await tick();document.getElementById('global-command-palette-trigger')?.click();}
 async function openReadingQueue(){mobileNavOpen=false;await tick();document.getElementById('reading-queue-trigger')?.click();}
 function toggleSidebar(){if(viewportWidth<=760)mobileNavOpen=!mobileNavOpen;else{showSources=!showSources;savePanes();}}
 $effect(()=>{if(viewportWidth>760){mobileNavOpen=false;sourceWidth=Math.max(180,Math.min(280,sourceWidth));listWidth=Math.max(250,Math.min(460,viewportWidth-(showSources?sourceWidth+6:54)-330,listWidth));}});
 let readerVisible=$state(true);
 let sourceWidth=$state(220),listWidth=$state(310),showSources=$state(true);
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
 async function chooseCollection(id:number){mobileNavOpen=false;collectionId=id;selected=0;categoryFilter=null;libraryMode='all';searchQuery='';await changeLibrary();}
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
 async function prepareUpdateRestart(){window.dispatchEvent(new Event('fluxus:podcast-stop'));window.dispatchEvent(new Event('fluxus:tts-stop'));await readerSession.suspend();return()=>readerSession.resume();}
 async function afterRestore(){++loadSequence;collectionId=0;quotes=[];readingQueue=[];selected=0;categoryFilter=null;libraryMode='all';contentKind='all';searchQuery='';active=null;await syncSubscriptions();}
 async function beforeRestore(){window.dispatchEvent(new Event('fluxus:library-reset'));const drain=readerSession.suspend();++loadSequence;active=null;readingQueue=[];loadingContent=false;await drain;return ()=>readerSession.resume();}
 async function syncOfflineContent(){
  if(!active)return;
  const id=active.id,session=readerSession.capture(),sequence=loadSequence,location=view;
  const current=()=>readerSession.current(session)&&sequence===loadSequence&&location===view&&active?.id===id;
  if(!current())return;
  try{
   const stored=await DatabaseService.Article(id);if(!current()||!active)return;
   const content={contentText:stored.contentText,contentMarkup:stored.contentMarkup};
   const update=(article:Article)=>article.id===id||!!stored.canonicalKey&&article.canonicalKey===stored.canonicalKey?{...article,...content}:article;
   active={...active,...content};articles=articles.map(update);latest=latest.map(update);readingQueue=readingQueue.map(update);
  }catch(cause){if(current())error=String(cause);}
 }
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
 let backgroundWatchRefresh=0;
 async function syncWatchedUpdates(sourceCurrent:()=>boolean){
  const request=++backgroundWatchRefresh,session=readerSession.capture(),sequence=loadSequence,revision=libraryRevision,navigation=collectionContext();
  const feed=selected,category=categoryFilter,mode=libraryMode,query=searchQuery,kind=contentKind,collection=collectionId,dedupe=deduplicate;
  const current=()=>sourceCurrent()&&readerSession.current(session)&&navigation()&&sequence===loadSequence&&revision===libraryRevision&&request===backgroundWatchRefresh;
  if(!current())return;
  try{
   const [sources,groups,items,recent,counts]=await Promise.all([
    DatabaseService.ListFeeds(),DatabaseService.ListCollections(0),
    DatabaseService.LibraryCollection(feed,category,mode,query,0,dedupe,kind,collection),
    category===null?DatabaseService.ListArticles(0):DatabaseService.ListCategoryArticles(category),DatabaseService.Stats()
   ]);
   if(!current())return;
   ++libraryRevision;feeds=sources??[];collections=groups??[];articles=items??[];latest=recent??[];stats=counts;hasMore=articles.length===100;
  }catch(cause){if(current())error=String(cause);}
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
  mobileNavOpen=false;categoryFilter=null;
  const sequence=++loadSequence, scope=categoryFilter;
  view='dashboard';collectionId=0;active=null;quotes=[];readingQueue=[];error='';
  const current=()=>sequence===loadSequence&&scope===categoryFilter&&view==='dashboard';
  try{
   const [items,counts]=await Promise.all([scope===null?DatabaseService.ListArticles(0):DatabaseService.ListCategoryArticles(scope),DatabaseService.Stats()]);
   if(current()){latest=items??[];stats=counts;}
  }catch(cause){if(current())error=String(cause);}
 }
 function goDiscover(){mobileNavOpen=false;++loadSequence;view='discover';active=null;readingQueue=[];error='';}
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
 async function openMode(mode:string){mobileNavOpen=false;libraryMode=mode;selected=0;categoryFilter=null;collectionId=0;searchQuery='';contentKind='all';await changeLibrary();}
 const secondaryTools=$derived([
  {id:'update-tools-trigger',label:'App updates',icon:'refresh',disabled:busy},
  {id:'offline-cleanup-trigger',label:'Storage cleanup',icon:'inbox',disabled:busy},
  {id:'site-watch-trigger',label:'Watch web pages',icon:'monitor',disabled:busy},
  {id:'quiet-hours-trigger',label:'Notification quiet hours',icon:'clock',disabled:busy},
  {id:'pdf-tools-trigger',label:'PDF library',icon:'article',disabled:busy},
  {id:'author-tools-trigger',label:'Follow authors',icon:'article',disabled:busy},
  {id:'reading-reminders-trigger',label:'Reading reminders',icon:'clock',disabled:busy},
  {id:'source-insights-trigger',label:'Source insights',icon:'grid',disabled:busy},
  {id:'research-tools-trigger',label:'Research files',icon:'folder',disabled:busy},
  {id:'newsletter-tools-trigger',label:'Newsletter inbox',icon:'inbox',disabled:busy},
  {id:'read-aloud-trigger',label:'Listen to article',icon:'volume',disabled:busy||!active},
  {id:'topic-timeline-trigger',label:'Topic timeline',icon:'clock',disabled:busy},
  {id:'topic-tools-trigger',label:'Follow topics',icon:'compass',disabled:busy},
  {id:'translation-tools-trigger',label:'Translate article',icon:'article',disabled:busy||!active},
  {id:'browser-tools-trigger',label:'Browser connection',icon:'monitor',disabled:busy},
  {id:'export-tools-trigger',label:'Export Markdown',icon:'external',disabled:busy},
  {id:'sync-tools-trigger',label:'Device synchronization',icon:'refresh',disabled:busy},
  {id:'offline-tools-trigger',label:'Offline downloads',icon:'inbox',disabled:busy},
  {id:'automation-tools-trigger',label:'Automation rules',icon:'bolt',disabled:busy},
  {id:'subscription-tools-trigger',label:'Manage sources',icon:'rss',disabled:busy},
  {id:'workspace-tools-trigger',label:'Library tools & backup',icon:'settings',disabled:busy}
 ]);
 const commands=$derived.by(()=>[
  {id:'queue',label:'Open reading queue',run:openReadingQueue},
  {id:'speak',label:'Listen to current article',disabled:busy||!active,run:()=>openSecondaryTool('read-aloud-trigger')},
  {id:'newsletters',label:'Import email newsletters',disabled:busy,run:()=>openSecondaryTool('newsletter-tools-trigger')},
  {id:'research',label:'Open research files and linked quotes',disabled:busy,run:()=>openSecondaryTool('research-tools-trigger')},
  {id:'insights',label:'Compare source reading activity and shared links',disabled:busy,run:()=>openSecondaryTool('source-insights-trigger')},
  {id:'reminders',label:'Schedule or review reading reminders',disabled:busy,run:()=>openSecondaryTool('reading-reminders-trigger')},
  {id:'app-updates',label:'Check for Fluxus updates',disabled:busy,run:()=>openSecondaryTool('update-tools-trigger')},
  {id:'cleanup',label:'Manage automatic offline storage cleanup',disabled:busy,run:()=>openSecondaryTool('offline-cleanup-trigger')},
  {id:'page-watches',label:'Follow website changes without RSS',disabled:busy,run:()=>openSecondaryTool('site-watch-trigger')},
  {id:'quiet-hours',label:'Set notification quiet hours',disabled:busy,run:()=>openSecondaryTool('quiet-hours-trigger')},
  {id:'pdfs',label:'Open PDF library and annotations',disabled:busy,run:()=>openSecondaryTool('pdf-tools-trigger')},
  {id:'authors',label:'Follow authors across sources',disabled:busy,run:()=>openSecondaryTool('author-tools-trigger')},
  {id:'timeline',label:'Open topic timeline',disabled:busy,run:()=>openSecondaryTool('topic-timeline-trigger')},
  {id:'daily',label:'Open daily selection',disabled:busy,run:()=>document.getElementById('daily-brief-trigger')?.click()},
  {id:'topics',label:'Follow topics across sources',disabled:busy,run:()=>document.getElementById('topic-tools-trigger')?.click()},
  {id:'translate',label:'Translate current article',disabled:busy||!active,run:()=>document.getElementById('translation-tools-trigger')?.click()},
  {id:'browser',label:'Connect browser extension',disabled:busy,run:()=>document.getElementById('browser-tools-trigger')?.click()},
  {id:'versions',label:'Check article changes and compare versions',disabled:busy||!active||view!=='reader'||!readerVisible,run:()=>document.getElementById('article-versions-trigger')?.click()},
  {id:'coverage',label:'Compare related coverage',disabled:busy||!active||view!=='reader'||!readerVisible,run:()=>document.getElementById('coverage-trigger')?.click()},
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
  {id:'refresh',label:'Refresh all feeds',disabled:busy,run:()=>refresh(feeds)},
  ...feeds.map(feed=>({id:`source-${feed.id}`,label:feed.title,category:'Source',run:()=>choose(feed.id)})),
  ...latest.slice(0,100).map(article=>({id:`story-${article.id}`,label:article.title,category:'Recent story',run:()=>openArticle(article)}))
 ]);
 onMount(()=>{
  const keydown=(event:KeyboardEvent)=>{
   const target=event.target as HTMLElement;
   if(mobileNavActive||event.defaultPrevented||event.repeat||event.metaKey||event.ctrlKey||event.altKey||document.querySelector('dialog[open]')||target.closest('input,textarea,select,[contenteditable=true]'))return;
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
 const libraryTitle=$derived(searchQuery.startsWith('author:')?'Author · '+searchQuery.slice(7):searchQuery.startsWith('topic:')?'Topic · '+searchQuery.slice(6):collections.find(c=>c.id===collectionId)?.name??feeds.find(feed=>feed.id===selected)?.title??(categoryFilter!==null?categoryFilter||'Uncategorized':libraryMode==='unread'?'Unread':libraryMode==='saved'?'Read later':libraryMode==='history'?'Reading history':'All articles'));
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
    case 'check-updates': openSecondaryTool('update-tools-trigger'); break;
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
   feeds = (await DatabaseService.ListFeeds()) ?? []; address = ''; categoryFilter=null; view = 'reader'; await load(feed.id); addDialog?.close(); mobileNavOpen=false;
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
 async function choose(id: number) { mobileNavOpen=false; collectionId=0; if(id) categoryFilter=null; view = 'reader'; error = ''; try { await load(id); } catch (e) { error = String(e); } }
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
<main class="app-shell" class:sidebar-collapsed={!showSources} class:mobile-nav-open={mobileNavOpen} style={`--source-width:${sourceWidth}px;--list-width:${listWidth}px`}>
 <aside class="app-sidebar" aria-label="Library navigation" role={mobileNavActive?'dialog':undefined} aria-modal={mobileNavActive?true:undefined} tabindex="-1" use:mobileNavigation={{enabled:mobileNavActive,close:()=>mobileNavOpen=false}}>
  <button class="brand" onclick={goHome} aria-label="Fluxus home"><img src={logo} alt="" width="29" height="29"/><span>fluxus<span class="brand-dot">.</span></span><small>READER</small></button>
  <button class="sidebar-search" onclick={openPalette}><Icon name="search" size={14}/><span>Search or jump to…</span><kbd>⌘ K</kbd></button>
  <nav class="primary-nav" aria-label="Primary navigation">
   <button class:current={view==='dashboard'} onclick={goHome}><Icon name="home" size={17}/><span>Reading desk</span></button>
   <button class:current={view==='reader'&&libraryMode==='all'&&!selected&&!collectionId&&categoryFilter===null} onclick={()=>openMode('all')}><Icon name="inbox" size={17}/><span>All articles</span><small>{stats.totalArticles}</small></button>
   <button class:current={view==='reader'&&libraryMode==='unread'} onclick={()=>openMode('unread')}><Icon name="bolt" size={17}/><span>Unread</span></button>
   <button class:current={view==='reader'&&libraryMode==='saved'} onclick={()=>openMode('saved')}><Icon name="bookmark" size={17}/><span>Read later</span></button>
   <button onclick={openReadingQueue}><Icon name="list" size={17}/><span>Reading queue</span></button>
   <button class:current={view==='reader'&&libraryMode==='history'} onclick={()=>openMode('history')}><Icon name="clock" size={17}/><span>History</span></button>
   <button class:current={view==='discover'} onclick={goDiscover}><Icon name="compass" size={17}/><span>Discover</span><span class="new-label">EXPLORE</span></button>
  </nav>
  <div class="sidebar-scroll">
   <section class="sidebar-sources"><div class="sidebar-heading"><h2>Sources <span>{feeds.length}</span></h2><button class="icon-button" aria-label="Add a source" disabled={busy} onclick={openAdd}><Icon name="plus" size={14}/></button></div>
    {#each feeds as feed (feed.id)}<button class="feed-link" class:current={view==='reader'&&selected===feed.id} style={`--custom-contextmenu:feed;--custom-contextmenu-data:${feed.id}`} onclick={()=>choose(feed.id)}><SourceAvatar {feed} size={21}/><span>{feed.title}</span>{#if feed.lastError}<span class="feed-error" title={feed.lastError} aria-label="Feed refresh failed"></span>{:else}<small>{stats.feedCounts?.find(count=>count.feedId===feed.id)?.count??0}</small>{/if}</button>{:else}<button class="empty-sources" onclick={openAdd}><Icon name="plus" size={14}/> Follow your first source</button>{/each}
   </section>
   <CollectionsPanel {collections} selected={view==='reader'?collectionId:0} locked={busy} onbusy={(value)=>busy=value} onchoose={chooseCollection} onchange={notebookChanged} context={collectionContext}/>
  </div>
  <footer class="sidebar-footer"><span class="local-status"></span><div>Local library<small>Stored on this device</small></div><Icon name="monitor" size={16}/></footer>
 </aside>
 <div class="sidebar-divider"><PaneDivider bind:value={sourceWidth} min={180} max={280} label="Resize navigation sidebar" oncommit={savePanes}/></div>
 <aside class="nav-rail" aria-label="Compact navigation" inert={mobileNavActive}><button class="rail-brand" onclick={toggleSidebar} aria-label="Expand navigation"><img src={logo} width="27" height="27" alt=""/></button><button title="Reading desk" aria-label="Reading desk" class:current={view==='dashboard'} onclick={goHome}><Icon name="home"/></button><button title="All articles" aria-label="All articles" class:current={view==='reader'} onclick={()=>openMode('all')}><Icon name="inbox"/></button><button title="Read later" aria-label="Read later" onclick={()=>openMode('saved')}><Icon name="bookmark"/></button><button title="Discover" aria-label="Discover" class:current={view==='discover'} onclick={goDiscover}><Icon name="compass"/></button><button class="rail-expand" title="Expand navigation" aria-label="Expand navigation" onclick={toggleSidebar}><Icon name="sidebar"/></button></aside>
 {#if mobileNavActive}<button class="nav-backdrop" aria-label="Close navigation" onclick={()=>mobileNavOpen=false}></button>{/if}
 <div class="app-content" inert={mobileNavActive}>
  <header class="topbar"><div class="breadcrumbs"><button class="icon-button" aria-label="Toggle navigation" onclick={toggleSidebar}><Icon name="sidebar" size={16}/></button><span class="breadcrumb-root">Workspace</span><Icon name="chevron" size={12}/><strong>{view==='dashboard'?'Reading desk':view==='discover'?'Discover':libraryTitle}</strong></div><div class="topbar-actions"><CommandPalette {commands} compact suppressed={mobileNavActive} id="global-command-palette-trigger" onerror={(cause)=>error=String(cause)}/><DailyBrief {feeds} locked={busy} onbusy={(value)=>busy=value} onopen={openArticle}/><ReadingQueue {active} locked={busy} onbusy={(value)=>busy=value} onopen={async(article,queue)=>{mobileNavOpen=false;readingQueue=queue;await openArticle(article,true);}}/><details class="tools-menu" bind:this={toolsMenu}><summary class="du-btn du-btn-ghost du-btn-sm" aria-label="More reading tools"><Icon name="more" size={18}/><span>More tools</span></summary><div class="tools-menu-content">{#each secondaryTools as tool (tool.id)}<button disabled={tool.disabled} onclick={()=>openSecondaryTool(tool.id)}><Icon name={tool.icon} size={15}/>{tool.label}</button>{/each}</div></details><div class="tool-staging"><UpdateTools locked={busy} onbusy={(value)=>busy=value} beforeRestart={prepareUpdateRestart}/><OfflineCleanupTools {active} locked={busy} onbusy={(value)=>busy=value}/><SiteWatchTools locked={busy} onbusy={(value)=>busy=value} onsync={syncSubscriptions} onbackgroundsync={syncWatchedUpdates}/><QuietHoursTools locked={busy} onbusy={(value)=>busy=value}/><PDFTools locked={busy} onbusy={(value)=>busy=value} onsync={syncSubscriptions} catalog={collections}/><AuthorTools {active} locked={busy} onbusy={(value)=>busy=value} onapply={applyView}/><SourceInsights locked={busy} onfeed={choose}/><ResearchTools locked={busy} onbusy={(value)=>busy=value} onchange={notebookChanged} onopen={openArticle}/><NewsletterTools locked={busy} onbusy={(value)=>busy=value} onsync={syncSubscriptions}/><TopicTimeline {feeds} locked={busy} onopen={openArticle}/><BrowserTools locked={busy} onbusy={(value)=>busy=value}/><TranslationTools {active} locked={busy}/><TopicTools locked={busy} onbusy={(value)=>busy=value} onapply={applyView}/><ExportTools {active} locked={busy} onbusy={(value)=>busy=value}/><SyncTools locked={busy} onbusy={(value)=>busy=value} beforeSync={beforeRestore} onsync={afterRestore}/><OfflineTools {active} locked={busy} onbusy={(value)=>busy=value} onsync={syncOfflineContent}/><AutomationTools {feeds} locked={busy} onbusy={(value)=>busy=value} onsync={syncSubscriptions}/><SubscriptionTools {feeds} onsync={syncSubscriptions} onbusy={(value)=>busy=value} locked={busy} compact={viewportWidth<1200}/><ReaderTools {feeds} {currentView} locked={busy} onbusy={(value)=>busy=value} onsync={syncSubscriptions} onapply={applyView} {beforeRestore} onrestore={afterRestore} compact={viewportWidth<1200}/></div><div class="topbar-separator"></div><ThemeSelect/><button class="du-btn du-btn-primary du-btn-sm add-source" disabled={busy} onclick={openAdd}><Icon name="plus" size={14}/><span>Add source</span></button></div></header>
  <section class="workspace" class:reading-workspace={view==='reader'} aria-label={view==='dashboard'?'Reading desk':view==='discover'?'Discover feeds':'Reader library'}>
   {#if error}<div class="error-notice" role="alert"><span>{error}</span><button aria-label="Dismiss error" onclick={()=>error=''}><Icon name="close" size={14}/></button></div>{/if}
   {#if view==='reader'}
    <header class="library-heading"><div><p class="eyebrow">YOUR LIBRARY</p><h1>{libraryTitle}</h1></div><div class="library-actions"><button class="du-btn du-btn-ghost du-btn-sm" aria-label="Refresh current sources" disabled={busy||!feeds.length} onclick={()=>refresh(selected?feeds.filter(feed=>feed.id===selected):feeds)}><span class:spinning={busy}><Icon name="refresh" size={15}/></span></button><button class="du-btn du-btn-ghost du-btn-sm" class:filter-active={filtersOpen} aria-expanded={filtersOpen} onclick={()=>filtersOpen=!filtersOpen}><Icon name="filter" size={15}/> Filters</button><div class="layout-switch" role="group" aria-label="Reader layout"><button aria-label="Magazine view" aria-pressed={!readerVisible&&!compact} onclick={()=>{readerVisible=false;compact=false;savePanes();saveLayout();}}><Icon name="grid" size={15}/></button><button aria-label="Compact list view" aria-pressed={!readerVisible&&compact} onclick={()=>{readerVisible=false;compact=true;savePanes();saveLayout();}}><Icon name="list" size={15}/></button><button aria-label="Split reader view" aria-pressed={readerVisible} onclick={()=>{readerVisible=true;savePanes();}}><Icon name="panel" size={15}/></button></div></div></header>
    <div class="library-toolbar"><div class="content-tabs" role="group" aria-label="Content type">{#each [{id:'all',label:'All',icon:'grid'},{id:'article',label:'Articles',icon:'article'},{id:'image',label:'Pictures',icon:'image'},{id:'video',label:'Videos',icon:'video'},{id:'audio',label:'Podcasts',icon:'audio'}] as item}<button class:chosen={contentKind===item.id} aria-pressed={contentKind===item.id} onclick={()=>selectContent(item.id)}><Icon name={item.icon} size={14}/><span>{item.label}</span></button>{/each}</div>{#if articles.length}<button class="mark-read" onclick={markRead} title={collectionId?'Mark collection as read':selected?'Mark source as read':categoryFilter!==null?'Mark category as read':'Mark all as read'}><Icon name="check" size={14}/><span>Mark as read</span></button>{/if}</div>
    {#if filtersOpen}<div class="filter-panel">
     <label>Show<select class="du-select du-select-sm" bind:value={libraryMode} onchange={changeLibrary}><option value="all">All articles</option><option value="unread">Unread</option><option value="saved">Read later</option><option value="history">History</option></select></label>
     <label>Category<select class="du-select du-select-sm" bind:value={categoryFilter} onchange={filterCategory}><option value={null}>All categories</option><option value="">Uncategorized</option>{#each categories as category}<option value={category}>{category}</option>{/each}</select></label>
     <label>Collection<select class="du-select du-select-sm" bind:value={collectionId} onchange={changeLibrary}><option value={0}>All collections</option>{#each collections as collection}<option value={collection.id}>{collection.name}</option>{/each}</select></label>
     <label>Auto refresh<select class="du-select du-select-sm" bind:value={refreshMinutes} onchange={saveRefresh}><option value={0}>Manual</option>{#each [5,15,30,60] as minutes}<option value={minutes}>{minutes} min</option>{/each}</select></label>
     <label class="dedupe-control"><input type="checkbox" bind:checked={deduplicate} onchange={setDeduplicate}/> Merge duplicates</label><button class="du-btn du-btn-ghost du-btn-sm" disabled={!feeds.length||busy} onclick={editCategories}>Edit source</button>
    </div>{/if}
   {/if}
   {#key `${view}-${selected}`}<div class="view-stage" use:enter={splashFinished}>
   {#if view==='discover'}<Discover {feeds} {busy} onfollow={followSource}/>
   {:else if view==='dashboard'}<Dashboard feeds={visibleFeeds} articles={latest} stats={visibleStats} {busy} onfeed={choose} onarticle={(article)=>openArticle(article)} onadd={openAdd} onrefresh={()=>refresh(feeds)} onall={()=>openMode('all')} ondiscover={goDiscover}/>
   {:else}<div class="reader-split" class:reader-collapsed={!readerVisible}>
    <div class="library-pane"><form class="library-search" onsubmit={(event)=>{event.preventDefault();void changeLibrary();}}><Icon name="search" size={15}/><input id="library-search" type="search" maxlength="500" bind:value={searchQuery} placeholder="Search text, quotes & notes…" aria-label="Search titles, summaries, saved full text, quotes, and notes"/><button class="search-submit" aria-label="Search library"><Icon name="arrow" size={15}/></button></form><div class="list-context"><span>{searchQuery?'SEARCH RESULTS':libraryMode==='unread'?'UNREAD STORIES':libraryMode==='saved'?'SAVED FOR LATER':libraryMode==='history'?'RECENTLY OPENED':'LATEST STORIES'}</span><small>{articles.length}{hasMore?'+':''}</small></div>
     <MediaLibrary {articles} {feeds} kind={contentKind} compact={readerVisible?(contentKind==='all'||contentKind==='article'):compact} activeId={active?.id??0} onopen={(article)=>openArticle(article)}/>
     {#if hasMore}<button class="du-btn du-btn-ghost du-btn-sm load-more" disabled={paging} onclick={nextPage}>{paging?'Loading…':'Load more stories'}<Icon name="down" size={14}/></button>{/if}
    </div>
    {#if readerVisible}<div class="list-divider"><PaneDivider bind:value={listWidth} min={250} max={Math.max(250,Math.min(460,viewportWidth-(showSources?sourceWidth+6:60)-360))} label="Resize article list" oncommit={savePanes}/></div><aside class="reader-pane" data-reader-scroll aria-label="Article reader">
     {#if active}{#key active.id}<div class="reader-actionbar"><button class="icon-button" aria-label="Close article" onclick={backToList}><Icon name="back" size={16}/></button><span class="reader-source"><SourceAvatar feed={feeds.find(feed=>feed.id===active?.feedId)} size={19}/>{feeds.find(feed=>feed.id===active?.feedId)?.title??'Article'}</span><div class="reader-controls"><button class="icon-button" class:action-selected={active.isRead} aria-label={active.isRead?'Mark as unread':'Mark as read'} title={active.isRead?'Mark as unread':'Mark as read'} onclick={()=>active&&setRead(active,!active.isRead)}><Icon name="check" size={16}/></button><button class="icon-button" class:action-selected={active.saved} aria-pressed={active.saved} aria-label={active.saved?'Remove from Read later':'Save to Read later'} title="Read later" onclick={()=>active&&setSaved(active)}><Icon name="bookmark" size={16}/></button>{#if active.url}<button class="icon-button" aria-label="Open original article" onclick={()=>active?.url&&Browser.OpenURL(active.url)}><Icon name="external" size={15}/></button>{/if}</div></div>
     <article use:readingPosition={{id:active.id,progress:active.progress}} style={`--custom-contextmenu:article;--custom-contextmenu-data:${active.id};--reader-size:${readerSize}px;max-width:min(100%,${readerWidth}px)`} class="reading-article"><div class="article-overline"><span>{shortDate(active.published)}</span>{#if active.author}<span>· {active.author}</span>{/if}{#if active.duration}<span>· {active.duration}</span>{/if}</div><h2>{active.title}</h2><details class="reader-preferences"><summary><Icon name="article" size={13}/> Reading options<Icon name="down" size={12}/></summary><div class="reader-settings"><button class="du-btn du-btn-sm du-btn-ghost" disabled={loadingContent} onclick={loadFullText}>{loadingContent?'Fetching article…':active.contentText&&fullText?'Show summary':active.contentText?'Show full text':'Fetch full text'}</button><label>Size<select bind:value={readerSize} onchange={saveReader}>{#each [15,17,19,21] as size}<option value={size}>{size}px</option>{/each}</select></label><label>Width<select bind:value={readerWidth} onchange={saveReader}>{#each [{value:600,label:'Narrow'},{value:760,label:'Medium'},{value:920,label:'Wide'}] as option}<option value={option.value}>{option.label}</option>{/each}</select></label></div></details>
      <RevisionTools article={active} locked={busy} onbusy={(value)=>busy=value} onsync={syncOfflineContent}/><Coverage article={active} {feeds} onopen={openArticle}/><MediaPlayer article={active}/><RichReader markup={fullText&&active.contentText?active.contentMarkup:active.summary} text={fullText?active.contentText:''} base={active.url} {quotes}/>
      {#if active.mediaType==='audio'}<TranscriptTools article={active} locked={busy} onbusy={(value)=>busy=value}/>{/if}{#if active.url||feeds.find(feed=>feed.id===active?.feedId)?.watchUrl}<a class="original-link" href={active.url||feeds.find(feed=>feed.id===active?.feedId)?.watchUrl} target="_blank" rel="noopener noreferrer">Read at source <Icon name="external" size={14}/></a>{/if}<ArticleNotebook catalog={collections} articleId={active.id} locked={busy} onbusy={(value)=>busy=value} onchange={notebookChanged} context={collectionContext} onquotes={(value)=>quotes=value}/>
     </article>{/key}{:else}<div class="reader-empty"><div class="empty-reader-icon"><Icon name="article" size={28}/></div><h2>Room for a good read.</h2><p>Select a story from your library.<br />We’ll keep your place in the list.</p><div><kbd class="du-kbd du-kbd-sm">J</kbd><kbd class="du-kbd du-kbd-sm">K</kbd><span>next / previous story</span></div></div>{/if}
    </aside>{/if}
   </div>{/if}</div>{/key}
  </section>
  <div class="speech-staging"><ReminderTools {active} locked={busy} onbusy={(value)=>busy=value} onsync={()=>load(selected,true,true)} onopen={async(article)=>{await openArticle(article);return active?.id===article.id;}}/><ReadAloud {active} locked={busy}/></div>
  <PodcastPlayer locked={busy}/>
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
 .sidebar-search{display:flex;align-items:center;gap:8px;width:100%;border:1px solid var(--line);border-radius:7px;background:var(--canvas);color:var(--subtle);padding:8px 9px;font-size:10px;white-space:nowrap;}.sidebar-search span{flex:1;text-align:left;}.sidebar-search kbd{font-family:inherit;font-size:8px;letter-spacing:-.03em;}
 .app-shell{display:grid;grid-template-columns:var(--source-width) 6px minmax(0,1fr);height:100dvh;overflow:hidden;background:var(--canvas);}.app-sidebar{display:flex;flex-direction:column;min-height:0;background:var(--sidebar);padding:48px 12px 0;}.brand{display:flex;align-items:center;gap:9px;padding:4px 9px 22px;text-align:left;}.brand img,.rail-brand img{border-radius:8px;}.brand>span{font-size:23px;letter-spacing:-.065em;font-weight:650;}.brand-dot{color:var(--accent);}.brand small{font-size:7px;letter-spacing:.1em;color:var(--subtle);margin-left:auto;font-weight:650;}.primary-nav{display:grid;gap:3px;margin-top:18px;}.primary-nav button{display:flex;align-items:center;gap:11px;padding:9px 10px;font-size:12px;text-align:left;border-radius:7px;color:var(--muted);min-height:36px;}.primary-nav button>span:not(.new-label){flex:1;}.primary-nav button:hover,.feed-link:hover{background:var(--hover);color:var(--ink);}.primary-nav .current,.feed-link.current{background:var(--selected);color:var(--accent);font-weight:550;}.primary-nav small{font-size:9px;font-variant-numeric:tabular-nums;color:var(--muted);}.new-label{font-size:7px;letter-spacing:.06em;border:1px solid var(--line);border-radius:4px;padding:2px 4px;color:var(--subtle);}.sidebar-scroll{flex:1;min-height:0;overflow:auto;margin-top:24px;}.sidebar-heading{display:flex;align-items:center;justify-content:space-between;margin:0 8px 9px;}.sidebar-heading h2{font-size:9px;color:var(--subtle);font-weight:550;letter-spacing:.06em;}.sidebar-heading h2>span{font-size:8px;margin-left:6px;color:var(--subtle);}.feed-link{display:flex;align-items:center;gap:9px;width:100%;padding:8px 9px;color:var(--muted);font-size:11px;border-radius:6px;text-align:left;}.feed-link>span:not(.feed-error){min-width:0;flex:1;overflow:hidden;white-space:nowrap;text-overflow:ellipsis;}.feed-link :global(.source-avatar){flex:0 0 21px;}.feed-link small{font-size:8px;font-variant-numeric:tabular-nums;color:var(--subtle);}.feed-error{width:5px;height:5px;border-radius:50%;background:var(--danger);}.empty-sources{display:flex;gap:7px;align-items:center;font-size:9px;color:var(--muted);padding:10px;}.sidebar-footer{display:flex;align-items:center;gap:8px;padding:18px 8px;border-top:1px solid var(--line);margin-top:14px;font-size:10px;color:var(--muted);}.sidebar-footer>div{flex:1;}.sidebar-footer small{display:block;font-size:8px;color:var(--subtle);margin-top:2px;}.local-status{width:5px;height:5px;border-radius:50%;background:var(--success);}.sidebar-divider{height:100%;background:var(--sidebar);}.sidebar-divider :global(.divider::before){inset:0 0 0 5px;}.nav-rail{display:none;background:var(--sidebar);border-right:1px solid var(--line);padding:48px 8px 14px;align-items:center;flex-direction:column;gap:8px;}.nav-rail>button:not(.rail-brand){display:grid;place-items:center;width:36px;height:36px;border-radius:7px;color:var(--muted);}.nav-rail>button:hover,.nav-rail>button.current{background:var(--selected);color:var(--accent);}.nav-rail .rail-brand{margin-bottom:22px;}.nav-rail .rail-expand{margin-top:auto;}.sidebar-collapsed{grid-template-columns:54px minmax(0,1fr);}.sidebar-collapsed .app-sidebar,.sidebar-collapsed .sidebar-divider{display:none;}.sidebar-collapsed .nav-rail{display:flex;}.app-content{min-width:0;min-height:0;display:flex;flex-direction:column;}.topbar{height:auto;min-height:75px;flex-wrap:wrap;gap:10px;flex-shrink:0;padding:22px 26px 0;display:flex;align-items:center;gap:20px;border-bottom:1px solid var(--line);background:var(--canvas);}.breadcrumbs{display:flex;align-items:center;gap:10px;min-width:0;flex:1;color:var(--subtle);font-size:10px;}.breadcrumbs strong{color:var(--ink);font-weight:500;white-space:nowrap;overflow:hidden;text-overflow:ellipsis;max-width:190px;}.breadcrumbs>.icon-button{margin-right:2px;}.topbar-actions{display:flex;flex-wrap:wrap;max-width:100%;min-width:0;align-items:center;gap:7px;}.topbar-separator{height:16px;width:1px;background:var(--line);margin:0 5px;}.add-source{margin-left:4px;height:30px;min-height:30px;font-size:10px;padding:0 11px;}.icon-button{display:inline-grid;place-items:center;width:27px;height:27px;border-radius:6px;color:var(--muted);flex-shrink:0;}.icon-button:hover{background:var(--hover);color:var(--ink);}.icon-button:disabled{opacity:.4;}.workspace{min-height:0;flex:1;overflow:auto;padding:32px;}.reading-workspace{display:flex;flex-direction:column;padding:0;overflow:hidden;}.error-notice{display:flex;align-items:start;gap:14px;justify-content:space-between;border:1px solid var(--danger-line);background:var(--danger-surface);color:var(--danger);padding:12px 16px;border-radius:8px;font-size:11px;white-space:pre-line;overflow-wrap:anywhere;margin-bottom:20px;max-height:160px;overflow:auto;}.reading-workspace>.error-notice{margin:12px 20px 0;flex-shrink:0;}.view-stage{min-height:0;}.reading-workspace>.view-stage{flex:1;overflow:hidden;}.library-heading{display:flex;justify-content:space-between;align-items:center;gap:14px;padding:22px 24px 18px;flex-shrink:0;}.eyebrow{font-size:8px;font-weight:550;letter-spacing:.12em;color:var(--subtle);margin-bottom:6px;}.library-heading h1{font-size:24px;font-weight:580;letter-spacing:-.045em;line-height:1.2;max-width:360px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;}.library-actions{display:flex;align-items:center;gap:5px;}.library-actions>.du-btn{height:28px;min-height:28px;font-size:10px;padding:0 8px;}.filter-active{background:var(--selected);color:var(--accent);}.layout-switch{display:flex;border:1px solid var(--line);border-radius:7px;padding:3px;margin-left:8px;background:var(--surface);gap:2px;}.layout-switch button{width:27px;height:24px;display:grid;place-items:center;border-radius:4px;color:var(--subtle);}.layout-switch button[aria-pressed=true]{background:var(--selected);color:var(--accent);}.library-toolbar{display:flex;align-items:center;gap:12px;border-bottom:1px solid var(--line);padding:0 24px;flex-shrink:0;}.content-tabs{display:flex;align-items:center;gap:18px;flex:1;overflow-x:auto;}.content-tabs button{position:relative;display:flex;gap:6px;align-items:center;color:var(--muted);font-size:10px;white-space:nowrap;padding:10px 0 13px;border-bottom:2px solid transparent;}.content-tabs button.chosen{border-color:var(--accent);color:var(--accent);}.mark-read{display:flex;align-items:center;gap:6px;color:var(--muted);font-size:9px;white-space:nowrap;}.mark-read:hover{color:var(--accent);}.filter-panel{display:flex;align-items:end;flex-wrap:wrap;gap:12px;padding:14px 24px;background:var(--surface);border-bottom:1px solid var(--line);font-size:9px;flex-shrink:0;max-height:35vh;overflow:auto;}.filter-panel label{display:grid;gap:5px;color:var(--muted);}.filter-panel select{font-size:10px;min-width:105px;height:29px;min-height:29px;}.filter-panel .dedupe-control{display:flex;gap:7px;align-items:center;padding-bottom:6px;}.dedupe-control input{width:13px;height:13px;color:var(--accent);border-color:var(--line);border-radius:3px;background:var(--canvas);}.reader-split{height:100%;min-height:0;display:grid;grid-template-columns:var(--list-width) 6px minmax(0,1fr);}.reader-collapsed{grid-template-columns:minmax(0,1fr);}.library-pane{overflow:auto;min-width:0;padding:16px 14px 30px;background:var(--canvas);}.library-search{display:flex;align-items:center;gap:8px;border:1px solid var(--line);background:var(--surface);border-radius:7px;padding:7px 9px;color:var(--muted);}.library-search input{flex:1;min-width:0;padding:0;border:0;box-shadow:none;background:transparent;color:var(--ink);font-size:10px;}.library-search input:focus{outline:none;box-shadow:none;}.search-submit{display:grid;place-items:center;color:var(--subtle);}.list-context{display:flex;align-items:center;justify-content:space-between;padding:20px 6px 9px;color:var(--subtle);font-size:8px;letter-spacing:.08em;}.list-context small{font-size:8px;letter-spacing:0;}.reader-collapsed .library-pane{padding:20px 24px;}.reader-collapsed .library-search{max-width:440px;}.reader-collapsed .list-context{margin:8px 0 16px;}.reader-pane{overflow:auto;min-width:0;background:var(--surface);padding:0 26px 50px;scrollbar-gutter:stable;}.reader-actionbar{display:flex;align-items:center;gap:10px;position:sticky;top:0;background:var(--surface);border-bottom:1px solid var(--line);padding:12px 0;z-index:2;}.reader-source{display:flex;gap:7px;align-items:center;color:var(--muted);font-size:9px;min-width:0;flex:1;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;}.reader-controls{display:flex;gap:2px;}.action-selected{color:var(--accent);background:var(--selected);}.reading-article{margin:0 auto;padding-top:26px;}.article-overline{display:flex;align-items:center;gap:6px;flex-wrap:wrap;font-size:9px;color:var(--muted);margin-bottom:14px;}.reading-article>h2{font-size:clamp(24px,2.5vw,36px);font-weight:580;letter-spacing:-.045em;line-height:1.22;margin:0 0 20px;}.reader-preferences{font-size:9px;color:var(--muted);margin-bottom:24px;}.reader-preferences>summary{display:flex;align-items:center;gap:7px;list-style:none;cursor:pointer;}.reader-preferences>summary::-webkit-details-marker{display:none;}.reader-settings{display:flex;align-items:center;gap:12px;flex-wrap:wrap;padding:12px 0;border-bottom:1px solid var(--line);margin-top:8px;}.reader-settings label{display:flex;align-items:center;gap:5px;font-size:10px;}.reader-settings select{background:var(--canvas);color:var(--ink);border:1px solid var(--line);border-radius:5px;font-size:10px;padding:5px 24px 5px 8px;}.original-link{display:inline-flex;align-items:center;gap:8px;font-size:10px;color:var(--accent);margin-top:26px;}.reader-empty{display:flex;flex-direction:column;align-items:center;justify-content:center;min-height:280px;height:90%;text-align:center;}.empty-reader-icon{padding:18px;background:var(--canvas);border:1px solid var(--line);border-radius:16px;color:var(--subtle);margin-bottom:24px;}.reader-empty h2{font-size:19px;font-weight:500;letter-spacing:-.04em;}.reader-empty p{font-size:11px;line-height:1.9;color:var(--muted);margin:10px 0 24px;}.reader-empty>div:last-child{display:flex;align-items:center;gap:5px;}.reader-empty>div:last-child>span{font-size:9px;color:var(--subtle);margin-left:6px;}.load-more{display:flex;margin:24px auto 0;}.nav-backdrop{display:none;}.spinning{display:flex;animation:spin 1s linear infinite;}@keyframes spin{to{transform:rotate(360deg);}}
 .add-dialog{width:min(480px,calc(100vw - 32px));max-height:calc(100dvh - 48px);overflow:auto;margin:auto;padding:28px;border:1px solid var(--line);border-radius:16px;background:var(--surface);color:var(--ink);box-shadow:0 24px 80px #0003;}.add-dialog::backdrop{background:#080e1880;backdrop-filter:blur(8px);}.dialog-heading{display:flex;align-items:center;justify-content:space-between;gap:16px;}.dialog-heading h2{font-size:21px;font-weight:550;letter-spacing:-.04em;}.dialog-heading>button{font-size:22px;color:var(--muted);}.add-dialog>p,.add-dialog form>p{font-size:11px;line-height:1.8;color:var(--muted);margin:14px 0 22px;}.add-dialog label{display:block;font-size:10px;color:var(--muted);margin-bottom:7px;}.add-dialog input,.add-dialog select{display:block;width:100%;border:1px solid var(--line);border-radius:7px;padding:10px 12px;background:var(--canvas);color:var(--ink);font-size:12px;margin-bottom:16px;}.source-modes{display:flex;gap:4px;padding:4px;border:1px solid var(--line);border-radius:8px;background:var(--canvas);margin:20px 0 12px;}.source-modes button{flex:1;padding:7px;font-size:10px;color:var(--muted);border-radius:5px;}.source-modes button[aria-pressed=true]{background:var(--surface);box-shadow:0 1px 4px #0001;color:var(--ink);}.suggestion{display:flex;align-items:center;gap:12px;text-align:left;width:100%;padding:12px 4px;border-bottom:1px solid var(--line);}.suggestion-mark{display:grid;place-items:center;width:32px;height:32px;background:var(--selected);color:var(--accent);font-size:10px;font-weight:600;border-radius:8px;flex-shrink:0;}.suggestion-name{flex:1;min-width:0;}.suggestion-name strong{display:block;font-size:12px;font-weight:550;}.suggestion-name>span{display:block;font-size:10px;color:var(--muted);margin-top:3px;}.suggestion-action{font-size:11px;color:var(--accent);}.suggestion:disabled{opacity:.45;}.dialog-submit{width:100%;background:var(--accent);color:var(--on-accent);font-size:12px;font-weight:550;padding:11px;border-radius:7px;margin-top:14px;}.dialog-submit:disabled{opacity:.4;}.address-help button{color:var(--accent);text-decoration:underline;}.discovered{border:1px solid var(--line);padding:12px;border-radius:8px;margin-top:16px;}.discovered legend{font-size:10px;color:var(--muted);}.discovered button{display:block;width:100%;text-align:left;font-size:12px;padding:9px;color:var(--accent);}.discovered small{display:block;font-size:9px;color:var(--muted);margin-top:4px;overflow-wrap:anywhere;}
 @media(max-width:1100px){.workspace:not(.reading-workspace){padding:28px 24px;}.topbar{padding-left:20px;padding-right:20px;gap:12px;}.breadcrumb-root{display:none;}.library-heading{padding:20px;}.library-heading h1{font-size:22px;max-width:240px;}.library-toolbar{padding-left:20px;padding-right:20px;}.content-tabs{gap:14px;}.mark-read>span{display:none;}.reader-pane{padding-left:22px;padding-right:22px;}}
 @media(max-width:760px){.app-shell,.sidebar-collapsed{grid-template-columns:54px minmax(0,1fr);}.app-sidebar{position:fixed;inset:0 auto 0 0;width:240px;z-index:51;display:none;border-right:1px solid var(--line);box-shadow:20px 0 80px #0003;}.sidebar-divider{display:none;}.nav-rail,.sidebar-collapsed .nav-rail{display:flex;}.mobile-nav-open .app-sidebar{display:flex;}.nav-backdrop{display:block;position:fixed;inset:0;z-index:50;background:#080e1860;backdrop-filter:blur(3px);}.topbar{padding:20px 14px 0;height:68px;}.topbar-actions{gap:3px;}.breadcrumbs{gap:7px;}.breadcrumbs>:global(svg),.breadcrumbs>.icon-button{display:none;}.topbar-separator{margin:0 3px;}.workspace:not(.reading-workspace){padding:24px 20px;}.reader-split{grid-template-columns:minmax(225px,40%) 4px minmax(0,1fr);}.list-divider{visibility:hidden;}.library-heading{padding:18px 16px 14px;}.library-heading h1{max-width:180px;font-size:21px;}.content-tabs{gap:14px;}.content-tabs button{font-size:9px;}.content-tabs button :global(svg){display:none;}.library-toolbar{padding:0 16px;}.library-actions>.du-btn{font-size:0;gap:0;}.library-actions>.du-btn :global(svg){width:15px;}.reader-pane{padding-left:18px;padding-right:18px;}}
 @media(max-width:640px){.nav-rail{padding-top:48px;}.topbar{gap:8px;}.breadcrumbs strong{max-width:110px;font-size:9px;}.add-source{padding:0 7px;}.add-source>span{display:none;}.topbar-separator{display:none;}.reader-split{display:block;overflow:hidden;}.library-pane{height:100%;}.reader-pane{overflow:auto;height:100%;padding-bottom:40px;}.reader-split:has(.reading-article) .library-pane{display:none;}.reader-split:not(:has(.reading-article)) .reader-pane{display:none;}.list-divider{display:none;}.library-heading h1{max-width:155px;font-size:19px;}.library-heading{gap:8px;}.layout-switch{margin-left:2px;}.layout-switch button{width:23px;}.library-actions{gap:2px;}.library-actions>.du-btn:first-child{display:none;}.content-tabs{gap:13px;}.mark-read{display:none;}.filter-panel{padding:12px 16px;}.workspace:not(.reading-workspace){padding:24px 16px;}.library-search input{font-size:11px;}.reader-source{font-size:9px;}.reading-article>h2{font-size:27px;}}
 @media(prefers-reduced-motion:reduce){.spinning{animation:none;}}

@media(max-width:1100px){.topbar{height:auto;min-height:75px;flex-wrap:wrap;gap:10px;padding:20px 14px 12px;}.topbar-actions{flex-wrap:wrap;max-width:100%;min-width:0;}.breadcrumbs{min-width:0;}}
 .speech-staging{display:contents;}.speech-staging > :global(button){display:none;}.tool-staging{display:contents;}.tool-staging > :global(button){display:none;}.tools-menu{position:relative;}.tools-menu>summary{list-style:none;cursor:pointer;}.tools-menu>summary::-webkit-details-marker{display:none;}.tools-menu-content{position:absolute;top:calc(100% + 8px);right:0;z-index:40;width:235px;max-height:65vh;overflow:auto;padding:7px;border:1px solid var(--line);border-radius:10px;background:var(--surface);box-shadow:0 12px 40px #0003;}.tools-menu-content button{display:flex;align-items:center;gap:10px;width:100%;padding:10px;text-align:left;border-radius:6px;font-size:11px;color:var(--ink);}.tools-menu-content button:hover{background:var(--selected);}.tools-menu-content button:disabled{opacity:.4;}
</style>
