// Small fallbacks for the built-ins used by PDF.js in desktop webviews.
// They are loaded in the document and in both workers before the PDF.js code.
function define(target,key,value){if(typeof target[key]!=='function')Object.defineProperty(target,key,{value,writable:true,configurable:true});}
define(Promise,'withResolvers',function(){let resolve,reject;const promise=new Promise((a,b)=>{resolve=a;reject=b;});return{promise,resolve,reject};});
define(Promise,'try',function(fn,...args){return new Promise(resolve=>resolve(fn(...args)));});
for(const Type of [Map,WeakMap])define(Type.prototype,'getOrInsertComputed',function(key,callback){if(this.has(key))return this.get(key);const value=callback(key);this.set(key,value);return value;});
define(Map.prototype,'getOrInsert',function(key,value){if(this.has(key))return this.get(key);this.set(key,value);return value;});
define(Uint8Array,'fromBase64',function(value){return Uint8Array.from(atob(value),char=>char.charCodeAt(0));});
define(Uint8Array.prototype,'toBase64',function(){let value='';for(let i=0;i<this.length;i+=16384)value+=String.fromCharCode(...this.subarray(i,i+16384));return btoa(value);});
define(Uint8Array.prototype,'toHex',function(){return Array.from(this,byte=>byte.toString(16).padStart(2,'0')).join('');});
// PDF.js uses this for bounded coordinate/width and byte-count sums.
define(Math,'sumPrecise',function(values){const numbers=Array.from(values);if(numbers.some(value=>!Number.isFinite(value)))return numbers.reduce((a,b)=>a+b,0);let sum=0,correction=0;for(const value of numbers){const next=sum+value;correction+=Math.abs(sum)>=Math.abs(value)?(sum-next)+value:(value-next)+sum;sum=next;}return sum+correction;});
if(typeof Response!=='undefined')define(Response.prototype,'bytes',async function(){return new Uint8Array(await this.arrayBuffer());});
