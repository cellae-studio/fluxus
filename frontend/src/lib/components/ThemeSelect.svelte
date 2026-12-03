<script lang="ts">
 import { onMount } from 'svelte';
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

<label class="ml-auto flex items-center gap-2 text-xs text-muted">
 <span>Theme</span>
 <select aria-label="Appearance theme" bind:value={preference} onchange={change} class="rounded-lg border border-line bg-surface px-3 py-2 text-sm text-ink">
  <option value="system">System</option>
  <option value="light">Light</option>
  <option value="dark">Dark</option>
 </select>
</label>
