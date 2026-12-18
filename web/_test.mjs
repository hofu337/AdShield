// Run from any directory with node --test web/_test.mjs. Not embedded by Go.
// Tests only pure presentation logic. Never contacts a router or tests actual DNS.
import test from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync, readdirSync } from 'node:fs'
import vm from 'node:vm'

const read=file=>readFileSync(new URL(file, import.meta.url),'utf8')
const source=read('app.js').split('\nboot().catch(')[0]
const files=readdirSync(new URL('locale/', import.meta.url))
const locales=Object.fromEntries(files.map(file=>[file.slice(0,-5),JSON.parse(read('locale/'+file))]))
const elements={}
const context=vm.createContext({
  locales,
  document:{
    querySelector:(key)=>elements[key]||null, documentElement:{},
    body:{classList:{toggle(){}}}, addEventListener(){}
  },
  window:{addEventListener(){}}, setInterval(){}, assert, clearTimeout, AbortSignal,
  navigator:{languages:['zh-TW']}, location:{hash:''},
})
for(const id of ['#brand','#tools','nav','#main','dialog']) elements[id]={}
elements['#wall']={children:[{},{}]}
const run=s=>vm.runInContext(s,context)
run(source)
test('20 complete dictionaries and all labels in the fixed menu',()=>{
  assert.equal(files.length,20)
  assert.equal(run('browserLanguage()'),'zh-Hant')
  const keys=Object.keys(locales.en).sort()
  for(const [code,dict] of Object.entries(locales)){
    assert.deepEqual(Object.keys(dict).sort(),keys,code)
    assert.ok(Object.values(dict).every(v=>typeof v==='string'&&v.trim()&&!/[<>"&]/.test(v)),code)
    run(`lang='${code}';tr=locales[lang];auth={username:'root'};route='home';header()`)
    const hrefs=Array.from(elements.nav.innerHTML.matchAll(/href="#(.*?)"/g),m=>m[1])
    assert.deepEqual(hrefs,'home trend observe black white subscriptions ai network logs'.split(' '))
  }
})
test('Render all page templates and escape stored values',()=>{
  run(`
    const marker='<svg/onload="bad()">'
    const entry={name:marker,url:marker,group:'cn',model:marker,category:'system',message:marker,domain:marker,source:marker,batch:marker}
    const testData={stats:{requests:0,total:0,pauses:{all:100},observe:{domains:[marker]}},sys:{os:marker,version:marker},
      points:[],items:[entry],total:1,browser:{selectors:[marker],patterns:[marker],token:marker}}
    for(const supported of Object.keys(languages)){
      lang=supported
      tr=locales[lang]
      for(const key of Object.keys(renderer)){
        route=key
        const html=renderer[key](testData)
        assert.ok(html.includes('<h1>'),key)
        assert.ok(!html.includes(marker),key)
        assert.ok(!html.includes('undefined'),key)
      }
      login()
      assert.ok(main.innerHTML.includes('type="password"'))
      assert.ok(!main.innerHTML.includes('value="password"'))
    }
  `)
})
test('Bank of four offline WebP resources',()=>{
  for(const id of ['sunrise','day','sunset','night']) {
    const raw=readFileSync(new URL(id+'.webp',import.meta.url))
    assert.equal(raw.subarray(8,12).toString(),'WEBP')
  }
})
test('API requests use explicit POST with current anti-CSRF token',async()=>{
  run("auth={csrf:'test'}")
  context.fetch=async(url,args)=>{
    assert.equal(url,'/api/stats')
    assert.equal(args.method,'POST')
    assert.equal(args.headers['X-CSRF'],'test')
    assert.equal(args.credentials,'same-origin')
    return {ok:true,json:()=>({})}
  }
  await run("api('stats')")
})
test('Backup parsing and restart URLs reject foreign origins and malformed inputs',()=>{
  context.URL=URL
  context.location.protocol='http:'
  run(`
    const saved={Version:1,Settings:{web:'192.168.1.1:8088',dnsAddr:'127.0.0.1:5354',trial:'',upstream:'[::1]:53'},Policy:{},Filters:{}}
    const parsed=readBackup(JSON.stringify(saved))
    assert.equal(parsed.Settings.web,saved.Settings.web)
    assert.equal(reconnectURL(parsed.Settings.web),'http://192.168.1.1:8088/')
    assert.equal(reconnectURL('[::1]:8090'),'http://[::1]:8090/')
    assert.throws(()=>readBackup('no json'))
    assert.throws(()=>readBackup('{}'))
    for(const input of ['http://evil.test','127.0.0.1:8088@evil.test', '127.0.0.1:8088\\n123']){
      assert.throws(()=>reconnectURL(input))
      saved.Settings.web=input
      assert.throws(()=>readBackup(JSON.stringify(saved)))
    }
  `)
})
test('Whitelisted domains, model metadata, log output and account labels cannot inject markup',()=>{
  run(`
    tr=locales.en;lang='en';route='logs'
    const xss='\x22><img src=x onerror=alert(1)>'
    const rows=Array.from({length:60},(_,i)=>({time:i+1,category:'block',message:'127.0.0.1 '+xss+i}))
    const result=logs({items:rows})
    assert.equal((result.match(/data-action="newWhite"/g)||[]).length,50)
    assert.ok(!result.includes('<img src=x'))
    assert.ok(!field('name','name',xss).includes('<img src=x'))
    assert.ok(!multi('names','domains','</textarea>'+xss).includes('<img src=x'))
    assert.ok(!pill(xss).includes('<img src=x'))
    assert.ok(!select('model','model',[[xss,xss]]).includes('<img src=x'))
    offset=50
    assert.equal((logs({items:rows}).match(/data-action="newWhite"/g)||[]).length,10)
    offset=0
  `)
})
test('Expired credentials clear the session on HTTP 401 and disable protected navigation',async()=>{
  context.fetch=async()=>({ok:false,status:401,json:()=>({error:'unauthorized'})})
  await assert.rejects(run("auth={csrf:'test'};api('stats')"),/unauthorized/)
  assert.equal(run('auth'),null)
  assert.equal(elements.nav.hidden,true)
  assert.ok(elements['#main'].innerHTML.includes('id="login"'))
})
test('Password and bulk rules reject invalid input and saved model keys remain masked',async()=>{
  context.TextEncoder=TextEncoder
  context.fetch=async()=>{throw Error('unexpected network call')}
  for(const password of ['abc','密'.repeat(25),'😀'.repeat(6)]){
    context.passwordEntry=password
    await assert.rejects(run("submitted('password',{password:passwordEntry,confirm:passwordEntry})"),/invalid/)
  }
  await assert.rejects(run("submitted('password',{password:'different',confirm:'confirmation'})"),/match/)
  await assert.rejects(run("submitted('rule',{domains:' '})"),/invalid/)
  run(`assert.equal(modelPayload({key:'masked secret'}).key,'')`)
})
