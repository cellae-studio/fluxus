import type { Article } from '#lib/services/backend.js';
import { safeReaderURL } from './rich.ts';

export function plainText(value:string):string {
 return value.replace(/<[^>]*>/g,' ').replace(/&nbsp;|&#160;/g,' ').replace(/&amp;/g,'&').replace(/&quot;/g,'"').replace(/&#39;|&apos;/g,"'").replace(/&lt;/g,'<').replace(/&gt;/g,'>').replace(/\s+/g,' ').trim();
}
export function articleImage(article:Article):string {
 if(article.imageUrl)return safeReaderURL(article.imageUrl,article.url);
 // Older library entries can carry their cover in the stored feed summary.
 const match=/<img\b[^>]*\bsrc\s*=\s*(?:"([^"]+)"|'([^']+)')/i.exec(article.summary);
 return match?safeReaderURL((match[1]??match[2]).replace(/&amp;/g,'&'),article.url):'';
}
export function shortDate(value:string):string {
 const date=new Date(value);return Number.isNaN(date.getTime())?'':new Intl.DateTimeFormat('en-US',{month:'short',day:'numeric'}).format(date);
}
export function readingTime(article:Article):string {
 const words=plainText(article.contentText||article.summary).split(/\s+/).filter(Boolean).length;
 return words>=150?`${Math.max(1,Math.ceil(words/220))} min read`:'';
}
