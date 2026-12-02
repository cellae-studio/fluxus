<script lang="ts">
  import {onMount} from 'svelte';
  import logo from '#lib/assets/fluxus.svg';
  import {Events, WML} from "@wailsio/runtime";
  import {GreetService} from "#lib/services/backend.js";

  const wailsVersion = "v3.0.0";

  let name: string = $state('');
  let time: string = $state('Listening for Time event...');

  let titleNameEl: HTMLElement;
  let toastEl: HTMLElement;
  let resultEl: HTMLElement;
  let toastTimer: ReturnType<typeof setTimeout>;

  onMount(() => {
    const unsubscribe = Events.On('time', (v) => {
      // On a narrow screen the full RFC1123 stamp is too wide for the footer, so
      // show just the clock time there (matching the CSS breakpoint).
      const full = v.data;
      const compact = (full.match(/\d{1,2}:\d{2}:\d{2}/) || [full])[0];
      time = window.matchMedia('(max-width: 640px)').matches ? compact : full;
    });
    // Wire up data-wml-openURL links (logos + footer "Docs" link).
    WML.Reload();
    return () => {
      unsubscribe();
      clearTimeout(toastTimer);
    };
  });

  // Crossfade the framework word in the heading ("Wails + Svelte") to the name
  // the user entered ("Wails + <name>"): the old word fades out while the new one
  // fades in over the same spot.
  function swapTitleName(name: string): void {
    const current = titleNameEl.querySelector('.title-name-text:not(.is-outgoing)');
    if (!current || current.textContent === name) {
      return;
    }
    const incoming = document.createElement('span');
    incoming.className = 'title-name-text is-entering';
    incoming.textContent = name;
    current.classList.add('is-outgoing');
    titleNameEl.appendChild(incoming);
    // Force a reflow so the transitions run from the starting state.
    void incoming.offsetWidth;
    incoming.classList.remove('is-entering');
    current.classList.add('is-leaving');
    current.addEventListener('transitionend', () => current.remove(), {once: true});
  }

  // Pop the toast with the message Go returned, then auto-dismiss it.
  function showToast(message: string): void {
    resultEl.innerText = message;
    toastEl.classList.add('is-visible');
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => toastEl.classList.remove('is-visible'), 4000);
  }

  const doGreet = (): void => {
    let n = name || 'anonymous';
    swapTitleName(n);
    GreetService.Greet(n).then(showToast).catch(console.error);
  }
</script>

<main class="app-container">
  <img src={logo} alt="Fluxus" class="mb-6 h-20 w-20 rounded-2xl" />
  <h1 class="title"><span class="title-accent">Wails +</span> <span class="title-name" bind:this={titleNameEl}><span class="title-name-text">Svelte</span></span></h1>
  <p class="subtitle text-balance">Build beautiful cross-platform apps with Go and SvelteKit.</p>

  <div class="greet">
    <div class="input-box">
      <svg class="input-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2"/><circle cx="12" cy="7" r="4"/></svg>
      <input aria-label="input" class="input" bind:value={name} type="text" placeholder="Your name" autocomplete="off"/>
      <button aria-label="greet-btn" class="btn" onclick={doGreet}>Greet
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><line x1="5" y1="12" x2="19" y2="12"/><polyline points="12 5 19 12 12 19"/></svg>
      </button>
    </div>
  </div>
</main>

<div class="toast" bind:this={toastEl} role="status" aria-live="polite">
  <span class="toast-label">From Go</span>
  <span aria-label="result" class="toast-msg" bind:this={resultEl}></span>
</div>
