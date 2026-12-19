(() => {
  // Isolated extension world. No server URL or credential ever reaches this script.
  globalThis.adshieldCleanup?.();
  let alive = true, selectors = [], scanTimer, reportTimer, pending = 0;
  const counted = new WeakSet(), hidden = new Map();
  function reveal(el, previous) {
    if (el.style.display === 'none' && el.style.getPropertyPriority('display') === 'important') {
      el.style.setProperty('display', ...previous);
    }
    hidden.delete(el);
  }
  function report() {
    reportTimer = undefined;
    if (!pending) return;
    const count = pending;
    pending = 0;
    chrome.runtime.sendMessage({type:'hit', count}).catch(() => {});
  }
  function scan() {
    scanTimer = undefined;
    const match = new Set();
    for (const selector of selectors) {
      try {
        for (const el of document.querySelectorAll(selector)) {
          if (!(el instanceof HTMLElement) ||
              el.matches('html,body,head,main,article,section,header,nav,footer,button,input,textarea,script,style,link') ||
              el.closest('form,video,audio,[contenteditable]') ||
              el.querySelector('article,main,form,input,audio,video,textarea')) continue;
          match.add(el);
        }
      } catch { /* Ignore selectors unsupported by this browser. */ }
    }
    for (const [el,previous] of hidden) {
      if (!match.has(el)) reveal(el, previous);
      // A single-page app can reuse a node and replace its inline style.
      // Re-evaluate it without losing the new style or charging a second hit.
      else if (el.style.display !== 'none' || el.style.getPropertyPriority('display') !== 'important') {
        hidden.delete(el);
      }
    }
    for (const el of match) {
      if (hidden.has(el) || !el.checkVisibility({checkVisibilityCSS:true, checkOpacity:true}) ||
          !el.getClientRects().length) continue;
      hidden.set(el,[el.style.display,el.style.getPropertyPriority('display')]);
      el.style.setProperty('display','none','important');
      if (!counted.has(el) && getComputedStyle(el).display === 'none') {
        counted.add(el);
        pending++;
        if (pending >= 100000) report();
      }
    }
    if (pending && !reportTimer) reportTimer = setTimeout(report,1000);
  }
  function schedule() {
    if (alive && !scanTimer) scanTimer = setTimeout(scan,400);
  }
  const observer = new MutationObserver(schedule);
  function setRules(list) {
    if (!alive || !Array.isArray(list)) return;
    observer.disconnect();
    clearTimeout(scanTimer);
    selectors = [...new Set(list)];
    scan();
    if (selectors.length) observer.observe(document, {subtree:true, childList:true, attributes:true});
  }
  function listener(m) {
    if (m.type === 'stop') cleanup();
    if (m.type === 'rules') setRules(m.selectors);
  }
  function cleanup() {
    alive = false;
    clearTimeout(scanTimer);
    clearTimeout(reportTimer);
    observer.disconnect();
    for (const [el,previous] of hidden) reveal(el,previous);
    chrome.runtime.onMessage.removeListener(listener);
    removeEventListener('pagehide',report);
  }
  globalThis.adshieldCleanup = cleanup;
  addEventListener('pagehide',report);
  chrome.runtime.onMessage.addListener(listener);
  chrome.runtime.sendMessage({type:'load'}).then(setRules).catch(cleanup);
})();
