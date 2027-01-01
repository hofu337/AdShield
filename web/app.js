'use strict';
// All server-supplied text passes through esc(), textContent or a typed formatter.
const $ = (q, el = document) => el.querySelector(q)
const main = $('#main'), dialog = $('dialog'), nav = $('nav')
const languages = {
  'zh-Hans':'简体中文','zh-Hant':'繁體中文',en:'English',ja:'日本語',ko:'한국어',ru:'Русский',
  fr:'Français',de:'Deutsch',es:'Español',pt:'Português',it:'Italiano',ar:'العربية',hi:'हिन्दी',
  th:'ไทย',vi:'Tiếng Việt',id:'Bahasa Indonesia',ms:'Bahasa Melayu',tr:'Türkçe',nl:'Nederlands',fil:'Filipino'
}
const icons = {
  shield:'M12 2c3 2 6 3 9 3v6c0 5-4 9-9 11-5-2-9-6-9-11V5c3 0 6-1 9-3Z M8 11l3 3 5-6',
  software:'M22 12a10 10 0 1 1-20 0a10 10 0 1 1 20 0M12 17V7m-4 4 4-4 4 4',
  language:'M22 12a10 10 0 1 1-20 0a10 10 0 1 1 20 0M2 12h20M12 2C6.6 7 6.6 17 12 22c5.4-5 5.4-15 0-20Z',
  user:'M16 7a4 4 0 1 1-8 0a4 4 0 1 1 8 0ZM4 21v-2a6 5 0 0 1 6-5h4a6 5 0 0 1 6 5v2',
  home:'M3 3h7v7H3zM14 3h7v7h-7zM3 14h7v7H3zM14 14h7v7h-7z',
  download:'M12 3v12m-5-5 5 5 5-5M4 16v4h16v-4',
  bolt:'M14 2 4 14h7l-1 8 10-13h-7Z',
  ranking:'M4 6h1m4 0h11M4 12h1m4 0h11M4 18h1m4 0h11',
  toggleMenu:'M3 5h18M3 12h18M3 19h18',
  chevron:'M6 9l6 6 6-6',
  options:'M16 8a4 4 0 1 1-8 0a4 4 0 1 1 8 0M2 8h6M16 8h6M8 17a3 3 0 1 1-6 0a3 3 0 1 1 6 0M8 17h14',
  filters:'M3 4h18v2l-7 7v6l-4 2v-8L3 6Z',
  eye:'M2 12C7 3 17 3 22 12 17 21 7 21 2 12ZM15 12a3 3 0 1 0-6 0a3 3 0 1 0 6 0',
  black:'M21 12a9 9 0 1 1-18 0a9 9 0 1 1 18 0M6 6l12 12',
  white:'M21 12a9 9 0 1 1-18 0a9 9 0 1 1 18 0M8 12l3 3 5-6',
  subscriptions:'M5 18a1 1 0 1 0 0 .1ZM4 11a9 9 0 0 1 9 9M4 4a16 16 0 0 1 16 16',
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
let search='', category='', offset=0, hours=24
let state = {}, interval=5
let softwareInfo=null, softwareRequest=0, softwareTimer
const t = key => Object.hasOwn(tr,key) ? tr[key] : key
const n = v => Number.isFinite(v) ? v.toLocaleString(lang,{maximumFractionDigits:2}) : t('na')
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

const groups={options:['settings','dnsOptions','protocols','clients','dhcp'],filters:['black','white','subscriptions','rewrites','services','custom']}
const collapsed=new Set()
const small=()=>window.matchMedia?.('(max-width: 980px)').matches
let compact=recall('compact')===true,drawer=false
function updateMenu(){
  const visible=!!auth&&(small()?drawer:!compact)
  nav.hidden=!visible
  document.body.classList.toggle('rail',visible)
  $('#toggle')?.setAttribute('aria-expanded',String(visible))
  if($('#scrim'))$('#scrim').hidden=!visible||!small()
}
function hideDrawer(){
  if(drawer){drawer=false;updateMenu()}
}
window.addEventListener('resize',updateMenu)
document.addEventListener('keydown',event=>{
  if(event.key==='Escape'){hideMenu();hideDrawer();$('#toggle')?.focus()}
})
function header() {
  $('#brand').innerHTML='<img src="/logo.svg" alt="">'+(lang.startsWith('zh')?'<span>广告卫士</span>':'')+'<b>AdShield</b>'
  $('#tools').innerHTML=(auth?softwareButton():'')+['language',...(auth?['user']:[])].map(k=>`<button class="iconbtn" data-action="${k}" aria-label="${t(k)}" title="${t(k)}" aria-expanded="false">${icon(k)}</button>`).join('')
  const toggle=$('#toggle')
  if(toggle){
    toggle.hidden=!auth
    toggle.innerHTML=icon('toggleMenu')
    toggle.setAttribute('aria-label',t('toggleMenu'))
  }
  const link=(key,sub=false)=>`<a href="#${key}" ${key===route?'aria-current="page"':''}>${sub?'':icon(key)}${t(key)}</a>`
  const group=(key,items)=>{
    if(items.includes(route))collapsed.delete(key)
    const open=!collapsed.has(key)
    return `<button data-action="group" data-id="${key}" aria-expanded="${open}" aria-controls="group-${key}">${icon(key)}${t(key)}${icon('chevron')}</button>
      <div class="subnav" id="group-${key}" ${open?'':'hidden'}>${items.map(item=>link(item,true)).join('')}</div>`
  }
  nav.innerHTML=auth ? link('home')+Object.entries(groups).map(([k,v])=>group(k,v)).join('')+
    link('logs')+link('guide')+`<button data-action="logout">${icon('logout')}${t('logout')}</button>`:''
  drawer=false
  updateMenu()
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
    ${auth.passwordEnabled?`<a href="#password">${icon('password')}${t('password')}</a>
    <button data-action="logout">${icon('logout')}${t('logout')}</button>`:''}`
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
const reads=new Set(['session','dashboard','system','stats','rules','subscriptions','logs'])
const delay=ms=>new Promise(resolve=>setTimeout(resolve,ms))
async function api(op, args={}){
  const current=auth
  const read=reads.has(op)||(['protocols','dhcp','resolver'].includes(op)&&['list','guide'].includes(args.action))||((['bypass','resolver','protection','telemetry'].includes(op))&&args.action==='list')||(op==='software'&&args.action==='status')
  const body=JSON.stringify(args)
  for(let attempt=0; ; attempt++){
    if(current!==auth)throw Error('unauthorized')
    let res,json
    const controller=typeof AbortController==='function'?new AbortController():null
    const deadline=controller&&setTimeout(()=>controller.abort(),read?12000:65000)
    try{
      res=await fetch('/api/'+op,{method:'POST',credentials:'same-origin',cache:'no-store',redirect:'error',
        headers:{'Content-Type':'application/json','X-Requested-With':'XMLHttpRequest',...(current?{'X-CSRF':current.csrf}:{})},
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
  return `<label>${t(key)}${type==='password'?'<span class="secret">'+input+mini('reveal','reveal','','eye')+'</span>':input}</label>`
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
function login(direct=false){
  hideMenu()
  clearTimeout(timer);ticket++;auth=null;state={};
  clearTimeout(softwareTimer);softwareTimer=null;softwareInfo=null;softwareRequest++
  category=search=''
  if(dialog.open) dialog.close()
  header()
  main.innerHTML=`<article><img class="logo" src="/logo.svg" alt=""><h1>${t('brand')}</h1>
    <form id="login" class="stack">
    ${field('username','user','root','text','autocomplete="username" required')}
    ${field('password','pass','','password','autocomplete="current-password" required')}
    ${errBox}${submit('login')}</form></article>`
  if(direct)main.innerHTML=`<article class="stack"><img class="logo" src="/logo.svg" alt=""><h1>${t('brand')}</h1>${btn('reopen','directLogin','primary')}</article>`
}
function passwordFields(enabled){
  const current=auth?.passwordEnabled?field('old','current','','password','autocomplete="current-password" required'):''
  return current+(enabled?
    field('password','new','','password','autocomplete="new-password" minlength="8" required')+
    field('confirm','confirm','','password','autocomplete="new-password" minlength="8" required')+
    '<small>'+t('passwordHint')+'</small>':'<small>'+t('directHint')+'</small>')
}
function password(){
  return page()+`<article><form class="stack narrow" id="password">
    ${passwordFields(true)}${errBox}${submit()}</form></article>`
}

function softwareButton(){
  const available=!!softwareInfo?.available
  const label=t('software')+(available?' · '+t('updateReady'):'')
  return `<button class="iconbtn${available?' available':''}" data-action="software" aria-haspopup="dialog"
    aria-label="${label}" title="${label}">${icon('software')}</button>`
}
function softwarePanel(){
  const info=softwareInfo||{}
  const showInstall=info.available&&info.latest&&!info.busy&&!info.error
  return `<div class="stack" data-software>
    ${list([['currentVersion',esc(info.current||state.sys?.version||t('na'))],['latest',esc(info.latest||t('untested'))]])}
    ${typeof info.auto==='boolean'?check('autoCheck','autoCheck',info.auto):''}
    ${info.available?'<span class="chip good">'+t('updateReady')+'</span>':''}
    <small>${t('updateHint')}</small>
    <div class="actions">${info.busy?'':btn('checkUpdate','checkNow','','','refresh')}
    ${showInstall?btn('installUpdate','installUpdate','primary',info.latest,'software'):''}</div>
    <div role="status" class="${info.error?'danger':''}">${esc(info.error||info.message||(info.busy?t('updating'):''))}</div>
  </div>`
}
function showSoftware(){
  const button=$('#tools [data-action=software]')
  if(button)button.outerHTML=softwareButton()
  for(const container of [main,dialog]){
    const panel=$('[data-software]',container)
    if(panel)panel.outerHTML=softwarePanel()
  }
}
// Timers request locally cached status only. Install is never replayed.
async function software(action='status',args={}){
  const mine=++softwareRequest,owner=auth
  clearTimeout(softwareTimer)
  try{
    const next=await api('software',{action,...args})
    if(owner!==auth||mine!==softwareRequest)return
    softwareInfo=next
  }catch(e){
    if(owner!==auth||mine!==softwareRequest)return
    const known=['offline','failed','timeout','badResponse','conflict','forbidden','invalid','limited']
    softwareInfo={...softwareInfo,busy:false,error:known.includes(e.message)?t(e.message):e.message||t('failed')}
  }
  showSoftware()
  softwareTimer=setTimeout(()=>{if(auth)software()},softwareInfo.busy?4000:60000)
}

function meter(key,value){
  return `<div>${pair(key,pc(value))}${Number.isFinite(value)?'<progress max="100" value="'+Number(value)+'" aria-label="'+t(key)+'"></progress>':''}</div>`
}
function devices(stats,selected,name='device'){
  const values=[...new Set([...(stats.devices||[]),selected].filter(Boolean))]
  return select(name,'device',[['',t('devices')],...values.map(ip=>[ip,ip])],selected)
}
const pct=(v,total)=>Number.isFinite(v)&&Number.isFinite(total)?(total?100*v/total:0):null
const metric=(v,unit='')=>Number.isFinite(v)?n(v)+(unit?' '+unit:''):t('noData')
function spark(series,key){
  const a=(series||[]).map(p=>p[key])
  if(a.length<2||!a.every(Number.isFinite))return ''
  const scale=Math.max(1,...a)
  const pts=a.map((v,i)=>(100*i/(a.length-1)).toFixed(1)+','+(23-20*v/scale).toFixed(1)).join(' ')
  return `<svg class="spark" viewBox="0 0 100 24" aria-hidden="true"><polygon points="0,24 ${pts} 100,24"/><polyline points="${pts}"/></svg>`
}
function tile(m,key){
  const share=pct(m[key],m.requests)
  return `<article class="tile ${key}">
    <div class="between"><strong>${metric(m[key])}</strong>${key!=='requests'&&share!=null?'<small>'+pc(share)+'</small>':''}</div>
    <div class="between"><span>${t(key)}</span>${spark(m.series,key)}</div></article>`
}
// Independent rings. Neutral tracks do not imply a positive count.
function rings(key,rows,center,label,footer='',unit='',rank=''){
  const circles=rows.map(([,v,total],i)=>{
    const ratio=Math.max(0,Math.min(100,pct(v,total)||0))
    const attr=`cx="80" cy="80" r="${72-i*13}" pathLength="100"`
    return `<g class="c${i}"><circle ${attr} class="track"/><circle ${attr} class="arc" stroke-dasharray="100" stroke-dashoffset="${100-ratio}"/></g>`
  }).join('')
  const legend=rows.map(([name,v],i)=>`<div class="between c${i}"><span>${t(name)}</span><b>${metric(v,unit)}</b></div>`).join('')
  const pic=key==='download'?'download':key==='latency'?'bolt':''
  return `<article class="report ${key}"${key==='download'?' title="'+t('speedHint')+'"':''}>
    <div class="between reportHead"><h2>${t(key)}</h2>${rank?mini('ranking','ranking',rank,'ranking'):''}</div>
    <div class="reportBody">
      <div class="dial"><svg viewBox="0 0 160 160" aria-hidden="true">${circles}</svg>
        <div class="center">${pic?icon(pic):''}<strong class="${center.length>6?'compact':''}">${center}</strong>${center===t('noData')?'':'<small>'+t(label)+'</small>'}</div>
      </div><div class="legend">${legend}${footer}</div>
    </div></article>`
}
function showRanking(key){
  const title={topClients:'clientRank',topDomains:'domainRank',topBlocked:'blockedRank'}[key]
  if(!title)return
  const rows=state.metrics?.[key]
  modal(title,(key==='topClients'?'<small>'+t('sourceHint')+'</small>':'')+(rows?
    table([key==='topClients'?'device':'domain','requests','blocked'],rows.map(r=>[[esc(r.name)],n(r.requests),n(r.blocked)])):
    '<p class="empty">'+t('noData')+'</p>'))
}
function protectionSwitch(p,paused,dns){
  if(typeof p?.enabled!=='boolean')return ''
  const active=p.enabled&&!paused&&dns
  const label=!dns?'dnsOff':paused?'pause':p.enabled?'protecting':'protectionOff'
  return `<label class="check ${active?'good':'muted'}"><input name="filterToggle" type="checkbox" role="switch" aria-label="${t('filtering')}" ${p.enabled?'checked':''}>${t(label)}</label>`
}
function home({sys,stats,metrics,protection}){
  const m=metrics?.enabled===false?{}:metrics||{}
  const {requests:r,blocked:b,ads,threats,adult,allowed,clients,domains,adDomains,latency:l,download:d}=m
  const share=(k,v,total)=>`<div class="between share"><span>${t(k)}</span><b>${metric(pct(v,total),'%')}</b></div>`
  const period=select('hours','period',[1,6,24,168].map(i=>[i,n(i)+' '+t('hours')]),hours)
  const actual=metrics?.hours&&metrics.hours<hours?`<small>${t('retained')} ${n(metrics.hours)} ${t('hours')}</small>`:''
  const paused=Object.keys(stats.pauses||{}).length
  return `<div class="between title"><div class="row"><h1>${t('home')}</h1>${protectionSwitch(protection,stats.pauses?.all,sys.dns)}
    ${paused?'<a class="pill" href="#settings">'+t('pause')+' · '+n(paused)+'</a>':''}</div>
    <div class="actions">${actual}${btn('refresh','refreshStats','','','refresh')}${period}</div></div>
    <div class="stack"><div class="quad">${['requests','ads','threats','adult'].map(k=>tile(m,k)).join('')}</div>
    <div class="grid reports">
    ${rings('overview',[['sum',r,r],['blocked',b,r],['allowed',allowed,r]],r==null||b==null?t('noData'):pc(pct(b,r)),'rate',share('rate',b,r))}
    ${rings('clientRank',[['activeClients',clients,r],['countRequests',r,r],['countBlocks',b,r]],metric(clients),'clientCount',share('rate',b,r),'','topClients')}
    ${rings('domainRank',[['domainsCount',domains,domains],['adDomains',adDomains,domains],['otherDomains',domains!=null&&adDomains!=null?domains-adDomains:null,domains]],metric(domains),'domainCount',share('adRatio',adDomains,domains),'','topDomains')}
    ${rings('blockedRank',[['block',ads,b],['threatBlocks',threats,b],['adultBlocks',adult,b]],metric(b),'blocked',share('rate',b,r),'','topBlocked')}
    ${rings('download',[['currentSpeed',d?.current,d?.peak],['avgSpeed',d?.avg,d?.peak],['peakSpeed',d?.peak,d?.peak]],metric(d?.current),'MB/s','','MB/s')}
    ${rings('latency',[['avgTime',l?.avg,l?.max],['minTime',l?.min,l?.max],['maxTime',l?.max,l?.max]],metric(l?.avg),'ms','','ms')}
    </div>${m.errors?'<a class="danger" href="#logs">'+t('errorCount')+' · '+n(m.errors)+'</a>':''}</div>`
}
function animateRings(previous){
  if(!main.querySelectorAll)return
  const arcs=Array.from(main.querySelectorAll('.arc'))
  const targets=arcs.map(el=>el.getAttribute('stroke-dashoffset'))
  arcs.forEach((el,i)=>el.setAttribute('stroke-dashoffset',previous[i]||'100'))
  requestAnimationFrame(()=>requestAnimationFrame(()=>arcs.forEach((el,i)=>el.setAttribute('stroke-dashoffset',targets[i]))))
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
function feedSummary(s){
  const title='<strong>'+esc(s.name)+'</strong>'+(s.tier?' · '+esc(s.tier):'')+'<br><small>'+esc(s.url)+'</small>'
  if(!s.sha256)return title
  const rate=new Intl.NumberFormat(lang,{style:'percent',maximumFractionDigits:2}).format(s.dedupRate||0)
  return title+'<br><small>'+esc(t('dedupRate'))+' '+esc(rate)+' ('+n(s.duplicates)+'/'+n(s.validRules)+')</small>'+
    '<details><summary>SHA-256</summary><code dir="ltr">'+esc(s.sha256)+'</code></details>'
}
function subscriptions({items}){
  return page(btn('add','add','primary','','add'))+'<article>'+table(['name','status','count','updated','actions'],items.map((s,i)=>[
    [feedSummary(s)],(s.enabled&&s.status==='failed'?'<span class="pill bad">'+esc(t('failed'))+'</span><br><small>'+esc(s.reason||t('failed'))+(s.count?' · '+t('keptRules')+' '+n(s.count):'')+(s.retryAt?' · '+stamp(s.retryAt):'')+'</small>':pill(s.enabled?s.status:'disabled')),n(s.count),stamp(s.updated),
    actions(s,i,(s.enabled?btn('update','update','',i):'')+(s.canRollback?btn('rollbackFeed','rollback','',i):''))]))+'</article>'
}
function subDialog(idx=''){
  const s=state.items[idx]
  modal('subscriptions',form('subscription',`<input type="hidden" name="idx" value="${idx}">`+
    field('name','name',s?.name,'text','required')+field('url','URL',s?.url,'url','required dir="ltr" placeholder="https://"')+check('enabled','enable',s?.enabled??false)))
}
const categories=['system','dns','block','black','white','subscription','network','error','config','auth','audit']
// Localized summaries for structured daemon events. Preserve raw log text in exports.
function logMessage(row){
  const raw=row.message
  const text=(...keys)=>keys.map(t).join(' · ')
  const exact={
    'password changed':text('password','done'),
    'policy rollback failed':text('rollback','failed'),
    'listener unavailable, restored previous settings':text('dns','na','rollback','done'),
    'invalid totals file':text('system','invalid'),
    'cannot write totals':text('system','save','failed'),
  }
  let status=Object.hasOwn(exact,raw)?exact[raw]:raw
  if(status===raw&&row.category!=='dns'){
    const keys=['dns','login','logout','save','delete','add','toggle','edit','mark','undo','start','stop',
      'settings','pause','restore','rollback','manual','protected','subscription','ok','failed','update','all']
    status=raw.split(' ').map(k=>keys.includes(k)?t(k):k).join(' ')
    if(raw.endsWith(' started'))status=raw.slice(0,-7)+t('active')
  }
  return '<span title="'+esc(raw)+'">'+esc(status)+'</span>'
}
// The engine supplies the queried domain separately from the alias that
// matched. Never parse free-form log text into an executable rule.
function logRule(row){
  if(!row.domain||!['block','dns'].includes(row.category))return ''
  return `<div class="actions">${btn('logWhite','white','',row.domain,'add')}${btn('logBlack','black','',row.domain,'add')}</div>`
}
function logSource(row){
  const source=row.source?esc(row.source):''
  const alias=row.alias?'<bdi dir="ltr">CNAME · '+esc(row.alias)+'</bdi>':''
  return [source,alias].filter(Boolean).join('<br>')||'—'
}
function logs({items}){
  const filters=select('category','category',[['',t('all')],...categories],category)
  const total=items.length
  if(offset>=total)offset=Math.max(0,Math.floor((total-1)/limit)*limit)
  return page(btn('export','export','','','export')+btn('clear','clear','danger'))+
    '<article><div class="between">'+searchBar(filters)+'<div class="actions">'+
    (offset?btn('prev'):'')+'<span>'+(total?n(offset+1)+' – '+n(Math.min(total,offset+limit))+' / ':'')+
    n(total)+'</span>'+(offset+limit<total?btn('next'):'')+'</div></div>'+
    table(['time','category','message','source','actions'],items.slice(offset,offset+limit).map(row=>[
      stamp(row.time),esc(t(row.category)),[logMessage(row)],[logSource(row)],logRule(row)]))+'</article>'
}

function settings({sys:s,stats,bypass,protection={},telemetry={}}){
  const dnsSettings=`<form class="stack" id="settings">
    ${list([['dns',pill(s.dns)],['upstream',pill(!!s.upstream)]])}
    <div class="grid">${field('refresh','interval',s.refresh,'number','required min="1" max="3600"')}
    ${field('logLimit','logLimit',s.logLimit,'number','required min="100" max="5000"')}</div>
    <small>${t('dnsHint')} <code>adshield.conf</code></small><div>${submit()}</div></form>`
  const access=`<div class="stack">${check('passwordEnabled','requirePassword',auth?.passwordEnabled)}
    ${auth?.passwordEnabled?'<div>'+btn('changePassword','password')+'</div>':'<small>'+t('directHint')+'</small>'}</div>`
  const system=list([
    ['version',esc(s.version)],['system',esc(s.os)+' · '+esc(s.arch)],
    ['memory',s.ramMB?n(s.ramMB)+' MB':t('na')],['disk',s.diskMB?n(s.diskMB)+' MB':t('na')],
    ['autoStart',pill(s.autoStart)],['uptime',duration(s.uptime)]])
  const exceptions=`<form id="bypass" class="stack">
    <small>${t('bypassHint')}</small>
    ${multi('ips','IPv4 / IPv6',(bypass?.ips||[]).join('\n'),'dir="ltr" spellcheck="false"')}
    ${multi('macs','MAC',(bypass?.macs||[]).join('\n'),'dir="ltr" spellcheck="false"')}
    <div>${submit()}</div></form>`
  const pauses=Object.entries(stats.pauses||{})
  const pauseForm=`<form class="stack" id="pause"><div class="row">
    ${devices(stats,'','target')}${field('seconds','seconds','300','number','required min="1" max="86400"')}
    ${submit('pause')}</div>
    <div class="actions">${[5,30,60].map(m=>btn('quickPause',m+' '+t('minutes'),'',m)).join('')}</div></form>
    ${pauses.length?table(['device','expires','actions'],pauses.map(([ip,until])=>[ip==='all'?t('devices'):esc(ip),stamp(until),btn('resume','resume','',ip)])):''}`
  const time=names.map((k,i)=>field(k,k,wall.times[i],'time','required')).join('')
  const wallForm=`<form class="stack" id="wallpaper">
    ${select('wallMode','wallpaper',['auto',...names,...(wall.img?['custom']:[]),'off'],wall.mode)}
    <div class="grid" id="wallTimes" ${wall.mode==='auto'?'':'hidden'}>${time}</div>
    <div class="actions">${fileBtn('wallFile','upload','image/png,image/jpeg,image/webp')}${submit()}</div>
    <small>${t('local')}</small></form>`
  return page()+protectionForm(protection)+telemetryForm(telemetry)+`<div class="grid">
    <div class="stack">
      ${box('config',dnsSettings)}
      ${box('pause',pauseForm)}
      ${box('bypass',exceptions)}
    </div>
    <div class="stack">
      ${box('software',softwarePanel())}
      ${box('login',access)}
      ${box('system',system)}
      ${box('maintenance',`<div class="stack"><div class="actions">${btn('reload')}${btn('diagnostics')}${btn('backup')}${fileBtn('restore','restore','.json,application/json')}${btn('rollback')}${s.service?btn('restart','restart','danger'):''}</div><small>${t('backupHint')}</small></div>`)}
      ${box('wallpaper',wallForm)}
    </div></div>`
}

function resolverValues(f){
  return {upstream:f.upstream,fallback:f.fallback,bootstrap:f.bootstrap,cache:!!f.cache,minTTL:+f.minTTL,maxTTL:+f.maxTTL,dnssec:!!f.dnssec,ipv6:!!f.ipv6}
}
function protectionForm(p){
  return box('security',form('protection',['enabled','safeBrowsing','parental','safeSearch'].map(k=>check(k,k==='enabled'?'filtering':k,p[k])).join('')+'<small>'+t('categoryHint')+'</small>'))
}
function telemetryForm(v){
  return box('privacy',form('telemetry',check('queryLog','queryLog',v.queryLog)+check('anonymize','anonymize',v.anonymize)+
    field('logDays','logDays',v.logDays,'number','min="1" max="90" required')+multi('ignoreLogs','ignoreLogs',v.ignoreLogs)+
    check('statistics','statistics',v.statistics)+field('retentionHours','retentionHours',v.retentionHours,'number','min="1" max="168" required')+
    multi('ignoreStats','ignoreStats',v.ignoreStats)+btn('resetStats','resetStats','danger')))
}
function dnsOptions(v){
  return page()+box('dns',form('resolver',multi('upstream','upstream',v.upstream,'spellcheck="false" dir="ltr"')+
    multi('fallback','fallback',v.fallback,'spellcheck="false" dir="ltr"')+multi('bootstrap','bootstrap',v.bootstrap,'spellcheck="false" dir="ltr"')+
    check('cache','cache',v.cache)+field('minTTL','minTTL',v.minTTL,'number','min="0" max="86400" required')+
    field('maxTTL','maxTTL',v.maxTTL,'number','min="0" max="86400" required')+
    check('dnssec','dnssec',v.dnssec)+check('ipv6','ipv6',v.ipv6)+'<small>'+t('dnssecHint')+'</small>'+
    btn('testResolver','testResolver')))+'<article id="probeResult" role="status"></article>'
}
function protocolOptions(v){
  return page()+box('encryptedDNS','<p>'+t('tlsHint')+'</p>'+form('protocols',
    ['https','tls','quic'].map(k=>field(k,k.toUpperCase(),v[k]||'','text','dir="ltr" autocomplete="off"')).join('')))
}
function clientOptions({metrics:m}){
  const rows=m?.topClients?.map(c=>[[esc(c.name)],n(c.requests),n(c.blocked),stamp(c.last)])
  return page()+box('clientRank','<p>'+t('sourceHint')+'</p>'+(rows?table(['device','requests','blocked','lastQuery'],rows):t('noData')))
}
function customOptions(v){
  return page()+box('custom',form('custom',multi('custom','customHint',v.config.custom,'spellcheck="false" dir="ltr"')))+
    box('checkDomain',form('checkDomain',field('domain','domain','','text','required dir="ltr"'),'checkDomain')+'<div id="ruleResult" role="status"></div>')
}
function rewriteOptions(v){
  return page()+box('rewrites','<p>'+t('rewriteHint')+'</p>'+form('rewrites',multi('rewrites','rewrites',
    (v.config.rewrites||[]).map(r=>r.domain+' '+r.answer).join('\n'),'spellcheck="false" dir="ltr"')))
}
function serviceOptions(v){
  const selected=new Set(v.config.services||[])
  return page()+box('services',form('services',Object.keys(v.catalog).sort().map(id=>check('service_'+id,id,selected.has(id))).join('')))
}
function setupGuide(v){
  const available=(v.listening||[]).map(addr=>'<li><code>'+esc(addr)+'</code></li>').join('')
  return page()+box('guide','<p>'+t('guideHint')+'</p><ul>'+available+'</ul>'+
    '<p>'+t('interfaceHint')+'</p><ul>'+(v.interfaces||[]).map(ip=>'<li><code>'+esc(ip)+'</code></li>').join('')+'</ul>'+
    select('deviceGuide','device',[['router','router'],['windows','Windows'],['macos','macOS'],['ios','iOS'],['android','Android']],'router')+
    '<p id="deviceHelp">'+t('guide_router')+'</p>')
}
function dhcpOptions(v){
  return page()+box('dhcp','<p>'+t('dhcpHint')+'</p>'+list([['status',v.detected?(v.occupied?t('occupied'):t('disabled')):t('noData')]])+
    form('dhcpConfig',field('interface','interface','','text','required pattern="[a-zA-Z0-9_.-]+"')+
    field('start','poolStart','','text','required dir="ltr"')+field('end','poolEnd','','text','required dir="ltr"')+
    field('gateway','gateway','','text','required dir="ltr"'),'export'))
}

const renderer={home,black:rules,white:rules,subscriptions,logs,settings,password,dnsOptions,protocols:protocolOptions,clients:clientOptions,custom:customOptions,rewrites:rewriteOptions,services:serviceOptions,guide:setupGuide,dhcp:dhcpOptions}
const rulePage=()=>route==='white'||route==='black'
async function data(){
  switch(route){
    case 'home':{
      const [dashboard,protection]=await Promise.all([api('dashboard',{hours}),api('protection',{action:'list'})])
      return {...dashboard,protection:protection.config}
    }
    case 'settings':{
      const [sys,stats,bypass,protection,telemetry]=await Promise.all([api('system'),api('stats'),api('bypass',{action:'list'}),api('protection',{action:'list'}),api('telemetry',{action:'list'})])
      return {sys,stats,bypass,protection:protection.config,telemetry}
    }
    case 'dnsOptions':return api('resolver',{action:'list'})
    case 'protocols':return api('protocols',{action:'list'})
    case 'clients':return api('dashboard',{hours})
    case 'custom':case 'rewrites':case 'services':return api('protection',{action:'list'})
    case 'guide':return api('resolver',{action:'guide'})
    case 'dhcp':return api('dhcp',{action:'list'})
    case 'black': case 'white': return api('rules',{kind:route,search,offset,limit})
    case 'subscriptions': return api('subscriptions')
    case 'logs': return api('logs',{search,category})
    default: return {}
  }
}
function schedule(){
  clearTimeout(timer)
  if(!auth||document.hidden||!['home','subscriptions'].includes(route))return
  timer=setTimeout(()=>{if(dialog.open||$('main select:focus')||$('main button:disabled')) schedule();else refresh(true)},interval*1000)
}
// Avoid discarding unsaved edits in a sibling form when a setting takes effect.
const formIDs=['settings','wallpaper','pause','bypass','protection','telemetry','resolver','protocols','custom','rewrites','services']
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
    const previous=route==='home'?Array.from(main.querySelectorAll?.('.arc')||[],el=>el.getAttribute('stroke-dashoffset')):[]
    main.innerHTML=renderer[route](next)
    if(route==='home')animateRings(previous)
    resumeDrafts(draft)
    state=next
    if(scroll&&$('.table'))$('.table').scrollLeft=scroll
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
  if(!softwareInfo&&!softwareTimer)software()
  main.innerHTML='<p class="muted">'+t('updating')+'</p>'
  refresh()
}
window.addEventListener('hashchange',navigate)
document.addEventListener('visibilitychange',()=>{if(document.hidden)clearTimeout(timer);else{wallpaper();if(auth&&!dialog.open&&['home','subscriptions'].includes(route))refresh(true)}})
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
  if(formIDs.includes(path))clearDraft(path)
  if(dialog.open)dialog.close()
  toast(result?.ms!=null?n(result.ms)+' ms':t('done'))
  await refresh()
}
function confirmAction(key,detail=''){
  return window.confirm(t(key)+'?'+(detail?'\n'+detail:''))
}
function signout(direct=false){
  history.replaceState(null,'',location.pathname)
  remember('signout',Date.now())
  login(direct)
}
async function restart(){
  if(!confirmAction('restart','AdShield'))return
  await api('restart')
  signout()
  main.innerHTML='<article class="stack"><h1>'+t('restart')+'</h1><p>'+t('updating')+'</p></article>'
  setTimeout(()=>location.reload(),9000)
}
function readBackup(text){
  let backup
  try{backup=JSON.parse(text)}catch{throw Error('invalid')}
  if(backup?.Version!==1||!backup.Settings||!backup.Policy)throw Error('invalid')
  return backup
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
  if(action==='reopen'){auth=await api('session');return navigate()}
  if(!auth)return
  switch(action){
    case 'toggleMenu':
      if(small())drawer=!drawer
      else remember('compact',compact=!compact)
      return updateMenu()
    case 'group':{
      const panel=$('#group-'+id)
      if(!panel)return
      panel.hidden=!panel.hidden
      el.setAttribute('aria-expanded',String(!panel.hidden))
      if(panel.hidden)collapsed.add(id);else collapsed.delete(id)
      return
    }
    case 'changePassword':return modal('password',form('password',passwordFields(true)))
    case 'software':
      modal('software',softwarePanel())
      return software()
    case 'testResolver':{
      const values=Object.fromEntries(new FormData($('#resolver')))
      const r=await api('resolver',{action:'test',...resolverValues(values)})
      $('#probeResult').textContent=(r.ok?t('ok'):t('failed'))+' · '+(r.code||'NOERROR')+' · '+n(r.ms||0)+' ms'
      return
    }
    case 'resetStats':if(confirmAction('resetStats'))return mutate('telemetry',{action:'clear'});return
    case 'checkUpdate':return software('check')
    case 'installUpdate':
      if(!softwareInfo?.available||softwareInfo.busy||softwareInfo.error||id!==softwareInfo.latest)return
      if(!confirmAction('installUpdate',`AdShield ${id}\n${t('updateHint')}`))return
      softwareInfo={...softwareInfo,busy:true,message:t('updating')}
      showSoftware()
      return software('install',{version:id,confirm:true})
    case 'logout': await api('logout');return signout(!auth?.passwordEnabled)
    case 'close':return dialog.close()
    case 'ranking':return showRanking(id)
    case 'refresh':return refresh()
    case 'logWhite':case 'logBlack':{
      const kind=action==='logWhite'?'white':'black'
      if(route!=='logs'||!id||!confirmAction(kind,id))return
      return mutate('rule',{kind,action:'add',domains:[id],enabled:true,subdomains:false})
    }
    case 'prev':case 'next':
      offset=Math.max(0,offset+(action==='next'?limit:-limit))
      if(route==='logs')main.innerHTML=logs(state)
      else await refresh()
      window.scrollTo(0,0)
      return
    case 'export':return exportData()
    case 'add':case 'edit':
      if(rulePage())return ruleDialog(route,id)
      return subDialog(id)
    case 'undo':if(confirmAction('undo'))return mutate('rule',{action,kind:route});return
    case 'undoBatch':if(!confirmAction('undo',state.items[id].batch))return;return itemAction(action,id)
    case 'delete':case 'toggle':case 'update':return itemAction(action,id)
    case 'clear':if(confirmAction('clear'))return mutate('clearLogs');return
    case 'reload':
      if(confirmAction('reload','adshield.conf · allow.txt · block.txt'))return mutate('reload',{confirm:true})
      return
    case 'diagnostics':return download('diagnostics.json',JSON.stringify(await api('diagnostics'),null,2))
    case 'backup':return download('backup.json',JSON.stringify(await api('backup')))
    case 'rollbackFeed':{
      const feed=state.items?.[id]
      if(route!=='subscriptions'||!feed?.canRollback||!confirmAction('rollback',feed.name))return
      return mutate('subscription',{action:'rollback',id:feed.id,confirm:true})
    }
    case 'rollback':if(confirmAction('rollback',t('networkConfirm')))return mutate('rollback',{confirm:true});return
    case 'quickPause':{
      const minutes=Number(id)
      if(![5,30,60].includes(minutes))throw Error('invalid')
      return submitted('pause',{target:$('#pause [name=target]').value,seconds:minutes*60})
    }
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
  if(!el){hideMenu();if(e.target.closest('a'))hideDrawer();return}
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
      if(confirmAction('restore',t('networkConfirm')))
        return mutate('restore',{backup,confirm:true})
    }
  }
  switch(name){
    case 'deviceGuide':$('#deviceHelp').textContent=t('guide_'+value);return
    case 'hours':hours=Number(value);return refresh()
    case 'filterToggle':
      el.disabled=true
      try{await mutate('protection',{action:'save',enabled:el.checked})}
      catch(err){el.checked=!el.checked;throw err}
      finally{el.disabled=false}
      return
    case 'autoCheck':return software('auto',{auto:el.checked})
    case 'passwordEnabled':{
      const enabled=el.checked
      el.checked=!!auth.passwordEnabled
      return modal('requirePassword',form(enabled?'password':'disablePassword',passwordFields(enabled),enabled?'enable':'disable'))
    }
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
      await api('password',{enabled:true,old:f.old||'',password:f.password,confirm:f.confirm})
      signout();toast(t('done'));return
    case 'disablePassword':
      await api('password',{enabled:false,old:f.old,password:'',confirm:''})
      signout();location.reload();return
    case 'search':category=f.category||'';search=f.search;offset=0;return refresh()
    case 'rule':
      if(!lines(f.domain||f.domains).length)throw Error('invalid')
      return mutate('rule',{kind:f.kind,action:item?'edit':'add',domains:lines(f.domain||f.domains),old:item?.domain||'',
        enabled:item?.enabled??true,subdomains:!!f.subdomains,expires:f.expires?Math.floor(new Date(f.expires).getTime()/1000):0})
    case 'subscription':return mutate('subscription',{action:'save',id:item?.id||'',name:f.name,url:f.url,enabled:!!f.enabled})
    case 'protection':return mutate('protection',{action:'save',...Object.fromEntries(['enabled','safeBrowsing','parental','safeSearch'].map(k=>[k,!!f[k]]))})
    case 'telemetry':return mutate('telemetry',{action:'save',queryLog:!!f.queryLog,anonymize:!!f.anonymize,logDays:+f.logDays,statistics:!!f.statistics,retentionHours:+f.retentionHours,ignoreLogs:f.ignoreLogs,ignoreStats:f.ignoreStats})
    case 'custom':return mutate('protection',{action:'save',custom:f.custom})
    case 'rewrites':return mutate('protection',{action:'save',rewrites:lines(f.rewrites).map(row=>{const [domain,answer,...extra]=row.split(/\s+/);if(!domain||!answer||extra.length)throw Error('invalid');return {domain,answer}})})
    case 'services':return mutate('protection',{action:'save',services:Object.keys(f).filter(k=>k.startsWith('service_')&&f[k]).map(k=>k.slice(8))})
    case 'checkDomain':{
      const r=await api('protection',{action:'check',domain:f.domain})
      $('#ruleResult').textContent=(r.blocked?t('blocked'):t('allowed'))+' · '+(r.source||t('unmatched'))
      return
    }
    case 'resolver':return mutate('resolver',{action:'save',...resolverValues(f)})
    case 'protocols':return mutate('protocols',{action:'save',https:f.https,tls:f.tls,quic:f.quic})
    case 'dhcpConfig':{
      const r=await api('dhcp',{action:'generate',...f})
      return download('adshield-dhcp.conf',r.config)
    }
    case 'settings':return mutate('settings',{refresh:+f.refresh,logLimit:+f.logLimit,confirm:true})
    case 'bypass':{
      const ips=lines(f.ips),macs=lines(f.macs)
      if(ips.length+macs.length>512)throw Error('invalid')
      if(!confirmAction('bypass','IP × '+ips.length+' · MAC × '+macs.length))return
      return mutate('bypass',{action:'set',ips,macs})
    }
    case 'pause':
      if(!confirmAction('pause',(f.target||t('devices'))+' · '+(f.seconds%60===0?n(f.seconds/60)+' '+t('minutes'):f.seconds+' s')))return
      return mutate('pause',{device:f.target,seconds:+f.seconds})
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
