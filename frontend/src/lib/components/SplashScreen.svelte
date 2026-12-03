<script lang="ts">
 import { onMount } from 'svelte';
 import logo from '#lib/assets/fluxus.svg';
 let { ready = false, oncomplete }: { ready: boolean; oncomplete: () => void } = $props();
 let minimumElapsed = $state(false);
 let dismissed = $state(false);
 let leaving = $state(false);
 onMount(() => {
  const timer = setTimeout(() => minimumElapsed = true, 500);
  return () => clearTimeout(timer);
 });
 $effect(() => {
  if (!ready || !minimumElapsed) return;
  leaving = true;
  const timer = setTimeout(() => { dismissed = true; oncomplete(); }, 400);
  return () => clearTimeout(timer);
 });
</script>

{#if !dismissed}
 <div class="splash" class:leaving role="status" aria-live="polite" aria-label="Opening Fluxus" aria-busy={!ready}>
  <div class="brand"><div class="logo-tile"><img src={logo} alt="" width="60" height="60"/></div><h1>fluxus<span>.</span></h1><p>Your reading space.</p><div class="loading" aria-hidden="true"><span></span></div><span class="status">{ready?'Ready':'Opening your library…'}</span></div>
 </div>
{/if}
<style>
 .splash{position:fixed;inset:0;z-index:1000;display:grid;place-items:center;background:var(--sidebar);color:var(--ink);opacity:1;transition:opacity 350ms,visibility 350ms;}.splash.leaving{opacity:0;visibility:hidden;pointer-events:none;}.brand{text-align:center;padding:32px;animation:arrive 450ms cubic-bezier(.2,.8,.2,1) both;}.logo-tile{width:60px;height:60px;border-radius:16px;overflow:hidden;margin:0 auto 20px;box-shadow:0 0 0 1px var(--line),0 8px 24px #0001;}.logo-tile img{display:block;width:100%;height:100%;}h1{font-size:32px;font-weight:650;letter-spacing:-.065em;line-height:1.2;}h1>span{color:var(--accent);}.brand>p{font-size:11px;color:var(--muted);margin-top:9px;}.loading{height:2px;width:88px;margin:30px auto 0;background:var(--line);border-radius:2px;overflow:hidden;}.loading span{display:block;width:45%;height:100%;background:var(--accent);animation:flow 1.5s ease-in-out infinite;}.status{display:block;color:var(--subtle);font-size:9px;margin-top:12px;}@keyframes arrive{from{transform:translateY(8px);}to{transform:translateY(0);}}@keyframes flow{from{transform:translateX(-110%);}to{transform:translateX(330%);}}@media(prefers-reduced-motion:reduce){.brand,.loading span{animation:none;}.loading span{width:100%;}.splash{transition-duration:1ms;}}
</style>
