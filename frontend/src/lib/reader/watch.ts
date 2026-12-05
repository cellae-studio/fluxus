export function watchedText(markup:string,selector:string){
 const document=new DOMParser().parseFromString(markup,'text/html');
 for(const node of document.querySelectorAll('script,style,noscript,svg,template,iframe,canvas'))node.remove();
 const sections=document.querySelectorAll(selector);if(!sections.length)throw new Error('The CSS selector did not match a section of this page.');
 const text=Array.from(sections,node=>node.textContent??'').join(' ').replace(/\s+/gu,' ').trim();
 if(!text)throw new Error('The selected section has no readable text.');if(new TextEncoder().encode(text).length>1024*1024)throw new Error('The selected section exceeds 1 MB. Narrow the CSS selector.');return text;
}
