// standby_browsing_probe.cjs
// Actual Chromium against the disposable ordinary app/standby fixture only.
// Network interception confines every browser request to that loopback origin.
process.umask(0o077);
const fs = require('node:fs');
const path = require('node:path');
const { chromium } = require('playwright');
const fixture = JSON.parse(fs.readFileSync(process.argv[2], 'utf8'));
if (new URL(fixture.url).hostname !== '127.0.0.1' || new URL(fixture.url).protocol !== 'http:') throw Error('disposable loopback origin required');
const output = process.env.FILTEREST_TEST_BROWSER_OUTPUT;
if (!output || !path.isAbsolute(output)) throw Error('private absolute output required');
fs.mkdirSync(output, {recursive:false, mode:0o700});
const report = {kind:'synthetic-physical-standby-browser', sourceSchema:fixture.schema, checks:[], unexpected503:[], errors:[], expectedFingerprintRefusals:0, blockedExternal:0};
const check = (name, value) => { report.checks.push({name, passed:!!value}); if(!value) throw Error(name); };
const checkVisibleBanner = async (page, label) => {
 const geometry = await page.locator('.maintenance-browsing-banner').evaluate(banner => {
  const r=banner.getBoundingClientRect();const hit=document.elementFromPoint(r.left+r.width/2,r.top+r.height/2);
  const overlap=Array.from(document.querySelectorAll('button,input,select,a[href]')).filter(el=>{
   if(banner.contains(el)||!el.checkVisibility({checkVisibilityCSS:true,checkOpacity:true}))return false;
   const b=el.getBoundingClientRect();return b.width>0&&b.height>0&&b.right>0&&b.left<innerWidth&&b.top<r.bottom&&b.bottom>r.top;
  }).length;
  return {top:r.top,bottom:r.bottom,height:r.height,viewport:innerHeight,hit:banner===hit||banner.contains(hit),overlap};
 });
 check(label+' notice in viewport',geometry.top>=0&&geometry.height>0&&geometry.bottom<=geometry.viewport&&geometry.hit);
 check(label+' notice does not cover controls',geometry.overlap===0);
};
const save = () => fs.writeFileSync(path.join(output,'proof.json'), JSON.stringify(report,null,2), {mode:0o600});
(async()=> {
 const browser = await chromium.launch({...(process.env.FILTEREST_TEST_CHROMIUM_PATH ? {executablePath:process.env.FILTEREST_TEST_CHROMIUM_PATH} : {}),headless:true, args:['--no-sandbox']});
 report.chromium = browser.version();
 let currentPage;
 try {
  for (const role of ['Basic','Admin','Guest']) {
   const context = await browser.newContext({locale:'en-US', viewport:{width:1360,height:950}});
   await context.route('**/*', route => {
    if(new URL(route.request().url()).origin === fixture.url) return route.continue();
    report.blockedExternal++; return route.abort();
   });
   await context.addCookies((fixture[role]||[]).map(c=>({name:c.Name,value:c.Value,url:fixture.url,httpOnly:!!c.HttpOnly,sameSite:'Lax',secure:false})));
   const page = await context.newPage(); currentPage = page;
   page.on('pageerror', e=>report.errors.push({role,message:e.message}));
   page.on('response', r=>{if(r.status()===503&&new URL(r.url()).pathname==='/api/check-fingerprint'){report.expectedFingerprintRefusals++;return;} if(r.status()===503&&!new URL(r.url()).pathname.match(/^\/(login|api\/(update-row|update-profile|logout|login))$/)) report.unexpected503.push({role,path:new URL(r.url()).pathname});});
   const response = await page.goto(fixture.url+'/palvelukatalogi', {waitUntil:'networkidle'});
   check(role+' direct dataset HTTP',response.status()===200);
   check(role+' mode header',response.headers()['x-filterest-browsing-mode']==='standby-'+fixture.schema);
   await page.locator('.maintenance-browsing-banner').waitFor({state:'visible',timeout:15000});
   await checkVisibleBanner(page,role+' dataset');
   check(role+' English notice',(await page.locator('.maintenance-browsing-banner').innerText()).includes('Saving is temporarily unavailable'));
   await page.locator('[data-testid="card-item"]').first().waitFor({state:'visible',timeout:20000});
   check(role+' rendered cards',await page.locator('[data-testid="card-item"]').count()>0);
   await page.screenshot({path:path.join(output,role.toLowerCase()+'-dataset.png')});
   const search = page.locator('input[data-testid^="dataset-search-input"]:visible').first();
   await search.waitFor({state:'visible',timeout:10000});
   const searchID = await search.getAttribute('data-testid');
   const submit = page.locator('[data-testid="'+searchID.replace('input','submit')+'"]:visible').first();
   await search.fill('palvelu'); await submit.click();
   await page.waitForFunction(()=>new URL(location.href).searchParams.get('search')==='palvelu');
   check(role+' search navigation',new URL(page.url()).searchParams.get('search')==='palvelu');
   await search.fill(''); await submit.click();
   await page.locator('[data-testid="card-item"]').first().waitFor({state:'visible',timeout:10000});
   const card = page.locator('[data-testid="card-item"]').first();
   await card.locator('[data-testid="card-item-header"]').first().click();
   await page.waitForTimeout(500);
   check(role+' article click route',new URL(page.url()).pathname.startsWith('/palvelukatalogi/'));
   const articlePath = new URL(page.url()).pathname;
   check(role+' article refresh HTTP',(await page.reload({waitUntil:'networkidle'})).status()===200);
   check(role+' article refresh route',new URL(page.url()).pathname===articlePath);
   await checkVisibleBanner(page,role+' article refresh');
   await page.mouse.move(600,600); await page.mouse.wheel(0,500); await page.waitForTimeout(100);
   await checkVisibleBanner(page,role+' article scroll');
   await page.screenshot({path:path.join(output,role.toLowerCase()+'-article.png')});
   const csrf = await page.evaluate(async()=>{const r=await fetch('/api/csrf-token');return {status:r.status,body:await r.json()};});
   const rss = await page.evaluate(async()=>{const r=await fetch('/rss.xml'); return {status:r.status,type:r.headers.get('content-type')};});
   check(role+' RSS read',rss.status===200);
   check(role+' CSRF read',csrf.status===200 && !!csrf.body.csrf_token);
   const rights = await page.evaluate(async token=>{const r=await fetch('/api/check-table-rights',{method:'POST',headers:{'Content-Type':'application/json','X-CSRF-Token':token},body:JSON.stringify({dataset:'palvelukatalogi',routes:['/api/get-results']})});return {status:r.status};},csrf.body.csrf_token);
   check(role+' structured POST read',rights.status===200);
   const write = await page.evaluate(async()=>{const r=await fetch('/api/update-row',{method:'POST',headers:{'Content-Type':'application/json'},body:'{}'});return {status:r.status,body:await r.json()};});
   check(role+' write refusal',write.status===503 && write.body.error_lang_key==='maintenance_read_only_notice');
   if (role === 'Basic') {
    await page.goto(fixture.url+'/palvelukatalogi',{waitUntil:'networkidle'});
    await page.locator('#showMenuButton:visible, [data-testid="shared-topbar-menu-button"]:visible').first().click();
    await page.getByTestId('navbar-auth-user').click();
    const website=page.locator('#edit_website');await website.waitFor({state:'visible',timeout:10000});
    const original=await website.inputValue();const draft='https://draft.example.invalid';
    await website.fill(draft);
    const saveButton=page.locator('#user_profile_form [type=submit]');
    const [saved]=await Promise.all([page.waitForResponse(r=>new URL(r.url()).pathname==='/api/update-profile'&&r.request().method()==='POST'),saveButton.click()]);
    check('ordinary profile save refused',saved.status()===503);
    await page.waitForFunction(()=>!document.querySelector('#user_profile_form [type=submit]').disabled);
    check('profile draft retained',await website.inputValue()===draft);
    await page.locator('[data-lang-key="maintenance_read_only_notice"]').first().waitFor({state:'visible'});
    check('profile refusal translated',!(await page.locator('body').innerText()).includes('Service temporarily unavailable for route'));
    const record=await page.evaluate(async()=>{const r=await fetch('/api/user-profile');return r.json();});
    check('profile data unchanged',(record.website||'')===original);
    await page.screenshot({path:path.join(output,'basic-preserved-draft.png')});
   }
   check(role+' login HTML refusal',(await page.goto(fixture.url+'/login',{waitUntil:'domcontentloaded'})).status()===503);
   check(role+' login visible notice',(await page.locator('main[role="status"]').innerText()).includes('Please try again shortly'));
   await page.goto(fixture.url+'/palvelukatalogi?lang=fi',{waitUntil:'networkidle'});
   check(role+' Finnish notice',(await page.locator('.maintenance-browsing-banner').innerText()).includes('Tallennus on tilapäisesti pois käytöstä'));
   await context.close();
  }
  check('no unexpected 503',report.unexpected503.length===0);
  check('no browser exceptions',report.errors.length===0);
  report.passed=true;
 } catch(e) {report.passed=false;report.failure=e.message; if(currentPage&&!currentPage.isClosed()){await currentPage.screenshot({path:path.join(output,"failure.png")}).catch(()=>{});report.failureLayout=await currentPage.evaluate(()=>({scrollX,scrollY,banner:document.querySelector('.maintenance-browsing-banner')?.getBoundingClientRect().toJSON(),rootOverflow:getComputedStyle(document.documentElement).overflow,bodyOverflow:getComputedStyle(document.body).overflow})).catch(()=>null);report.visibleText=(await currentPage.locator("body").innerText().catch(()=>"")).slice(0,4000);} throw e;}
 finally {save();await browser.close();}
 console.log(JSON.stringify({passed:report.passed,checks:report.checks.length,blockedExternal:report.blockedExternal}));
})().catch(e=>{console.error(e.message);process.exitCode=1;});
