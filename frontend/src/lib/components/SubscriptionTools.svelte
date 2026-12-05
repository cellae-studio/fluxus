<script lang="ts">
 import Icon from './Icon.svelte';
 import { DatabaseService } from '#lib/services/backend.js';
 import type { Feed } from '#lib/services/backend.js';
 let {feeds, onsync, onbusy, locked,compact=false}:{feeds:Feed[];onsync:()=>Promise<void>;onbusy:(value:boolean)=>void;locked:boolean;compact?:boolean}=$props();
 let dialog:HTMLDialogElement|undefined=$state();
 let picked:number[]=$state([]);
 let category=$state('');
 let busy=$state(false);
 let confirmDelete=$state(false);
 let message=$state('');
 let failures:string[]=$state([]);
 let stopped=$state(false);
 let progress=$state(0);
 let total=$state(0);
 let importing=$state(false);
 function open(){picked=[];confirmDelete=false;message='';failures=[];dialog?.showModal();}
 async function edit(remove:boolean){
  if(!picked.length||busy)return;busy=true;onbusy(true);message='';failures=[];
  try{await DatabaseService.BulkEditFeeds(picked,category,remove);await onsync();message=remove?'Selected feeds and their articles deleted.':'Categories updated.';picked=[];confirmDelete=false;}
  catch(e){failures=[String(e)];}finally{busy=false;onbusy(false);}
 }
 async function exportFile(){
  busy=true;onbusy(true);
  try{if(await DatabaseService.ExportOPMLFile()) message='OPML file saved.';}
  catch(e){failures=[String(e)];}finally{busy=false;onbusy(false);}
 }
 async function importFile(event:Event){
  const input=event.currentTarget as HTMLInputElement;const file=input.files?.[0];if(!file||busy)return;
  busy=true;onbusy(true);importing=true;stopped=false;message='';failures=[];progress=0;total=0;
  let imported=0,skipped=0;
  try{
   if(file.size>1024*1024)throw new Error('OPML file must be 1 MB or smaller.');
   const sources=(await DatabaseService.ParseOPML(await file.text())) ?? [];total=sources.length;
   const existing=new Set(feeds.map(f=>f.url));
   for(const source of sources){
    if(stopped)break;
    if(existing.has(source.url)){skipped++;progress++;continue;}
    try{
     const feed=await DatabaseService.AddFeedWithCategory(source.url,source.category);
     existing.add(feed.url);imported++;
     try{await DatabaseService.UpdateFeedDetails(feed.id,source.title,source.category);}catch(e){failures=[...failures,`${source.title}: added, but title could not be saved (${String(e)})`];}
    }catch(e){failures=[...failures,`${source.title}: ${String(e)}`];}
    progress++;
   }
   message=`${imported} feeds imported, ${skipped} existing skipped.${stopped?' Import stopped.':''}`;
  }catch(e){failures=[...failures,String(e)];}
  finally{try{await onsync();}catch(e){failures=[...failures,String(e)];}busy=false;onbusy(false);importing=false;input.value='';}
 }
</script>

<button id="subscription-tools-trigger" class="du-btn du-btn-ghost du-btn-sm" aria-label="Manage sources" title="Manage sources" disabled={locked} onclick={open}><Icon name="rss" size={15}/>{#if !compact}<span>Manage sources</span>{/if}</button>
<dialog bind:this={dialog} oncancel={(event)=>{if(busy){event.preventDefault();stopped=true;}}}>
 <header><h2>Manage feeds</h2><button disabled={busy} aria-label="Close dialog" onclick={()=>dialog?.close()}>×</button></header>
 <section class="transfer"><h3>Transfer subscriptions</h3><p>OPML files contain feed URLs and categories, not articles.</p><div class="transfer-actions"><label class="file-label" class:disabled={busy}>Import OPML<input type="file" accept=".opml,.xml,text/xml,application/xml" onchange={importFile} disabled={busy}/></label><button disabled={busy} onclick={exportFile}>Export OPML</button></div></section>
 {#if importing}<div role="status"><p>Importing feeds: {progress} / {total}</p><progress max={total||1} value={progress}></progress><button class="stop" onclick={()=>stopped=true} disabled={stopped}>{stopped?'Waiting for current request…':'Stop import'}</button></div>{/if}
 {#if message}<p role="status" class="message">{message}</p>{/if}
 {#if failures.length}<div role="alert" class="errors">{#each failures as failure}<p>{failure}</p>{/each}</div>{/if}
 <section><div class="list-heading"><h3>Bulk edit</h3><button disabled={busy||!feeds.length} onclick={()=>picked=picked.length===feeds.length?[]:feeds.map(f=>f.id)}>{picked.length===feeds.length && feeds.length?'Deselect all':'Select all'}</button></div>
  <div class="feed-list">{#each feeds as feed (feed.id)}<label><input type="checkbox" bind:group={picked} value={feed.id} disabled={busy}/><span>{feed.title}<small>{feed.category||'Uncategorized'}</small></span></label>{:else}<p>No feeds yet.</p>{/each}</div>
  <div class="bulk"><label>Category<input bind:value={category} maxlength="80" placeholder="Blank = Uncategorized" disabled={busy}/></label><button disabled={busy||!picked.length} onclick={()=>edit(false)}>Move selected ({picked.length})</button></div>
  {#if confirmDelete}<div class="delete-confirm"><p>{picked.length} feeds and all their articles will be deleted. This cannot be undone.</p><button class="danger" disabled={busy||!picked.length} onclick={()=>edit(true)}>Delete feeds and articles</button><button disabled={busy} onclick={()=>confirmDelete=false}>Cancel</button></div>
  {:else}<button class="danger" disabled={busy||!picked.length} onclick={()=>confirmDelete=true}>Delete selected feeds…</button>{/if}
 </section>
</dialog>

<style>

 dialog{margin:auto;width:min(600px,calc(100vw - 32px));max-height:calc(100dvh - 40px);overflow:auto;border:1px solid var(--line);border-radius:18px;background:var(--surface);color:var(--ink);padding:28px;}dialog::backdrop{background:#101b2b80;backdrop-filter:blur(6px);}
 header,.list-heading{display:flex;align-items:center;justify-content:space-between;gap:20px;}h2{font-size:20px;font-weight:500;letter-spacing:-.03em;}header>button{font-size:24px;color:var(--muted);}section{border-top:1px solid var(--line);margin-top:24px;padding-top:24px;}h3{font-size:13px;font-weight:600;}p{font-size:12px;line-height:1.7;color:var(--muted);margin:10px 0;}.transfer-actions{display:flex;flex-wrap:wrap;gap:18px;margin-top:16px;}button,.file-label{cursor:pointer;color:var(--accent);font-size:12px;}button:disabled,.disabled{opacity:.4;cursor:default;}.file-label input{display:block;font-size:11px;max-width:260px;margin-top:8px;}.list-heading>button{font-size:11px;}
 .feed-list{max-height:240px;overflow:auto;margin-top:16px;}.feed-list>label{display:flex;align-items:center;gap:12px;padding:12px 4px;border-bottom:1px solid var(--line);font-size:12px;}.feed-list input{border-color:var(--line);border-radius:4px;background:var(--canvas);color:var(--accent);}small{display:block;color:var(--muted);font-size:10px;margin-top:4px;}.bulk{display:flex;gap:16px;align-items:end;margin:20px 0;flex-wrap:wrap;}.bulk label{font-size:11px;color:var(--muted);}.bulk input{display:block;border:1px solid var(--line);border-radius:8px;padding:9px 12px;background:var(--canvas);color:var(--ink);font-size:12px;margin-top:6px;}.bulk button{padding:10px;border:1px solid var(--line);border-radius:8px;}.danger{color:var(--danger);}.delete-confirm{background:var(--danger-surface);padding:16px;border-radius:10px;}.delete-confirm button{margin-right:20px;}.errors{max-height:180px;overflow:auto;}.errors p{color:var(--danger);}.message{color:var(--accent);}progress{width:100%;accent-color:var(--accent);}.stop{margin:10px 0;}
</style>
