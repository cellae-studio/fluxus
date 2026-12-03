<script lang="ts">
 import { onMount } from 'svelte';
 import Icon from './Icon.svelte';
 export type Command = {id:string;label:string;category?:string;shortcut?:string;disabled?:boolean;run:()=>void|Promise<void>};
 let {commands,onerror,compact=false,suppressed=false,id='command-palette-trigger'}:{commands:Command[];onerror:(error:unknown)=>void;compact?:boolean;suppressed?:boolean;id?:string}=$props();
 let dialog:HTMLDialogElement|undefined=$state();
 let input:HTMLInputElement|undefined=$state();
 let query=$state('');let highlighted=$state(0);
 const matches=$derived(commands.filter(c=>c.label.toLowerCase().includes(query.toLowerCase())).slice(0,60));
 function open(){if(suppressed||document.querySelector('dialog[open]'))return;query='';highlighted=0;dialog?.showModal();input?.focus();}
 async function run(command:Command){if(command.disabled)return;dialog?.close();try{await command.run();}catch(error){onerror(error);}}
 onMount(()=>{const handler=(event:KeyboardEvent)=>{if((event.metaKey||event.ctrlKey)&&event.key.toLowerCase()==='k'){event.preventDefault();if(suppressed)return;if(dialog?.open)dialog.close();else open();}};window.addEventListener('keydown',handler);return()=>window.removeEventListener('keydown',handler);});
 function navigate(event:KeyboardEvent){if(event.key==='ArrowDown'||event.key==='ArrowUp'){event.preventDefault();highlighted=(highlighted+(event.key==='ArrowDown'?1:-1)+Math.max(1,matches.length))%Math.max(1,matches.length);document.getElementById(`command-${highlighted}`)?.scrollIntoView({block:'nearest'});}if(event.key==='Enter'){event.preventDefault();const command=matches[highlighted];if(command)void run(command);}}
</script>
<button {id} class="palette-trigger" class:compact onclick={open} aria-label="Open command palette" title={compact?'Search commands (⌘ / Ctrl K)':undefined}><Icon name="search" size={14}/>{#if !compact}<span>Search or jump to…</span><kbd>⌘ K</kbd>{/if}</button>
<dialog bind:this={dialog} onkeydown={navigate} aria-label="Command palette">
 <header><input bind:this={input} bind:value={query} oninput={()=>highlighted=0} placeholder="Commands, sources, and recent stories…" aria-label="Search commands" aria-controls="command-results" aria-activedescendant={matches.length?`command-${highlighted}`:undefined}/><button onclick={()=>dialog?.close()} aria-label="Close command palette">Esc</button></header>
 <div id="command-results" class="commands">{#each matches as command,i (command.id)}<button id={`command-${i}`} class:highlighted={i===highlighted} disabled={command.disabled} onpointermove={()=>highlighted=i} onclick={()=>run(command)}><span><strong>{command.label}</strong><small>{command.category??'Action'}</small></span><kbd>{command.shortcut??''}</kbd></button>{:else}<p>No matching commands.</p>{/each}</div>
 <footer>↑ ↓ navigate · Enter run · Esc close</footer>
</dialog>
<style>
 .palette-trigger.compact{display:grid;place-items:center;width:27px;height:27px;padding:0;border-color:transparent;background:transparent;flex-shrink:0;}.palette-trigger.compact:hover{background:var(--hover);color:var(--ink);}
 .palette-trigger{display:flex;align-items:center;gap:8px;width:100%;border:1px solid var(--line);border-radius:7px;background:var(--canvas);color:var(--subtle);padding:8px 9px;font-size:10px;white-space:nowrap;}.palette-trigger span{flex:1;text-align:left;}.palette-trigger>kbd{font-size:8px;letter-spacing:-.03em;}kbd{font-family:inherit;font-size:10px;color:var(--muted);}dialog{margin:15vh auto auto;width:min(520px,calc(100vw - 32px));max-height:70vh;border:1px solid var(--line);border-radius:16px;background:var(--surface);color:var(--ink);box-shadow:0 24px 80px #0003;}dialog::backdrop{background:#101b2b80;backdrop-filter:blur(6px);}header{display:flex;padding:18px;border-bottom:1px solid var(--line);gap:10px;}header input{flex:1;min-width:0;border:0;background:transparent;color:var(--ink);font-size:14px;padding:0;box-shadow:none;}header input:focus{outline:none;box-shadow:none;}header>button{font-size:10px;color:var(--muted);border:1px solid var(--line);border-radius:5px;padding:4px;}.commands{max-height:45vh;overflow:auto;padding:8px;}.commands button{display:flex;width:100%;justify-content:space-between;gap:16px;text-align:left;font-size:13px;padding:12px;border-radius:8px;}.commands strong{font-size:12px;font-weight:500;}.commands small{display:block;color:var(--muted);font-size:9px;margin-top:4px;}.commands button.highlighted{background:var(--selected);}.commands button:disabled{opacity:.4;}.commands p{font-size:12px;color:var(--muted);padding:20px;}footer{font-size:10px;color:var(--muted);padding:12px 18px;border-top:1px solid var(--line);}
</style>
