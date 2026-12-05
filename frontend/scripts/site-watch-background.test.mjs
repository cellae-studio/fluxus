import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import vm from 'node:vm';
import ts from 'typescript';
import {createReaderSession} from '../src/lib/reader/session.ts';

function deferred(){let resolve;const promise=new Promise(done=>resolve=done);return {promise,resolve};}
function harness(pending){
 const source=readFileSync(new URL('../src/routes/+page.svelte',import.meta.url),'utf8');
 const start=source.indexOf(' async function syncWatchedUpdates('),end=source.indexOf(' let sourceMode',start);
 const contextHelper=source.match(/^ function collectionContext\(\).*$/m)[0];
 const session=createReaderSession();const context=vm.createContext({readerSession:session,DatabaseService:{
  ListFeeds:async()=>[{id:1,title:'Updated watch'}],ListCollections:async()=>[{id:3,name:'Research'}],
  LibraryCollection:(...args)=>{assert.deepEqual(args,[1,'Tech','saved','camera',0,true,'article',3]);return pending;},
  ListCategoryArticles:async category=>{assert.equal(category,'Tech');return [{id:99,title:'New watched-page update'}];},
  Stats:async()=>({totalArticles:2,feedCounts:[]})
 },load:()=>assert.fail('background update reloaded navigation')});
 const prelude='let backgroundWatchRefresh=0,loadSequence=8,libraryRevision=2,view="reader",selected=1,categoryFilter="Tech",libraryMode="saved",searchQuery="camera",contentKind="article",collectionId=3,deduplicate=true,active={id:42,title:"Currently reading"},readingQueue=[active],feeds=[],collections=[],articles=[],latest=[],stats={},hasMore=false,error="";';
 vm.runInContext(ts.transpileModule(prelude+contextHelper+source.slice(start,end)+';globalThis.api={syncWatchedUpdates,navigate:()=>{++loadSequence;active={id:7};selected=2;},get:()=>({active,readingQueue,selected,categoryFilter,libraryMode,searchQuery,contentKind,collectionId,view,loadSequence,articles,latest,feeds,stats,error})};',{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.None}}).outputText,context);
 return {api:context.api,session};
}

test('background watch changes refresh lists while preserving the open article and reading queue',async()=>{
 const h=harness(Promise.resolve([{id:99}]));const before=h.api.get();await h.api.syncWatchedUpdates(()=>true);const after=h.api.get();
 assert.equal(after.active,before.active);assert.equal(after.readingQueue,before.readingQueue);assert.equal(after.active.id,42);assert.equal(after.loadSequence,8);
 for(const key of ['selected','categoryFilter','libraryMode','searchQuery','contentKind','collectionId','view'])assert.equal(after[key],before[key]);
 assert.equal(after.articles[0].id,99);assert.equal(after.latest[0].id,99);assert.equal(after.feeds[0].title,'Updated watch');assert.equal(after.stats.totalArticles,2);
});

for(const stale of ['navigation','reader session','watch disposal'])test(`background watch results are discarded after ${stale}`,async()=>{
 const pending=deferred(),h=harness(pending.promise);let sourceCurrent=true;
 const update=h.api.syncWatchedUpdates(()=>sourceCurrent);
 if(stale==='navigation')h.api.navigate();else if(stale==='reader session'){await h.session.suspend();h.session.resume();}else sourceCurrent=false;
 pending.resolve([{id:99}]);await update;const result=h.api.get();
 assert.equal(result.articles.length,0);assert.equal(result.latest.length,0);assert.equal(result.feeds.length,0);assert.equal(result.error,'');
 if(stale==='navigation'){assert.equal(result.active.id,7);assert.equal(result.selected,2);}else assert.equal(result.active.id,42);
});
