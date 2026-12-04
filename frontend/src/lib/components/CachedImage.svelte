<script lang="ts">
 import { localAssetURL, assetCacheRevision } from '#lib/reader/localAsset.js';
 let {src,alt='',loading='lazy',onerror}:{src:string;alt?:string;loading?:'lazy'|'eager';onerror?:()=>void}=$props();
 let resolved=$state('');
 $effect(()=>{void $assetCacheRevision;const address=src;let alive=true;void localAssetURL(address).then(value=>{if(alive)resolved=value;});return()=>{alive=false;};});
 function failed(){if(resolved!==src){resolved=src;}else{onerror?.();}}
</script>
{#if resolved}<img src={resolved} {alt} {loading} decoding="async" referrerpolicy="no-referrer" onerror={failed}/>{/if}
