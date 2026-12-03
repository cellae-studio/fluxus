<script lang="ts">
 let {value=$bindable(220),min=160,max=420,label,oncommit}:{value?:number;min?:number;max?:number;label:string;oncommit:()=>void}=$props();
 let dragging=$state(false),startX=0,startValue=0;
 const clamp=(n:number)=>Math.max(min,Math.min(max,n));
 function down(event:PointerEvent){if(event.button!==0)return;event.preventDefault();startX=event.clientX;startValue=value;dragging=true;(event.currentTarget as HTMLElement).setPointerCapture(event.pointerId);}
 function move(event:PointerEvent){if(dragging)value=clamp(startValue+event.clientX-startX);}
 function end(){if(dragging){dragging=false;oncommit();}}
 function key(event:KeyboardEvent){if(!['ArrowLeft','ArrowRight','Home','End'].includes(event.key))return;event.preventDefault();value=clamp(event.key==='Home'?min:event.key==='End'?max:value+(event.key==='ArrowLeft'?-16:16));oncommit();}
</script>
<!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions (Focusable separator implements the ARIA window-splitter pattern.) -->
<div class="divider" class:dragging role="separator" aria-orientation="vertical" aria-label={label} aria-valuemin={min} aria-valuemax={max} aria-valuenow={Math.round(value)} tabindex="0" onpointerdown={down} onpointermove={move} onpointerup={end} onpointercancel={end} onlostpointercapture={end} onkeydown={key}></div>
<style>
 .divider{position:relative;width:6px;height:100%;cursor:col-resize;touch-action:none;flex-shrink:0;}.divider::before{content:'';position:absolute;inset:0 2px;background:var(--line);transition:background 140ms;}.divider:hover::before,.divider:focus-visible::before,.divider.dragging::before{background:var(--accent);inset:0 1px;}.divider:focus-visible{outline:none;box-shadow:inset 0 0 0 1px var(--accent);}@media(prefers-reduced-motion:reduce){.divider::before{transition:none;}}
</style>
