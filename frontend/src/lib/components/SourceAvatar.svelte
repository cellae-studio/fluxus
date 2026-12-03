<script lang="ts">
 import type { Feed } from '#lib/services/backend.js';
 let {feed,size=24}:{feed?:Feed;size?:number}=$props();
 let failed=$state(false);
 $effect(()=>{void feed?.iconUrl;failed=false;});
</script>
<span class="source-avatar" style={`--avatar-size:${size}px`} aria-hidden="true">{#if feed?.iconUrl&&!failed}<img src={feed.iconUrl} alt="" loading="lazy" referrerpolicy="no-referrer" onerror={()=>failed=true}/>{:else}<span>{feed?.title.trim().charAt(0).toUpperCase()||'F'}</span>{/if}</span>
<style>
 .source-avatar{width:var(--avatar-size);height:var(--avatar-size);flex-shrink:0;display:inline-grid;place-items:center;border-radius:calc(var(--avatar-size)*.26);background:color-mix(in srgb,var(--accent) 10%,var(--surface));color:var(--accent);border:1px solid color-mix(in srgb,var(--accent) 12%,transparent);font-size:calc(var(--avatar-size)*.42);font-weight:650;line-height:1;}img{width:100%;height:100%;object-fit:contain;border-radius:inherit;}
</style>
