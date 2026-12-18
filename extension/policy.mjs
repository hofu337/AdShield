// Pure validation shared between the options page, worker and Node tests.
export function connection(server, sites) {
  const url = new URL(server);
  if (!['http:', 'https:'].includes(url.protocol) || url.pathname !== '/' ||
      url.search || url.hash || url.username || url.password ||
      !/^(127\.0\.0\.1|10\.[0-9.]+|192\.168\.[0-9.]+|172\.(1[6-9]|2[0-9]|3[01])\.[0-9.]+)$/.test(url.hostname)) {
    throw Error('管理地址仅限本机或局域网 IPv4，请勿附加路径、用户名或令牌。');
  }
  const hosts = [...new Set(sites.toLowerCase().trim().split(/\s+/))];
  if (hosts.length > 60 || hosts.some(x => !/^[a-z0-9.-]{1,253}$/.test(x) ||
      !/\.[a-z]{2,63}$/.test(x) || /\.(?:localhost|local|internal|lan)$/.test(x) ||
      x.split('.').some(y => !/^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$/.test(y)))) {
    throw Error('请输入 1 至 60 个完整的英文网站域名，每行一个，不带协议或通配符。');
  }
  const matches = hosts.map(x => 'https://' + x + '/*');
  return {server:url.origin, hosts, matches, origins:[url.protocol+'//'+url.hostname+'/*', ...matches]};
}

export function compile(payload, hosts, server) {
  const {selectors: css = [], patterns: filters = []} = payload;
  const selectors = [...new Set(css || [])], patterns = [...new Set(filters || [])];
  if (![css,filters].every(x => x === null || Array.isArray(x)) ||
      selectors.length + patterns.length > 1000) throw Error('过滤规则格式或数量无效。');
  // Accept only specific selectors. Never interpolate these strings into style sheets.
  for (const value of selectors) {
    if (typeof value !== 'string' || value.length > 512 ||
        /[\x00-\x1f\\{},:();]/.test(value) ||
        !/[.#][\w-]+|\[[a-z][\w-]*/i.test(value)) {
      throw Error('仅接受具体的类、ID 或属性选择器，请拆分含逗号的规则。');
    }
  }
  const rules = patterns.map((urlFilter, i) => {
    if (typeof urlFilter !== 'string' || urlFilter.length > 512 ||
        !/^[!-~]+$/.test(urlFilter) || !/[a-zA-Z0-9_-]{3}/.test(urlFilter) ||
        /[#$]|^@@|^\|\|\*/.test(urlFilter)) {
      throw Error('请使用具体的 Chrome urlFilter 规则，不支持元素语法或脚本。');
    }
    return {id:i+1, priority:1, action:{type:'block'}, condition:{
      urlFilter, initiatorDomains:hosts, excludedRequestDomains:[new URL(server).hostname, 'localhost'],
      resourceTypes:['script','image','sub_frame','ping','xmlhttprequest','websocket']
    }};
  });
  return {selectors, rules};
}
