// Restore replaces article IDs. Fence old work and drain dispatched writes first.
export function createReaderSession() {
 let generation=0, suspended=false;
 const pending=new Set<Promise<unknown>>();
 const capture=()=>generation;
 const current=(token:number)=>!suspended && token===generation;
 return {
  capture,current,
  async write<T>(token:number, operation:()=>Promise<T>):Promise<T|undefined> {
   if(!current(token)) return;
   const promise=operation();
   pending.add(promise);
   try { return await promise; } finally { pending.delete(promise); }
  },
  async suspend() {
   suspended=true; ++generation;
   await Promise.allSettled([...pending]);
  },
  resume() { ++generation; suspended=false; }
 };
}
export const readerSession=createReaderSession();
