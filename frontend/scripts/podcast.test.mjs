import test from 'node:test';
import assert from 'node:assert/strict';
import {nextEpisodeIndex,resumePodcast} from '../src/lib/reader/podcast.ts';
test('podcast queue advances only when the current episode still exists',()=>{
 const episodes=[{canonicalKey:'one'},{canonicalKey:'two'}];
 assert.equal(nextEpisodeIndex(episodes,'one'),1);assert.equal(nextEpisodeIndex(episodes,'two'),-1);assert.equal(nextEpisodeIndex(episodes,'removed'),-1);
});
test('podcast resumes saved seconds and restarts completed episodes',()=>{
 assert.equal(resumePodcast(50,120),50);assert.equal(resumePodcast(120,120),0);assert.equal(resumePodcast(NaN,120),0);
});

test('queued progress saves stay ordered and restore drains every accepted save',async()=>{
 const {createPodcastWriteQueue}=await import('../src/lib/reader/podcast.ts');
 const {createReaderSession}=await import('../src/lib/reader/session.ts');
 const session=createReaderSession(),save=createPodcastWriteQueue(session),token=session.capture();
 let release;const pending=new Promise(resolve=>release=resolve),events=[];
 const first=save(token,async()=>{events.push('old position');await pending;events.push('old complete');});
 const seek=save(token,async()=>events.push('seek backward'));
 const rate=save(token,async()=>events.push('new rate'));
 const drain=session.suspend().then(()=>events.push('restore'));
 await new Promise(resolve=>setTimeout(resolve,0));
 assert.deepEqual(events,['old position']);
 release();await Promise.all([first,seek,rate,drain]);
 assert.deepEqual(events,['old position','old complete','seek backward','new rate','restore']);
 session.resume();await save(token,async()=>assert.fail('old reader wrote after restore'));
 await save(session.capture(),async()=>events.push('new library'));
 assert.equal(events.at(-1),'new library');
});

test('pending podcast queue reload cannot repopulate IDs after a library reset',async()=>{
 const {readFileSync}=await import('node:fs');const {default:vm}=await import('node:vm');const {default:ts}=await import('typescript');
 const {createPodcastWriteQueue}=await import('../src/lib/reader/podcast.ts');const {createReaderSession}=await import('../src/lib/reader/session.ts');
 let resolve;const pending=new Promise(done=>resolve=done),listeners=new Map(),session=createReaderSession();
 const source=readFileSync(new URL('../src/lib/components/PodcastPlayer.svelte',import.meta.url),'utf8').split('<script lang="ts">')[1].split('</script>')[0].replace(/^ import .*;\n/gm,'');
 const context=vm.createContext({$state:value=>value,$derived:value=>value,$props:()=>({locked:false}),$effect:()=>{},onMount:callback=>callback(),readerSession:session,createPodcastWriteQueue,nextEpisodeIndex,resumePodcast,localAssetURL:async address=>address,window:{addEventListener:(name,callback)=>listeners.set(name,callback),removeEventListener:()=>{}},DatabaseService:{ListReadingQueue:()=>pending,SavePodcastPosition:async()=>{}}});
 vm.runInContext(ts.transpileModule(source+';globalThis.api={reloadQueue,get:()=>({queue,error})};',{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.None}}).outputText,context);
 const reload=context.api.reloadQueue();listeners.get('fluxus:library-reset')();await session.suspend();session.resume();resolve([{id:1,mediaType:'audio',mediaUrl:'https://example.com/audio.mp3'}]);await reload;
 assert.equal(context.api.get().queue.length,0);assert.equal(context.api.get().error,'');
});

test('next episode waiting on a queue reload cannot advance a newly selected episode',async()=>{
 const {readFileSync}=await import('node:fs');const {default:vm}=await import('node:vm');const {default:ts}=await import('typescript');
 const {createPodcastWriteQueue}=await import('../src/lib/reader/podcast.ts');const {createReaderSession}=await import('../src/lib/reader/session.ts');
 let resolve;const pending=new Promise(done=>resolve=done),opened=[];
 const episodes=[1,2,3].map(id=>({id,canonicalKey:'episode:'+id,mediaType:'audio',mediaUrl:'https://example.com/'+id+'.mp3'}));
 const source=readFileSync(new URL('../src/lib/components/PodcastPlayer.svelte',import.meta.url),'utf8').split('<script lang="ts">')[1].split('</script>')[0].replace(/^ import .*;\n/gm,'');
 const audio={currentTime:10,duration:100,pause:()=>{},load:()=>{},paused:true};
 const context=vm.createContext({$state:value=>value,$derived:value=>value,$props:()=>({locked:false}),$effect:()=>{},onMount:()=>{},readerSession:createReaderSession(),createPodcastWriteQueue,nextEpisodeIndex,resumePodcast,localAssetURL:async address=>address,window:{dispatchEvent:()=>true},Event:class{constructor(type){this.type=type;}},DatabaseService:{ListReadingQueue:()=>pending,SavePodcastPosition:async()=>{},Article:async id=>{opened.push(id);return episodes[id-1];},PodcastPosition:async()=>({position:0,duration:100,speed:1})}});
 vm.runInContext(ts.transpileModule(source+';globalThis.api={next,play,set:(episode,player)=>{current=episode;audio=player;},get:()=>current};',{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.None}}).outputText,context);
 context.api.set(episodes[0],audio);const next=context.api.next();await new Promise(done=>setTimeout(done,0));await context.api.play(2);resolve(episodes);await next;await new Promise(done=>setTimeout(done,0));
 assert.deepEqual(opened,[2]);assert.equal(context.api.get().id,2);
});
