// Register each queued write immediately so restore drains the entire chain.
export function createPodcastWriteQueue(session:{write:(token:number,operation:()=>Promise<void>)=>Promise<unknown>}) {
 let chain=Promise.resolve();
 return (token:number,operation:()=>Promise<void>)=>session.write(token,()=>{
  const task=chain.catch(()=>{}).then(operation);
  chain=task;
  return task;
 });
}

export function nextEpisodeIndex(episodes:{canonicalKey:string}[],key:string):number {
 const index=episodes.findIndex(episode=>episode.canonicalKey===key);
 return index>=0&&index+1<episodes.length?index+1:-1;
}
export function resumePodcast(position:number,duration:number):number {
 if(!Number.isFinite(position)||position<0)return 0;
 return duration>0&&position>=duration-1?0:position;
}
