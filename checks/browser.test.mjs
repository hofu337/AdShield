import test from 'node:test';
import assert from 'node:assert/strict';
import {compile,connection} from '../extension/policy.mjs';

const host = 'https://192.168.1.1:8088';
const website = 'www.example.org';
const settings = connection(host,website);
const parse = (selectors,patterns) => compile({selectors,patterns},settings.hosts,settings.server);

test('exact hosts only, implicit ports and duplicate sites canonicalized', () => {
  assert.deepEqual(connection('http://10.1.2.3:8088/', 'A.example.org\na.example.org').origins,
                   ['http://10.1.2.3/*','https://a.example.org/*']);
  for (const ip of ['172.16.0.1','172.31.255.253','127.0.0.1','192.168.12.1']) {
    assert.equal(connection('http://'+ip,website).server,'http://'+ip);
  }
});
test('refuse external destinations and URL tricks', () => {
  for (const url of ['https://example.org','http://172.32.0.1','https://192.168.0.1@example.org',
                    'https://192.168.0.1/path','file://127.0.0.1','http://10.0.0.1?token=bad',
                    'http://192.168.1.1.bad.local','https://127.0.0.1:65536']) {
    assert.throws(() => connection(url,website));
  }
});
test('website access is scoped to named HTTPS origins', () => {
  for (const site of ['*','*.example.org','localhost','a.internal','192.168.1.1','bad.org/abc',
      'abc@def.org','a..b.org','-a.example.org']) assert.throws(() => connection(host,site));
});
test('deny global selectors and malformed rule classes', () => {
  for (const bad of ['*','html','body','article','*{display:none}', '.ad,body','main:has(.ad)']) {
    assert.throws(() => parse([bad],[]));
  }
  for (const bad of ['*','@@||ads.example.org^','##.ad','* $script','||*']) {
    assert.throws(() => parse([],[bad]));
  }
  assert.throws(() => parse(new Array(1001).fill(0).map((_,i) => '.banner'+i),[]));
});
test('rules are deduplicated, scoped and never block main frames', () => {
  assert.deepEqual(parse(null,null),{selectors:[],rules:[]});
  const {selectors, rules} = parse(['.ad','.ad','[data-ad]'],['/ads.js','/ads.js']);
  assert.equal(selectors.length,2);
  assert.equal(rules.length,1);
  assert.deepEqual(rules[0].condition.initiatorDomains,[website]);
  assert.ok(!rules[0].condition.resourceTypes.includes('main_frame'));
  assert.ok(rules[0].condition.excludedRequestDomains.includes('192.168.1.1'));
});
