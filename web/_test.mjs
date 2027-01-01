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
  window:{addEventListener(){}}, setInterval(){}, assert, setTimeout, clearTimeout, AbortController, AbortSignal,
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
    assert.deepEqual(hrefs,'home settings dnsOptions protocols clients dhcp black white subscriptions rewrites services custom logs guide'.split(' '))
  }
})
test('Render all page templates and escape stored values',()=>{
  run(`
    const marker='<svg/onload="bad()">'
    const entry={name:marker,url:marker,category:'system',message:marker,domain:marker,source:marker,batch:marker}
    const testData={stats:{requests:0,total:0,pauses:{all:100}},sys:{os:marker,version:marker},
      items:[entry],total:1,config:{custom:marker,rewrites:[{domain:marker,answer:marker}],services:[]},catalog:{youtube:[]},listening:[marker],interfaces:[marker]}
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
    assert.equal(args.headers['X-Requested-With'],'XMLHttpRequest')
    assert.equal(args.credentials,'same-origin')
    return Response.json({})
  }
  await run("api('stats')")
})
test('Backup validation never routes the browser to an imported address',()=>{
  run(`
    const saved={Version:1,Settings:{web:'untrusted.invalid'},Policy:{}}
    assert.equal(readBackup(JSON.stringify(saved)).Version,1)
    assert.throws(()=>readBackup('no json'))
    assert.throws(()=>readBackup('{}'))
    assert.throws(()=>readBackup('{"Version":1,"Settings":{}}'))
  `)
  assert.doesNotMatch(source,/reconnectURL|location\.assign/)
})
test('Whitelisted domains, log output and account labels cannot inject markup',()=>{
  run(`
    tr=locales.en;lang='en';route='logs'
    const xss='\x22><img src=x onerror=alert(1)>'
    const rows=Array.from({length:60},(_,i)=>({time:i+1,category:'block',domain:xss+i,source:xss,alias:xss,message:'127.0.0.1 '+xss+i}))
    const result=logs({items:rows})
    assert.equal((result.match(/data-action="logWhite"/g)||[]).length,50)
    assert.ok(!result.includes('<img src=x'))
    assert.ok(!field('name','name',xss).includes('<img src=x'))
    assert.ok(!multi('names','domains','</textarea>'+xss).includes('<img src=x'))
    assert.ok(!pill(xss).includes('<img src=x'))
    assert.ok(!select('device','device',[[xss,xss]]).includes('<img src=x'))
    offset=50
    assert.equal((logs({items:rows}).match(/data-action="logWhite"/g)||[]).length,10)
    offset=0
  `)
})
test('Expired credentials clear the session on HTTP 401 and disable protected navigation',async()=>{
  context.fetch=async()=>Response.json({error:'unauthorized'},{status:401})
  await assert.rejects(run("auth={csrf:'test'};api('stats')"),/unauthorized/)
  assert.equal(run('auth'),null)
  assert.equal(elements.nav.hidden,true)
  assert.ok(elements['#main'].innerHTML.includes('id="login"'))
})
test('Password and bulk rules reject invalid input',async()=>{
  context.TextEncoder=TextEncoder
  context.fetch=async()=>{throw Error('unexpected network call')}
  for(const password of ['abc','密'.repeat(25),'😀'.repeat(6)]){
    context.passwordEntry=password
    await assert.rejects(run("submitted('password',{password:passwordEntry,confirm:passwordEntry})"),/invalid/)
  }
  await assert.rejects(run("submitted('password',{password:'different',confirm:'confirmation'})"),/match/)
  await assert.rejects(run("submitted('rule',{domains:' '})"),/invalid/)
})

test('Transient read errors recover without replaying mutations or masking HTTP errors',async()=>{
  const previous=context.fetch
  let calls=0
  try{
    for(const op of ['dashboard','logs','subscriptions']){
      calls=0
      context.fetch=async()=>{if(!calls++)throw new TypeError('reset');return Response.json({n:15})}
      assert.equal((await run("api('"+op+"')")).n,15)
      assert.equal(calls,2)
    }
    calls=0
    context.fetch=async()=>{calls++;throw new TypeError('reset')}
    for(const expr of ["api('login')","api('rule')","api('subscription',{action:'delete'})","api('pause',{seconds:10})","api('password')"]){
      await assert.rejects(run(expr),/offline/)
    }
    assert.equal(calls,5)
    calls=0
    context.fetch=async()=>{calls++;return new Response('gateway',{status:502})}
    await assert.rejects(run("api('subscriptions')"),e=>e.message==='badResponse'&&e.status===502)
    assert.equal(calls,2)
    const timer=context.setTimeout
    calls=0
    try{
      context.setTimeout=fn=>timer(fn,1)
      context.fetch=async(_,init)=>{
        calls++
        return new Promise((resolve,reject)=>init.signal.addEventListener('abort',()=>reject(Error('aborted'))))
      }
      await assert.rejects(run("api('dashboard')"),/timeout/)
      assert.equal(calls,2)
      await assert.rejects(run("api('settings')"),/timeout/)
      assert.equal(calls,3)
    }finally{context.setTimeout=timer}
    context.fetch=async()=>Response.json({error:'forbidden'},{status:403})
    await assert.rejects(run("api('system')"),/forbidden/)
    context.fetch=async()=>new Response('broken',{headers:{'Content-Type':'application/json'}})
    await assert.rejects(run("api('rule')"),/badResponse/)
  }finally{context.fetch=previous}
})

test('Independent console offers confirmed upgrades and no network takeover',()=>{
  context.version=read('../main.go').match(/const version = "([0-9.]+)"/)[1]
  run('lang="zh-Hans";tr=locales[lang];auth={username:"root",passwordEnabled:false};softwareInfo={current:version,latest:version.replace(/[0-9]+$/,p=>Number(p)+1),auto:true,available:true};header()')
  const tools=elements['#tools'].innerHTML
  assert.ok(tools.indexOf('data-action="software"')>=0)
  assert.ok(tools.indexOf('data-action="software"')<tools.indexOf('data-action="language"'))
  assert.match(tools,/iconbtn available/)
  assert.match(run('softwarePanel()'),/data-action="installUpdate"/)
  assert.match(run('softwarePanel()'),/autoCheck/)
  assert.match(run('passwordFields(true)'),/name="confirm"/)
  assert.doesNotMatch(run('passwordFields(true)'),/name="old"/)
  run('auth.passwordEnabled=true;softwareInfo.busy=true')
  assert.match(run('passwordFields(false)'),/name="old"/)
  assert.doesNotMatch(run('softwarePanel()'),/data-action="installUpdate"/)
  assert.doesNotMatch(source,/applyDNS|undoDNS|dnsLink/)
})
test('Device exceptions require both lists, pause presets use the selected client and resume clears it',async()=>{
  elements['#pause [name=target]']={value:'192.168.9.3'}
  await run(`(async()=>{
    lang='zh-Hans';tr=locales[lang]
    const html=settings({sys:{},stats:{pauses:{all:100}},bypass:{ips:['192.168.9.3'],macs:['02:aa:bb:cc:dd:ee']}})
    for(const value of ['dnsmasq','192.168.9.3','02:aa:bb:cc:dd:ee','5 分钟','30 分钟','60 分钟','data-action="resume"'])assert.ok(html.includes(value),value)
    const before=mutate,previous=window.confirm
    const writes=[]
    try{
      mutate=(op,v)=>writes.push({op,v})
      window.confirm=()=>false
      await submitted('bypass',{ips:'192.168.9.3'})
      assert.equal(writes.length,0)
      window.confirm=()=>true
      await submitted('bypass',{ips:'192.168.9.3',macs:''})
      assert.deepEqual(writes[0].v,{action:'set',ips:['192.168.9.3'],macs:[]})
      for(const minutes of [5,30,60]){
        await click('quickPause',String(minutes))
        assert.deepEqual(writes.at(-1).v,{seconds:minutes*60,device:'192.168.9.3'})
      }
      await click('resume','all')
      assert.deepEqual(writes.at(-1).v,{seconds:0,device:''})
    }finally{mutate=before;window.confirm=previous}
  })()`)
})
test('DNS attribution separates CNAME from the domain used for confirmed exact rules',async()=>{
  await run(`(async()=>{
    route='logs'
    const row={domain:'news.example.org',source:'Test list',category:'block',alias:'ads.example.org',message:'client news.example.org'}
    const html=logs({items:[row]})
    for(const part of ['CNAME · ads.example.org','Test list','logWhite','logBlack'])assert.ok(html.includes(part))
    assert.ok(!html.includes('data-id="ads.example.org"'))
    assert.equal(logRule({message:'client news.example.org',category:'block'}),'')
    const before=mutate,previous=window.confirm,writes=[]
    try{
      mutate=(op,v)=>writes.push({op,v})
      window.confirm=()=>false
      await click('logWhite',row.domain)
      assert.equal(writes.length,0)
      window.confirm=()=>true
      for(const kind of ['white','black']){
        await click(kind==='white'?'logWhite':'logBlack',row.domain)
        assert.deepEqual(writes.at(-1),{op:'rule',v:{kind,action:'add',domains:[row.domain],enabled:true,subdomains:false}})
      }
    }finally{mutate=before;window.confirm=previous}
  })()`)
})
test('Snapshot metrics and explicit per-feed rollback',async()=>{
  await run(`(async()=>{
    route='subscriptions';lang='en';tr=locales.en
    const s={name:'HaGeZi',enabled:true,id:'hagezi',tier:'Lite',sha256:'d'.repeat(64),dedupRate:.25,duplicates:2,validRules:8}
    state={items:[s]}
    assert.ok(!subscriptions(state).includes('rollbackFeed'))
    s.canRollback=true
    const html=subscriptions(state)
    for(const term of ['25%','Lite',s.sha256,'rollbackFeed'])assert.ok(html.includes(term))
    const save=mutate,confirm=window.confirm,calls=[]
    try{
      mutate=(op,v)=>calls.push({op,v})
      window.confirm=()=>false
      await click('rollbackFeed','0')
      assert.equal(calls.length,0)
      window.confirm=()=>true
      await click('rollbackFeed','0')
      assert.deepEqual(calls,[{op:'subscription',v:{action:'rollback',id:'hagezi',confirm:true}}])
    }finally{mutate=save;window.confirm=confirm}
  })()`)
})
test('Four real counters, six triple rings and unavailable samples kept separate from zero',()=>{
  run(`
    tr=locales['zh-Hans'];lang='zh-Hans';route='home'
    const hm={sys:{dns:true},stats:{},metrics:{enabled:true,requests:12,blocked:3,ads:2,threats:1,adult:0,allowed:9,clients:1,domains:5,adDomains:2}}
    const html=home(hm)
    assert.equal((html.match(/class="tile /g)||[]).length,4)
    assert.equal((html.match(/class="report /g)||[]).length,6)
    assert.equal((html.match(/class="arc"/g)||[]).length,18)
    assert.ok(html.includes('暂无数据')&&html.includes('25%')&&html.includes('stroke-dashoffset="75"'))
    assert.doesNotMatch(html,/NaN|Infinity|undefined/)
    hm.metrics.download={current:0,avg:0,peak:0}
    assert.ok(home(hm).includes('0 MB/s'))
    hm.metrics.enabled=false
    assert.ok(!home(hm).includes('0 MB/s'))
  `)
})
