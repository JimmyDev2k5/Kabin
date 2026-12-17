// Exercise the actual QA DOM in an isolated, headless Chrome profile. Only
// chrome.runtime messaging is stubbed. No installed extension or real login.
import test from 'node:test';
import assert from 'node:assert/strict';
import {spawn} from 'node:child_process';
import {createServer} from 'node:http';
import {once} from 'node:events';
import {mkdtemp,readFile,rm} from 'node:fs/promises';
import {tmpdir} from 'node:os';
import {join} from 'node:path';

const binary = process.env.KABIN_TEST_CHROME;
test('QA approvals, duplicate sends and search field identity', {skip:!binary, timeout:20000}, async t=>{
  const profile = await mkdtemp(join(tmpdir(),'kabin-test-'));
  const html = await readFile(new URL('computer-use.html',import.meta.url),'utf8');
  const receiver = await readFile(new URL('../computer-page.js',import.meta.url),'utf8');
  let sends=0;
  const server=createServer((req,res)=>{
    if(req.method==='POST'&&req.url.startsWith('/send?id=')){sends++;res.end('accepted');return;}
    if(req.url!=='/'){res.writeHead(404).end();return;}
    const harness=`<script>
      const chrome={runtime:{id:'test',onMessage:{addListener(fn){window.listener=fn;}}}};
      window.kabinBinding='fixture';
      ${receiver}
      // A second isolated listener uses a synthetic HTTPS origin and real DOM.
      let searchListener;
      delete window.kabinSelection;
      ((location,chrome)=>{ ${receiver} })(new URL('https://example.org/'),{
        runtime:{id:'test',onMessage:{addListener(fn){searchListener=fn;}}}
      });
      const search = (verb,text) => {
        let ok=false;
        searchListener({type:'kabin_search',verb,text,binding:'fixture',url:'https://example.org/'},
          {id:'test'},v=>{ok=v?.ok===true;});
        return ok;
      };
      function searchTrial() {
        const field=document.createElement('input');
        field.type='search';
        document.body.prepend(field);
        // The fixture starts with a password field, so admission must fail.
        if(search('inspect'))return false;
        document.querySelector('form').remove();
        if(!search('inspect'))return false;
        field.name='changed';
        if(search('focus'))return false;
        if(!search('inspect')||!search('focus'))return false;
        field.value='manual';
        if(search('fill','wrong'))return false;
        field.value='';
        let clicks=0,inputs=0;
        field.onclick=()=>clicks++;
        field.oninput=()=>inputs++;
        return search('inspect')&&search('focus')&&search('fill','Việt Nam')&&
          field.value==='Việt Nam'&&clicks===1&&inputs===1&&!search('fill','again');
      }
      const step=verb=>new Promise(resolve=>{
        const async=listener({type:'kabin_qa',verb,binding:'fixture',url:location.href},{id:'test'},v=>resolve(v?.text));
        if(!async)resolve(null);
      });
      window.onload=async()=>{
        const list=await step('read'), draft=await step('draft');
        const team=document.querySelector('h2');
        const original=team.textContent;
        team.textContent='Changed';
        const blocked=await step('send');
        team.textContent=original;
        const sent=await step('send'), again=await step('send');
        if(searchTrial()&&list?.includes('KB-03')&&list===draft&&!blocked&&sent==='accepted'&&!again)document.body.dataset.ok='pass';
      };
      </script>`;
    res.setHeader('Content-Type','text/html; charset=utf-8');
    res.end(html.replace('</html>',harness+'</html>'));
  });
  server.listen(0,'127.0.0.1');
  await once(server,'listening');
  const child=spawn(binary,['--headless','--disable-background-networking','--no-first-run','--disable-sync',
    '--user-data-dir='+profile,'--virtual-time-budget=8500','--dump-dom','http://127.0.0.1:'+server.address().port+'/']);
  t.after(async()=>{
    if(child.exitCode===null)child.kill();
    server.close();
    await rm(profile,{force:true,recursive:true,maxRetries:3});
  });
  child.stderr.resume();
  let output='';
  child.stdout.on('data',buf=>{output+=buf;});
  const [code]=await once(child,'close');
  assert.equal(code,0);
  assert.equal(sends,1);
  assert.match(output,/<body[^>]*data-ok="pass"/);
});
