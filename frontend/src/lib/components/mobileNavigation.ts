import type { Action } from 'svelte/action';

type Options={enabled:boolean;close:()=>void};
export const mobileNavigation:Action<HTMLElement,Options>=(node,initial)=>{
 let options=initial,release:(()=>void)|undefined;
 const sync=()=>{
  if(!options.enabled){release?.();release=undefined;return;}
  if(release)return;
  const previous=document.activeElement instanceof HTMLElement?document.activeElement:null;
  const focusable=()=>Array.from(node.querySelectorAll<HTMLElement>('button,a[href],input,select,textarea,[tabindex]')).filter(element=>element.tabIndex>=0&&!element.matches(':disabled')&&!element.closest('[inert]')&&element.getClientRects().length>0);
  const focusFirst=()=>{(focusable()[0]??node).focus();};
  const keydown=(event:KeyboardEvent)=>{
   if(document.querySelector('dialog[open]'))return;
   if(event.key==='Escape'){event.preventDefault();event.stopPropagation();options.close();return;}
   if(event.key!=='Tab')return;
   const elements=focusable(),first=elements[0],last=elements.at(-1);
   if(!first){event.preventDefault();node.focus();return;}
   if(event.shiftKey&&(document.activeElement===first||!node.contains(document.activeElement))){event.preventDefault();last?.focus();}
   else if(!event.shiftKey&&(document.activeElement===last||!node.contains(document.activeElement))){event.preventDefault();first.focus();}
  };
  const focusin=(event:FocusEvent)=>{if(!node.contains(event.target as Node)&&!document.querySelector('dialog[open]'))focusFirst();};
  document.addEventListener('keydown',keydown,true);
  document.addEventListener('focusin',focusin);
  queueMicrotask(()=>{if(options.enabled)focusFirst();});
  release=()=>{
   document.removeEventListener('keydown',keydown,true);document.removeEventListener('focusin',focusin);
   queueMicrotask(()=>{if(previous?.isConnected&&!previous.closest('[inert]')&&previous.getClientRects().length)previous.focus();});
  };
 };
 sync();
 return {update(value){options=value;sync();},destroy(){options={...options,enabled:false};release?.();}};
};
