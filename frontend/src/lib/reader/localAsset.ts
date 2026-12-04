import { DatabaseService } from '#lib/services/backend.js';
import { writable } from 'svelte/store';
export const assetCacheRevision=writable(0);
export function invalidateAssetCache(){assetCacheRevision.update(revision=>revision+1);}
export async function localAssetURL(address:string):Promise<string>{if(!address||!/^https?:\/\//i.test(address))return address;try{return (await DatabaseService.CachedAssetURLs([address]))?.[address]??address;}catch{return address;}}
