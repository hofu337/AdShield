import {compile, connection} from './policy.mjs';
const db = chrome.storage.session;
const dnr = chrome.declarativeNetRequest;
const SCRIPT = 'adshield';
const read = async () => (await db.get('session')).session;
const save = session => db.set({session});
let tail = Promise.resolve();
function serial(fn) {
  const task = tail.then(fn);
  tail = task.catch(() => undefined);
  return task;
}
async function add(count, host, key) {
  const s = await read();
  if (!s || !Number.isSafeInteger(count) || count < 1 || count > 100000 ||
      !s.hosts.includes(host) || (key && s.seen.includes(key))) return;
  if (key) s.seen = [...s.seen.slice(-511), key];
  s.pending = Math.min(100000, s.pending+count);
  await save(s);
}
async function eachTab(s, fn) {
  const tabs = await chrome.tabs.query({url:s.matches});
  await Promise.allSettled(tabs.filter(t => t.id !== undefined).map(t => fn(t.id)));
}
async function updateRules(rules) {
  const old = await dnr.getSessionRules();
  await dnr.updateSessionRules({removeRuleIds:old.map(r => r.id), addRules:rules});
}
async function clear() {
  const s = await read();
  await chrome.alarms.clear(SCRIPT);
  await updateRules([]);
  const scripts = await chrome.scripting.getRegisteredContentScripts({ids:[SCRIPT]});
  if (scripts.length) await chrome.scripting.unregisterContentScripts({ids:[SCRIPT]});
  if (s) await eachTab(s, tabId => chrome.tabs.sendMessage(tabId, {type:'stop'}));
  await db.remove('session');
}
async function dropPermissions(keep) {
  const {origins = []} = await chrome.permissions.getAll();
  const revoke = origins.filter(p => !keep.includes(p));
  if (revoke.length) await chrome.permissions.remove({origins:revoke});
}
async function refresh(s, first = false) {
  if (!s) throw Error('请先连接广告卫士。');
  if (!(await chrome.permissions.contains({origins:s.origins}))) {
    await clear();
    throw Error('授权已变更，已停止过滤。');
  }
  // At-most-once reporting. A lost response cannot be safely retried.
  const count = s.pending;
  s.pending = 0;
  if (count) await save(s);
  const response = await fetch(s.server+'/api/extension', {
    method:'POST', headers:{Authorization:'Bearer '+s.token, 'Content-Type':'application/json'},
    body:JSON.stringify({count}), credentials:'omit', cache:'no-store',
    referrerPolicy:'no-referrer', redirect:'error', signal:AbortSignal.timeout(8000)
  });
  if ([401,403].includes(response.status)) {
    await clear();
    throw Error('令牌已失效，已停止过滤。');
  }
  if (!response.ok) throw Error('同步失败 HTTP '+response.status);
  const {selectors,rules} = compile(await response.json(), s.hosts, s.server);
  await updateRules(rules);
  const changed = JSON.stringify(s.selectors) !== JSON.stringify(selectors);
  Object.assign(s, {selectors, rules:rules.length, synced:Date.now(), error:''});
  await save(s);
  if (first) {
    await chrome.scripting.registerContentScripts([{id:SCRIPT,js:['content.js'],matches:s.matches,
      persistAcrossSessions:false, runAt:'document_idle'}]);
    await eachTab(s, tabId => chrome.scripting.executeScript({target:{tabId},files:['content.js']}));
    await chrome.alarms.create(SCRIPT,{periodInMinutes:2});
  } else if (changed) {
    await eachTab(s, tabId => chrome.tabs.sendMessage(tabId, {type:'rules', selectors}));
  }
}
async function manage(m) {
  if (m.type === 'stop') {
    await clear();
    await dropPermissions([]);
  } else if (m.type === 'connect') {
    const c = connection(m.config.server, m.config.hosts.join('\n'));
    if (!/^[a-f0-9]{64}$/i.test(m.token)) throw Error('令牌格式无效。');
    await clear();
    try {
      await dropPermissions(c.origins);
      await refresh({...c, token:m.token, pending:0, seen:[], selectors:[]}, true);
    } catch (error) {
      await clear();
      await dropPermissions([]);
      throw error;
    }
  } else if (m.type === 'sync') {
    try { await refresh(await read()); }
    catch (err) {
      const s = await read();
      if (s) await save({...s, error:'上次同步失败，保留已加载规则。'+err.message});
      throw err;
    }
  }
  const s = await read();
  if (!s) return {message:'未连接'};
  const message = [s.error, '同步时间 '+new Date(s.synced).toLocaleString(),
    '元素规则 '+s.selectors.length+' · 请求规则 '+s.rules+' · 待上报 '+s.pending].filter(Boolean).join('\n');
  return {message, server:s.server, hosts:s.hosts};
}
chrome.runtime.onMessage.addListener((m, sender, reply) => {
  if (sender.id !== chrome.runtime.id) return;
  serial(async () => {
    if (sender.url === chrome.runtime.getURL('options.html')) return manage(m);
    if (sender.frameId !== 0 || !sender.tab || !sender.url?.startsWith('https://')) return;
    const host = new URL(sender.url).hostname;
    if (m.type === 'hit') return add(m.count, host);
    const s = await read();
    return s?.hosts.includes(host) ? s.selectors : [];
  }).then(reply, err => reply({message:err.message}));
  return true;
});
chrome.action.onClicked.addListener(() => chrome.runtime.openOptionsPage());
chrome.alarms.onAlarm.addListener(a => {
  if (a.name === SCRIPT) serial(() => manage({type:'sync'}));
});
chrome.permissions.onRemoved.addListener(() => serial(async () => {
  const s = await read();
  if (s && !(await chrome.permissions.contains({origins:s.origins}))) await clear();
}));
// Chrome only exposes per-request notifications for unpacked builds. Never transmit URLs.
dnr.onRuleMatchedDebug?.addListener(({request,rule}) => {
  if (rule.rulesetId !== '_session' || !request.initiator?.startsWith('https://')) return;
  const host = new URL(request.initiator).hostname;
  serial(() => add(1, host, request.requestId));
});
