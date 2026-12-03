import type { Action } from 'svelte/action';
import { DatabaseService } from '#lib/services/backend.js';
import { readerSession } from './session.js';

type Position = { id: number; progress: number };
export const readingPosition: Action<HTMLElement, Position> = (node, initial) => {
 const session=readerSession.capture();
 let id=initial.id, restored=false, last=initial.progress;
 let timer:ReturnType<typeof setTimeout>|undefined;
 let frame=requestAnimationFrame(()=>{
  frame=requestAnimationFrame(()=>{
   const top=node.getBoundingClientRect().top+window.scrollY;
   const range=Math.max(0,node.offsetHeight-window.innerHeight);
   if(initial.progress>0&&range>0) window.scrollTo({top:Math.max(0,top+range*initial.progress),behavior:'instant'});
   restored=true;
  });
 });
 const save=()=>{if(restored) void readerSession.write(session,()=>DatabaseService.SaveReadingPosition(id,last)).catch(()=>{});};
 const scroll=()=>{
  if(!restored)return;
  const top=node.getBoundingClientRect().top+window.scrollY;
  const range=node.offsetHeight-window.innerHeight;
  if(range<=0)return;
  last=Math.max(0,Math.min(1,(window.scrollY-top)/range));
  clearTimeout(timer);timer=setTimeout(save,600);
 };
 window.addEventListener('scroll',scroll,{passive:true});
 return {update(value){id=value.id;},destroy(){window.removeEventListener('scroll',scroll);cancelAnimationFrame(frame);clearTimeout(timer);save();}};
};
