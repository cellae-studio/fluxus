<script lang="ts">
 import RichNodes from './RichNodes.svelte';
 import { textSegments, richTags, type RichNode } from '#lib/reader/rich.js';
 let {nodes,query=''}:{nodes:RichNode[];query?:string}=$props();
</script>
{#each nodes as node}
 {#if node.tag==='#text'}{#each textSegments(node.text??'',query) as segment}{#if segment.match}<mark data-find-match>{segment.text}</mark>{:else}{segment.text}{/if}{/each}
 {:else if node.tag==='img'}<img src={node.src} alt={node.alt??''} loading="lazy" decoding="async" referrerpolicy="no-referrer"/>
 {:else if node.tag==='br'}<br/>
 {:else if node.tag==='hr'}<hr/>
 {:else if node.tag==='a'}<a href={node.href||undefined} target="_blank" rel="noopener noreferrer"><RichNodes nodes={node.children} {query}/></a>
 {:else if node.tag==='mark'}<mark class="saved-highlight"><RichNodes nodes={node.children} {query}/></mark>
 {:else if richTags.has(node.tag)}<svelte:element this={node.tag}><RichNodes nodes={node.children} {query}/></svelte:element>{/if}
{/each}
