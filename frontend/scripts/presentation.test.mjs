import test from 'node:test';
import assert from 'node:assert/strict';
import {articleImage,plainText} from '../src/lib/reader/presentation.ts';

test('legacy feed covers resolve web URLs without allowing executable image sources',()=>{
 const article={imageUrl:'',url:'https://example.com/posts/story',summary:'<p>Story</p><img src="/cover.jpg?a=1&amp;b=2">'};
 assert.equal(articleImage(article),'https://example.com/cover.jpg?a=1&b=2');
 for(const src of ['javascript:alert(1)','data:image/svg+xml,test','file:///etc/passwd'])assert.equal(articleImage({...article,summary:`<img src="${src}">`}), '');
 assert.equal(articleImage({...article,imageUrl:'https://cdn.example.com/cover.jpg'}),'https://cdn.example.com/cover.jpg');
 assert.equal(plainText('<p>A &amp; B</p> <b>read</b>'),'A & B read');
});
