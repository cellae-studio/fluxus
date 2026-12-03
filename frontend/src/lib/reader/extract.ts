// Extract semantic article paragraphs and render only text, never remote HTML.
export function extractArticle(markup: string): string {
 const doc = new DOMParser().parseFromString(markup, 'text/html');
 doc.querySelectorAll('script,style,noscript,nav,aside,footer,header,form,iframe,svg,button,figure').forEach(node => node.remove());
 const root = doc.querySelector('article') ?? doc.querySelector('main,[role="main"]');
 const paragraphs = Array.from((root ?? doc.body).querySelectorAll('h2,h3,p,li,blockquote,pre'))
  .filter(node => !node.parentElement?.closest('p,li,blockquote,pre'))
  .map(node => node.textContent?.replace(/\s+/g,' ').trim() ?? '')
  .filter(text => root ? text.length > 0 : text.length > 80);
 const text = paragraphs.join('\n\n');
 if (text.length < 150) throw new Error('Could not extract article text from this page. Try opening the original link.');
 return text;
}
