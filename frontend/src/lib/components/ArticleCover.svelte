<script lang="ts">
 let {src='',label='',shape='wide'}:{src?:string;label?:string;shape?:'wide'|'square'|'portrait'}=$props();
 let failed=$state(false);
 $effect(()=>{void src;failed=false;});
</script>
<div class="cover" class:square={shape==='square'} class:portrait={shape==='portrait'}>
 {#if src&&!failed}<img {src} alt={label} loading="lazy" decoding="async" referrerpolicy="no-referrer" onerror={()=>failed=true}/>{:else}<div class="placeholder" aria-hidden="true"><span>{label.trim().charAt(0).toUpperCase()||'F'}</span></div>{/if}
</div>
<style>
 .cover{width:100%;aspect-ratio:16/10;background:var(--selected);overflow:hidden;border-radius:10px;}.cover.square{aspect-ratio:1;}.cover.portrait{aspect-ratio:4/5;}img{display:block;width:100%;height:100%;object-fit:cover;transition:scale 350ms cubic-bezier(.2,.8,.2,1);}.cover:hover img{scale:1.025;}.placeholder{height:100%;display:grid;place-items:center;background:linear-gradient(140deg,var(--surface),var(--selected));border:1px solid var(--line);border-radius:inherit;}.placeholder span{font-family:Georgia,serif;font-size:clamp(36px,6vw,80px);font-style:italic;color:var(--accent);opacity:.35;}@media(prefers-reduced-motion:reduce){img{transition:none;}}
</style>
