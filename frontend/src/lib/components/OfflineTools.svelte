<script lang="ts">
 import { onMount } from 'svelte';
 import { DatabaseService } from '#lib/services/backend.js';
 import { readerSession } from '#lib/reader/session.js';
 import { richArticle } from '#lib/reader/rich.js';
 import { invalidateAssetCache } from '#lib/reader/localAsset.js';
 import Icon from './Icon.svelte';
 import type { Article, OfflineStatus } from '../../../bindings/fluxus/internal/services';
 let {active,locked,onbusy,onsync}:{active:Article|null;locked:boolean;onbusy:(value:boolean)=>void;onsync:()=>Promise<void>}=$props();
 let dialog:HTMLDialogElement|undefined=$state(),working=$state(false),preparing=$state(false),downloading=$state(false),error=$state(''),message=$state('');
 let status:OfflineStatus=$state({usedBytes:0,limitBytes:256*1024*1024,files:0}),limit=$state(256),includeMedia=$state(false),confirmClear=$state(false);
 const mb=(bytes:number)=>(bytes/1024/1024).toFixed(1);
 let alive=true;
 onMount(()=>()=>{alive=false;if(working)onbusy(false);});
 async function reload(current:()=>boolean=()=>alive){const result=await DatabaseService.OfflineStatus();if(current()){status=result;limit=Math.round(status.limitBytes/1024/1024);}}
 async function run(task:(current:()=>boolean)=>Promise<void>){if(!alive||working||locked)return;const session=readerSession.capture(),current=()=>alive&&readerSession.current(session);if(!current())return;working=true;onbusy(true);error='';message='';try{await readerSession.write(session,()=>task(current));if(current())await reload(current);}catch(cause){if(current())error=String(cause);}finally{if(alive){working=false;preparing=false;downloading=false;if(current())onbusy(false);}}}
 async function open(){dialog?.showModal();await run(current=>reload(current));}
 async function download(){
  if(!active)return;const article=active;
  await run(async(current)=>{
   const warnings:string[]=[];preparing=true;
   try{
    if(!article.contentText){try{
     const markup=await DatabaseService.FetchArticlePage(article.id);if(!current())return;
     const content=richArticle(markup,article.url,true);
     await DatabaseService.SaveArticleRichContent(article.id,content.text,content.markup);
    }catch(cause){if(!current())return;warnings.push(`Full text unavailable; the feed summary remains available offline. ${String(cause)}`);}}
    if(!current())return;preparing=false;downloading=true;
    const result=await DatabaseService.DownloadArticleOffline(article.id,includeMedia);if(!current())return;
    message=`${result.downloaded} files downloaded · ${result.cached} already cached.`;
    const failures=[...warnings,...(result.warnings??[])];if(failures.length)error=failures.join('\n');
   }finally{if(current()){invalidateAssetCache();if(active?.id===article.id)await onsync();}}
  });
 }
 async function clearDownloads(){const article=active;await run(async(current)=>{await DatabaseService.ClearOfflineDownloads();if(!current())return;invalidateAssetCache();if(article&&active?.id===article.id)await onsync();if(current()){confirmClear=false;message='Downloaded media removed. Your articles and notes are unchanged.';}});}
</script>
<button id="offline-tools-trigger" class="du-btn du-btn-ghost du-btn-sm" aria-label="Offline downloads" title="Offline downloads" disabled={locked} onclick={open}><Icon name="inbox" size={15}/></button>
<dialog bind:this={dialog} oncancel={(event)=>{if(working)event.preventDefault();}}><header><h2>Offline downloads</h2><button class="du-btn du-btn-ghost du-btn-sm" aria-label="Close offline downloads" disabled={working} onclick={()=>dialog?.close()}><Icon name="close" size={17}/></button></header><p>Keep article images and selected audio/video files on this device. Text and annotations already live in your local library. YouTube embeds require an internet connection.</p>{#if error}<p class="error" role="alert">{error}</p>{/if}{#if message}<p class="message" role="status">{message}</p>{/if}<div class="storage"><strong>{mb(status.usedBytes)} / {mb(status.limitBytes)} MB</strong><span>{status.files} downloaded files</span><progress max={status.limitBytes} value={status.usedBytes}></progress></div><form onsubmit={(event)=>{event.preventDefault();void run(()=>DatabaseService.SetOfflineLimit(limit));}}><label>Storage limit (MB)<input class="du-input du-input-sm" type="number" min="64" max="4096" step="1" bind:value={limit} disabled={working} required/></label><button class="du-btn du-btn-ghost du-btn-sm" disabled={working}>Save limit</button></form>{#if active}<section><h3>{active.title}</h3><label class="check"><input type="checkbox" bind:checked={includeMedia} disabled={working}/> Include the audio/video enclosure (up to 200 MB)</label><button class="du-btn du-btn-primary du-btn-sm" disabled={working} onclick={download}>{preparing?'Fetching full text…':downloading?'Downloading…':'Download current article'}</button>{#if downloading}<button class="du-btn du-btn-ghost du-btn-sm" onclick={()=>DatabaseService.CancelOfflineDownload()}>Cancel download</button>{/if}</section>{:else}<p>Open an article to download its images or media.</p>{/if}<section><label class="check"><input type="checkbox" bind:checked={confirmClear} disabled={working}/> Remove downloaded media files</label><button class="du-btn du-btn-ghost du-btn-sm error" disabled={working||!confirmClear} onclick={clearDownloads}>Clear downloads</button></section></dialog>
<style>
 dialog{margin:auto;padding:26px;width:min(620px,calc(100vw - 32px));max-height:calc(100dvh - 40px);overflow:auto;border:1px solid var(--line);border-radius:15px;background:var(--surface);color:var(--ink);}dialog::backdrop{background:#080e1880;backdrop-filter:blur(8px);}header{display:flex;align-items:center;justify-content:space-between;}h2{font-size:22px;letter-spacing:-.04em;}p{font-size:11px;color:var(--muted);line-height:1.8;margin:14px 0;white-space:pre-line;overflow-wrap:anywhere;}.storage{display:grid;gap:8px;margin:24px 0;font-size:12px;}.storage span{color:var(--muted);font-size:10px;}progress{width:100%;height:5px;accent-color:var(--accent);}form{display:flex;align-items:end;gap:12px;}label{font-size:11px;color:var(--muted);}form label{display:grid;gap:8px;}section{margin-top:24px;padding-top:22px;border-top:1px solid var(--line);}h3{font-size:14px;font-weight:550;line-height:1.6;margin-bottom:14px;}.check{display:flex;gap:8px;align-items:center;margin-bottom:16px;}.error{color:var(--danger);}.message{color:var(--success);}
</style>
