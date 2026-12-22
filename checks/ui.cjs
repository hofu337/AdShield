// Local end-to-end DOM checks. Use a fresh disposable loopback instance only.
const {JSDOM,VirtualConsole}=require('jsdom')
const {createCanvas}=require('@napi-rs/canvas')
const assert=require('node:assert/strict')
const port=+process.argv[2]
assert(Number.isInteger(port)&&port>1024&&port<65536)
const origin='http://127.0.0.1:'+port
const sleep=ms=>new Promise(res=>setTimeout(res,ms))
async function test(){
 const errs=[], vc=new VirtualConsole()
 vc.on('jsdomError', e=>errs.push(e.message))
 let cookie='',count=0
 const dom=await JSDOM.fromURL(origin+'/',{runScripts:'dangerously',resources:'usable',pretendToBeVisual:true,virtualConsole:vc,beforeParse(w){
  w.AbortSignal=AbortSignal
  w.fetch=async(path,init={})=>{
   const url=new URL(path,origin)
   assert.equal(url.origin,origin)
   const r=await fetch(url,{...init,headers:{...init.headers,'Origin':origin,'Cookie':cookie}})
   if(r.headers.has('set-cookie'))cookie=r.headers.get('set-cookie').split(';')[0]
   if(!r.ok&&!(r.status===401&&path==='/api/session'))errs.push(path+' '+r.status)
   count++
   return r
  }
  w.scrollTo=()=>{};w.HTMLElement.prototype.scrollIntoView=()=>{}
  w.HTMLDialogElement.prototype.showModal=function(){this.open=true}
  w.HTMLDialogElement.prototype.close=function(){this.open=false}
  const proto=w.HTMLCanvasElement.prototype
  Object.defineProperties(proto,{clientWidth:{get:()=>800},clientHeight:{get:()=>220}})
  proto.getContext=function(){return createCanvas(800,220).getContext('2d')}
  w.TextEncoder=TextEncoder
 }})
 const w=dom.window,d=w.document,q=s=>d.querySelector(s)
 async function until(f){
  for(let i=0;i<200;i++){if(f())return;await sleep(25)}
  throw Error('Timeout '+f+' '+errs.join(',')+' '+q('main').textContent.slice(0,400))
 }
 try{
  await until(()=>q('#login'))
  q('[data-action=language]').click()
  const codes=Array.from(d.querySelectorAll('[data-action=lang]'),x=>x.dataset.id)
  assert.equal(codes.length,20)
  for(const c of codes.concat(['zh-Hans'])){
   if(!q('.menu'))q('[data-action=language]').click()
   q('[data-action=lang][data-id="'+c+'"]').click()
   await until(()=>d.documentElement.lang===c)
   if(c==='ar')assert.equal(d.documentElement.dir,'rtl')
   await sleep(25)
  }
  console.log('PASS 20 downloaded language resources, locale switches and Arabic document direction')
  q('input[name=password]').value='password'
  q('#login [type=submit]').click()
  await until(()=>q('nav a')&&q('canvas'))
  const originalFetch=w.fetch, chart=q('canvas')
  let drops=0
  w.fetch=async(path,init)=>{
   if(path==='/api/dashboard'){drops++;throw new TypeError('disconnected')}
   return originalFetch(path,init)
  }
  q('main [data-action=refresh]').click()
  await until(()=>q('main #err:not([hidden])'))
  assert.equal(q('canvas'),chart)
  assert.match(q('main #err').textContent,/上次成功读取/)
  assert.equal(drops,2)
  w.fetch=originalFetch
  q('main [data-action=refresh]').click()
  await until(()=>q('canvas')!==chart&&q('canvas')&&!q('main #err:not([hidden])'))
  console.log('PASS dashboard disconnect, stale data indicator and live refresh recovery')
  const routes=Array.from(d.querySelectorAll('nav a'),x=>x.hash.slice(1))
  assert.deepEqual(routes,['home','trend','observe','black','white','subscriptions','ai','network','logs'])
  for(const route of [...routes,'settings','password']){
   if(['settings','password'].includes(route))q('[data-action=user]').click()
   q('a[href="#'+route+'"]').click()
   await until(()=>w.location.hash==='#'+route)
   await sleep(90)
   assert(!q('#main #err:not([hidden])'),route+' '+q('#main').textContent.slice(-120))
   assert(q('#main').textContent.trim().length>=8,route)
   if(route==='network'){
    await until(()=>q('#diagnose'))
    const body=q('main').textContent
    assert(body.indexOf('IPv4')<body.indexOf('IPv6')&&body.indexOf('IPv6')<body.indexOf('路由器接入管理'))
    w.confirm=()=>true
    q('[data-action=newRouter]').click()
    await until(()=>q('dialog[open] #managedRouter'))
    q('#managedRouter [name=name]').value='Lab'
    q('#managedRouter [name=host]').value='fd00::11'
    q('#managedRouter [type=submit]').click()
    await until(()=>q('[data-action=bindRouter]'))
    q('[data-action=bindRouter]').click()
    await until(()=>q('[data-action=lockRouter]'))
    q('[data-action=lockRouter]').click()
    await until(()=>q('[data-action=unlockRouter]'))
    assert(!q('[data-action=editRouter]')&&!q('[data-action=removeRouter]'))
    w.confirm=()=>false
    q('[data-action=unlockRouter]').click()
    await sleep(60); assert(q('[data-action=unlockRouter]'))
    w.confirm=()=>true
    q('[data-action=unlockRouter]').click()
    await until(()=>q('[data-action=editRouter]'))
    q('[data-action=editRouter]').click()
    await until(()=>q('#managedRouter [name=host]'))
    q('#managedRouter [name=host]').value='router.lan'
    q('#managedRouter [type=submit]').click()
    await until(()=>q('[data-action=bindRouter]'))
    q('[data-action=removeRouter]').click()
    await until(()=>!q('[data-action=removeRouter]'))
    console.log('PASS network sections, router binding, locking, cancel, unlock, edit, address rebind and delete')
   }
   if(route==='settings'){
    w.confirm=()=>true
    q('[data-action=addClient]').click()
    await until(()=>q('dialog[open] #clientRule'))
    q('#clientRule [name=device]').value='192.168.11.19'
    q('#clientRule [name=allow]').value='news.example.org'
    q('#clientRule [name=deny]').value='ads.example.org\nnews.example.org'
    q('#clientRule [type=submit]').click()
    await until(()=>q('[data-action=editClient]'))
    q('[data-action=editClient]').click()
    await until(()=>q('dialog[open] #clientRule [name=device][readonly]'))
    assert.equal(q('#clientRule [name=deny]').value,'ads.example.org')
    q('#clientRule [name=deny]').value='ad2.example.org'
    q('#clientRule [type=submit]').click()
    await until(()=>!q('dialog[open]'))
    await sleep(100)
    q('[data-action=dropClient]').click()
    await until(()=>!q('[data-action=dropClient]'))
    console.log('PASS client rule CRUD, exception and conflict cleanup')
   }
   console.log('PASS',route)
  }
  q('[data-action=user]').click();q('[data-action=logout]').click()
  await until(()=>q('#login'))
  console.log('PASS logout. HTTP requests',count)
  assert.deepEqual(errs,[])
 }finally{w.close()}
}
test().catch(e=>{console.error(e);process.exitCode=1})
