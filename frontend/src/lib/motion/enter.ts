import { animate } from 'motion/mini';
import type { Action } from 'svelte/action';

// Scope animations to the current view and release them when Svelte removes it.
export const enter: Action<HTMLElement, boolean> = (node, enabled) => {
 const preference = window.matchMedia('(prefers-reduced-motion: reduce)');
 let animations: ReturnType<typeof animate>[] = [];
 let started = false;
 function start(ready: boolean) {
  if (!ready || started) return;
  started = true;
  if (preference.matches) return;
  const panels = Array.from(node.querySelectorAll<HTMLElement>('.intro, .metric, .panel'));
  const targets = panels.length ? panels : [node];
  animations = targets.map((element, index) => animate(element, {
   // Keep content visible when a background WebView suspends its animation timeline.
   transform: ['translateY(8px)', 'translateY(0px)']
  }, {
   duration: panels.length ? 0.38 : 0.22,
   delay: Math.min(index * 0.045, 0.18),
   ease: [0.2, 0.8, 0.2, 1]
  }));
 }
 function reduce() {
  if (preference.matches) animations.forEach(animation => animation.complete());
 }
 preference.addEventListener('change', reduce);
 start(enabled);
 return {
  update: start,
  destroy() {
   preference.removeEventListener('change', reduce);
   animations.forEach(animation => animation.cancel());
  }
 };
};
