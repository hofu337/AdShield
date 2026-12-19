// Test fixture for an empty, offline browser document. The real content script
// runs against browser DOM APIs. This harness replaces Chrome IPC only.
async (contentScript) => {
  const sleep = ms => new Promise(resolve => setTimeout(resolve, ms));
  const hits = [];
  let listener;
  const channel = {
    onMessage: {
      addListener: f => { listener = f; },
      removeListener: f => { if (listener === f) listener = undefined; }
    },
    async sendMessage(message) {
      if (message.type === 'load') return ['.ad'];
      if (message.type === 'hit') hits.push(message.count);
    }
  };
  const assert = (v, why) => { if (!v) throw new Error(why); };
  const visible = id => !!document.getElementById(id).getClientRects().length;
  if (document.URL !== 'about:blank' || document.body.childNodes.length) {
    throw new Error('Requires a fresh about:blank page');
  }
  document.body.innerHTML = '<div id="banner" style="display:inline-block" class="ad">banner</div>' +
    '<div id="checkout" class="ad"><form><input></form></div>' +
    '<main id="article" class="ad">body</main><div id="player" class="ad"><video></video></div>';
  new Function('chrome', contentScript)({runtime:channel});
  await sleep(100);
  assert(!visible('banner'), 'visible banner');
  assert(['checkout','article','player'].every(visible), 'legitimate content hidden');
  document.body.insertAdjacentHTML('beforeend', '<div id="later" class="ad">dynamic</div>');
  await sleep(1800);
  assert(!visible('later'), 'dynamic banner');
  const later = document.getElementById('later');
  later.style.display = 'flex';
  await sleep(900);
  assert(!visible('later'), 'reused banner was displayed again');
  later.innerHTML = '<form><input></form>';
  await sleep(900);
  assert(visible('later') && later.style.display === 'flex', 'reused payment form hidden');
  later.textContent = 'banner';
  await sleep(900);
  assert(!visible('later'), 'ad returned after checkout');
  listener({type:'rules', selectors:[]});
  assert(visible('later') && document.getElementById('banner').style.display === 'inline-block', 'style restore');
  listener({type:'rules', selectors:['.ad']});
  await sleep(1200);
  assert(!visible('later') && hits.reduce((n,h) => n+h,0) === 2, 'repeated reporting');
  listener({type:'stop'});
  assert(!listener && ['banner','later','checkout','article','player'].every(visible), 'cleanup');
  return 'PASS static and dynamic banners, form, article, video, deduplication, style restoration, stop';
}
