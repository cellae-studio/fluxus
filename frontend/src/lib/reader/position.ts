import type { Action } from 'svelte/action';
import { DatabaseService } from '#lib/services/backend.js';
import { readerSession } from './session.js';

type Position = { id: number; progress: number };
export const readingPosition: Action<HTMLElement, Position> = (node, initial) => {
 const session=readerSession.capture();
 const pane=node.closest<HTMLElement>('[data-reader-scroll]');
 const scroller=()=>window.innerWidth>640?pane:null;
 const scrollTop=()=>scroller()?.scrollTop??window.scrollY;
 const viewport=()=>scroller()?.clientHeight??window.innerHeight;
 const articleTop=()=>node.getBoundingClientRect().top-(scroller()?.getBoundingClientRect().top??0)+scrollTop();
 const scrollTo=(options:ScrollToOptions)=>(scroller()??window).scrollTo(options);
 let id=initial.id, restored=false, last=initial.progress;
 let timer:ReturnType<typeof setTimeout>|undefined;
 let frame=requestAnimationFrame(()=>{
  frame=requestAnimationFrame(()=>{
   const top=articleTop();
   const range=Math.max(0,node.offsetHeight-viewport());
   if(initial.progress>0&&range>0) scrollTo({top:Math.max(0,top+range*initial.progress),behavior:'instant'});
   restored=true;
  });
 });
 const save=()=>{if(restored) void readerSession.write(session,()=>DatabaseService.SaveReadingPosition(id,last)).catch(()=>{});};
 const scroll=()=>{
  if(!restored)return;
  const top=articleTop();
  const range=node.offsetHeight-viewport();
  if(range<=0)return;
  last=Math.max(0,Math.min(1,(scrollTop()-top)/range));
  clearTimeout(timer);timer=setTimeout(save,600);
 };
 window.addEventListener('scroll',scroll,{passive:true});pane?.addEventListener('scroll',scroll,{passive:true});
 return {update(value){id=value.id;},destroy(){window.removeEventListener('scroll',scroll);pane?.removeEventListener('scroll',scroll);cancelAnimationFrame(frame);clearTimeout(timer);save();}};
};
