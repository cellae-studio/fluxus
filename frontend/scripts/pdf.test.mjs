import test from 'node:test';
import assert from 'node:assert/strict';

function samplePDF(){
 const objects=['<< /Type /Catalog /Pages 2 0 R >>','<< /Type /Pages /Kids [3 0 R] /Count 1 >>','<< /Type /Page /Parent 2 0 R /MediaBox [0 0 600 800] /Resources << /Font << /F1 4 0 R >> >> /Contents 5 0 R >>','<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>'];
 const stream='BT /F1 18 Tf 40 740 Td (Fluxus PDF reader) Tj ET';objects.push(`<< /Length ${stream.length} >>\nstream\n${stream}\nendstream`);
 let result='%PDF-1.7\n';const offsets=[0];for(let i=0;i<objects.length;i++){offsets.push(result.length);result+=`${i+1} 0 obj\n${objects[i]}\nendobj\n`;}
 const xref=result.length;result+=`xref\n0 ${objects.length+1}\n0000000000 65535 f \n`;for(const offset of offsets.slice(1))result+=`${String(offset).padStart(10,'0')} 00000 n \n`;result+=`trailer\n<< /Size ${objects.length+1} /Root 1 0 R >>\nstartxref\n${xref}\n%%EOF`;
 return new TextEncoder().encode(result);
}
test('bundled browser PDF.js parses real PDF objects and extracts searchable text without scripts',async()=>{
 const savedProcess=globalThis.process;let pdf;
 try{globalThis.process=undefined;await import('../static/pdfjs/pdf.worker.mjs');pdf=await import('../static/pdfjs/pdf.mjs');}finally{globalThis.process=savedProcess;}
 assert.equal(pdf.version,'6.5.438');pdf.GlobalWorkerOptions.workerSrc='/pdfjs/pdf.worker.mjs';
 const task=pdf.getDocument({data:samplePDF(),isEvalSupported:false,useSystemFonts:true,disableFontFace:true});
 try{const document=await task.promise;assert.equal(document.numPages,1);const page=await document.getPage(1);const text=await page.getTextContent();assert.equal(text.items.map(item=>item.str??'').join(''),'Fluxus PDF reader');assert.equal(page.getViewport({scale:1}).width,600);}finally{await task.destroy();}
});
