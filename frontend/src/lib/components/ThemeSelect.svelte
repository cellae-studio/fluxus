<script lang="ts">
 import { onMount } from 'svelte';
 import Icon from './Icon.svelte';
 type Theme = 'system' | 'light' | 'dark';
 let preference: Theme = $state('system');
 function valid(value: string | null): Theme {
  return value === 'light' || value === 'dark' ? value : 'system';
 }
 onMount(() => {
  const media = window.matchMedia('(prefers-color-scheme: dark)');
  try { preference = valid(localStorage.getItem('fluxus-theme')); } catch { /* Use system preference when storage is unavailable. */ }
  const apply = () => {
   document.documentElement.dataset.theme = preference === 'system' ? (media.matches ? 'dark' : 'light') : preference;
  };
  apply();
  const changed = () => apply();
  const storage = (event: StorageEvent) => {
   if (event.key === 'fluxus-theme' || event.key === null) { preference = valid(event.newValue); apply(); }
  };
  media.addEventListener('change', changed);
  window.addEventListener('storage', storage);
  return () => { media.removeEventListener('change', changed); window.removeEventListener('storage', storage); };
 });
 function change() {
  document.documentElement.dataset.theme = preference === 'system'
   ? (window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light') : preference;
  try { localStorage.setItem('fluxus-theme', preference); } catch { /* Theme still works for this session. */ }
 }
</script>

<label class="theme-select" title="Appearance"><Icon name={preference==='dark'?'moon':preference==='light'?'sun':'monitor'} size={14}/><select aria-label="Appearance theme" bind:value={preference} onchange={change}><option value="system">System</option><option value="light">Light</option><option value="dark">Dark</option></select></label>
<style>
 .theme-select{display:flex;align-items:center;gap:5px;padding:0 3px;color:var(--muted);}select{border:0;box-shadow:none;background-color:transparent;color:var(--muted);font-size:10px;padding:5px 18px 5px 0;min-width:58px;cursor:pointer;}select:focus{box-shadow:none;}@media(max-width:640px){.theme-select{gap:3px;}.theme-select :global(svg){display:none;}select{font-size:9px;min-width:54px;}}
</style>
