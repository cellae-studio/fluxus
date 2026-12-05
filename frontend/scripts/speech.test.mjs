import test from 'node:test';import assert from 'node:assert/strict';import {speechChunk} from '../src/lib/reader/speech.ts';
test('speech chunks preserve text and do not split surrogate pairs',()=>{const input='word '.repeat(700)+'🙂 end';let offset=0,output='';while(offset<input.length){const chunk=speechChunk(input,offset);assert.ok(chunk.end>offset);assert.ok(chunk.text.length<=1200);assert.ok(!/[\uD800-\uDBFF]$/.test(chunk.text));output+=chunk.text;offset=chunk.end;}assert.equal(output,input);assert.deepEqual(speechChunk(input,input.length),{text:'',end:input.length});});

async function speechHarness(state){
 const {readFileSync}=await import('node:fs');const {default:vm}=await import('node:vm');const {default:ts}=await import('typescript');
 const {createReaderSession}=await import('../src/lib/reader/session.ts');const {createPodcastWriteQueue}=await import('../src/lib/reader/podcast.ts');
 const session=createReaderSession(),utterances=[],listeners=new Map();
 class Utterance{constructor(text){this.text=text;}}
 const synth={getVoices:()=>[{voiceURI:'local',localService:true,lang:'en',name:'Local voice'}],cancel:()=>{},speak:utterance=>utterances.push(utterance),addEventListener:()=>{},removeEventListener:()=>{}};
 const source=readFileSync(new URL('../src/lib/components/ReadAloud.svelte',import.meta.url),'utf8').split('<script lang="ts">')[1].split('</script>')[0].replace(/^ import .*;\n/gm,'');
 const context=vm.createContext({$state:value=>value,$props:()=>({active:{id:1,title:'Long article',contentText:'word '.repeat(700)},locked:false}),onMount:callback=>callback(),DatabaseService:{SpeechState:()=>state,SaveSpeechState:async()=>{}},readerSession:session,createPodcastWriteQueue,speechChunk,plainText:value=>value,SpeechSynthesisUtterance:Utterance,Event:class{constructor(type){this.type=type;}},window:{speechSynthesis:synth,SpeechSynthesisUtterance:Utterance,addEventListener:(name,callback)=>listeners.set(name,callback),removeEventListener:()=>{},dispatchEvent:()=>{}}});
 vm.runInContext(ts.transpileModule(source+';globalThis.api={open,speak,pause,stop,setLocked:value=>locked=value,get:()=>({working,playing,article,error})};',{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.None}}).outputText,context);
 return {api:context.api,session,utterances,listeners};
}

test('podcast stop during speech preparation does not leave Preparing stuck',async()=>{
 let resolve;const state=new Promise(done=>resolve=done);const {api,listeners}=await speechHarness(state);
 const preparing=api.open();await new Promise(done=>setTimeout(done,0));assert.equal(api.get().working,true);
 listeners.get('fluxus:tts-stop')();resolve({hash:'fingerprint',offset:0,rate:1});await preparing;
 assert.equal(api.get().working,false);assert.equal(api.get().article.id,1);assert.equal(api.get().playing,false);assert.equal(api.get().error,'');
});

test('authorized speech continues across chunks while refresh locks new starts',async()=>{
 const {api,utterances,session}=await speechHarness(Promise.resolve({hash:'fingerprint',offset:0,rate:1}));
 await api.open();api.speak();assert.equal(utterances.length,1);
 api.setLocked(true);utterances[0].onend();await new Promise(done=>setTimeout(done,0));assert.equal(utterances.length,2);assert.equal(api.get().playing,true);
 api.pause();api.speak();assert.equal(utterances.length,2);
 // Pausing/resetting still invalidates any late continuation callback.
 utterances[1].onend();await new Promise(done=>setTimeout(done,0));assert.equal(utterances.length,2);
 api.setLocked(false);api.speak();const count=utterances.length;await session.suspend();session.resume();utterances.at(-1).onend();await new Promise(done=>setTimeout(done,0));assert.equal(utterances.length,count);
});
