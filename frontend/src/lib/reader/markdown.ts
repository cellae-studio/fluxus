import { safeReaderURL, type RichNode } from './rich.ts';

export const escapeMarkdown=(text:string)=>text.replace(/\\/g,'\\\\').replace(/[\`*_\[\]#!|]/g,'\\$&').replace(/</g,'&lt;').replace(/>/g,'&gt;');
const plain=(nodes:RichNode[]):string=>nodes.map(node=>node.tag==='#text'?node.text??'':plain(node.children)).join('');
const delimiter=(text:string,minimum:number)=>{let length=minimum;for(const match of text.matchAll(/`+/g))length=Math.max(length,match[0].length+1);return '`'.repeat(length);};
const fence=(text:string)=>delimiter(text,3);
const address=(url:string|undefined)=>{const safe=safeReaderURL(url??'','');return safe?`<${safe.replace(/</g,'%3C').replace(/>/g,'%3E')}>`:'';};

export function renderMarkdown(nodes:RichNode[]):string {
 function render(node:RichNode):string {
  if(node.tag==='#text')return escapeMarkdown(node.text??'');
  const body=()=>node.children.map(render).join('');
  switch(node.tag){
   case 'pre': {const text=plain(node.children),delimiter=fence(text);return `\n\n${delimiter}\n${text}\n${delimiter}\n\n`;}
   case 'code': {const text=plain(node.children),marker=delimiter(text,1);return `${marker} ${text} ${marker}`;}
   case 'strong':case 'b':return `**${body()}**`;
   case 'em':case 'i':return `*${body()}*`;
   case 's':case 'del':return `~~${body()}~~`;
   case 'a': {const url=address(node.href);return url?`[${body()}](${url})`:body();}
   case 'img': {const url=address(node.src);return url?`\n\n![${escapeMarkdown(node.alt??'')}](${url})\n\n`:'';}
   case 'br':return '  \n';
   case 'hr':return '\n\n---\n\n';
   case 'blockquote':return '\n\n'+body().trim().split('\n').map(line=>'> '+line).join('\n')+'\n\n';
   case 'ul':case 'ol':return '\n\n'+node.children.filter(child=>child.tag==='li').map((child,index)=>{const marker=node.tag==='ol'?`${index+1}. `:'- ';return marker+child.children.map(render).join('').trim().replace(/\n/g,'\n'+' '.repeat(marker.length));}).join('\n')+'\n\n';
   case 'table': {const rows:RichNode[]=[];const collect=(items:RichNode[])=>{for(const item of items){if(item.tag==='tr')rows.push(item);else collect(item.children);}};collect(node.children);return '\n\n'+rows.map((row,index)=>{const cells=row.children.filter(cell=>cell.tag==='td'||cell.tag==='th').map(cell=>cell.children.map(render).join('').trim().replace(/\n/g,' '));const line='| '+cells.join(' | ')+' |';return index===0?line+'\n| '+cells.map(()=>'---').join(' | ')+' |':line;}).join('\n')+'\n\n';}
   default:if(/^h[1-6]$/.test(node.tag))return '\n\n'+'#'.repeat(Number(node.tag[1]))+' '+body().trim()+'\n\n';
    return ['p','div','figure','figcaption'].includes(node.tag)?'\n\n'+body()+'\n\n':body();
  }
 }
 // Keep code block whitespace intact; blocks already supply separators.
 return nodes.map(render).join('').trim()+'\n';
}
export function articleMarkdown(article:{title:string;url:string;author:string;published:string;contentText:string},nodes:RichNode[],notes:{quote:string;text:string;createdAt:string}[]):string {
 let output=`# ${escapeMarkdown(article.title)}\n\n`;
 if(article.author)output+=`${escapeMarkdown(article.author)}\n\n`;
 if(article.published)output+=`${escapeMarkdown(article.published)}\n\n`;
 const source=address(article.url);if(source)output+=`[Original article](${source})\n\n`;
 output+=nodes.length?renderMarkdown(nodes):escapeMarkdown(article.contentText)+'\n';
 if(notes.length){output+='\n## Notes & highlights\n\n';for(const note of notes){output+=`### ${escapeMarkdown(note.createdAt)}\n\n`;if(note.quote)output+='> '+escapeMarkdown(note.quote).replace(/\n/g,'\n> ')+'\n\n';if(note.text)output+=escapeMarkdown(note.text)+'\n\n';}}
 return output;
}
