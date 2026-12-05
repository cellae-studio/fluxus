import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import vm from 'node:vm';
import ts from 'typescript';

test('research link refresh preserves overview drafts and explicit collection changes reset them',async()=>{
 let board={name:'First',overview:'Saved overview',notes:[{uid:'one'},{uid:'two'}],links:[]};
 const source=readFileSync(new URL('../src/lib/components/ResearchTools.svelte',import.meta.url),'utf8').split('<script lang="ts">')[1].split('</script>')[0].replace(/^ import .*;\n/gm,'');
 const context=vm.createContext({$state:value=>value,$derived:value=>value,$props:()=>({locked:false,onbusy:()=>{},onchange:async()=>{},onopen:async()=>{}}),onMount:()=>{},DatabaseService:{ResearchFile:async()=>board}});
 vm.runInContext(ts.transpileModule(source+';globalThis.api={reload,set:(id,draft)=>{selected=id;if(draft!==undefined)overview=draft;},get:()=>({overview,board})};',{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.None}}).outputText,context);
 context.api.set(1);await context.api.reload(()=>true,true);assert.equal(context.api.get().overview,'Saved overview');
 context.api.set(1,'Unsaved overview draft');board={...board,links:[{from:'one',to:'two',label:'Supports'}]};await context.api.reload(()=>true);
 assert.equal(context.api.get().overview,'Unsaved overview draft');assert.equal(context.api.get().board.links.length,1);
 board={...board,links:[]};await context.api.reload(()=>true);assert.equal(context.api.get().overview,'Unsaved overview draft');assert.equal(context.api.get().board.links.length,0);
 context.api.set(2);board={...board,name:'Second',overview:'Second saved overview'};await context.api.reload(()=>true,true);assert.equal(context.api.get().overview,'Second saved overview');
});
