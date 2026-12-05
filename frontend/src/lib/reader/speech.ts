export function speechChunk(text:string,offset:number):{text:string;end:number}{
 const start=Math.max(0,Math.min(text.length,Math.floor(offset)));let end=Math.min(text.length,start+1200);
 if(end<text.length){for(let i=end;i>start+600;i--){if(/[\s.!?。]/.test(text[i-1])){end=i;break;}}if(end>start&&/[\uD800-\uDBFF]/.test(text[end-1]))end--;}
 return {text:text.slice(start,end),end};
}
