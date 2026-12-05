import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import vm from 'node:vm';
import ts from 'typescript';
import {createReaderSession} from '../src/lib/reader/session.ts';

function deferred(){let resolve,reject;const promise=new Promise((yes,no)=>{resolve=yes;reject=no});return {promise,resolve,reject};}
function harness(){
 const initial=deferred(),publisher=deferred(),listeners=new Map(),busy=[],session=createReaderSession();let dispose;
 const source=readFileSync(new URL('../src/lib/components/TranscriptTools.svelte',import.meta.url),'utf8').split('<script lang="ts">')[1].split('</script>')[0].replace(/^ import .*;\n/gm,'');
 const imported=[{start:0,text:'New imported transcript',timed:false}];
 const context=vm.createContext({$state:value=>value,$derived:value=>value,$props:()=>({article:{id:1},locked:false,onbusy:value=>busy.push(value)}),onMount:callback=>dispose=callback(),readerSession:session,window:{addEventListener:(name,callback)=>listeners.set(name,callback),removeEventListener:name=>listeners.delete(name)},DatabaseService:{ArticleTranscript:()=>initial.promise,FetchPublishedTranscript:()=>publisher.promise,SaveTranscript:async()=>imported}});
 vm.runInContext(ts.transpileModule(source+';globalThis.api={load,get:()=>({cues,error,working})};',{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.None}}).outputText,context);
 return {api:context.api,initial,publisher,busy,imported,dispose:()=>dispose(),reset:()=>listeners.get('fluxus:library-reset')()};
}

for(const failInitial of [false,true])test(`completed import fences late initial transcript ${failInitial?'error':'result'}`,async()=>{
 const h=harness();await h.api.load({size:10,text:async()=>'Imported text'});
 if(failInitial)h.initial.reject(Error('Old initial read failed'));else h.initial.resolve([{start:0,text:'Stale transcript',timed:false}]);
 await new Promise(resolve=>setTimeout(resolve,0));
 assert.equal(h.api.get().cues[0].text,'New imported transcript');assert.equal(h.api.get().error,'');assert.equal(h.api.get().working,false);assert.deepEqual(h.busy,[true,false]);
 h.dispose();
});

test('disposal releases owned transcript busy state once and stale publisher completion cannot release a newer owner',async()=>{
 const h=harness();h.initial.resolve([]);const pending=h.api.load();assert.deepEqual(h.busy,[true]);
 h.dispose();assert.deepEqual(h.busy,[true,false]);h.busy.push(true);
 h.publisher.resolve('Old library text');await pending;
 assert.deepEqual(h.busy,[true,false,true]);assert.equal(h.api.get().cues.length,0);
});

test('reset releases transcript ownership while old completion cannot clear a new import busy state',async()=>{
 const h=harness();h.initial.resolve([]);const old=h.api.load();h.reset();assert.deepEqual(h.busy,[true,false]);
 const file=deferred();const fresh=h.api.load({size:10,text:()=>file.promise});assert.deepEqual(h.busy,[true,false,true]);
 h.publisher.resolve('Old publisher text');await old;assert.equal(h.api.get().working,true);assert.deepEqual(h.busy,[true,false,true]);
 file.resolve('New import');await fresh;assert.equal(h.api.get().cues[0].text,'New imported transcript');assert.equal(h.api.get().working,false);assert.deepEqual(h.busy,[true,false,true,false]);h.dispose();
});
