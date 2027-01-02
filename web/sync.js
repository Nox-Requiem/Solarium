// Gravity, the devices' side: shared by Tempest and Neptune.
// Eight secret words make every key. The server only ever sees locked boxes with meaningless names.
//
//   const s=await Sync.open({address:'192.168.1.20',words:'...',net});   // keys only; asks nothing yet
//   await s.start(code)            the first device: makes the space on the server with its server code
//   await s.check()                another device: are these words known there?
//   await s.changes(since,wait)    {since, items:[{path,rev,gone,size}]}; waits up to wait seconds for news
//   await s.get(path)              {bytes,rev}, or null when there's nothing there
//   await s.put(path,bytes,rev)    {ok:true,rev}, or {ok:false,rev,bytes} with what is there now (bytes null: removed).
//                                  rev is the one you built on, 0 for something new
//   await s.remove(path,rev)       the same answers
//   await s.library()              {files:[{i,p,s,v,h}],other,ready}: the PDFs and pictures in the server's library folder;
//                                  null when it has none, or is too old for it (library.go says what the letters are)
//   await s.piece(file,at,n)       n bytes of one, from at (at most 4 MB); null when it has changed or gone
//   await s.add(blob,{name,folder},tell)  puts a new file in the library; {p,had}: where it is, and whether it was there already.
//                                  It never replaces one. tell(0..1) says how far it is
//   Shares (synchome/friends.go; friends.js does the whole of it): open({address,net,share:{owner}}) or {read}, the
//                                  secrets of one share, in place of the words. put() may carry a tag, which changes() gives back
//   await s.backup()               {at,bad,apart}: the server's last backup; null when it's too old for that
//   await s.seek(addresses,find)   nothing answers any more? Tries these addresses, then those that find() sees on the
//                                  home network; true when one is the right server: s.address is then the new one
//
// Errors carry .why: 'offline', 'words' (not known there), 'code' (wrong server code), 'full', 'server'.
// Nothing is kept here: remember the address, the words, since and the revs yourself. Several can be open at once.
//
// net({method,url,headers,body,timeout}) is the app's own way to reach the home server, because a page
// may not: it gives back {status,headers:{lower case names},bytes:Uint8Array}, and throws when nothing answers.
const Sync=(()=>{
  const te=new TextEncoder,td=new TextDecoder,C=crypto.subtle;
  const hex=b=>[...new Uint8Array(b)].map(x=>x.toString(16).padStart(2,'0')).join('');
  const b64=b=>{let s='';for(let i=0;i<b.length;i+=8192)s+=String.fromCharCode(...b.subarray(i,i+8192));return btoa(s)},un64=s=>Uint8Array.from(atob(s),c=>c.charCodeAt(0));
  const oops=(why,m)=>Object.assign(Error(m||why),{why});
  const hmacKey=(k,u)=>C.importKey('raw',k,{name:'HMAC',hash:'SHA-256'},false,u);
  const join=(a,b)=>{const o=new Uint8Array(a.length+b.length);o.set(a);o.set(b,a.length);return o};
  const lock=async(key,b,name)=>{const iv=crypto.getRandomValues(new Uint8Array(12));return join(iv,new Uint8Array(await C.encrypt({name:'AES-GCM',iv,additionalData:te.encode(name)},key,b)))};
  const unlock=async(key,b,name)=>new Uint8Array(await C.decrypt({name:'AES-GCM',iv:b.subarray(0,12),additionalData:te.encode(name)},key,b.subarray(12)));
  const tidy=w=>w.toLowerCase().normalize('NFKC').split(/[^a-z]+/).filter(Boolean).join(' ');
  const site=a=>{a=a.trim().replace(/\/+$/,'');if(!/^https?:\/\//i.test(a))a='http://'+a;const u=new URL(a);if(!u.port&&u.protocol==='http:')u.port='47931';return u.origin};
  // 88 bits of chance
  const newWords=()=>[...crypto.getRandomValues(new Uint16Array(8))].map(n=>SECRET_WORDS[n%2048]).join(' ');
  // the first word that isn't on the list, or that something's missing; '' when they could be right
  const wrongWord=w=>{const l=tidy(w).split(' ');const b=l.find(x=>!SECRET_WORDS.includes(x));return b||(l.length!==8?'8 words are needed':'')};
  const seedOf=async words=>C.deriveBits({name:'PBKDF2',hash:'SHA-256',iterations:600000,salt:te.encode('solless-sync words 1')},await C.importKey('raw',te.encode(tidy(words)),'PBKDF2',false,['deriveBits']),256);
  const derive=async(raw,info)=>new Uint8Array(await C.deriveBits({name:'HKDF',hash:'SHA-256',salt:new Uint8Array(32),info:te.encode('solless-sync '+info)},await C.importKey('raw',raw,'HKDF',false,['deriveBits']),256));
  const readOf=owner=>derive(un64(owner),'share read').then(b64);
  // a share's owner has one secret; the friend gets another that is made from it, and can't be turned back
  async function shareKeys({owner,read}){const r=un64(read||await readOf(owner)),k=await keysOf(r);if(owner){k.rawWrite=await derive(un64(owner),'share write');k.write=await hmacKey(k.rawWrite,['sign'])}return k}
  const keys=async words=>keysOf(await seedOf(words));
  async function keysOf(seed){
    const k=await C.importKey('raw',seed,'HKDF',false,['deriveBits']),part=async(info,n)=>new Uint8Array(await C.deriveBits({name:'HKDF',hash:'SHA-256',salt:new Uint8Array(32),info:te.encode('solless-sync '+info)},k,n));
    const raw=await part('sign',256);
    const lib=await C.importKey('raw',await C.sign('HMAC',await hmacKey(raw,['sign']),te.encode('library')),'AES-GCM',false,['encrypt','decrypt']);
    return{lib,id:hex(await part('space',128)),raw,sign:await hmacKey(raw,['sign']),name:await hmacKey(await part('name',256),['sign']),box:await C.importKey('raw',await part('box',256),'AES-GCM',false,['encrypt','decrypt'])};
  }
  async function open({address,words,net,share}){
    let at=site(address);const k=share?await shareKeys(share):await keys(words),names=new Map();let off=0; // off: how far this device's clock is from the server's
    const nameOf=async p=>{if(!names.has(p))names.set(p,hex(await C.sign('HMAC',k.name,te.encode(p))).slice(0,32));return names.get(p)};
    const reach=async q=>{try{return await net(q)}catch(e){throw oops('offline',e.message)}};
    async function ask(method,path,{base='',meta='',body=null,timeout=15000}={}){
      const hash=body?hex(await C.digest('SHA-256',body)):'';
      for(let i=0;;i++){
        const t=String(Date.now()+off),url=`/v1/${k.id}/${path}`,sign=hex(await C.sign('HMAC',method!=='GET'&&k.write||k.sign,te.encode([method,url,t,base,meta,hash].join('\n'))));
        const headers={'X-Time':t,'X-Sign':sign};if(base!=='')headers['X-Base']=String(base);if(meta)headers['X-Meta']=meta;if(hash)headers['X-Hash']=hash;
        const r=await reach({method,url:at+url,headers,body,timeout});
        if(r.status===200)return{...r,sign};
        let j={};try{j=JSON.parse(td.decode(r.bytes))}catch{}
        if(!r.headers['x-time'])throw oops('offline','Something else answers at that address.');
        if(j.error==='time'&&!i){off=+r.headers['x-time']-Date.now();continue}
        if(r.status===409)return{changed:true,...j};
        if(r.status===404&&j.error==='gone')return{gone:true};
        if(j.error==='unknown'||j.error==='sign')throw oops('words');
        throw oops(r.status===507||r.status===413?'full':'server',j.error);
      }
    }
    const json=r=>JSON.parse(td.decode(r.bytes));
    const s={id:k.id,get address(){return at},
      async seek(addresses,find){const was=at,own=addresses.filter(Boolean).map(site),tried=new Set([was]);
        // a server that was only found, not typed, must prove that it knows this space's key
        const right=async(a,typed)=>{if(tried.has(a))return false;tried.add(a);at=a;try{const r=await ask('GET','changes?since=0',{timeout:6000});if(typed||r.headers['x-proof']===hex(await C.sign('HMAC',k.sign,te.encode('proof\n'+r.sign))))return true}catch{}at=was;return false};
        for(const a of own)if(await right(a,true))return true;
        for(const a of await find().catch(()=>[]))if(await right(site(a),false))return true;return false},
      async hello(){const r=await reach({method:'GET',url:at+'/hello',headers:{},body:null,timeout:6000});let j;try{j=json(r)}catch{}if(j?.app!=='solless-sync')throw oops('offline','Something else answers at that address.');return j},
      async start(code){
        const c=tidyCode(code),g=await C.importKey('raw',await C.digest('SHA-256',te.encode('solless-sync code\n'+c)),'AES-GCM',false,['encrypt']);
        const r=await reach({method:'POST',url:`${at}/v1/${k.id}/open`,headers:{},body:te.encode(b64(await lock(g,k.raw,k.id))),timeout:15000});if(r.status!==200)throw oops(r.status===403?'code':'server')},
      async check(){await ask('GET','changes?since=0')},
      async changes(since=0,wait=0){const r=json(await ask('GET',`changes?since=${since}&wait=${wait}`,{timeout:(wait+15)*1000})),items=[];
        for(const i of r.items)try{const {p,t}=JSON.parse(td.decode(await unlock(k.box,un64(i.m),i.n+' name')));names.set(p,i.n);items.push({path:p,rev:i.rev,gone:!!i.gone,size:i.size,...(t===undefined?{}:{tag:t})})}catch{} // not made by these words
        return{since:r.seq,restarted:r.from<since,items}},
      async get(path){const n=await nameOf(path),r=await ask('GET','i/'+n,{timeout:120000});if(r.gone)return null;return{bytes:await unlock(k.box,r.bytes,n),rev:+r.headers['x-rev']}},
      async put(path,bytes,rev,tag){const n=await nameOf(path),r=await ask('PUT','i/'+n,{base:rev,meta:b64(await lock(k.box,te.encode(JSON.stringify({p:path,t:tag})),n+' name')),body:await lock(k.box,bytes,n),timeout:300000});return r.changed?now(path):{ok:true,rev:json(r).rev}},
      async library(){let r;try{r=await ask('GET','lib',{timeout:60000})}catch(e){if(e.message==='no library'||e.message==='Nothing here.')return null;throw e}return JSON.parse(td.decode(await unlock(k.lib,r.bytes,r.sign)))},
      async piece(f,at,n){const r=await ask('GET',`lib/${f.i}?v=${f.v}&at=${at}&n=${n}`,{timeout:60000});return r.gone||r.changed?null:unlock(k.lib,r.bytes,r.sign)},
      async add(blob,{name,folder=''},tell=()=>{}){
        const id=hex(crypto.getRandomValues(new Uint8Array(16))),MAX=4<<20;
        const send=async(q,b,timeout)=>{const at=`lib/add/${id}?${q}`;for(let i=0;;i++)try{return await ask('PUT',at,{body:await lock(k.lib,b,at),timeout})}catch(e){if(e.why!=='offline'||i>4)throw e;await new Promise(r=>setTimeout(r,500*2**i))}};
        for(let at=0;at<blob.size;at+=MAX){await send('at='+at,new Uint8Array(await blob.slice(at,at+MAX).arrayBuffer()),120000);tell(Math.min(1,(at+MAX)/blob.size))}
        const r=await send('done='+blob.size,te.encode(JSON.stringify({name,folder})),600000);return JSON.parse(td.decode(await unlock(k.lib,r.bytes,r.sign)))},
      // friends: the server's side of friends.js
      friends:{
        async state(){let r;try{r=await ask('GET','friends')}catch(e){if(e.message==='Nothing here.')return null;throw e}return json(r)},
        async me(pub){return json(await ask('PUT','friends/me',{body:pub})).code},
        async who(code){try{return un64(json(await ask('GET','friends/who?code='+code)).pub)}catch(e){if(e.message==='nobody')return null;throw e}},
        async send(code,box){try{await ask('PUT','friends/mail?to='+code,{body:box});return true}catch(e){if(e.message==='nobody')return false;throw e}},
        async withdraw(code){try{await ask('DELETE','friends/mail?to='+code)}catch(e){if(e.message!=='nobody')throw e}},
        async drop(code){await ask('DELETE','friends/mail?from='+code)},
        async share(owner){const o=await shareKeys({owner}),g=await C.importKey('raw',await C.sign('HMAC',k.sign,te.encode('share')),'AES-GCM',false,['encrypt']);await ask('PUT','friends/share?id='+o.id,{body:te.encode(b64(await lock(g,join(o.raw,o.rawWrite),o.id)))})},
        async unshare(owner){await ask('DELETE','friends/share?id='+(await shareKeys({owner})).id)}},
      async backup(){try{return json(await ask('GET','backup'))}catch(e){if(e.message==='Nothing here.')return null;throw e}},
      async remove(path,rev){const r=await ask('DELETE','i/'+await nameOf(path),{base:rev});return r.changed?now(path):{ok:true,rev:json(r).rev}}};
    const now=async path=>{const g=await s.get(path);return g?{ok:false,...g}:{ok:false,rev:0,bytes:null}};
    return s;
  }
  const tidyCode=c=>c.toUpperCase().replace(/[^A-Z2-7]/g,'');
  return{open,newWords,wrongWord,tidy,readOf,b64,un64,lock,unlock};
})();
