import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import { runInNewContext } from 'node:vm';
import { webcrypto } from 'node:crypto';

const workerSource = await readFile(new URL('../desktop-bridge.js',import.meta.url),'utf8');
function workerHarness() {
  const calls = [];
  const hook = { addListener() {} };
  const port = { onMessage:hook, onDisconnect:hook, postMessage(m){ calls.push(m); } };
  const tab = { id:1, windowId:2, status:'complete', active:true, url:'https://example.org/' };
  const chrome = {
    runtime:{ onMessage:hook, onInstalled:hook, onStartup:hook, connectNative:()=>port,
      getManifest:()=>({version:'0.10.0'}) },
    permissions:{ onAdded:hook, onRemoved:hook, contains:async()=>true },
    windows:{ get:async()=>({focused:true}) },
    storage:{ local:{get:async()=>({showCursor:false})} },
    tabs:{ onUpdated:hook, onRemoved:hook, get:async()=>tab, query:async()=>[tab],
      sendMessage:async(id,m,target)=>{
        calls.push({m,target});
        if (m.type === 'kabin_status') return { binding:m.binding,challenge:m.challenge };
        if (m.type === 'kabin_selection') return { text:'synthetic' };
      } },
    scripting:{ executeScript:async opts=>{
      calls.push(opts);
      return [{frameId:0,documentId:'doc',result:opts.args?.[0]}];
    } },
  };
  const api = runInNewContext(workerSource.replace(/^import .*$/m,'') + '\n({guarded,worker})',
    {chrome,URL,crypto:webcrypto});
  let n = 0;
  const send = (command, extra={})=>api.guarded({
    command,worker:api.worker,taskId:'task',grant:String(++n),binding:'page',url:tab.url,...extra,
  });
  return {calls,chrome,send,tab};
}
test('first binding is inert and reads never inject or repair', async()=>{
  const {calls,send,tab} = workerHarness();
  assert.equal(calls[0].protocolMajor,2);
  assert.equal((await send('mixed_bind')).settled,true);
  assert.equal((await send('mixed_install')).status,'ready');
  const r=await send('mixed_read');
  assert.equal(r.message,'synthetic');
  tab.active=false;
  assert.equal((await send('mixed_read')).status,'error');
  assert.equal(calls.filter(x=>x.files || x.func).length,2);
  assert.equal(calls.filter(x=>x.m?.type==='kabin_selection').length,1);
});
test('a grant loss before binding causes no injection',async()=>{
  const {send,calls,chrome}=workerHarness();
  chrome.permissions.contains=async()=>false;
  const result=await send('mixed_bind');
  assert.equal(result.status,'error');
  assert.equal(result.settled,true);
  assert.equal(calls.length,1);
});
test('a missing first reply cannot be repaired with a new injection',async()=>{
  const {send,chrome,calls}=workerHarness();
  chrome.tabs.sendMessage=async()=>undefined;
  assert.equal((await send('mixed_bind')).settled,false);
  const recovery=await send('revoke',{grant:'1',challenge:'challenge'});
  assert.equal(recovery.settled,false);
  assert.equal(calls.filter(x=>x.func).length,1);
});
test('revocation during permission check stops before dispatch',async()=>{
  const {send,calls,chrome}=workerHarness();
  let release;
  chrome.permissions.contains=()=>new Promise(r=>{release=r;});
  const bind=send('mixed_bind');
  const revoke=send('revoke',{grant:'1',challenge:'test'});
  release(true);
  assert.equal((await bind).status,'error');
  assert.equal((await revoke).settled,true);
  assert.equal(calls.length,1);
});

test('retired QA commands cannot send even to an old fixture', async()=>{
  const {send,calls,tab}=workerHarness();
  tab.url='http://127.0.0.1:43210/';
  await send('mixed_bind');
  await send('mixed_install');
  for (const cmd of ['mixed_qa_read','mixed_qa_draft','mixed_qa_send']) assert.equal((await send(cmd)).status,'error');
  assert.equal(calls.filter(x=>x.m?.type==='kabin_qa').length,0);
});

test('DOM list and named fields stay bound to the document and consume each grant once',async()=>{
  const {chrome,send}=workerHarness();
  const seen=[];
  const original=chrome.tabs.sendMessage;
  chrome.tabs.sendMessage=async(id,m,target)=>{
    if(m.type!=='kabin_dom') return original(id,m,target);
    assert.equal(target.documentId,'doc');
    seen.push([m.verb,m.label,m.text]);
    return {ok:true, controls:[{role:'textbox',label:'Ghi chú'}]};
  };
  await send('mixed_bind');
  await send('mixed_install');
  const result=await send('mixed_dom_list');
  assert.deepEqual(JSON.parse(result.message),[{role:'textbox',label:'Ghi chú'}]);
  assert.equal((await send('mixed_dom_focus')).status,'error');
  await send('mixed_bind',{binding:'second'});
  const step=(verb,extra)=>send('mixed_dom_'+verb,{binding:'second',...extra});
  assert.equal((await step('inspect',{label:'Ghi chú',prompt:'too soon'})).status,'error');
  assert.equal((await step('inspect',{label:'Ghi chú'})).status,'ready');
  assert.equal((await step('fill',{prompt:'too soon'})).status,'error');
  assert.equal((await step('focus',{label:'changed'})).status,'error');
  assert.equal((await step('focus')).status,'ready');
  assert.equal((await step('fill',{prompt:'Hello'})).status,'ready');
  assert.equal((await step('fill',{prompt:'again'})).status,'error');
  assert.deepEqual(seen,[['list',undefined,undefined],['inspect','Ghi chú',undefined],
    ['focus',undefined,undefined],['fill',undefined,'Hello']]);
});

test('interactive grants pin the active HTTPS tab, origin and observation',async()=>{
  const {send,chrome,tab}=workerHarness();
  const calls=[];
  const original=chrome.tabs.sendMessage;
  chrome.tabs.sendMessage=async(id,m,target)=>{
    if(m.type!=='kabin_ui')return original(id,m,target);
    calls.push(m.verb);
    return {ok:true,controls:[{role:'button',label:'New',action:'click'}]};
  };
  const step=(verb,extra={})=>send('mixed_ui_'+verb,{url:undefined,challenge:'snapshot',...extra});
  tab.url='https://example.org/notes?query=private';
  assert.equal((await step('bind')).message,'https://example.org');
  assert.equal((await step('click',{label:'0'})).status,'error');
  assert.equal((await step('observe')).status,'ready');
  assert.equal((await step('click',{label:'0',challenge:'stale'})).status,'error');
  assert.equal((await step('click',{label:'0'})).status,'ready');
  assert.equal((await step('click',{label:'0'})).status,'error');
  tab.url='https://example.org/new';
  assert.equal((await step('observe',{challenge:'updated'})).status,'ready');
  tab.url='https://another.example/';
  assert.equal((await step('observe')).status,'error');
  tab.url='https://example.org/new';
  chrome.permissions.contains=async()=>false;
  assert.equal((await step('fill',{challenge:'updated',label:'0',prompt:'X'})).status,'error');
  assert.deepEqual(calls,['observe','click','observe']);
});
