<script lang="ts">
 import CachedImage from './CachedImage.svelte';
 let {src='',label='',shape='wide'}:{src?:string;label?:string;shape?:'wide'|'square'|'portrait'}=$props();
 let failed=$state(false);
 $effect(()=>{void src;failed=false;});
</script>
<div class="cover" class:square={shape==='square'} class:portrait={shape==='portrait'}>
 {#if src&&!failed}<CachedImage {src} alt={label} onerror={()=>failed=true}/>{:else}<div class="placeholder" aria-hidden="true"><span>{label.trim().charAt(0).toUpperCase()||'F'}</span></div>{/if}
</div>
<style>
 .cover{width:100%;aspect-ratio:16/10;background:var(--selected);overflow:hidden;border-radius:10px;}.cover.square{aspect-ratio:1;}.cover.portrait{aspect-ratio:4/5;}.cover :global(img){display:block;width:100%;height:100%;object-fit:cover;transition:scale 350ms cubic-bezier(.2,.8,.2,1);}.cover:hover :global(img){scale:1.025;}.placeholder{height:100%;display:grid;place-items:center;background:var(--selected);border:1px solid var(--line);border-radius:inherit;}.placeholder span{font-family:inherit;font-size:clamp(24px,4vw,46px);font-weight:550;letter-spacing:-.06em;color:var(--accent);opacity:.35;}@media(prefers-reduced-motion:reduce){.cover :global(img){transition:none;}}
</style>
