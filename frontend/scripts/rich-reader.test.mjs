import test from 'node:test';
import assert from 'node:assert/strict';
import {safeReaderURL,textSegments,richTags} from '../src/lib/reader/rich.ts';

test('reader URLs allow web links and reject executable/local/credential URLs',()=>{
 assert.equal(safeReaderURL('../image.png','https://example.com/story/post'),'https://example.com/image.png');
 assert.equal(safeReaderURL('https://example.com/image.png',''),'https://example.com/image.png');
 for(const url of ['', 'javascript:alert(1)','data:image/svg+xml,<svg/>','file:///etc/passwd','https://user:password@example.com/'])assert.equal(safeReaderURL(url,'https://example.com'),'');
 for(const tag of ['script','svg','iframe','object','form','style'])assert.equal(richTags.has(tag),false);
});
test('find treats punctuation as literal and preserves original Unicode text',()=>{
 assert.deepEqual(textSegments('a+b aab','a+b'),[{text:'a+b',match:true},{text:' aab',match:false}]);
 assert.equal(textSegments('Hello HELLO','hello').filter(part=>part.match).length,2);
 assert.equal(textSegments('İstanbul TITLE','title').map(part=>part.text).join(''),'İstanbul TITLE');
});
