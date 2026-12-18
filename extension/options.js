import {connection} from './policy.mjs';
const el = id => document.getElementById(id);
const call = async data => {
  el('status').textContent = '正在处理…';
  const result = await chrome.runtime.sendMessage(data);
  el('status').textContent = result.message;
  if (result.server) {
    el('server').value = result.server;
    el('sites').value = result.hosts.join('\n');
  }
};
const fail = e => { el('status').textContent = e.message; };
document.querySelector('form').onsubmit = async e => {
  e.preventDefault();
  try {
    const config = connection(el('server').value, el('sites').value);
    const token = el('token').value.trim();
    if (!/^[a-f0-9]{64}$/i.test(token)) throw Error('请输入 64 位浏览器专用令牌。');
    const allowed = await chrome.permissions.request({origins:config.origins});
    if (!allowed) throw Error('未获得必要的网站授权。');
    el('token').value = '';
    await call({type:'connect', config, token});
  } catch (error) { fail(error); }
};
for (const type of ['sync','stop']) el(type).onclick = () => call({type}).catch(fail);
call({type:'status'}).catch(fail);
