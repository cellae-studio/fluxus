<script lang="ts">
 import {onMount} from 'svelte';
 import {DatabaseService} from '#lib/services/backend.js';
 import Icon from './Icon.svelte';
 let {onpreview}:{onpreview:(url:string)=>Promise<void>}=$props();
 let instance=$state('https://rsshub.app'),route=$state(''),busy=$state(false),error=$state('');
 let alive=true;
 onMount(()=>{try{instance=localStorage.getItem('fluxus-rsshub-instance')||instance;}catch{}return()=>{alive=false;};});
 async function preview(){if(!alive||busy)return;busy=true;error='';try{const address=await DatabaseService.RSSHubURL(instance,route);if(!alive)return;try{localStorage.setItem('fluxus-rsshub-instance',instance);}catch{}await onpreview(address);}catch(cause){if(alive)error=String(cause);}finally{if(alive)busy=false;}}
</script>
<details class="hub"><summary><Icon name="rss" size={17}/><span>Connect an RSSHub route</span><Icon name="down" size={14}/></summary><p>Use an RSSHub instance to follow supported websites that do not publish their own feed. Route availability and authentication depend on that instance.</p><form onsubmit={(event)=>{event.preventDefault();void preview();}}><label>Instance URL<input class="du-input du-input-sm" type="url" bind:value={instance} required disabled={busy}/></label><label>Route<input class="du-input du-input-sm" bind:value={route} placeholder="/telegram/channel/channel_name" required disabled={busy}/></label><button class="du-btn du-btn-primary du-btn-sm" disabled={busy}>{busy?'Loading…':'Preview route'}</button></form><div class="links"><button disabled={busy} onclick={()=>route='/telegram/channel/awesomeRSSHub'}>Telegram example</button><a href="https://docs.rsshub.app/" target="_blank" rel="noopener noreferrer">Browse documented routes ↗</a></div>{#if error}<p class="error" role="alert">{error}</p>{/if}</details>
<style>
 .hub{border:1px solid var(--line);border-radius:11px;padding:16px 20px;margin-bottom:28px;background:var(--surface);}summary{display:flex;gap:10px;align-items:center;list-style:none;font-size:12px;color:var(--accent);}summary span{flex:1;}summary::-webkit-details-marker{display:none;}p{font-size:11px;line-height:1.8;color:var(--muted);margin:14px 0;}form{display:grid;grid-template-columns:1fr 1fr auto;gap:12px;align-items:end;}label{display:grid;gap:7px;font-size:10px;color:var(--muted);}input{width:100%;}.links{display:flex;gap:20px;flex-wrap:wrap;font-size:10px;color:var(--accent);margin-top:16px;}.error{color:var(--danger);}@media(max-width:900px){form{grid-template-columns:1fr;}form>button{justify-self:start;}}
</style>
