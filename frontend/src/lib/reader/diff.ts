export type TextChange={kind:'same'|'added'|'removed';text:string};
export function diffText(before:string,after:string):TextChange[]{
 const a=before.split(/\s+/).filter(Boolean),b=after.split(/\s+/).filter(Boolean),result:TextChange[]=[];
 const add=(kind:TextChange['kind'],words:string[])=>{if(!words.length)return;const text=words.join(' '),previous=result.at(-1);if(previous?.kind===kind)previous.text+=' '+text;else result.push({kind,text});};
 let prefix=0;while(prefix<a.length&&prefix<b.length&&a[prefix]===b[prefix])prefix++;
 let suffix=0;while(suffix<a.length-prefix&&suffix<b.length-prefix&&a[a.length-1-suffix]===b[b.length-1-suffix])suffix++;
 add('same',a.slice(0,prefix));const left=a.slice(prefix,a.length-suffix),right=b.slice(prefix,b.length-suffix);
 if(left.length>1000||right.length>1000){add('removed',left);add('added',right);}else{
  const matrix=Array.from({length:left.length+1},()=>new Uint16Array(right.length+1));
  for(let i=left.length-1;i>=0;i--)for(let j=right.length-1;j>=0;j--)matrix[i][j]=left[i]===right[j]?matrix[i+1][j+1]+1:Math.max(matrix[i+1][j],matrix[i][j+1]);
  let i=0,j=0;while(i<left.length||j<right.length){if(i<left.length&&j<right.length&&left[i]===right[j]){add('same',[left[i++]]);j++;}else if(i<left.length&&(j>=right.length||matrix[i+1][j]>=matrix[i][j+1]))add('removed',[left[i++]]);else add('added',[right[j++]]);}
 }
 add('same',suffix?a.slice(a.length-suffix):[]);return result;
}
