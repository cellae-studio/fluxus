<script lang="ts">
 import { onMount } from 'svelte';
 export type Command = {id:string;label:string;shortcut?:string;disabled?:boolean;run:()=>void|Promise<void>};
 let {commands,onerror}:{commands:Command[];onerror:(error:unknown)=>void}=$props();
 let dialog:HTMLDialogElement|undefined=$state();
 let input:HTMLInputElement|undefined=$state();
 let query=$state('');let highlighted=$state(0);
 const matches=$derived(commands.filter(c=>c.label.toLocaleLowerCase('tr').includes(query.toLocaleLowerCase('tr'))));
 function open(){if(document.querySelector('dialog[open]'))return;query='';highlighted=0;dialog?.showModal();input?.focus();}
 async function run(command:Command){if(command.disabled)return;dialog?.close();try{await command.run();}catch(error){onerror(error);}}
 onMount(()=>{const handler=(event:KeyboardEvent)=>{if((event.metaKey||event.ctrlKey)&&event.key.toLowerCase()==='k'){event.preventDefault();if(dialog?.open)dialog.close();else open();}};window.addEventListener('keydown',handler);return()=>window.removeEventListener('keydown',handler);});
 function navigate(event:KeyboardEvent){if(event.key==='ArrowDown'||event.key==='ArrowUp'){event.preventDefault();highlighted=(highlighted+(event.key==='ArrowDown'?1:-1)+Math.max(1,matches.length))%Math.max(1,matches.length);document.getElementById(`command-${highlighted}`)?.scrollIntoView({block:'nearest'});}if(event.key==='Enter'){event.preventDefault();const command=matches[highlighted];if(command)void run(command);}}
</script>
<button class="palette-trigger" onclick={open} aria-label="Komut paletini aç">Komutlar <kbd>⌘ / Ctrl K</kbd></button>
<dialog bind:this={dialog} onkeydown={navigate} aria-label="Komut paleti">
 <header><input bind:this={input} bind:value={query} oninput={()=>highlighted=0} placeholder="Bir işlem ara…" aria-label="Komut ara" aria-controls="command-results" aria-activedescendant={matches.length?`command-${highlighted}`:undefined}/><button onclick={()=>dialog?.close()} aria-label="Komut paletini kapat">Esc</button></header>
 <div id="command-results" class="commands">{#each matches as command,i (command.id)}<button id={`command-${i}`} class:highlighted={i===highlighted} disabled={command.disabled} onpointermove={()=>highlighted=i} onclick={()=>run(command)}><span>{command.label}</span><kbd>{command.shortcut??''}</kbd></button>{:else}<p>Eşleşen komut yok.</p>{/each}</div>
 <footer>↑ ↓ gezin · Enter çalıştır · Esc kapat</footer>
</dialog>
<style>
 .palette-trigger{font-size:12px;color:var(--muted);display:flex;gap:10px;align-items:center;white-space:nowrap;}kbd{font-family:inherit;font-size:10px;color:var(--muted);}dialog{margin:15vh auto auto;width:min(520px,calc(100vw - 32px));max-height:70vh;border:1px solid var(--line);border-radius:16px;background:var(--surface);color:var(--ink);box-shadow:0 24px 80px #0003;}dialog::backdrop{background:#101b2b80;backdrop-filter:blur(6px);}header{display:flex;padding:18px;border-bottom:1px solid var(--line);gap:10px;}header input{flex:1;min-width:0;border:0;background:transparent;color:var(--ink);font-size:14px;padding:0;box-shadow:none;}header input:focus{outline:none;box-shadow:none;}header>button{font-size:10px;color:var(--muted);border:1px solid var(--line);border-radius:5px;padding:4px;}.commands{max-height:45vh;overflow:auto;padding:8px;}.commands button{display:flex;width:100%;justify-content:space-between;gap:16px;text-align:left;font-size:13px;padding:12px;border-radius:8px;}.commands button.highlighted{background:var(--selected);}.commands button:disabled{opacity:.4;}.commands p{font-size:12px;color:var(--muted);padding:20px;}footer{font-size:10px;color:var(--muted);padding:12px 18px;border-top:1px solid var(--line);}@media(max-width:700px){.palette-trigger>kbd{display:none;}}
</style>
