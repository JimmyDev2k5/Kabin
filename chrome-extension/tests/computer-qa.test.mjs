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
test('DOM labels, shadow roots, ambiguous and stale fields', {skip:!binary, timeout:20000}, async t=>{
  const profile = await mkdtemp(join(tmpdir(),'kabin-test-'));
  const html = await readFile(new URL('computer-use.html',import.meta.url),'utf8');
  const page = await readFile(new URL('../page.js',import.meta.url),'utf8');
  const receiver = await readFile(new URL('../computer-page.js',import.meta.url),'utf8');
  let sends=0;
  const server=createServer((req,res)=>{
    if(req.method==='POST'&&req.url.startsWith('/send?id=')){sends++;res.end('accepted');return;}
    if(req.url!=='/'){res.writeHead(404).end();return;}
    const harness=`<script>
      const chrome={runtime:{id:'test',onMessage:{addListener(fn){window.listener=fn;}}}};
      window.kabinBinding='fixture';
      ${page}
      ${receiver}
      // A second isolated listener uses a synthetic HTTPS origin and real DOM.
      let searchListener;
      delete window.kabinSelection;
      ((location,chrome)=>{ ${receiver} })(new URL('https://example.org/'),{
        runtime:{id:'test',onMessage:{addListener(fn){searchListener=fn;}}}
      });
      const search = (verb,text) => {
        let ok=false;
        searchListener({type:'kabin_dom',verb,text,binding:'fixture',url:'https://example.org/'},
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
      function domTrial() {
        const probe = (verb,label,text) => {
          let result;
          searchListener({type:'kabin_dom',verb,label,text,binding:'fixture',url:'https://example.org/'},
            {id:'test'},v=>{result=v;});
          return result;
        };
        const inspect = label => probe('inspect',label)?.ok;
        const fill = text => probe('fill',undefined,text)?.ok;
        const fixture = html => { document.body.innerHTML = html; };
        fixture('<h2>Trang thử</h2><label>Ghi chú<textarea></textarea></label><button>Lưu lại</button>' +
          '<input type=text aria-label="Khác" value="PRIVATE"><input placeholder="Mã xác minh">' +
          '<input aria-label="Ẩn" hidden><input readonly aria-label="Chỉ đọc">');
        const list = probe('list')?.controls;
        if (!list || list.length!==4 || JSON.stringify(list).includes('PRIVATE') ||
            list[1].label!=='Ghi chú' || list[2].role!=='button' || inspect('Mã xác minh') ||
            inspect('Chỉ đọc') || inspect('Khác')) return 'list';
        if (!inspect('ghi chú') || !search('focus') || !fill('Thử nghiệm') ||
            document.querySelector('textarea').value!=='Thử nghiệm') return 'textarea';
        fixture('<span id="a">Chủ đề</span><input aria-labelledby="a">');
        if (!inspect('Chủ đề')) return 'aria';
        document.querySelector('span').textContent='Đã thay đổi';
        if (search('focus')) return 'label changed';
        fixture('<input placeholder="Tiêu đề">');
        if (!inspect('Tiêu đề')) return 'placeholder';
        const input=document.querySelector('input');
        input.replaceWith(input.cloneNode());
        if (search('focus')) return 'replaced';
        if (!inspect('Tiêu đề') || !search('focus')) return 'before duplicate';
        document.body.append(input);
        if (fill('wrong') || inspect('Tiêu đề') || input.value) return 'duplicate';
        fixture('<div role="textbox" aria-label="Bản nháp" style="height:40px" contenteditable="true"><br></div>');
        if (!inspect('Bản nháp') || !search('focus') || !fill('<b>Chào</b>') ||
            document.querySelector('b') || document.querySelector('div').textContent!=='<b>Chào</b>') return 'editable';
        fixture('<div></div>');
        const shadow=document.querySelector('div').attachShadow({mode:'open'});
        shadow.innerHTML='<input role="searchbox" aria-label="Products">';
        if (!inspect() || !search('focus') || !fill('test') || shadow.querySelector('input').value!=='test') return 'shadow';
        shadow.innerHTML='<input type="password">';
        document.body.insertAdjacentHTML('afterbegin','<input aria-label="X">');
        if (inspect('X') || probe('list')) return 'shadow password';
        fixture('<input placeholder="Tìm kiếm sản phẩm">');
        if (!inspect() || !search('focus')) return 'semantic search';
        document.querySelector('input').readOnly=true;
        if (fill('wrong')) return 'readonly';
        const ui = (verb,index,revision,text) => {
          let result;
          searchListener({type:'kabin_ui',verb,index,revision,text,binding:'fixture',url:'https://example.org/'},
            {id:'test'},v=>result=v);
          return result;
        };
        const observe = revision => ui('observe',undefined,revision)?.controls;
        fixture('<button>New note</button><input aria-label="Private note" value="PRIVATE">');
        let clicks=0;
        document.querySelector('button').onclick=()=>{
          clicks++;
          fixture('<input aria-label="Title"><button>Back</button>');
        };
        const first=observe('a');
        if(first?.[0].action!=='click'||first[1].action||JSON.stringify(first).includes('PRIVATE')) return 'ai-list';
        if(!ui('click',0,'a')?.ok || clicks!==1 || ui('click',0,'a')) return 'ai-click';
        if(observe('b')?.[0].action!=='fill' || !ui('fill',0,'b','Hà Nội')?.ok) return 'ai-fill';
        const after=observe('c');
        if(after[0].state!=='filled' || after[0].action || JSON.stringify(after).includes('Hà Nội')) return 'ai-verify';
        const button=document.querySelector('button');
        button.replaceWith(button.cloneNode(true));
        if(ui('click',1,'c')) return 'ai-replaced';
        fixture('<label><input type="checkbox">Dark mode</label>');
        if(observe('d')?.[0].state!=='off'|| !ui('click',0,'d')?.ok || observe('e')?.[0].state!=='on') return 'ai-checkbox';
        fixture('<input aria-label="Title">');
        document.querySelector('input').oninput=e=>{e.target.value='reset';};
        if(!observe('f') || ui('fill',0,'f','Test')?.ok) return 'ai-rejected';
        fixture('<form><input type="search" aria-label="Search"><input type="submit" value="Google Search"></form>');
        let submissions=0;
        document.querySelector('form').onsubmit=e=>{e.preventDefault();submissions++;};
        const searchControls=observe('g');
        if(searchControls?.[1]?.role!=='button'|| !searchControls[1].confirm ||
           searchControls[1].label!=='Google Search'||searchControls[1].action!=='click') return 'search-button';
        if(!ui('fill',0,'g','Hà Nội')?.ok || submissions) return 'search-input';
        if(JSON.stringify(observe('h')).includes('Hà Nội') || !ui('click',1,'h')?.ok ||
           submissions!==1 || ui('click',1,'h')) return 'search-submit';
        return 'pass';
      }
      window.onload=()=>{
        if(searchTrial())document.body.dataset.ok=domTrial();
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
  assert.equal(sends,0);
  assert.match(output,/<body[^>]*data-ok="pass"/);
});
