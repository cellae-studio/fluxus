import {rolldown} from '../frontend/node_modules/rolldown/dist/index.mjs';
import {execFileSync} from 'node:child_process';
import fs from 'node:fs/promises';import path from 'node:path';import vm from 'node:vm';
const root=path.resolve(process.argv[2]??'');
if(!process.argv[2]||execFileSync('git',['-C',root,'rev-parse','HEAD'],{encoding:'utf8'}).trim()!=='0a4153349dc473ba950fc17941c5ca7eda43c1de')throw new Error('Pass a clean Mozilla pdf.js v6.5.438 checkout.');
if(execFileSync('git',['-C',root,'status','--porcelain'],{encoding:'utf8'}).trim())throw new Error('PDF.js source checkout must be clean.');
const out=path.resolve(import.meta.dirname,'../frontend/static/pdfjs');
await fs.mkdir(out,{recursive:true});
const base={SKIP_BABEL:true,WORKER_THREAD:false,TESTING:false,COVERAGE:false,INTERNAL_EVT:'fluxus-pdf-internal-event',GENERIC:true,MOZCENTRAL:false,GECKOVIEW:false,CHROME:false,MINIFIED:false,COMPONENTS:false,LIB:false,IMAGE_DECODERS:false,INTERNAL_VIEWER:false,BUNDLE_VERSION:'6.5.438',BUNDLE_BUILD:'0a4153349',DEFAULT_FTL:''};
for(const [entry,worker] of [['pdf',false],['pdf.worker',true],['pdf.renderer',true]]){
 const defines={...base,WORKER_THREAD:worker};
 const bundle=await rolldown({input:path.join(root,'src',entry+'.js'),external:['node:fs','node:module','node:path','node:stream','node:util','@napi-rs/canvas'],plugins:[{name:'pdfjs-browser',resolveId(id){if(id==='display-node_utils')return path.join(root,'src/display/stubs.js');if(id==='display-binary_data_factory')return path.join(root,'src/display/binary_data_factory.js');if(id==='display-network_stream')return path.join(root,'src/display/network_stream.js');if(id.startsWith('pdfjs/'))return path.join(root,'src',id.slice(6));},async transform(code,id){if(!id.startsWith(root)||!id.endsWith('.js'))return;return code.replace(/typeof PDFJSDev/g,'"object"').replace(/PDFJSDev\.(test|eval)\(\s*"([^"\n]*)"\s*\)/g,(_,kind,expr)=>JSON.stringify(kind==='test'?!!vm.runInNewContext(expr,defines,{timeout:100}):defines[expr]));}}]});
 await bundle.write({file:path.join(out,entry+'.mjs'),format:'es',codeSplitting:false,minify:false,banner:"import './compat.mjs';"});await bundle.close();
}

for(const [src,dest] of [['external/bcmaps','cmaps'],['external/standard_fonts','standard_fonts'],['external/openjpeg','wasm'],['external/qcms','wasm'],['external/jbig2','wasm']]){await fs.cp(path.join(root,src),path.join(out,dest),{recursive:true});}
await fs.copyFile(path.join(root,'LICENSE'),path.join(out,'LICENSE'));
await fs.copyFile(path.join(root,'web/text_layer_builder.css'),path.join(out,'text_layer.css'));

await fs.copyFile(path.resolve(import.meta.dirname,'pdfjs-compat.mjs'),path.join(out,'compat.mjs'));
