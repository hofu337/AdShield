'use strict';
// All server-supplied text passes through esc(), textContent or a typed formatter.
const $ = (q, el = document) => el.querySelector(q)
const main = $('#main'), dialog = $('dialog'), nav = $('nav')
const pages = ['home','trend','observe','black','white','subscriptions','ai','network','logs']
const languages = {
  'zh-Hans':'简体中文','zh-Hant':'繁體中文',en:'English',ja:'日本語',ko:'한국어',ru:'Русский',
  fr:'Français',de:'Deutsch',es:'Español',pt:'Português',it:'Italiano',ar:'العربية',hi:'हिन्दी',
  th:'ไทย',vi:'Tiếng Việt',id:'Bahasa Indonesia',ms:'Bahasa Melayu',tr:'Türkçe',nl:'Nederlands',fil:'Filipino'
}
const icons = {
  shield:'M12 2c3 2 6 3 9 3v6c0 5-4 9-9 11-5-2-9-6-9-11V5c3 0 6-1 9-3Z M8 11l3 3 5-6',
  language:'M22 12a10 10 0 1 1-20 0a10 10 0 1 1 20 0M2 12h20M12 2C6.6 7 6.6 17 12 22c5.4-5 5.4-15 0-20Z',
  user:'M16 7a4 4 0 1 1-8 0a4 4 0 1 1 8 0ZM4 21v-2a6 5 0 0 1 6-5h4a6 5 0 0 1 6 5v2',
  home:'M3 10L12 3l9 7v10a1 1 0 0 1-1 1h-5v-7H9v7H4a1 1 0 0 1-1-1z',
  trend:'M3 3v18h18M6 15l5-6 4 3 6-7',
  observe:'M2 12C7 3 17 3 22 12 17 21 7 21 2 12ZM15 12a3 3 0 1 0-6 0a3 3 0 1 0 6 0',
  black:'M21 12a9 9 0 1 1-18 0a9 9 0 1 1 18 0M6 6l12 12',
  white:'M21 12a9 9 0 1 1-18 0a9 9 0 1 1 18 0M8 12l3 3 5-6',
  subscriptions:'M5 18a1 1 0 1 0 0 .1ZM4 11a9 9 0 0 1 9 9M4 4a16 16 0 0 1 16 16',
  ai:'M11 3Q12 11 20 12Q12 13 11 21Q10 13 2 12Q10 11 11 3ZM19 2v6M16 5h6',
  network:'M2 12h5l3-9 4 18 3-9h5',
  logs:'M5 2h10l4 4v16H5ZM14 2v5h5M9 11h6M9 15h6',
  settings:'M16 8a4 4 0 1 1-8 0a4 4 0 1 1 8 0M2 8h6M16 8h6M8 17a3 3 0 1 1-6 0a3 3 0 1 1 6 0M8 17h14',
  password:'M5 10h14v11H5ZM8 10V7a4 4 0 0 1 8 0v3M12 14v3',
  logout:'M12 3H4v18h8M10 12h12m-5-5 5 5-5 5',
  close:'M6 6l12 12M18 6 6 18',add:'M5 12h14M12 5v14',
  edit:'M4 16 17 3l4 4L8 20l-5 1ZM14 6l4 4',
  delete:'M3 6h18M9 6V3h6v3M6 6l1 15h10l1-15M10 10v6M14 10v6',
  refresh:'M21 10a9 9 0 1 0 0 5M21 4v6h-6',
  import:'M12 3v12m-4-4 4 4 4-4M4 16v5h16v-5',
  export:'M12 15V3M8 7l4-4 4 4M4 16v5h16v-5',
  rate:'M3 18a10 10 0 1 1 18 0ZM12 14l5-6M11 14a1 1 0 1 0 2 0a1 1 0 1 0-2 0'
}
function icon(id) {
  return `<svg class="icon" viewBox="0 0 24 24" aria-hidden="true"><path d="${icons[id] || icons.shield}"/></svg>`
}
const esc = s => String(s ?? '').replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]))
const lines = value => String(value||'').split(/\r?\n/).map(s=>s.trim()).filter(Boolean)
const remember = (key,val) => {try{localStorage.setItem('adshield.'+key,JSON.stringify(val));return true}catch{return false}}
const recall = key => {try{return JSON.parse(localStorage.getItem('adshield.'+key))}catch{return null}}
const names = ['sunrise','day','sunset','night']
function wallPreference(){
  const saved=recall('wall')
  if(['auto','off','custom',...names].includes(saved?.mode)&&
     Array.isArray(saved.times)&&saved.times.length===4&&
     saved.times.every((x,i,a)=>typeof x==='string'&&/^([01]\d|2[0-3]):[0-5]\d$/.test(x)&&(!i||x>a[i-1]))&&
     (!saved.img||typeof saved.img==='string'&&saved.img.startsWith('data:image/webp;base64,')))
    return saved
  return {mode:'auto',times:['05:00','08:00','17:00','19:00']}
}
let wall = wallPreference()
let currentWall, currentImg = 0
function wallpaper() {
  const d = new Date()
  const now = d.toTimeString().slice(0,5)
  let id = wall.mode
  if(id==='auto') {
    id = 'night'
    wall.times.forEach((start,i)=>{if(start<=now) id=names[i]})
  }
  const src = names.includes(id) ? '/'+id+'.webp' : id==='custom' && wall.img?.startsWith('data:image/webp;base64,') ? wall.img : ''
  if(currentWall===src) return
  currentWall=src
  const imgs = $('#wall').children
  if(!src){ for(const i of imgs) i.classList.remove('ready'); return }
  const prev=imgs[currentImg], next=imgs[1-currentImg]
  next.onload=()=>{if(src!==currentWall) return;next.classList.add('ready');prev.classList.remove('ready');currentImg=1-currentImg}
  next.src=src
}
wallpaper()
setInterval(wallpaper,15000)
window.addEventListener('storage',e=>{
  if(e.key==='adshield.wall'){wall=wallPreference();wallpaper()}
  if(e.key==='adshield.signout'&&auth)login()
  if(e.key==='adshield.lang'&&browserLanguage()!==lang&&!dialog.open)
    switchLanguage(browserLanguage(),false).catch(error)
})

let tr={}, lang, auth, route, timer, messageTimer, ticket=0, languageTicket=0
let search='', category='', offset=0, period='live', region='all', device='', series='dns'
let state = {}, interval=5, probes=null, link=null, servers=''
const t = key => Object.hasOwn(tr,key) ? tr[key] : key
const n = v => Number.isFinite(v) ? v.toLocaleString(lang,{maximumFractionDigits:2}) : t('na')
const moneyValue = v => Number.isFinite(v) ? v.toLocaleString(lang,{maximumFractionDigits:10}) : t('na')
const pc = v => Number.isFinite(v) ? n(v)+'%' : t('na')
const stamp = v => v>0 ? new Date(v*1000).toLocaleString(lang) : t('na')
function duration(secs) {
  if(!Number.isFinite(secs)||secs<0) return t('na')
  return [Math.floor(secs/3600),Math.floor(secs/60)%60,Math.floor(secs)%60].map(v=>String(v).padStart(2,'0')).join(':')
}
async function locale(code) {
  if(!Object.hasOwn(languages,code))throw Error('invalid')
  const mine=++languageTicket
  const response = await fetch('/locale/'+code+'.json')
  if(!response.ok) throw Error('failed')
  const dict=await response.json()
  if(mine!==languageTicket)return false
  tr=dict
  lang=code
  document.documentElement.lang=lang
  document.documentElement.dir=lang==='ar'?'rtl':'ltr'
  document.title=t('brand')
  return true
}
async function switchLanguage(id,save=true){
  if(!await locale(id))return
  if(save)remember('lang',id)
  if(auth){header();await refresh()}else login()
}
function browserLanguage() {
  const saved=recall('lang')
  if(Object.hasOwn(languages,saved)) return saved
  for(const code of navigator.languages||[navigator.language]){
    const short=code.split('-')[0]
    if(short==='zh') return /Hant|HK|TW|MO/i.test(code)?'zh-Hant':'zh-Hans'
    if(short==='tl') return 'fil'
    if(Object.hasOwn(languages,short)) return short
  }
  return 'en'
}

function header() {
  $('#brand').innerHTML=icon('shield')+(lang.startsWith('zh')?t('brand').split(' ')[0]+' <b>AdShield</b>':'AdShield')
  $('#tools').innerHTML=['language',...(auth?['user']:[])].map(k=>`<button class="iconbtn" data-action="${k}" aria-label="${t(k)}" title="${t(k)}" aria-expanded="false">${icon(k)}</button>`).join('')
  nav.hidden=!auth
  nav.innerHTML=auth ? pages.map(k=>`<a href="#${k}" ${k===route?'aria-current="page"':''}>${icon(k)}${t(k)}</a>`).join(''):''
  document.body.classList.toggle('login',!auth)
  $('nav [aria-current]')?.scrollIntoView({block:'nearest',inline:'nearest'})
  document.title=(auth?t(route):t('login'))+' · '+t('brand')
}
function hideMenu(){
  $('.menu')?.remove()
  $('#tools [aria-expanded=true]')?.setAttribute('aria-expanded','false')
}
function menu(k) {
  const trigger=$('#tools [data-action='+k+']')
  const show=trigger.getAttribute('aria-expanded')==='false'
  hideMenu()
  if(!show) return
  trigger.setAttribute('aria-expanded','true')
  const body=k==='language' ? Object.entries(languages).map(([id,name])=>
    `<button data-action="lang" data-id="${id}" class="${lang===id?'active':''}" lang="${id}">${name} ${lang===id?icon('white'):''}</button>`).join('') :
    `<strong>${icon('user')}${esc(auth.username)}</strong>
    <a href="#settings">${icon('settings')}${t('settings')}</a>
    <a href="#password">${icon('password')}${t('password')}</a>
    <button data-action="logout">${icon('logout')}${t('logout')}</button>`
  $('#tools').insertAdjacentHTML('beforeend','<div class="menu">'+body+'</div>')
}
function toast(value,bad=false){
  const box=$('#toast')
  clearTimeout(messageTimer)
  box.hidden=false
  box.className=bad?'danger':''
  box.textContent=value
  messageTimer=setTimeout(()=>box.hidden=true,4000)
}
function error(e) {
  const message=t(['timeout','badResponse','unauthorized','invalid','forbidden','limited','failed','conflict','offline','match'].includes(e.message)?e.message:'failed')+(e.status?' (HTTP '+e.status+')':'')
  const area=dialog.open?$('#err',dialog):$('#err',main)
  if(area){area.hidden=false;area.textContent=message}
  else toast(message,true)
}
// Never replay a mutation, login or a request after the user has signed out.
const reads=new Set(['session','dashboard','system','stats','trend','browser','rules','subscriptions','models','logs'])
const delay=ms=>new Promise(resolve=>setTimeout(resolve,ms))
async function api(op, args={}){
  const current=auth
  const read=reads.has(op)||(['routers','clientRules'].includes(op)&&args.action==='list')
  const body=JSON.stringify(args)
  for(let attempt=0; ; attempt++){
    if(current!==auth)throw Error('unauthorized')
    let res,json
    const controller=typeof AbortController==='function'?new AbortController():null
    const deadline=controller&&setTimeout(()=>controller.abort(),read?12000:65000)
    try{
      res=await fetch('/api/'+op,{method:'POST',credentials:'same-origin',cache:'no-store',redirect:'error',
        headers:{'Content-Type':'application/json',...(current?{'X-CSRF':current.csrf}:{})},
        body,signal:controller?.signal})
      if(res.status===401&&current&&current===auth)login()
      if(!res.headers.get('content-type')?.toLowerCase().startsWith('application/json'))throw Error('badResponse')
      json=await res.json()
      if(!json||typeof json!=='object'||Array.isArray(json))throw Error('badResponse')
    }catch(err){
      const code=controller?.signal.aborted?'timeout':res?'badResponse':'offline'
      if(read&&!attempt&&(!res||res.ok||[502,503,504].includes(res.status))){
        await delay(300)
        continue
      }
      throw Object.assign(Error(code),{status:res&&!res.ok?res.status:0})
    }finally{clearTimeout(deadline)}
    if(res.ok)return json
    if(read&&!attempt&&[502,503,504].includes(res.status)){
      await delay(300)
      continue
    }
    throw Object.assign(Error(json.error||'failed'),{status:res.status})
  }
}

function btn(action,label=action,cls='',id='',pic=''){
  return `<button type="button" class="${cls}" data-action="${action}" data-id="${esc(id)}">${pic?icon(pic):''}${t(label)}</button>`
}
function mini(action,label,id='',pic=label){
  return `<button type="button" data-action="${action}" data-id="${esc(id)}" class="iconbtn ${pic==='delete'?'danger':''}" title="${t(label)}" aria-label="${t(label)}">${icon(pic)}</button>`
}
function submit(label='save'){
  return `<button class="primary" type="submit">${t(label)}</button>`
}
function field(name,key,value='',type='text',attr=''){
  const input=`<input type="${type}" name="${name}" value="${esc(value)}" ${attr}>`
  return `<label>${t(key)}${type==='password'?'<span class="secret">'+input+mini('reveal','reveal','','observe')+'</span>':input}</label>`
}
function multi(name,key,value='',attr=''){
  return `<label>${t(key)}<textarea name="${name}" ${attr} dir="ltr">${esc(value)}</textarea></label>`
}
function check(name,key,on){
  return `<label class="check"><input type="checkbox" name="${name}" ${on?'checked':''}>${t(key)}</label>`
}
function select(name,key,items,value='',labeled=false){
  const options=items.map(item=>{
    const [k,text]=Array.isArray(item)?item:[item,t(item)]
    return `<option value="${esc(k)}" ${String(k)===String(value)?'selected':''}>${esc(text)}</option>`
  }).join('')
  const el=`<select name="${name}" aria-label="${t(key)}">${options}</select>`
  return labeled?'<label>'+t(key)+el+'</label>':el
}
const errBox='<div role="alert" class="notice danger" id="err" hidden></div>'
const page=(tools='')=>`<div class="between title"><h1>${t(route)}</h1><div class="actions">${tools}${mini('refresh','refresh')}</div></div>`
const box=(name,body)=>`<article><h2>${t(name)}</h2>${body}</article>`
const pair=(key,val)=>`<div class="between"><span class="muted">${t(key)}</span><strong>${val}</strong></div>`
const list=(items)=>'<div class="list">'+items.map(item=>pair(...item)).join('')+'</div>'
function tile(key,value,pic,hero=false){
  return `<article class="tile${hero?' hero':''}"><div class="row">${icon(pic)}${t(key)}</div><b>${value}</b>${hero?icon('shield'):''}</article>`
}
function table(head,rows){
  return rows.length?`<div class="table"><table><thead><tr>${head.map(k=>'<th>'+t(k)+'</th>').join('')}</tr></thead><tbody>${rows.map(row=>'<tr>'+row.map(cell=>Array.isArray(cell)?'<td class="wrap">'+cell[0]+'</td>':'<td>'+cell+'</td>').join('')+'</tr>').join('')}</tbody></table></div>`:'<p class="empty">'+t('empty')+'</p>'
}
function pill(value){
  const s=typeof value==='boolean'?(value?'on':'off'):value||'na'
  return `<span class="pill ${['ok','on','active'].includes(s)?'good':s==='failed'?'danger':''}">${esc(t(s==='unknown'?'untested':s))}</span>`
}
function form(id,body,label='save'){
  return `<form class="stack" id="${id}">${body}${errBox}<div class="actions">${btn('close','cancel')}${submit(label)}</div></form>`
}
function modal(title,html){
  dialog.innerHTML=`<div class="between sectionhead"><h2>${t(title)}</h2>${mini('close','close')}</div>${html}`
  if(!dialog.open) dialog.showModal()
}
dialog.onclose=()=>{dialog.innerHTML='';schedule()}
function login(){
  hideMenu()
  clearTimeout(timer);ticket++;auth=null;state={};link=null;probes=null;device=servers=category=search=''
  if(dialog.open) dialog.close()
  header()
  main.innerHTML=`<article><img class="logo" src="/logo.svg" alt=""><h1>${t('brand')}</h1>
    <form id="login" class="stack">
    ${field('username','user','root','text','autocomplete="username" required')}
    ${field('password','pass','','password','autocomplete="current-password" required')}
    ${errBox}${submit('login')}</form></article>`
}
function password(){
  return page()+`<article><form class="stack narrow" id="password">
    ${field('current','current','','password','autocomplete="current-password" required')}
    ${field('password','new','','password','autocomplete="new-password" minlength="8" required')}
    ${field('confirm','confirm','','password','autocomplete="new-password" minlength="8" required')}
    <small>${t('passwordHint')}</small>${errBox}${submit()}</form></article>`
}

function meter(key,value){
  return `<div>${pair(key,pc(value))}${Number.isFinite(value)?'<progress max="100" value="'+Number(value)+'" aria-label="'+t(key)+'"></progress>':''}</div>`
}
function health(sys,obs){
  return box('system',`<div class="stack">${meter('CPU',sys.cpu)}${meter('memory',sys.memory)}
    ${list([['interface',pill(sys.network)],['dns',pill(sys.dns)],['ai',pill(sys.ai)],
      ...(obs?[['observe',pill(obs.active?'active':obs.auto?'idle':'off')]]:[]),
      ['uptime',duration(sys.uptime)]])}</div>`)
}
function devices(stats,selected,name='device'){
  const values=[...new Set([...(stats.devices||[]),selected].filter(Boolean))]
  return select(name,'device',[['',t('devices')],...values.map(ip=>[ip,ip])],selected)
}
function graph(type,controls=''){
  return `<article><div class="between sectionhead"><h2>${t(type)}</h2><div class="actions">${controls}</div></div>
    <div class="chart"><canvas role="img" aria-label="${t(type)}"></canvas><output hidden></output></div></article>`
}
function dnsEvidence(sys,stats){
  if(!sys.dns)return pill('failed')
  const recent=ts=>ts>0&&stats.sampleTime>=ts&&stats.sampleTime-ts<=300
  const direct=recent(stats.lastClientDNS)
  const key=direct?'clientDNS':recent(stats.lastLocalDNS)?(sys.gateway?'relayDNS':'localDNS'):'waitingDNS'
  return `<a class="pill ${direct?'good':''}" href="#network">${esc(t(key))}</a>`
}
function home({sys,stats}){
  const paused=Object.keys(stats.pauses||{}).length
  const hint=paused?`<a href="#settings" class="pill danger">${t('pause')} · ${n(paused)}</a>`:''
  return page(hint+dnsEvidence(sys,stats))+`<div class="stack">
    <div class="quad">
      ${tile('total',n(stats.total),'shield',true)}${tile('today',n(stats.today),'black')}
      ${tile('requests',n(stats.requests),'network')}${tile('rate',pc(stats.requests===0?0:100*stats.total/stats.requests),'rate')}
    </div>
    <div class="split">
      <div class="stack">${graph('trend','<span class="pill">DNS · '+t('live')+'</span>')}
      <article><div class="between">
        ${['black','white','subscriptions','browser'].map(k=>`<a href="#${k==='browser'?'trend':k}"><span class="row muted">${icon(k==='browser'?'language':k)}${t(k)}</span><b class="big">${n(stats[k])}</b></a>`).join('')}
      </div></article></div>
      <div class="stack">${health(sys,stats.observe)}
      <article>${list([['lastFiltered',stamp(sys.gateway?stats.lastLocalDNS:stats.lastClientDNS)],['lastBlocked',stamp(sys.gateway?stats.lastLocalBlock:stats.lastClientBlock)]])}
      <small>${esc(t('clientDNSHint'))}</small>
      ${sys.lanClient?'<p>'+esc(sys.lanClient)+' → '+esc(sys.lanBind)+'</p>':''}</article>
      <article>${list([['updated',stamp(stats.updated)],['version',esc(sys.version)]])}</article></div>
    </div></div>`
}
function trend({stats,points}){
  const filters=select('period','time',['live',['24h',t('hours')],['7d',t('week')],['30d',t('month')]],period)+
    select('region','region',['all','cn','foreign','unknown'],region)+devices(stats,device)+select('series','category',[['dns','DNS'],'browser'],series)
  const sum=points.reduce((a,b)=>a+b[series],0)
  return page()+graph('trend',filters+`<span class="chip good">Σ ${n(sum)}</span>`)
}
function draw(points,key,range){
  const canvas=$('canvas',main)
  if(!canvas) return
  const ctx=canvas.getContext('2d'), out=$('output',main)
  const dpr=Math.min(3,window.devicePixelRatio||1), w=canvas.clientWidth,h=canvas.clientHeight
  canvas.width=w*dpr;canvas.height=h*dpr
  ctx.scale(dpr,dpr)
  const labels=points.map(p=>{
    const d=new Date(p.time*1000)
    if(range==='live') return d.toLocaleTimeString(lang,{hourCycle:'h23'})
    if(range==='24h') return d.toLocaleTimeString(lang,{hour:'2-digit',minute:'2-digit',hourCycle:'h23'})
    if(range==='7d') return d.toLocaleString(lang,{month:'numeric',day:'numeric',hour:'2-digit',hourCycle:'h23'})
    return d.toLocaleDateString(lang,{month:'numeric',day:'numeric'})
  })
  const values=points.map(p=>p[key])
  const max=values.reduce((m,v)=>Math.max(v,m),0)
  const step=Math.max(1,Math.ceil(max/4))
  if(!Number.isFinite(step)) {out.value=t('na');out.hidden=false;return}
  ctx.font='12px system-ui, sans-serif'
  const x0=ctx.measureText(n(4*step)).width+14, x1=w-8, y0=14, y1=h-32
  const dx=(x1-x0)/Math.max(1,values.length-1)
  const x=i=>x0+i*dx, y=v=>y1-v*(y1-y0)/(4*step)
  ctx.strokeStyle='#dfebe4';ctx.fillStyle='#667c73';ctx.textAlign='right'
  for(let i=0;i<=4;i++){
    ctx.beginPath();ctx.moveTo(x0,y(i*step));ctx.lineTo(x1,y(i*step));ctx.stroke()
    ctx.fillText(n(i*step),x0-10,y(i*step)+4)
  }
  if(values.length===0) return
  const count=Math.min(values.length,Math.max(2,Math.floor((x1-x0)/90)))
  for(let j=0;j<count;j++){
    const i=Math.round((values.length-1)*j/Math.max(count-1,1))
    ctx.textAlign=j===0?'left':j===count-1?'right':'center';ctx.fillText(labels[i],x(i),h-5)
  }
  ctx.beginPath()
  ctx.moveTo(x0,y(values[0]))
  for(let i=1;i<values.length;i++){
    const mid=x(i)-dx/2
    ctx.bezierCurveTo(mid,y(values[i-1]),mid,y(values[i]),x(i),y(values[i]))
  }
  ctx.strokeStyle='#009763';ctx.lineWidth=2.5;ctx.stroke()
  ctx.lineTo(x1,y1);ctx.lineTo(x0,y1)
  const grad=ctx.createLinearGradient(0,y0,0,y1)
  grad.addColorStop(0,'#18b67960');grad.addColorStop(1,'#18b67907')
  ctx.fillStyle=grad;ctx.fill()
  ctx.beginPath();ctx.arc(x(values.length-1),y(values.at(-1)),4,0,Math.PI*2);ctx.fillStyle='#008456';ctx.fill()
  canvas.setAttribute('aria-label',t(key)+' · Σ '+n(values.reduce((a,b)=>a+b,0)))
  canvas.onpointermove=e=>{
    const i=Math.max(0,Math.min(values.length-1,Math.round((e.offsetX-x0)/dx)))
    out.value=stamp(points[i].time)+' · '+n(values[i]);out.hidden=false
  }
  canvas.onpointerleave=()=>out.hidden=true
}
function observe({sys,stats}){
  const o=stats.observe
  const metrics=['captured','ads','normal','pending','addedBlack','addedWhite','duplicates']
  const controls=check('auto','autoObserve',o.auto)+devices(stats,o.device,'watch')+btn(o.active?'stop':'start',o.active?'stop':'start',o.active?'danger':'primary')+
    btn('mark')+btn('undoObserve','undo','danger')
  return page(controls)+`<div class="stack">
    <div class="split">
      ${graph('captured',pill(o.active?'active':o.auto?'idle':'off')+btn('newBlack','black','','','add')+btn('newWhite','white','','','add'))}
      <article class="stack">${list(metrics.map(k=>[k,n(o[k])]))}${meter('CPU',sys.cpu)}${meter('memory',sys.memory)}${pair('ai',pill(sys.ai))}</article>
    </div>
    ${box('pending',table(['domain','actions'],(o.domains||[]).map(name=>[esc(name),'<div class="actions">'+btn('newBlack','black','',name,'add')+btn('newWhite','white','',name,'add')+'</div>'])))}
  </div>`
}
function searchBar(selectors=''){
  return `<form id="search" class="row">${selectors}<input aria-label="${t('search')}" type="search" value="${esc(search)}" name="search" placeholder="${t('search')}">${submit('search')}</form>`
}
function fileBtn(id,label,accept){
  return `<button type="button" data-action="pick" data-id="${id}">${icon(id==='wallFile'?'add':'import')}${t(label)}</button><input type="file" hidden id="${id}" accept="${accept}">`
}
const limit=50
function actions(item,index,extra=''){
  return `<div class="actions">${btn('toggle',item.enabled?'disable':'enable','',index)}${extra}${mini('edit','edit',index)}${mini('delete','delete',index)}</div>`
}
function rules({items,total}){
  const tools=fileBtn('domainsFile','import','.txt,.list,text/plain')+btn('export','export','','','export')+
    btn('undo')+btn('add','add','primary','','add')
  const rows=items.map((r,i)=>[
    `<bdi dir="ltr">${esc(r.domain)}</bdi> ${r.subdomains?'<span class="chip">*.</span>':''}`,
    pill(r.enabled),esc(t(r.source)),stamp(r.created),n(r.hits),r.expires?stamp(r.expires):t('permanent'),
    actions(r,i,r.batch?btn('undoBatch','undo','',i):'')])
  return page(tools)+`<article><div class="between">${searchBar()}<div class="actions">
    ${offset?btn('prev'):''}<span>${total?n(offset+1)+' – '+n(Math.min(total,offset+limit))+' / ':''}${n(total)}</span>
    ${offset+limit<total?btn('next'):''}</div></div>
    ${table(['domain','status','source','created','hits','expires','actions'],rows)}</article>`
}
function localDate(timestamp){
  const d=new Date(timestamp*1000)
  if(!Number.isFinite(d.getTime()))return ''
  return new Date(d.getTime()-d.getTimezoneOffset()*60000).toISOString().slice(0,16)
}
function ruleDialog(kind,idx='',value=''){
  const r=state.items?.[idx]
  const input=r?field('domain','domain',r.domain,'text','required dir="ltr"'):multi('domains','domains',value,'required')
  const expiry=kind==='white'?field('expires','temporary',r?.expires?localDate(r.expires):'','datetime-local'):''
  modal(kind,form('rule',`<input type="hidden" name="kind" value="${kind}"><input type="hidden" name="idx" value="${idx}">
    ${input}${check('subdomains','subdomains',r?.subdomains)}${expiry}`))
}
function subscriptions({items}){
  return page(btn('add','add','primary','','add'))+'<article>'+table(['name','status','count','updated','actions'],items.map((s,i)=>[
    ['<strong>'+esc(s.name)+'</strong><br><small>'+esc(s.url)+'</small>'],pill(s.enabled?s.status:'disabled'),n(s.count),stamp(s.updated),
    actions(s,i,s.enabled?btn('update','update','',i):'')]))+'</article>'
}
function subDialog(idx=''){
  const s=state.items[idx]
  modal('subscriptions',form('subscription',`<input type="hidden" name="idx" value="${idx}">`+
    field('name','name',s?.name,'text','required')+field('url','URL',s?.url,'url','required dir="ltr" placeholder="https://"')+check('enabled','enable',s?.enabled??true)))
}
const groups=['cn','global','opencode']
function ai({items}){
  return page()+`<div class="stack">${groups.map(g=>{
    const rows=items.flatMap((v,i)=>v.group!==g?[]:[[
      ['<strong>'+esc(v.name)+'</strong><br><small>'+esc(v.model)+'</small>'],
      v.paid?t('paid'):t('free'),pill(v.enabled?v.status:'off'),n(v.calls),
      esc(v.currency)+' '+moneyValue(v.spent)+' / '+moneyValue(v.budget),v.ms?n(v.ms)+' ms':t('na'),
      actions(v,i,v.paid&&!v.enabled?'':btn('test','test','',i))]])
    return `<article><div class="between"><h2>${g==='opencode'?'OpenCode':t(g+'AI')}</h2>${btn('newModel','add','primary',g,'add')}</div>${table(['model','type','status','calls','budget','latency','actions'],rows)}</article>`
  }).join('')}</div>`
}
function modelDialog(group,idx=''){
  const v=state.items[idx]
  const money='min="0" required step="any" dir="ltr"'
  modal('ai',form('model',`<input type="hidden" name="idx" value="${idx}"><input type="hidden" name="group" value="${group}">`+
    field('name','name',v?.name,'text','required')+
    field('url','API URL',v?.url,'url','required dir="ltr" placeholder="https://…/v1/chat/completions"')+
    field('key','key','','password',`autocomplete="off" dir="ltr" placeholder="${esc(v?.key)}"`)+
    field('model','model',v?.model,'text','required')+
    '<div class="grid">'+check('paid','paid',v?.paid)+check('enabled','enable',v?.enabled)+
    field('budget','budget',v?.budget||0,'number',money)+field('currency','currency',v?.currency||'USD','text','required dir="ltr" maxlength="3" pattern="[A-Z]{3}"')+
    field('cost','cost',v?.cost||0,'number',money)+'</div><small>'+t('privacy')+'</small>'))
}
const netTag=(key,good=false)=>`<span class="pill ${good?'good':''}">${esc(t(key))}</span>`
const netText=value=>value?`<bdi>${esc(value)}</bdi>`:t('unconfirmed')
const netValues=values=>values?.length?values.map(netText).join('<br>'):t('unconfirmed')
const netTime=value=>value?stamp(value):t('unconfirmed')
const netMs=v=>Number.isFinite(v)?n(v)+' ms':t('na')
function familyPanel(title,family,rr){
  const status=family?.status
  const statusName={up:'ok',partial:'partialNet',down:'failed',disabled:'notEnabled',unknown:'unconfirmed'}[status]
  const head=`<div class="between"><h2>${title}</h2>${netTag(statusName||'untested',status==='up')}</div>`
  if(!family||status==='disabled')return `<article>${head}<p class="muted">${t(family?'notEnabled':'untested')}</p></article>`
  const verified=family.filter==='verified'
  return `<article class="stack">${head}${list([
    ['address',netValues(family.addresses)],['gateway',netText(family.gateway)],['dns',netValues(family.dns)],
    ['ICMP · '+t('latency'),netMs(family.latencyMs)],['packetLoss',pc(family.loss)],
    ['DNS · '+t('latency'),netMs(family.dnsMs)],
    ['filterCheck',rr+' '+netTag(verified?'verified':family.filter==='disabled'?'notEnabled':'unconfirmed',verified)],
    ['dnsAddrLabel',netText(family.filterVia)],
    ['bypass',netTag(family.bypass==='possible'?'possible':'unconfirmed')]
  ])}${family.filterDomain?`<small>${esc(family.filterDomain)}</small>`:''}</article>`
}
function routerDialog(r){
  modal(r?'edit':'addRouter',form('managedRouter',
    `<input type="hidden" name="routerId" value="${esc(r?.id)}">`+
    field('name','name',r?.name,'text','required maxlength="64"')+
    field('host','address',r?.host,'text','required maxlength="254" dir="ltr" placeholder="192.168.1.1 · fd00::1 · router.lan"')+
    `<small>${t('routerHint')}</small>`))
}
function routerPanel(routers){
  const rows=routers.map(r=>{
    const test=r.checked?netTag(r.reachable?'reachable':'unreachable',r.reachable)+'<br><small>'+netText(r.endpoint)+' · '+stamp(r.checked)+'</small>':netTag('untested')
    const actions=btn('testRouter','test','',r.id)+
      (r.bound?btn(r.locked?'unlockRouter':'lockRouter',r.locked?'unlockRouter':'lockRouter','',r.id):btn('bindRouter','bindRouter','',r.id))+
      (r.locked?'':mini('editRouter','edit',r.id)+mini('removeRouter','delete',r.id))
    return [[`<strong>${esc(r.name)}</strong><br>${netText(r.host)}`],
      r.bound?netText(r.bound)+(r.locked?'<br>'+netTag('locked'): ''):t('untested'),test,
      netTime(r.filtered),netTime(r.blocked),`<div class="actions">${actions}</div>`]
  })
  return `<article class="stack"><div class="between"><h2>${t('routerAccess')}</h2>${btn('newRouter','addRouter','primary','','add')}</div>
    <small>${t('routerHint')}</small>
    ${table(['name','boundIP','status','lastFiltered','lastBlocked','actions'],rows)}</article>`
}
function equipment(h){
  const kind=k=>({wired:t('wired'),wifi:'Wi-Fi',mesh:'Mesh',bridge:t('bridge'),ap:'AP · LLDP',switch:t('bridge')+' · LLDP',router:t('router')})[k]||t('unconfirmed')
  const ifaces=(h.interfaces||[]).map(v=>[netText(v.name),kind(v.kind),v.up==null?t('unconfirmed'):pill(v.up),[netValues(v.addresses)]])
  const rows=(h.devices||[]).map(v=>[netText(v.ip),netText(v.iface),kind(v.kind),netText(v.source),v.reachable===true?netTag('reachable',true):t('unconfirmed'),netTime(v.seen),netTime(v.filtered),netTime(v.blocked)])
  return `<div class="split">${box('interface',table(['name','type','status','address'],ifaces))}${box('system',list([['device',netText(h.brand)],['model',netText(h.model)],['CPU',netText(h.arch)],['version',netText(h.firmware)]]))}</div>
    <article class="stack"><h2>${t('devices')}</h2><small>${t('evidenceHint')}</small>${table(['IP','interface','type','source','status','DNS','lastFiltered','lastBlocked'],rows)}</article>`
}
function dnsPanel(sys){
  const x=link
  const path=[(x?.families||[]).join(' + '), 'dnsmasq :53', (x?.targets||[]).join(' / '), x?.upstream].filter(Boolean).map(esc).join(' → ')
  const keys={unavailable:'unconfirmed',standalone:'linkUnavailable',custom:'linkCustom',proxy:'linkProxy',bypass:'linkBypass',port:'port_conflict',no53:'linkPort',loop:'loop',wan:'upstream_failed',ready:'linkReady',connected:'linkConnected',broken:'dns_failed',changed:'conflict',reverted:'linkReverted',restored:'linkRestored',inactive:'notEnabled',backup:'linkBackup',restoreFailed:'linkFailed'}
  const action=x?.active?btn('undoDNS','rollback','danger'):x?.state==='ready'?btn('applyDNS','linkFix','primary'):''
  return `<article class="stack"><div class="between"><h2>${t('linkTitle')}</h2><span class="row">${btn('checkDNS','test')}${action}</span></div>
    <small>${esc(t('linkHint'))}</small>
    ${x?`<strong>${esc(t(keys[x.state]||'unconfirmed'))}</strong>
    <small>${path}</small>${x.active?'<small>/var/run/adshield-link/dhcp.before · '+esc(t('linkScope'))+'</small>':''}`:(sys.gateway?'<small>'+esc(sys.gateway)+'</small>':'')}
    ${x?.rules!=null?`<a href="#subscriptions">${t('subscriptions')} · ${t('count')} ${n(x.rules)}</a>${!x.rules?'<small>'+esc(t('linkEmpty'))+'</small>':''}`:''}
    </article>`
}
function network({sys,routers=[],hardware={}}){
  return page()+`<div class="stack">${dnsPanel(sys)}<form class="stack" id="diagnose">
    <article class="stack"><div class="between"><h2>IPv4 · IPv6 ${probes?.at?' · '+stamp(probes.at):''}</h2>${submit('test')}</div>
    <small>${t('probeHint')}</small>${errBox}
    <details><summary>${t('servers')}</summary>${multi('servers','DNS',servers,'placeholder="IP:port"')}</details></article>
    <div class="grid">${familyPanel('IPv4',probes?.ipv4,'A')}${familyPanel('IPv6',probes?.ipv6,'AAAA')}</div>
    ${probes?`<article>${table(['dns','latency','success','loss'],(probes.results||[]).map(r=>[esc(r.server),netMs(r.ms),pc(r.success),pc(r.loss)]))}
    ${(probes.issues||[]).map(k=>'<p class="notice danger">'+esc(t(k))+'</p>').join('')}</article>`:''}</form>
    ${routerPanel(routers)}${equipment(hardware)}${health(sys)}</div>`
}
const categories=['system','dns','block','observe','black','white','subscription','ai','network','error','config','auth']
// Localized summaries for structured daemon events. Preserve raw log text in exports.
function logMessage(row){
  const raw=row.message
  const [op,...rest]=raw.split(' ')
  const text=(...keys)=>keys.map(t).join(' · ')
  const exact={
    'password changed':text('password','done'),
    'browser rules updated':text('browser','done'),
    'observation commit failed':text('observe','save','failed'),
    'policy rollback failed':text('rollback','failed'),
    'listener unavailable, restored previous settings':text('dns','na','rollback','done'),
    'queue busy':text('ai','limited'),
    'invalid totals file':text('system','invalid'),
    'cannot write totals':text('system','save','failed'),
    'local analysis only':text('observe','ai','off')
  }
  let status=Object.hasOwn(exact,raw)?exact[raw]:raw
  if(row.category==='block'&&rest[0])return esc(raw)+' '+btn('newWhite','white','',rest[0],'add')
  if(row.category==='network'&&op==='DNS'){
    const issues=raw.match(/\[(.*?)\]/)?.[1]
    status=text('test',rest[1]||'',...(issues?issues.split(' '):['ok']))
  }else if(row.category==='observe'&&op.startsWith('auto=')){
    status=text('autoObserve',op.endsWith('true')?'on':'off',rest[0]?.slice(7)||'devices')
  }else if(status===raw&&row.category!=='dns'){
    const keys=['dns','login','logout','save','delete','add','toggle','edit','mark','undo','start','stop',
      'settings','model','pause','restore','rollback','manual','protected','subscription','ok','failed','update','all']
    status=raw.split(' ').map(k=>keys.includes(k)?t(k):k).join(' ')
    if(raw.endsWith(' started'))status=raw.slice(0,-7)+t('active')
  }
  return '<span title="'+esc(raw)+'">'+esc(status)+'</span>'
}
function logs({items}){
  const filters=select('category','category',[['',t('all')],...categories],category)
  const total=items.length
  if(offset>=total)offset=Math.max(0,Math.floor((total-1)/limit)*limit)
  return page(btn('export','export','','','export')+btn('clear','clear','danger'))+
    '<article><div class="between">'+searchBar(filters)+'<div class="actions">'+
    (offset?btn('prev'):'')+'<span>'+(total?n(offset+1)+' – '+n(Math.min(total,offset+limit))+' / ':'')+
    n(total)+'</span>'+(offset+limit<total?btn('next'):'')+'</div></div>'+
    table(['time','category','message'],items.slice(offset,offset+limit).map(row=>[stamp(row.time),esc(t(row.category)),[logMessage(row)]]))+'</article>'
}

function clientDialog(ip) {
  const row=state.clients?.[ip]
  const attrs='required dir="ltr" maxlength="45" placeholder="IPv4 / IPv6"'+(row?' readonly':'')
  const body=field('device','device',ip,'text',attrs)+
    multi('allow','white',(row?.allow||[]).join('\n'))+
    multi('deny','black',(row?.deny||[]).join('\n'))+
    '<small>'+t('domains')+'</small>'
  modal('clientRules',form('clientRule',body))
}

function settings({sys:s,stats,browser,clients}){
  const address='required dir="ltr" placeholder="IP:port"'
  const dnsSettings=`<form class="stack" id="settings">
    ${select('mode','mode',[['dnsmasq','dnsmasq'],['adguard','AdGuard Home'],'external'],s.mode,true)}
    <div class="grid">${field('web','web',s.web,'text',address)}${field('dnsAddr','dns',s.dnsAddr,'text',address)}
    ${field('upstream','upstream',s.upstream,'text',address)}${field('trial','trial',s.trial,'text','dir="ltr" placeholder="IP"')}
    ${field('refresh','interval',s.refresh,'number','required min="1" max="3600"')}
    ${field('logLimit','logLimit',s.logLimit,'number','required min="100" max="5000"')}</div>
    <small>${t('restartHint')}</small><div>${submit()}</div></form>`
  const system=list([
    ['version',esc(s.version)],['system',esc(s.os)+' · '+esc(s.arch)],
    ['memory',s.ramMB?n(s.ramMB)+' MB':t('na')],['disk',s.diskMB?n(s.diskMB)+' MB':t('na')],
    ['autoStart',pill(s.autoStart)],['uptime',duration(s.uptime)]])
  const policies=Object.entries(clients||{})
  const clientTable=btn('addClient','add','primary','','add')+(policies.length?table(['device','white','black','actions'],
    policies.map(([ip,c])=>[esc(ip),n(c.allow?.length||0),n(c.deny?.length||0),[mini('editClient','edit',ip)+mini('dropClient','delete',ip)]])):'')
  const pauses=Object.entries(stats.pauses||{})
  const pauseForm=`<form class="stack" id="pause"><div class="row">
    ${devices(stats,'','target')}${field('seconds','seconds','300','number','required min="1" max="86400"')}
    ${submit('pause')}</div></form>
    ${pauses.length?table(['device','expires','actions'],pauses.map(([ip,until])=>[ip==='all'?t('devices'):esc(ip),stamp(until),btn('resume','resume','',ip)])):''}`
  const time=names.map((k,i)=>field(k,k,wall.times[i],'time','required')).join('')
  const wallForm=`<form class="stack" id="wallpaper">
    ${select('wallMode','wallpaper',['auto',...names,...(wall.img?['custom']:[]),'off'],wall.mode)}
    <div class="grid" id="wallTimes" ${wall.mode==='auto'?'':'hidden'}>${time}</div>
    <div class="actions">${fileBtn('wallFile','upload','image/png,image/jpeg,image/webp')}${submit()}</div>
    <small>${t('local')}</small></form>`
  const extension=`<form class="stack" id="browser">
    ${field('token','token',browser.token,'password','readonly autocomplete="off" dir="ltr"')}
    ${multi('selectors','selectors',(browser.selectors||[]).join('\n'))}
    ${multi('patterns','patterns',(browser.patterns||[]).join('\n'))}
    ${check('rotate','rotate',false)}
    <div>${submit()}</div></form>`
  return page()+`<div class="grid">
    <div class="stack">
      ${box('config',dnsSettings)}
      ${box('observe','<div class="actions">'+check('auto','autoObserve',stats.observe.auto)+devices(stats,stats.observe.device,'watch')+'</div>')}
      ${box('clientRules',clientTable)}
      ${box('pause',pauseForm)}
      ${box('browser',extension)}
    </div>
    <div class="stack">
      ${box('system',system)}
      ${box('maintenance',`<div class="stack"><div class="actions">${btn('backup')}${fileBtn('restore','restore','.json,application/json')}${btn('rollback')}${s.service?btn('restart','restart','danger'):''}</div><small>${t('backupHint')}</small><small>${t('admin')}</small></div>`)}
      ${box('wallpaper',wallForm)}
    </div></div>`
}

const renderer={home,trend,observe,black:rules,white:rules,subscriptions,ai,network,logs,settings,password}
const rulePage=()=>route==='white'||route==='black'
async function data(){
  switch(route){
    case 'home': case 'trend': case 'observe': {
      const filter=route==='trend'?{period,region,device}:{period:'live',region:'all',device:''}
      const {sys,stats,history}=await api('dashboard',filter)
      return {sys,stats,points:history.points||[]}
    }
    case 'settings':{
      const [sys,stats,browser,clients]=await Promise.all([api('system'),api('stats'),api('browser'),api('clientRules',{action:'list'})])
      return {sys,stats,browser,clients}
    }
    case 'black': case 'white': return api('rules',{kind:route,search,offset,limit})
    case 'subscriptions': return api('subscriptions')
    case 'logs': return api('logs',{search,category})
    case 'network': {
      const [sys,inventory]=await Promise.all([api('system'),api('routers',{action:'list'})])
      return {sys,...inventory}
    }
    case 'ai': return api('models')
    default: return {}
  }
}
function chart(){
  if(state.points) draw(state.points,route==='trend'?series:route==='home'?'dns':'observed',route==='trend'?period:'live')
}
window.addEventListener('resize',chart)
function schedule(){
  clearTimeout(timer)
  if(!auth||document.hidden||!['home','observe','trend','subscriptions'].includes(route))return
  timer=setTimeout(()=>{if(dialog.open||$('main select:focus')||$('main button:disabled')) schedule();else refresh(true)},interval*1000)
}
// Avoid discarding unsaved edits in a sibling form when a setting takes effect.
const formIDs=['settings','browser','wallpaper','pause']
function drafts(){
  const values=[]
  for(const id of formIDs){
    const form=$('form#'+id,main)
    if(!form?.dataset.dirty)continue
    for(const el of form.elements){
      if(!el.name||el.readOnly||el.type==='file'||el.type==='password')continue
      values.push([id,el.name,el.type==='checkbox'?el.checked:el.value])
    }
  }
  return values
}
function resumeDrafts(values){
  for(const [id,name,value] of values){
    const form=$('form#'+id,main), el=form?.elements.namedItem(name)
    if(!el)continue
    form.dataset.dirty='1'
    if(el.type==='checkbox')el.checked=value
    else el.value=value
    if(name==='wallMode')$('#wallTimes').hidden=value!=='auto'
  }
}
function clearDraft(id){
  const el=$('form#'+id,main)
  if(el)delete el.dataset.dirty
}
document.addEventListener('input',e=>{
  const form=e.target.form
  if(route==='settings'&&formIDs.includes(form?.id))form.dataset.dirty='1'
})
async function refresh(silent=false){
  if(!auth)return
  clearTimeout(timer)
  const mine=++ticket
  try {
    const next=await data()
    if(mine!==ticket)return
    if('items' in next)next.items ||= []
    if(next.sys?.refresh)interval=next.sys.refresh
    if(rulePage()&&offset>=next.total&&offset>0){offset=Math.max(0,offset-limit);return refresh()}
    if(dialog.open||silent&&$('main select:focus'))return
    const scroll=$('.table')?.scrollLeft||0
    const draft=route==='settings'?drafts():[]
    main.innerHTML=renderer[route](next)
    resumeDrafts(draft)
    state=next
    if(scroll&&$('.table'))$('.table').scrollLeft=scroll
    chart()
  }catch(e){
    if(mine!==ticket)return
    if(!Object.keys(state).length)main.innerHTML=page()+errBox
    // Keep the last successful view, including unsaved input. Flag stale data
    // until a successful refresh replaces the whole view.
    if(!dialog.open && !$('#err',main))main.insertAdjacentHTML('afterbegin',errBox)
    error(e)
    if(!dialog.open && Object.keys(state).length){
      const box=$('#err',main)
      box.textContent+=' · '+t('stale')
      main.prepend(box)
    }
  }finally{if(mine===ticket)schedule()}
}
function navigate(){
  if(!auth)return
  if(dialog.open)dialog.close()
  const key=location.hash.slice(1)
  route=Object.hasOwn(renderer,key)?key:'home'
  category=search='';offset=0;state={}
  header();window.scrollTo(0,0)
  main.innerHTML='<p class="muted">'+t('updating')+'</p>'
  refresh()
}
window.addEventListener('hashchange',navigate)
document.addEventListener('visibilitychange',()=>{if(document.hidden)clearTimeout(timer);else{wallpaper();if(auth&&!dialog.open&&['home','observe','trend','subscriptions'].includes(route))refresh(true)}})
document.addEventListener('keydown',e=>{if(e.key==='Escape')hideMenu()})

function download(name,content){
  const a=document.createElement('a')
  a.href=URL.createObjectURL(new Blob([content],{type:'application/octet-stream'}))
  a.download='AdShield-'+name
  a.click()
  setTimeout(()=>URL.revokeObjectURL(a.href),30000)
}
async function exportData(){
  if(route==='logs')return download('logs.json',JSON.stringify(state.items,null,2))
  const kind=route,query=search,values=[]
  let count=Infinity
  while(values.length<count){
    const {items,total}=await api('rules',{kind,search:query,offset:values.length,limit:1000})
    count=total
    if(!items?.length){if(values.length<count)throw Error('conflict');break}
    values.push(...items.map(i=>i.domain))
  }
  download(kind+'.txt',values.join('\n'))
}
async function mutate(path,body){
  const owner=auth
  const result=await api(path,body)
  if(owner!==auth)return
  if(path==='restore'||path==='rollback')formIDs.forEach(clearDraft)
  if(path==='saveBrowser')clearDraft('browser')
  if(path==='settings'||path==='pause')clearDraft(path)
  if(dialog.open)dialog.close()
  toast(result?.ms!=null?n(result.ms)+' ms':t('done'))
  await refresh()
}
function confirmAction(key,detail=''){
  return window.confirm(t(key)+'?'+(detail?'\n'+detail:''))
}
function signout(){
  history.replaceState(null,'',location.pathname)
  remember('signout',Date.now())
  login()
}
function connectionDetails(s){
  return ['web','dnsAddr','upstream','trial'].map(k=>
    t(k==='dnsAddr'?'dns':k)+'  '+(s[k]||t('devices'))).join('\n')
}
function reconnectURL(web){
  // Only use a validated numeric listener from the running service.
  if(!/^(?:\[[0-9a-f:]+\]|(?:\d{1,3}\.){3}\d{1,3}):\d{1,5}$/i.test(web))throw Error('invalid')
  return new URL(location.protocol+'//'+web+'/').href
}
async function restart(){
  const sys=await api('system')
  const next=reconnectURL(sys.web)
  if(!confirmAction('restart',connectionDetails(sys)))return
  await api('restart')
  signout()
  // procd needs time to relaunch. Keep both endpoints accessible on bind rollback.
  main.innerHTML='<article class="stack"><h1>'+t('restart')+'</h1><p>'+t('updating')+'</p>'+
    [...new Set([next,location.origin+'/'])].map(url=>'<a class="button" dir="ltr" href="'+esc(url)+'">'+
      t('login')+' · '+esc(url)+'</a>').join('')+'</article>'
  const pending=ticket
  setTimeout(()=>{
    if(ticket!==pending)return
    if(next===location.origin+'/')location.reload()
    else $('article p',main).textContent=t('web')
  },9000)
}
function readBackup(text){
  let backup
  try{backup=JSON.parse(text)}catch{throw Error('invalid')}
  const s=backup?.Settings
  if(backup?.Version!==1||!s||!backup.Policy||!backup.Filters||
     !['web','dnsAddr','upstream','trial'].every(k=>typeof s[k]==='string'&&/^[a-f0-9.:\[\]]{0,72}$/i.test(s[k])))
    throw Error('invalid')
  return backup
}
function modelPayload(x){
  const {id,name,group,url,model,paid,enabled,budget,currency,cost}=x
  return {id,name,group,url,model,paid,enabled,budget,currency,cost,key:'',action:'save'}
}
async function itemAction(action,index){
  const x=state.items[index]
  if(action==='delete'&&!confirmAction('delete',x.domain||x.name))return
  if(rulePage()){
    return mutate('rule',{kind:route,action:action==='undoBatch'?'undo':action,domains:[x.domain],enabled:!x.enabled,batch:x.batch||''})
  }
  if(route==='subscriptions'){
    if(action==='toggle')return mutate('subscription',{action:'save',id:x.id,name:x.name,url:x.url,enabled:!x.enabled})
    return mutate('subscription',{action,id:x.id})
  }
  if(action==='test'&&x.paid&&!confirmAction('test',t('paid'))) return
  return mutate('model',action==='toggle'?{...modelPayload(x),enabled:!x.enabled}:{action,id:x.id})
}
async function click(action,id,el){
  if(action==='language'||action==='user')return menu(action)
  hideMenu()
  if(action==='lang')return switchLanguage(id)
  if(action==='reveal'){
    const input=el.previousElementSibling
    input.type=input.type==='password'?'text':'password'
    el.setAttribute('aria-pressed',String(input.type==='text'))
    return
  }
  if(!auth)return
  switch(action){
    case 'checkDNS':case 'applyDNS':case 'undoDNS':{
      const owner=auth
      const command={checkDNS:'check',applyDNS:'apply',undoDNS:'undo'}[action]
      const args={action:command}
      if(command!=='check'){
        if(!link?.token)return
        if(!confirmAction(command==='apply'?'linkFix':'rollback',t('linkScope')+'\n'+(link.targets||[]).join(' / ')+' → '+link.upstream))return
        args.confirm=true
        args.token=link.token
      }
      const result=await api('dnsLink',args)
      if(owner!==auth)return
      link=result
      if(command!=='check')probes=null
      if(route==='network')return refresh()
      return
    }
    case 'logout': await api('logout');return signout()
    case 'close':return dialog.close()
    case 'newRouter':return routerDialog()
    case 'editRouter':case 'removeRouter':case 'testRouter':case 'bindRouter':case 'lockRouter':case 'unlockRouter':{
      const r=state.routers.find(x=>x.id===id)
      if(!r)throw Error('conflict')
      if(action==='editRouter')return routerDialog(r)
      const op=action.slice(0,-6)
      const confirm=['unlock','remove','bind'].includes(op)
      if(confirm&&!confirmAction(op==='remove'?'delete':action,r.name+' · '+r.host))return
      return mutate('routers',{action:op,id,revision:r.revision,confirm})
    }
    case 'addClient':return clientDialog('')
    case 'editClient':return clientDialog(id)
    case 'dropClient':
      if(confirmAction('delete',id))return mutate('clientRules',{device:id,action:'remove'})
      return
    case 'refresh':return refresh()
    case 'start':case 'stop':case 'mark':return mutate('observe',{action,device:state.stats.observe.device||''})
    case 'undoObserve':if(confirmAction('undo'))return mutate('observe',{action:'undo'});return
    case 'newBlack':case 'newWhite':return ruleDialog(action==='newBlack'?'black':'white','',id)
    case 'prev':case 'next':
      offset=Math.max(0,offset+(action==='next'?limit:-limit))
      if(route==='logs')main.innerHTML=logs(state)
      else await refresh()
      window.scrollTo(0,0)
      return
    case 'export':return exportData()
    case 'add':case 'edit':
      if(rulePage())return ruleDialog(route,id)
      if(route==='subscriptions')return subDialog(id)
      return modelDialog(state.items[id].group,id)
    case 'undo':if(confirmAction('undo'))return mutate('rule',{action,kind:route});return
    case 'undoBatch':if(!confirmAction('undo',state.items[id].batch))return;return itemAction(action,id)
    case 'delete':case 'toggle':case 'update':case 'test':return itemAction(action,id)
    case 'newModel':return modelDialog(id)
    case 'clear':if(confirmAction('clear'))return mutate('clearLogs');return
    case 'backup':return download('backup.json',JSON.stringify(await api('backup')))
    case 'rollback':if(confirmAction('rollback',t('networkConfirm')))return mutate('rollback',{confirm:true});return
    case 'resume':return mutate('pause',{device:id==='all'?'':id,seconds:0})
    case 'restart':return restart()
    case 'pick':return document.getElementById(id).click()
  }
}
async function perform(el,fn){
  if(el?.disabled)return
  if(el)el.disabled=true
  try{await fn()}catch(e){error(e)}finally{if(el)el.disabled=false}
}
document.addEventListener('click',e=>{
  const el=e.target.closest('button[data-action]')
  if(!el){hideMenu();return}
  const {action,id}=el.dataset
  perform(action==='pick'?null:el,()=>click(action,id,el))
})

async function upload(file){
  if(!['image/jpeg','image/png','image/webp'].includes(file.type)||file.size>12*1024*1024) throw Error('invalid')
  const img=await createImageBitmap(file)
  const scale=Math.min(1,1920/Math.max(img.width,img.height))
  const canvas=document.createElement('canvas')
  canvas.width=Math.max(1,Math.round(img.width*scale));canvas.height=Math.max(1,Math.round(img.height*scale))
  canvas.getContext('2d').drawImage(img,0,0,canvas.width,canvas.height)
  img.close()
  const data=canvas.toDataURL('image/webp',.84)
  if(!data.startsWith('data:image/webp;base64,'))throw Error('failed')
  saveWall({...wall,img:data,mode:'custom'})
  return refresh()
}
function saveWall(next){
  if(!remember('wall',next))throw Error('failed')
  clearDraft('wallpaper')
  wall=next;wallpaper();toast(t('done'))
}
async function changed(el){
  const {name,value,id}=el
  const file=el.files?.[0]
  if(file){
    el.value=''
    if(id==='wallFile')return upload(file)
    if(file.size>(id==='restore'?20:2)*1024*1024)throw Error('invalid')
    const owner=auth, target=route
    const text=await file.text()
    if(owner!==auth||!auth||route!==target)return
    if(id==='domainsFile'&&rulePage())return ruleDialog(target,'',text)
    if(id==='restore'&&target==='settings'){
      const backup=readBackup(text)
      if(confirmAction('restore',t('networkConfirm')+'\n'+connectionDetails(backup.Settings)))
        return mutate('restore',{backup,confirm:true})
    }
  }
  switch(name){
    case 'auto':try{await mutate('observe',{action:'auto',auto:el.checked})}catch(e){el.checked=!el.checked;throw e}return
    case 'watch':try{await mutate('observe',{action:'device',device:value})}catch(e){el.value=state.stats.observe.device||'';throw e}return
    case 'period':period=value;break
    case 'region':region=value;break
    case 'device':device=value;break
    case 'series':series=value;break
    case 'wallMode':$('#wallTimes').hidden=value!=='auto';return
    case 'category':category=value;search=el.form.elements.search.value;offset=0;break
    default:return
  }
  await refresh()
}
document.addEventListener('change',e=>perform(null,()=>changed(e.target)))

async function submitted(id,f){
  const item=f.idx?state.items?.[f.idx]:undefined
  switch(id){
    case 'login':auth=await api('login',f);history.replaceState(null,'',location.pathname);return navigate()
    case 'password':
      if(f.password!==f.confirm)throw Error('match')
      if(Array.from(f.password).length<8||new TextEncoder().encode(f.password).length>72)throw Error('invalid')
      await api('password',f);signout();toast(t('done'));return
    case 'search':category=f.category||'';search=f.search;offset=0;return refresh()
    case 'rule':
      if(!lines(f.domain||f.domains).length)throw Error('invalid')
      return mutate('rule',{kind:f.kind,action:item?'edit':'add',domains:lines(f.domain||f.domains),old:item?.domain||'',
        enabled:item?.enabled??true,subdomains:!!f.subdomains,expires:f.expires?Math.floor(new Date(f.expires).getTime()/1000):0})
    case 'subscription':return mutate('subscription',{action:'save',id:item?.id||'',name:f.name,url:f.url,enabled:!!f.enabled})
    case 'model':
      return mutate('model',{...modelPayload({...f,id:item?.id||'',paid:!!f.paid,enabled:!!f.enabled,budget:+f.budget,cost:+f.cost}),key:f.key})
    case 'managedRouter':{
      const r=state.routers.find(x=>x.id===f.routerId)
      if(f.routerId&&!r)throw Error('conflict')
      if(r?.bound&&f.host.trim()!==r.host&&!confirmAction('edit',t('routerHint')))return
      return mutate('routers',{action:r?'edit':'add',id:r?.id,revision:r?.revision,name:f.name,host:f.host})
    }
    case 'diagnose':{
      const owner=auth
      servers=f.servers
      const result=await api('diagnose',{servers:lines(servers)})
      if(auth!==owner)return
      probes={...result,at:Date.now()/1000}
      if(route==='network')return refresh()
      return
    }
    case 'settings':
      if(['web','dnsAddr','upstream','mode','trial'].some(k=>state.sys[k]!==f[k])&&
         !confirmAction('save',t('networkConfirm')+'\n'+connectionDetails(f)))return
      return mutate('settings',{...f,refresh:+f.refresh,logLimit:+f.logLimit,confirm:true})
    case 'clientRule':{
      const allow=lines(f.allow),deny=lines(f.deny)
      if(!allow.length&&!deny.length)throw Error('invalid')
      const action=dialog.querySelector('[name=device]').readOnly?'edit':'add'
      return mutate('clientRules',{action,device:f.device.trim(),allow,deny})
    }
    case 'pause':
      if(!confirmAction('pause',(f.target||t('devices'))+' · '+f.seconds+' s'))return
      return mutate('pause',{device:f.target,seconds:+f.seconds})
    case 'browser':return mutate('saveBrowser',{selectors:lines(f.selectors),patterns:lines(f.patterns),rotate:!!f.rotate})
    case 'wallpaper':{
      const times=names.map(k=>f[k])
      if(times.some((v,i)=>i>0&&v<=times[i-1])) throw Error('invalid')
      return saveWall({...wall,times,mode:f.wallMode})
    }
  }
}
document.addEventListener('submit',e=>{
  e.preventDefault()
  const form=e.target
  perform($('button[type=submit]',form),()=>submitted(form.id,Object.fromEntries(new FormData(form))))
})
async function boot(){
  const preferred=browserLanguage()
  try{await locale(preferred)}catch{
    await delay(300)
    await locale(preferred)
  }
  try{auth=await api('session');navigate()}catch(e){login();if(e.message!=='unauthorized')error(e)}
}
boot().catch(()=>{
  main.innerHTML='<article><h1>AdShield</h1><p role="alert">界面资源加载失败 · Interface unavailable</p><button type="button">重新加载 · Reload</button></article>'
  $('button',main).onclick=()=>location.reload()
})

