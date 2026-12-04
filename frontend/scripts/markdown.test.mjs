import test from 'node:test';
import assert from 'node:assert/strict';
import {renderMarkdown,articleMarkdown} from '../src/lib/reader/markdown.ts';
const text=value=>({tag:'#text',text:value,children:[]});
const node=(tag,children=[],extra={})=>({tag,children,...extra});
test('Markdown exports rich structure and uses safe code fences',()=>{
 const output=renderMarkdown([node('h2',[text('Heading')]),node('p',[node('strong',[text('Bold')]),text(' <script>')]),node('pre',[text('const a = ```;\n  indented')]),node('ol',[node('li',[text('First')]),node('li',[text('Second')])])]);
 assert.match(output,/## Heading/);assert.match(output,/\*\*Bold\*\*/);assert.match(output,/&lt;script&gt;/);assert.match(output,/````\nconst a = ```;\n  indented\n````/);assert.match(output,/1\. First\n2\. Second/);
});
test('Markdown drops unsafe links and includes quoted annotations',()=>{
 const nodes=[node('a',[text('Unsafe')],{href:'javascript:alert(1)'}),node('img',[],{src:'data:text/html,hi'}),node('a',[text('Source')],{href:'https://example.com/a(b)'})];
 const output=articleMarkdown({title:'Title',url:'https://example.com',author:'Author',published:'2026',contentText:''},nodes,[{quote:'Line one\nLine two',text:'Personal <note>',createdAt:'2026'}]);
 assert.doesNotMatch(output,/javascript:|data:text/);assert.match(output,/\[Source\]\(<https:\/\/example.com\/a\(b\)>\)/);assert.match(output,/> Line one\n> Line two/);assert.match(output,/Personal &lt;note&gt;/);
});
