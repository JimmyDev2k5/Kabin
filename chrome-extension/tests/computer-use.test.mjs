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

test('QA fixture pins the document and consumes send before waiting for its reply',async()=>{
  const {send,chrome,tab}=workerHarness();
  tab.url='http://127.0.0.1:43210/';
  const pending=[];
  const original=chrome.tabs.sendMessage;
  chrome.tabs.sendMessage=async(id,m,target)=>{
    if(m.type!=='kabin_qa')return original(id,m,target);
    assert.equal(target.documentId,'doc');
    if(m.verb==='send')return new Promise(resolve=>pending.push(resolve));
    return {text:'sample'};
  };
  for(const command of ['mixed_bind','mixed_install','mixed_qa_read','mixed_qa_draft']){
    assert.equal((await send(command)).status,'ready');
  }
  const delivery=send('mixed_qa_send');
  await new Promise(resolve=>setImmediate(resolve));
  assert.equal(pending.length,1);
  const stop=send('revoke',{grant:'5',challenge:'abc'});
  assert.equal((await send('mixed_qa_send')).status,'error');
  pending[0]({text:'accepted'});
  assert.equal((await delivery).status,'error');
  assert.equal((await stop).settled,true);
  assert.equal((await send('mixed_qa_send')).status,'error');
  assert.equal(pending.length,1);
});
test('QA refuses a non-fixture origin and never forwards the action',async()=>{
  const {send,calls}=workerHarness();
  await send('mixed_bind');
  await send('mixed_install');
  assert.equal((await send('mixed_qa_read')).status,'error');
  assert.equal(calls.filter(x=>x.m?.type==='kabin_qa').length,0);
});
