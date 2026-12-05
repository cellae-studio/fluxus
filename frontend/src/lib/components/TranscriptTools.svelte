<script lang="ts">
 import {onMount} from 'svelte';
 import {DatabaseService} from '#lib/services/backend.js';
 import {readerSession} from '#lib/reader/session.js';
 import type {Article,TranscriptCue} from '../../../bindings/fluxus/internal/services';
 let {article,locked,onbusy}:{article:Article;locked:boolean;onbusy:(value:boolean)=>void}=$props();
 let cues:TranscriptCue[]=$state([]),query=$state(''),error=$state(''),working=$state(false),expanded=$state(false);let alive=true,request=0,busyOwner=0;
 const visible=$derived(cues.filter(cue=>!query||cue.text.toLocaleLowerCase().includes(query.toLocaleLowerCase())).slice(0,500));
 const stamp=(time:number)=>`${Math.floor(time/60)}:${String(Math.floor(time%60)).padStart(2,'0')}`;
 function releaseBusy(ticket=busyOwner){if(!ticket||busyOwner!==ticket)return;busyOwner=0;working=false;onbusy(false);}
 onMount(()=>{
  const session=readerSession.capture(),id=article.id,ticket=++request,valid=()=>alive&&ticket===request&&article.id===id&&readerSession.current(session);
  void DatabaseService.ArticleTranscript(id).then(result=>{if(valid())cues=result??[];}).catch(cause=>{if(valid())error=String(cause);});
  const reset=()=>{++request;releaseBusy();cues=[];error='';expanded=false;};
  window.addEventListener('fluxus:library-reset',reset);
  return()=>{alive=false;++request;releaseBusy();window.removeEventListener('fluxus:library-reset',reset);};
 });
 async function load(file?:File){
  if(!alive||working||locked)return;const session=readerSession.capture(),id=article.id,ticket=++request;const valid=()=>alive&&ticket===request&&article.id===id&&readerSession.current(session);if(!valid())return;busyOwner=ticket;working=true;onbusy(true);error='';
  try{if(file&&file.size>2*1024*1024)throw new Error('Choose a transcript smaller than 2 MB.');const text=file?await file.text():await DatabaseService.FetchPublishedTranscript(id);if(!valid())return;const result=await readerSession.write(session,()=>DatabaseService.SaveTranscript(id,text));if(valid()){cues=result??[];expanded=true;}}
  catch(cause){if(valid())error=String(cause);}finally{releaseBusy(ticket);}
 }
</script>
<section class="transcript"><header><button class="du-btn du-btn-ghost du-btn-sm" aria-expanded={expanded} onclick={()=>expanded=!expanded}>Transcript {cues.length?`· ${cues.length} passages`:''}</button><div>{#if article.transcriptUrl}<button class="du-btn du-btn-ghost du-btn-xs" disabled={locked||working} onclick={()=>load()}>Load publisher transcript</button>{/if}<label class="du-btn du-btn-ghost du-btn-xs" class:unavailable={locked||working}>Import text<input type="file" accept=".vtt,.srt,.txt,text/plain,text/vtt" disabled={locked||working} onchange={(event)=>{const file=event.currentTarget.files?.[0];event.currentTarget.value='';if(file)void load(file);}}/></label></div></header>{#if error}<p role="alert">{error}</p>{/if}{#if expanded}<p>Import SRT, WebVTT or plain text. Timed passages seek the podcast; imported speech is also included in library search.</p><input class="du-input du-input-sm" aria-label="Search transcript" placeholder="Search spoken words…" bind:value={query}/><div class="passages">{#each visible as cue,index (`${cue.start}:${index}`)}{#if cue.timed}<button disabled={locked||working} onclick={()=>window.dispatchEvent(new CustomEvent('fluxus:podcast-seek',{detail:{articleId:article.id,time:cue.start}}))}><time>{stamp(cue.start)}</time><span>{cue.text}</span></button>{:else}<p class="untimed">{cue.text}</p>{/if}{:else}<p>{cues.length?'No matching passages.':'No transcript imported yet.'}</p>{/each}{#if cues.length>500}<p>Showing up to 500 matches. Search to narrow the transcript.</p>{/if}</div>{/if}</section>
<style>.transcript{margin:24px 0;border-block:1px solid var(--line);padding:12px 0;}header{display:flex;align-items:center;justify-content:space-between;gap:10px;flex-wrap:wrap;}header>div{display:flex;align-items:center;gap:4px;}input[type=file]{display:none;}.unavailable{opacity:.4;}p{font-size:11px;line-height:1.8;color:var(--muted);margin:12px 0;}p[role=alert]{color:var(--danger);}.passages{max-height:360px;overflow:auto;margin-top:12px;}.passages button{display:flex;gap:18px;width:100%;text-align:left;padding:12px 8px;border-bottom:1px solid var(--line);font-size:12px;line-height:1.8;}.passages button:hover{background:var(--selected);}time{color:var(--accent);font-variant-numeric:tabular-nums;flex-shrink:0;}.untimed,.passages span{white-space:pre-wrap;}</style>
