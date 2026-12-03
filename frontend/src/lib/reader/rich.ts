export type RichNode = {tag:string;text?:string;href?:string;src?:string;alt?:string;children:RichNode[]};
export const richTags = new Set(['p','h1','h2','h3','h4','h5','h6','blockquote','pre','code','ul','ol','li','table','thead','tbody','tfoot','tr','th','td','strong','b','em','i','s','del','a','img','figure','figcaption','br','hr','sub','sup','div','span']);
const dropped = new Set(['script','style','noscript','template','iframe','object','embed','svg','math','form','input','button','select','textarea','nav','aside','footer','header']);
export function safeReaderURL(raw:string,base:string):string{
 if(!raw.trim())return '';
 try{const url=new URL(raw,base||undefined);return ['https:','http:'].includes(url.protocol)&&!url.username&&!url.password?url.href:'';}catch{return '';}
}
export function textSegments(text:string,query:string):{text:string;match:boolean}[]{
 if(!query)return [{text,match:false}];
 const result:{text:string;match:boolean}[]=[];let start=0;
 // Keep source offsets stable even with Unicode case folding.
 const escaped=query.replace(/[.*+?^${}()|[\]\\]/g,'\\$&');
 const pattern=new RegExp(escaped,'giu');
 for(const match of text.matchAll(pattern)){const at=match.index!;if(at>start)result.push({text:text.slice(start,at),match:false});result.push({text:match[0],match:true});start=at+match[0].length;}
 if(start<text.length)result.push({text:text.slice(start),match:false});return result;
}
export function richArticle(markup:string,base:string,extract=false):{nodes:RichNode[];markup:string;text:string}{
 const doc=new DOMParser().parseFromString(markup,'text/html');
 doc.querySelectorAll([...dropped].join(',')).forEach(node=>node.remove());
 const root=extract?(doc.querySelector('article')??doc.querySelector('main,[role="main"]')??doc.body):doc.body;
 let remaining=20000;
 function walk(node:Node,depth=0):RichNode[]{
  if(--remaining<0||depth>60)return [];
  if(node.nodeType===3)return [{tag:'#text',text:node.textContent??'',children:[]}];
  if(!(node instanceof Element))return [];
  const tag=node.tagName.toLowerCase();if(dropped.has(tag))return [];
  const children=[...node.childNodes].flatMap(child=>walk(child,depth+1));
  if(!richTags.has(tag))return children;
  if(tag==='img'){const src=safeReaderURL(node.getAttribute('src')??'',base);return src?[{tag,src,alt:node.getAttribute('alt')??'',children:[]}]:[];}
  return [{tag,children,...(tag==='a'?{href:safeReaderURL(node.getAttribute('href')??'',base)}:{})}];
 }
 const nodes=[...root.childNodes].flatMap(child=>walk(child));
 const text=root.textContent?.replace(/\s+/g,' ').trim()??'';
 if(extract&&text.length<150)throw new Error('Could not extract article content. Try opening the original link.');
 // Saved markup remains inert; every render rebuilds the allowlisted tree.
 return {nodes,markup:root.innerHTML,text};
}

// Map quotes over the full text stream so selections spanning inline elements
// can be highlighted without modifying or injecting the remote document.
export function highlightQuotes(nodes:RichNode[],quotes:string[]):RichNode[]{
 if(!quotes.length)return nodes;
 const blocks=new Set(['p','div','h1','h2','h3','h4','h5','h6','li','blockquote','pre','tr','td','th','br','figure']);
 const padding=(tag:string)=>blocks.has(tag)?'\n':'';
 const flatten=(items:RichNode[]):string=>items.map(node=>node.tag==='#text'?node.text??'':padding(node.tag)+flatten(node.children)+padding(node.tag)).join('');
 const full=flatten(nodes),mapping:number[]=[];let normalized='',wasSpace=false;
 for(let i=0;i<full.length;i++){const character=/\s/.test(full[i])?' ':full[i];if(character===' '&&wasSpace)continue;wasSpace=character===' ';normalized+=character;mapping.push(i);}
 const ranges:[number,number][]=[];
 for(const quote of new Set(quotes.filter(Boolean))){const needle=quote.replace(/\s+/g,' ').trim();if(!needle)continue;let start=0;for(let at=normalized.indexOf(needle,start);at>=0&&ranges.length<10000;at=normalized.indexOf(needle,start)){ranges.push([mapping[at],mapping[at+needle.length-1]+1]);start=at+needle.length;}}
 ranges.sort((a,b)=>a[0]-b[0]);const merged:[number,number][]=[];
 for(const range of ranges){const previous=merged.at(-1);if(previous&&range[0]<=previous[1])previous[1]=Math.max(previous[1],range[1]);else merged.push([...range]);}
 let offset=0,rangeIndex=0;
 function walk(items:RichNode[]):RichNode[]{return items.flatMap(node=>{
  if(node.tag!=='#text'){offset+=padding(node.tag).length;const children=walk(node.children);offset+=padding(node.tag).length;return [{...node,children}];}
  const text=node.text??'',begin=offset;offset+=text.length;let cursor=0;const result:RichNode[]=[];
  while(rangeIndex<merged.length&&merged[rangeIndex][1]<=begin)rangeIndex++;
  for(let i=rangeIndex;i<merged.length&&merged[i][0]<offset;i++){const [from,to]=merged[i];const start=Math.max(0,from-begin),end=Math.min(text.length,to-begin);if(start>=end)continue;if(start>cursor)result.push({tag:'#text',text:text.slice(cursor,start),children:[]});result.push({tag:'mark',children:[{tag:'#text',text:text.slice(start,end),children:[]}]});cursor=end;}
  if(cursor<text.length)result.push({tag:'#text',text:text.slice(cursor),children:[]});return result;
 });}
 return walk(nodes);
}
