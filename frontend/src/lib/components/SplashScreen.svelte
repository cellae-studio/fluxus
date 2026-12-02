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
 <div class="splash" class:leaving role="status" aria-live="polite" aria-label="Fluxus açılıyor" aria-busy={!ready}>
  <div class="ambient" aria-hidden="true"></div>
  <div class="brand">
   <div class="emblem">
    <div class="logo-tile"><img src={logo} alt="" width="88" height="88" /></div>
   </div>
   <h1>fluxus</h1>
   <div class="loading" aria-hidden="true"><span></span></div>
   <span class="status">{ready ? 'Hazır' : 'Haberler yükleniyor…'}</span>
  </div>
 </div>
{/if}

<style>
 .splash { position:fixed; inset:0; z-index:1000; display:grid; place-items:center; overflow:hidden; background:var(--canvas); color:var(--ink); isolation:isolate; opacity:1; transition:opacity 400ms ease, visibility 400ms; }
 .splash.leaving { opacity:0; visibility:hidden; pointer-events:none; }
 .ambient { position:absolute; inset:-25%; z-index:-1; background:radial-gradient(ellipse at 30% 35%, var(--glow) 0%, transparent 45%), radial-gradient(ellipse at 70% 65%, var(--halo), transparent 40%); animation:drift 8s ease-in-out infinite alternate; }
 .brand { text-align:center; padding:24px; animation:arrive 700ms cubic-bezier(.16,1,.3,1) both; }
 .emblem { position:relative; width:120px; height:120px; display:grid; place-items:center; margin:0 auto 20px; }
 .logo-tile { width:88px; height:88px; border-radius:24px; overflow:hidden; box-shadow:0 16px 40px -16px var(--shadow),0 0 0 1px var(--line); animation:settle .5s cubic-bezier(.16,1,.3,1) both; }
 .logo-tile img { display:block; width:100%; height:100%; }

 h1 { margin:0; font-size:clamp(42px,7vw,58px); font-weight:600; line-height:1.15; letter-spacing:-.065em; }

 .loading { width:104px; height:2px; margin:24px auto 0; overflow:hidden; border-radius:4px; background:var(--line); }
 .loading span { display:block; width:45%; height:100%; border-radius:inherit; background:var(--accent); animation:flow 1.5s ease-in-out infinite; }
 .status { display:block; margin-top:14px; color:var(--muted); font-size:10px; letter-spacing:.05em; }

 @keyframes arrive { from { opacity:0; transform:translateY(12px); } to { opacity:1; transform:translateY(0); } }
 @keyframes settle { from { transform:translateY(8px) scale(.92); } to { transform:translateY(0) scale(1); } }
 @keyframes flow { from { transform:translateX(-110%); } to { transform:translateX(330%); } }
 @keyframes drift { to { transform:translate(3%,2%); } }
 @media (prefers-reduced-motion:reduce) { .brand,.logo-tile,.ambient,.loading span { animation:none; } .loading span { width:100%; } .splash { transition-duration:1ms; } }
</style>
