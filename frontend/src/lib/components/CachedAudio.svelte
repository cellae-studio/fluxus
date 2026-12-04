<script lang="ts">
 import {tick} from 'svelte';
 import {localAssetURL,assetCacheRevision} from '#lib/reader/localAsset.js';
 let {src,label}:{src:string;label:string}=$props();let resolved=$state('');
 let player:HTMLAudioElement|undefined=$state();
 let previousAddress='',position=0,playing=false;
 $effect(()=>{void $assetCacheRevision;const address=src;let alive=true;void localAssetURL(address).then(value=>{if(!alive||resolved===value)return;const sameSource=address===previousAddress;position=sameSource?(player?.currentTime??0):0;playing=sameSource&&!!player&&!player.paused;previousAddress=address;resolved=value;void tick().then(()=>{if(alive&&playing&&player)void player.play().catch(()=>{});});});return()=>{alive=false;};});
 function restorePlayback(){if(!player)return;if(position>0)player.currentTime=Number.isFinite(player.duration)?Math.min(position,player.duration):position;position=0;if(playing){playing=false;void player.play().catch(()=>{});}}
</script>
{#if resolved}<audio bind:this={player} controls preload="none" src={resolved} aria-label={label} onloadedmetadata={restorePlayback}></audio>{/if}
<style>audio{width:100%;height:34px;}</style>
