<script lang="ts">
 import { suggestedSources } from '#lib/data/sources.js';
 import { DatabaseService } from '#lib/services/backend.js';
 import type { Feed, SourcePreview, DiscoveredSource } from '../../../bindings/fluxus/internal/services';
 import ArticleCover from './ArticleCover.svelte';
 let {feeds,busy,onfollow}:{feeds:Feed[];busy:boolean;onfollow:(url:string,category:string)=>Promise<void>}=$props();
 let query=$state(''),category=$state('All'),address=$state(''),followCategory=$state('');
 let preview:SourcePreview|null=$state(null),candidates:DiscoveredSource[]=$state([]);
 let loading=$state(false),error=$state(''),message=$state('');
 let request=0;
 const categories=['All',...new Set(suggestedSources.map(source=>source.category))];
 const matches=$derived(suggestedSources.filter(source=>(category==='All'||source.category===category)&&`${source.name} ${source.description}`.toLowerCase().includes(query.toLowerCase())));
 const followed=$derived(!!preview&&feeds.some(feed=>feed.url===preview?.url));
 async function inspect(url:string,group=''){
  const token=++request;loading=true;preview=null;error='';message='';followCategory=group;
  try{const result=await DatabaseService.PreviewSource(url);if(token===request)preview=result;}catch(cause){if(token===request)error=String(cause);}finally{if(token===request)loading=false;}
 }
 async function discover(){
  const token=++request;loading=true;preview=null;candidates=[];error='';message='';
  try{const results=await DatabaseService.DiscoverSources(address);if(token!==request)return;candidates=results??[];if(candidates.length===1)await inspect(candidates[0].url);}
  catch(cause){if(token===request)error=String(cause);}finally{if(token===request)loading=false;}
 }
 async function follow(){if(!preview||busy)return;const source=preview,token=request;error='';try{await onfollow(source.url,followCategory.trim());if(token===request&&preview?.url===source.url)message=`Following ${source.title}`;}catch(cause){if(token===request)error=String(cause);}}
</script>
<div class="discover">
 <header><div><p class="eyebrow">DISCOVER</p><h1>Find your next read.</h1><p>Browse sources, preview recent posts, then follow what interests you.</p></div></header>
 <form class="address" onsubmit={(event)=>{event.preventDefault();void discover();}}><input aria-label="Website or feed URL" type="text" bind:value={address} required placeholder="Paste a website, YouTube channel, or feed URL"/><button disabled={loading}>Find feeds →</button></form>
 <div class="discovery-grid"><section aria-label="Source catalogue">
  <div class="browse"><input type="search" aria-label="Search source catalogue" placeholder="Search sources" bind:value={query}/><div class="categories">{#each categories as group}<button aria-pressed={category===group} onclick={()=>category=group}>{group}</button>{/each}</div></div>
  <div class="sources">{#each matches as source}<button class="source" class:chosen={preview?.url===source.url} onclick={()=>{candidates=[];void inspect(source.url,source.category);}}><span class="mark">{source.mark}</span><span><small>{source.category}</small><strong>{source.name}</strong><p>{source.description}</p></span><span class="arrow" aria-hidden="true">↗</span></button>{:else}<p class="empty">No sources match your search.</p>{/each}</div>
 </section><aside aria-label="Feed preview" aria-busy={loading}>
  {#if error}<p class="error" role="alert">{error}</p>{/if}
  {#if loading}<p class="empty" role="status">Loading feed preview…</p>
  {:else if preview}<header class="preview-header"><small>FEED PREVIEW</small><h2>{preview.title}</h2><p class="url">{preview.url}</p><label>Category<input maxlength="80" bind:value={followCategory} placeholder="Optional category"/></label><button class="follow" disabled={busy||followed} onclick={follow}>{followed?'Following':busy?'Following…':'Follow feed'}</button>{#if message}<p role="status">{message}</p>{/if}</header>
   <h3>Recent posts</h3>{#each preview.articles as article}<div class="preview-post">{#if article.imageUrl}<ArticleCover src={article.imageUrl} label={article.title}/>{/if}<small>{article.mediaType==='audio'?'Podcast':article.mediaType==='video'?'Video':article.author}</small><h4>{article.title}</h4>{#if article.published}<time>{new Date(article.published).toLocaleDateString('en-US',{month:'short',day:'numeric'})}</time>{/if}</div>{:else}<p class="empty">This feed has no posts yet.</p>{/each}
  {:else if candidates.length}<h2>Choose a feed</h2>{#each candidates as source}<button class="candidate" onclick={()=>inspect(source.url)}><strong>{source.title}</strong><small>{source.url}</small></button>{/each}
  {:else}<div class="empty"><span aria-hidden="true">◎</span><h2>Take a look first.</h2><p>Select a source to preview its recent posts. Your library changes only when you follow it.</p></div>{/if}
 </aside></div>
</div>
<style>
 .discover{max-width:1200px;margin:auto;padding:16px 0 50px;}header h1{font-size:clamp(28px,4vw,42px);letter-spacing:-1.4px;margin:8px 0;}header p{font-size:13px;color:var(--muted);}.eyebrow{font-size:10px;letter-spacing:.16em;color:var(--accent);}.address{display:flex;gap:10px;margin:30px 0;}.address input,.browse input,label input{background:var(--surface);border:1px solid var(--line);border-radius:8px;font-size:13px;padding:12px;color:var(--ink);min-width:0;}.address input{flex:1;}.address button,.follow{background:var(--accent);color:var(--on-accent);border-radius:8px;padding:12px 18px;font-size:12px;}.discovery-grid{display:grid;grid-template-columns:minmax(0,1.3fr) minmax(280px,.8fr);gap:30px;align-items:start;}.categories{display:flex;flex-wrap:wrap;gap:6px;margin:14px 0 20px;}.categories button{font-size:11px;border:1px solid var(--line);border-radius:20px;padding:6px 11px;}.categories button[aria-pressed=true]{background:var(--selected);color:var(--accent);}.browse input{width:100%;}.sources{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:10px;}.source{display:flex;gap:14px;padding:20px 15px;align-items:start;text-align:left;background:var(--surface);border:1px solid var(--line);border-radius:10px;}.source:hover,.chosen{border-color:var(--accent);}.mark{display:grid;place-items:center;flex-shrink:0;width:32px;height:32px;background:var(--selected);border-radius:8px;font-weight:600;font-size:13px;color:var(--accent);}.source strong{display:block;font-size:14px;margin:4px 0 8px;}.source small,.preview-header>small{font-size:9px;letter-spacing:.08em;text-transform:uppercase;color:var(--muted);}.source p{font-size:11px;line-height:1.6;color:var(--muted);}.arrow{margin-left:auto;color:var(--muted);font-size:13px;}aside{border:1px solid var(--line);border-radius:12px;background:var(--surface);padding:24px;max-height:75vh;overflow:auto;position:sticky;top:20px;}aside h2{font-size:22px;margin:8px 0;}aside .url{overflow-wrap:anywhere;font-size:11px;}label{display:grid;gap:7px;margin:20px 0 12px;font-size:11px;color:var(--muted);}.follow{width:100%;}button:disabled{opacity:.5;}h3{font-size:11px;color:var(--muted);margin:24px 0 12px;}.preview-post{border-top:1px solid var(--line);padding:16px 0;}.preview-post small,time{font-size:10px;color:var(--muted);}.preview-post h4{font-size:14px;line-height:1.55;margin:6px 0;}.empty{padding:30px 5px;color:var(--muted);font-size:12px;line-height:1.8;}.empty>span{font-size:40px;color:var(--accent);}.empty h2{color:var(--ink);font-size:20px;}.error{font-size:12px;color:var(--danger);}.candidate{display:grid;gap:8px;text-align:left;overflow-wrap:anywhere;padding:16px 0;border-bottom:1px solid var(--line);font-size:12px;}.candidate small{color:var(--muted);}@media(max-width:900px){.sources{grid-template-columns:1fr;}}@media(max-width:640px){.discovery-grid{grid-template-columns:1fr;}aside{position:static;max-height:none;}.address{flex-wrap:wrap;}.address input{flex-basis:100%;}}
</style>
