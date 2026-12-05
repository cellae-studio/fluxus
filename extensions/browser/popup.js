const api=globalThis.browser??chrome;
const element=id=>document.getElementById(id);
const status=element('status');
const [tab]=await api.tabs.query({active:true,currentWindow:true});
const address=tab?.url??'',title=tab?.title??address;
element('title').textContent=title;element('url').textContent=address;
element('token').value=(await api.storage.local.get('token')).token??'';
element('pair').onclick=async()=>{await api.storage.local.set({token:element('token').value.trim()});status.textContent='Pairing key saved.';};
async function request(path,url=address){
 const token=element('token').value.trim();if(!/^[a-f0-9]{64}$/.test(token))throw new Error('Copy the pairing key from Fluxus first.');
 if(!/^https?:\/\//i.test(url))throw new Error('Open an HTTP or HTTPS page first.');
 let response;try{response=await fetch('http://127.0.0.1:9246/v1/'+path,{method:'POST',headers:{'Content-Type':'application/json',Authorization:'Bearer '+token},body:JSON.stringify({url,title}),signal:AbortSignal.timeout(40000)});}catch{throw new Error('Could not connect. Open Fluxus and enable Browser connection.');}
 if(!response.ok)throw new Error((await response.text()).slice(0,500));return response.json();
}
let working=false;
async function run(action){if(working)return;working=true;document.querySelectorAll('button').forEach(button=>button.disabled=true);status.textContent='Connecting…';try{await action();}catch(error){status.textContent=String(error.message??error);}finally{working=false;document.querySelectorAll('button').forEach(button=>button.disabled=false);}}
element('save').onclick=()=>run(async()=>{const result=await request('save');status.textContent=result.message;});
element('discover').onclick=()=>run(async()=>{const feeds=await request('discover');element('feeds').replaceChildren();for(const feed of feeds){const button=document.createElement('button');button.textContent='Follow '+feed.title+' · '+feed.url;button.onclick=()=>run(async()=>{await request('follow',feed.url);status.textContent='Source followed in Fluxus.';});element('feeds').append(button);}status.textContent=feeds.length?'Choose a source to follow.':'No RSS feeds found on this page.';});
