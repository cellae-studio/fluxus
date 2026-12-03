<script lang="ts">
 import type {Article} from '#lib/services/backend.js';
 let {article}:{article:Article}=$props();
 let playEmbed=$state(false);
 function youtubeId(address:string){try{const u=new URL(address);if(u.hostname==='youtu.be')return /^[\w-]{11}$/.test(u.pathname.slice(1))?u.pathname.slice(1):'';if(['youtube.com','www.youtube.com'].includes(u.hostname)){const id=u.searchParams.get('v')??u.pathname.match(/^\/(?:shorts|embed)\/([\w-]{11})/)?.[1]??'';return /^[\w-]{11}$/.test(id)?id:'';}}catch{}return '';}
 const embedId=$derived(youtubeId(article.mediaUrl||article.url));
 const articleId=$derived(article.id);
 $effect(()=>{void articleId;playEmbed=false;});
</script>
{#if article.mediaType==='audio'&&article.mediaUrl}<div class="player audio"><audio controls preload="none" src={article.mediaUrl} aria-label={`Play ${article.title}`}></audio></div>
{:else if article.mediaType==='video'&&embedId}<div class="player video">{#if playEmbed}<iframe title={article.title} src={`https://www.youtube-nocookie.com/embed/${embedId}?autoplay=1`} allow="autoplay; encrypted-media; picture-in-picture; fullscreen" sandbox="allow-scripts allow-same-origin allow-presentation" allowfullscreen referrerpolicy="no-referrer"></iframe>{:else}<button onclick={()=>playEmbed=true}>{#if article.imageUrl}<img src={article.imageUrl} alt="" referrerpolicy="no-referrer"/>{/if}<span>▶ Play video</span></button>{/if}</div>
{:else if article.mediaType==='video'&&article.mediaUrl}<div class="player video"><!-- svelte-ignore a11y_media_has_caption (Feed enclosures do not include caption tracks.) --><video controls playsinline preload="none" src={article.mediaUrl} poster={article.imageUrl||undefined} aria-label={article.title}></video></div>
{:else if article.imageUrl}<img class="article-image" src={article.imageUrl} alt={article.title} loading="lazy" referrerpolicy="no-referrer"/>{/if}
<style>
 .player{margin:20px 0;border-radius:12px;overflow:hidden;background:var(--selected);}.video{aspect-ratio:16/9;}.video video,.video iframe{width:100%;height:100%;border:0;}.video button{position:relative;width:100%;height:100%;display:grid;place-items:center;}.video img{position:absolute;inset:0;width:100%;height:100%;object-fit:cover;opacity:.5;}.video span{position:relative;padding:12px 20px;border-radius:30px;background:var(--surface);color:var(--accent);font-size:13px;}.audio{padding:16px;}audio{width:100%;}.article-image{display:block;max-width:100%;max-height:560px;object-fit:contain;margin:24px auto;border-radius:10px;}
</style>
