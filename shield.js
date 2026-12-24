// All text received from the network must be escaped. No remote content is embedded in the panel.
const journal=[],lastChecks=new Map();
let previousSuite=null,currentSuite=null,shieldReport=null,shieldRunning=false,shieldTicket=0,shieldSince=Date.now(),siteDraft='',primaryDraft=null,backupDraft=null;
const provider=()=>state.Settings.Shield?.Provider||'Quad9';
const uiInput=(id,label,value,placeholder='')=>'<label class="line" style="align-items:start;flex-direction:column;gap:5px"><small>'+label+'</small><input id="'+id+'" style="width:100%;box-sizing:border-box" maxlength="4096" value="'+esc(value)+'" placeholder="'+esc(placeholder)+'"></label>';
const act=(ru,en,id)=>btn(t(ru,en),'shield-'+id);
const mark=(r,want=0)=>r.Code===0&&(want?r.HTTP===want:r.HTTP>=100&&r.HTTP<400);
const summaryOf=(r)=>r.Connect===407?t('Требуется авторизация прокси','Proxy authentication required'):r.Code===0?'HTTP '+r.HTTP:([35,51,58,59,60,77,90,91].includes(r.Code)?t('Ошибка TLS: проверь сертификаты и часы','TLS failed: check certificates and clock'):r.Code===28?t('Тайм-аут','Timed out'):r.Code===6?t('DNS: адрес не найден','DNS: address not found'):r.Code===7?t('Не удалось подключиться','Connection failed'):t('Запрос не выполнен','Request failed'))+' ('+r.Code+')';
function addEvent(text){journal.unshift({at:new Date(),text});journal.length=Math.min(30,journal.length)}
function badgeFor(r,want){
 if(!r)return '<span class="diagbadge">—</span>';
 if(mark(r,want))return '<span class="diagbadge good">OK</span>';
 let label=r.Code===6?'DNS':r.Code===7?'TCP':[35,51,58,59,60,77,90,91].includes(r.Code)?'TLS':r.Code===28?t('Тайм-аут','Timeout'):r.HTTP?'HTTP':t('Сбой','Fail');
 return '<span class="diagbadge '+(r.Code===6?'warn':'bad')+'">'+label+'</span>'
}
const shieldTabs=[['net','Сеть','Network'],['options','Защита','Protection'],['form','Свой сайт','My site'],['services','Сервисы','Services']];
function shieldPage(label,content,tab='',tools=''){
 if($('#mask').hidden)lastButton=document.activeElement;
 shieldNavigation=true;modalID++;
 $('#mask').classList.add('full');$('#mask').hidden=false;
 const tabs=tab?'<div class="tabs" role="tablist">'+shieldTabs.map(([a,ru,en])=>'<button role="tab" aria-selected="'+(a===tab)+'" data-do="shield-'+a+'">'+t(ru,en)+'</button>').join('')+'</div>':'';
 const back=tab?'close':'shield-home';
 $('#modal').innerHTML='<div class="shield-head"><button class="back" data-do="'+back+'" aria-label="'+t('Назад','Back')+'">'+icon('back')+'</button>'+title('shield')+'<h2 class="grow" id="mt">'+label+'</h2><span class="shield-tools">'+(tools||btn(t('Готово','Done'),'shield-home'))+'</span></div>'+tabs+'<div class="shield-body">'+content+'<div class="error" role="alert"></div></div><div class="shield-footer"><button data-do="close">'+t('Настройки','Settings')+'</button><span>Arch · '+state.Version+'</span></div>';
 // The footer Settings button uses the actual global settings page rather than a fake indicator.
 const foot=$('.shield-footer button');foot.dataset.do='shield-settings';
 $('#modal .back')?.focus({preventScroll:true});
}
const fixedSites=[['Apple','www.apple.com'],['YouTube','www.youtube.com'],['Discord','discord.com'],['GitHub','github.com']];
const siteGlyph={Apple:'<svg class="siteicon" viewBox="0 0 24 24" fill="currentColor"><path d="M17 12c0-3 2-4 2-4-2-3-5-3-7-1-3-2-7-1-8 2-2 6 3 13 6 13 2 0 2-1 4-1s3 2 5-1c2-2 3-5 3-5s-5-1-5-3ZM12 6c0-3 2-5 5-5-1 3-3 5-5 5Z"/></svg>',YouTube:'<svg class="siteicon" viewBox="0 0 24 24" fill="currentColor"><rect x="2" y="4" width="20" height="16" rx="3"/><path fill="var(--plate)" d="M10 8v8l6-4Z"/></svg>',Discord:'<svg class="siteicon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M3 14v-3a9 9 0 0 1 18 0v3M3 12h4v8H5a2 2 0 0 1-2-2Zm18 0h-4v8h2a2 2 0 0 0 2-2Z"/></svg>',GitHub:'<svg class="siteicon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="m7 6-6 6 6 6m10-12 6 6-6 6M14 2l-4 20"/></svg>'};
function shieldHome(){
 const r=currentSuite;
 let failed=r?.Rows.find(x=>!mark(x.System,x.Target.Expected));
 const top=failed?.Target.Name, dns=failed?.System.Code===6, recovered=failed&&mark(failed.Secure,failed.Target.Expected);
 const summary=shieldRunning?t('Проверяю сеть…','Checking network…'):!r?t('Проверить сеть','Check network'):failed?top+' · '+(dns?'DNS':summaryOf(failed.System)):t('Все сайты отвечают','All sites respond');
 const explanation=!r?t('Flow сравнит обычный DNS и DNS через HTTPS. Настройки системы не меняются.','Flow compares normal DNS and DNS over HTTPS. System settings stay unchanged.'):failed&&dns&&recovered?t('Arch не нашёл адрес, а через '+failed.Provider+' сайт ответил. Проверь вкладку «Защита» и DNS в VPN.','Arch could not resolve the address, but '+failed.Provider+' worked. Check Protection and VPN DNS.'):failed?t('Проверь этап сбоя и сравни результат с другой сетью. Системные настройки не меняются.','Check the failure stage and compare another network. System settings stay unchanged.'):t('Четыре контрольных сайта ответили как ожидалось.','All four control sites responded as expected.');
 const when=r?new Date(r.Time*1000).toLocaleTimeString(lang==='ru'?'ru-RU':'en-GB',{hour:'2-digit',minute:'2-digit',hour12:false}):'';
 const rows=fixedSites.map(([name,host])=>({name,host,entry:r?.Rows.find(x=>x.Target.Name===name)})).sort((a,b)=>Number(!a.entry||mark(a.entry.System,a.entry.Target.Expected))-Number(!b.entry||mark(b.entry.System,b.entry.Target.Expected)));
 const grid='<div class="card diaggrid"><div class="gridrow th"><span>'+t('Сайт','Site')+'</span><span>Arch</span><span>DoH</span><span class="routeval">'+t('Маршрут','Route')+'</span><span></span></div>'+rows.map(({name,entry})=>'<button class="gridrow" data-do="shield-detail" data-id="'+name+'"><span class="sitecell">'+siteGlyph[name]+name+'</span><span>'+badgeFor(entry?.System,entry?.Target.Expected)+'</span><span>'+badgeFor(entry?.Secure,entry?.Target.Expected)+'</span><span class="routeval">—</span><span class="arrow">'+icon('right')+'</span></button>').join('')+'</div>';
 const actions='<div class="actions">'+act('Настроить DNS','DNS settings','options')+(state.Apps.happ?.Running?act('Проверить TUN','Check TUN','tunnels'):'')+'</div><div class="actions">'+btn(icon('pulse')+t('Разбор сети','Network audit'),'shield-audit')+act('Проверить восстановление','Verify recovery','recover-select')+'</div>';
 const tools='<button class="round" data-do="shield-audit" aria-label="'+t('Разбор сети','Network audit')+'">'+icon('pulse')+'</button><button class="round" data-do="shield-history" aria-label="'+t('Журнал','History')+'">'+icon('history')+'</button>'+act(shieldRunning?'Стоп':r?'Повторить':'Проверить',shieldRunning?'Stop':r?'Retry':'Check',shieldRunning?'stop':'suite');
 shieldPage('Flow Shield','<div class="diagnosis"><div class="diagline"><span class="'+(failed?'warn':'good')+'">'+(failed?'▲':r?'●':'○')+'</span><span class="grow">'+esc(summary)+'</span><small>'+esc(when)+'</small></div><p>'+esc(explanation)+'</p></div>'+grid+actions,'net',tools)
}
function shieldAudit(){
 const r=currentSuite, last=previousSuite;
 const content='<p>'+t('Сравнение адресов, этапов проверки и результатов до и после изменений сети.','Compare addresses, stages and results before and after network changes.')+'</p>'+(r?.Interface?'<p class="muted">'+t('Интерфейс IPv4 по умолчанию: ','Default IPv4 interface: ')+esc(r.Interface)+'</p>':'')+'<div class="card">'+fixedSites.map(([name])=>{const now=r?.Rows.find(x=>x.Target.Name===name),prev=last?.Rows.find(x=>x.Target.Name===name);return row(esc(name),'shield-detail',name,now?esc(summaryOf(now.System))+(prev&&prev.System.Address!==now.System.Address?' · '+t('Адрес изменился','Address changed'):''):'')}).join('')+'</div><div class="actions">'+act('Журнал','History','history')+act('Коды и сводки','Codes and status','share')+act('Проверить сеть','Check network','suite')+'</div>';
 shieldPage(t('Разбор сети','Network audit'),content)
}
function detailSite(name){
 const item=currentSuite?.Rows.find(x=>x.Target.Name===name);const fixed=fixedSites.find(x=>x[0]===name);
 if(!fixed)return;
 siteDraft=fixed[1];
 const content=item?'<p>'+t('Обычный DNS','System DNS')+': '+stageView(item.System)+'</p><p>'+esc(item.Provider)+': '+stageView(item.Secure)+'</p>'+(item.IPv6?'<p>IPv6: '+stageView(item.IPv6)+'</p>':'')+'<p class="muted">'+t('Маршрут конкретного запроса не подтверждён автоматически.','The individual request route is not verified automatically.')+'</p>':'<p>'+t('Сначала запусти проверку.','Run a check first.')+'</p>';
 shieldPage(name,content+'<div class="actions">'+act('Проверить восстановление','Verify recovery','recover')+act('Открыть через прокси','Open via proxy','route')+act('Повторить','Retry','suite')+'</div>')
}
function preserve(){
 if($('#shield-site'))siteDraft=$('#shield-site').value;
 if($('#shield-first'))primaryDraft=$('#shield-first').value;
 if($('#shield-backup'))backupDraft=$('#shield-backup').value;
}
const inlineField=(id,label,value,placeholder='')=>'<label class="inlinefield"><small>'+label+'</small><input id="'+id+'" value="'+esc(value)+'" placeholder="'+esc(placeholder)+'" maxlength="4096"></label>';
function shieldForm(){
 shieldPage('Flow Shield','<div class="card">'+inlineField('shield-site',t('Сайт','Site'),siteDraft,'github.com')+'</div><p>'+t('Проверяется только имя сайта. Путь и параметры ссылки не отправляются. Выбранный DNS получает имя сайта.','Only the hostname is checked. Paths and query parameters are discarded. Your selected DNS sees the hostname.')+'</p><div class="actions">'+act('Проверить','Check','site')+act('Подтвердить доступ','Verify recovery','recover')+act('Открыть через прокси','Open via proxy','route')+'</div>','form',act('Готово','Done','home'))
}
function shieldRoute(){
 const p=state.Settings.Shield||{};
 shieldPage(t('Прокси','Proxies'),'<p>'+t('Только для отдельного окна Flow. Основной прокси получит имя сайта. При сетевом сбое Flow попробует резервный, если он указан.','Only for a separate Flow window. The primary proxy receives the hostname. On a network failure Flow tries the optional backup.')+'</p><div class="card">'+inlineField('shield-site',t('Сайт','Site'),siteDraft,'github.com')+inlineField('shield-first',t('Основной','Primary'),primaryDraft??p.Primary??'','https://proxy.example.org:443')+inlineField('shield-backup',t('Резерв','Backup'),backupDraft??p.Backup??'','socks5://127.0.0.1:1080')+'</div><div class="actions">'+act('Открыть сайт','Open site','open')+act('Проверить','Check','proxies')+act('Запомнить','Remember','save')+act('Очистить','Clear','clear')+'</div><p class="muted route-description">'+t('«Проверить» опросит оба прокси. Откроется главная страница по HTTPS. Если оба прокси недоступны, прямого повтора не будет. Поддерживаются HTTPS и локальный SOCKS5 на 127.0.0.1. Адреса сохраняются только по кнопке «Запомнить».','Check tests each proxy separately. The HTTPS homepage opens. If both routes fail, no direct retry occurs. Supports HTTPS and local SOCKS5 on 127.0.0.1. Addresses are saved only with Remember.')+'</p><p class="muted route-description">'+t('Прокси получает имя сайта. Доверяй только известному оператору.','Your proxy receives the hostname. Only use a provider you trust.')+'</p>','',act('Готово','Done','form'));updateRouteButtons()
}
function updateRouteButtons(){
 if(!$('#shield-first'))return;
 const hasPrimary=$('#shield-first').value.trim().length>0,hasSite=$('#shield-site').value.trim().length>0;
 for(const [name,enabled] of [['open',hasPrimary&&hasSite],['proxies',hasPrimary&&hasSite],['save',hasPrimary]]){
   const button=$('#modal [data-do="shield-'+name+'"]');if(button)button.disabled=!enabled;
 }
}
document.addEventListener('input',e=>{if(['shield-site','shield-first','shield-backup'].includes(e.target.id))updateRouteButtons()});
function shieldServices(){
 shieldPage('Flow Shield','<div class="card">'+apps.map(id=>row(names[id],'details',id,status(id,state.Apps[id])[0])).join('')+'</div><div class="actions">'+btn(t('Проверить все','Check all'),'recheck')+'</div><p class="muted">'+t('Сервисы не управляются автоматически.','Services are not managed automatically.')+'</p>','services',act('Готово','Done','home'))
}
function shieldOptions(){
 const s=state.Settings.Shield||{},sel=(x,y)=>x===y?' selected':'';
 shieldPage('Flow Shield','<div class="card"><label class="line">DNS <select id="sh-provider">'+['Quad9','Cloudflare','Google'].map(x=>'<option'+sel(x,provider())+'>'+x+'</option>').join('')+'</select></label><label class="line">'+t('Интервал, мин','Interval, min')+'<select id="sh-interval">'+[0,5,15,30,60].map(n=>'<option value="'+n+'"'+sel(n,s.Minutes||0)+'>'+(n||t('Выкл','Off'))+'</option>').join('')+'</select></label><label class="line">'+t('Пауза в тарифицируемой или неизвестной сети','Pause on metered or unknown networks')+'<input type="checkbox" id="sh-meter" '+(s.UnmeteredOnly?'checked':'')+'></label><label class="line">'+t('Сравнить IPv6 при ручной проверке, если IPv4 не работает','Compare IPv6 on manual checks if IPv4 fails')+'<input type="checkbox" id="sh-ipv6" '+(s.IPv6?'checked':'')+'></label></div><p class="muted">'+t('Расписание действует, пока открыто окно или панель Flow. Запросы идут к четырём сайтам и выбранному DNS.','Scheduling runs while a Flow window or panel remains open. It contacts the four sites and the selected DNS provider.')+'</p><div class="actions">'+act('Сохранить','Save','apply')+act('Назад','Back','home')+'</div>','options',act('Готово','Done','home'))
}
function shieldHistory(){
 let diff='';
 if(previousSuite&&currentSuite){diff=currentSuite.Rows.map(r=>{const old=previousSuite.Rows.find(x=>x.Target.Name===r.Target.Name),oldOK=old&&mark(old.System,old.Target.Expected),newOK=mark(r.System,r.Target.Expected);return '<p>'+esc(r.Target.Name)+': '+(!old?'—':oldOK===newOK?t('без изменения статуса','status unchanged'):newOK?t('теперь отвечает','now responding'):t('появился сбой','new failure'))+((old?.System.Address||'')!==(r.System.Address||'')?' · '+t('адрес изменился','address changed'):'')+'</p>'}).join('')}
 dialog(t('Журнал и сравнение','History and comparison'),'<h3>'+t('Последние две общие проверки','Last two network checks')+'</h3>'+(diff||'<p>'+t('Нужны две общие проверки.','Run two network checks to compare.')+'</p>')+'<h3>'+t('Локальный журнал','Local history')+'</h3>'+journal.map(e=>'<p>'+esc(e.at.toLocaleTimeString())+' · '+esc(e.text)+'</p>').join('')+'<p class="muted">'+t('До 30 событий; журнал исчезает при закрытии.','Up to 30 events, cleared on exit.')+'</p>'+act('Назад','Back','home'))
}
function stageView(r){return [ ['DNS',r.DNS],['TCP',r.TCP],['TLS',r.TLS] ].map(([k,v])=>k+' '+(v>0?Math.round(v*1000)+' ms':'—')).join(' · ')+' · '+esc(summaryOf(r))+(r.Address?' · '+esc(r.Address):'')}
function showShieldReport(){
 if(!shieldReport)return dialog('Flow Shield','<p>'+t('Сначала запусти проверку.','Run a check first.')+'</p>'+act('К проверкам','Checks','home'));
 const rows=[...shieldReport.Rows].sort((a,b)=>Number(mark(a.System,a.Target.Expected))-Number(mark(b.System,b.Target.Expected)));
 dialog('Flow Shield · '+new Date(shieldReport.Time*1000).toLocaleTimeString(),(shieldReport.Interface?'<p>'+t('Интерфейс IPv4 по умолчанию: ','Default IPv4 interface: ')+esc(shieldReport.Interface)+'</p>':'')+rows.map(r=>'<h3>'+esc(r.Target.Name)+' · '+esc(summaryOf(r.System))+'</h3><p>'+t('Обычный DNS','System DNS')+': '+stageView(r.System)+'</p><p>'+esc(r.Provider)+': '+stageView(r.Secure)+'</p>'+(r.IPv6?'<p>IPv6: '+stageView(r.IPv6)+'</p>':'')+'<p class="muted">'+(mark(r.System,r.Target.Expected)?t('Сайт ответил как ожидалось.','The site responded as expected.'):mark(r.Secure,r.Target.Expected)?t('С защищённым DNS запрос прошёл. Это различие, не доказательство подмены.','The encrypted-DNS test worked. This difference does not prove tampering.'):t('Сравни с другой сетью и проверь время системы.','Compare another network and check the system clock.'))+'</p>').join('')+'<div class="actions">'+act('Свой сайт','My site','form')+act('Журнал','History','history')+act('Назад','Back','home')+'</div>')
}
async function shieldRun(kind,background=false){
 if(shieldRunning)return;
 preserve();shieldRunning=true;const seq=++shieldTicket;
 const opts={Provider:provider(),IPv6:!background&&!!state.Settings.Shield?.IPv6,Site:siteDraft,Primary:primaryDraft||'',Backup:backupDraft||''};
 if(!background){if(kind==='suite')shieldHome();else shieldPage('Flow Shield','<p>'+t('Проверяю…','Checking…')+'</p>'+act('Стоп','Stop','stop'))}
 const ticket=modalID;
 try{
  const data=await rpc('shield-'+kind,'',JSON.stringify(opts));
  if(seq!==shieldTicket)return;
  const display=!background&&ticket===modalID;
  if(kind==='suite'||kind==='site'){
   shieldReport=data;
   if(kind==='suite'){previousSuite=currentSuite;currentSuite=data}
   for(const r of data.Rows)lastChecks.set(r.Target.Name,r);
   addEvent(data.Rows.map(r=>r.Target.Name+': '+summaryOf(r.System)).join(' · '));
   if(display){if(kind==='suite')shieldHome();else showShieldReport()}
  }else{
   const ok=kind==='recover'&&data.length===2&&data.every(x=>mark(x));
   const text=kind==='recover'?(ok?t('Доступ подтверждён двумя ответами подряд.','Recovery confirmed by two consecutive replies.'):t('Доступ пока не подтверждён.','Recovery not confirmed.')):t('Прокси проверены отдельно.','Each route was tested independently.');
   addEvent(text);
   if(display)dialog('Flow Shield','<p>'+text+'</p>'+data.map((r,i)=>'<p>'+(kind==='proxies'?(i?t('Резерв','Backup'):t('Основной','Primary')):(i+1))+': '+esc(summaryOf(r))+'</p>').join('')+act('К сайту','Back to site',kind==='proxies'?'route':'form'))
  }
 }catch(e){if(e!=='cancelled'){if(!background&&ticket===modalID){if(kind==='suite'){shieldRunning=false;shieldHome()}failure(e);}else if(background)addEvent(t('Не удалось завершить проверку','Check could not finish'))}}finally{shieldRunning=false;shieldSince=Date.now();if(shieldNavigation&&$('.tabs [aria-selected=true]')?.dataset.do==='shield-net'&&kind==='suite'&&!$('.error')?.textContent)shieldHome();render()}
}
async function shieldActionUI(a,id){
 switch(a){
 case 'share':case 'compare':case 'bulletins':case 'submit':case 'totals':return extras(a);
 case 'tunnels':{const ticket=modalID,ifs=await rpc('shield-tunnels');if(ticket!==modalID)return;dialog(t('Проверить выбранный туннель','Check a selected tunnel'),'<p>'+t('Привяжем запросы Apple и GitHub к выбранному активному TUN. Flow не определяет автоматически, принадлежит ли он Happ.','Apple and GitHub requests bind to the selected active TUN. Flow does not assume it belongs to Happ.')+'</p>'+(ifs.length?'<select id="sh-tun">'+ifs.map(x=>'<option>'+esc(x)+'</option>').join('')+'</select> '+act('Проверить','Check','tunnel'):'<p>'+t('Нет активного TUN с IPv4.','No active IPv4 TUN found.')+'</p>')+act('Назад','Back','home'));return}
 case 'tunnel':{const intf=$('#sh-tun').value,ticket=modalID,list=await rpc('shield-tunnel','',JSON.stringify({Interface:intf}));if(ticket!==modalID)return;dialog(t('Через туннель','Via tunnel')+' · '+esc(intf),list.map(s=>'<p>'+s.Name+': '+esc(summaryOf(s.Result))+' · '+(s.Confirmed?t('локальный адрес подтверждён','local address confirmed'):t('путь не подтверждён','path not confirmed'))+'</p>').join('')+act('Назад','Back','home'));return}
 case 'settings':closeModal();return settings();
 case 'net':case 'home':preserve();return shieldHome();case 'form':preserve();return shieldForm();case 'services':return shieldServices();case 'audit':return shieldAudit();case 'detail':return detailSite(id);case 'route':preserve();return shieldRoute();
 case 'recover-select':{const r=currentSuite?.Rows.find(x=>!mark(x.System,x.Target.Expected));if(r){const entry=fixedSites.find(([name])=>name===r.Target.Name);if(entry){siteDraft=entry[1];return shieldRun('recover')}}return shieldForm()}
case 'history':return shieldHistory();case 'report':return showShieldReport();case 'options':return shieldOptions();
 case 'suite':case 'site':case 'recover':case 'proxies':return shieldRun(a);
 case 'stop':await rpc('shield-stop');shieldTicket++;addEvent(t('Проверка остановлена','Check stopped'));return shieldHome();
 case 'apply':{const opts={Provider:$('#sh-provider').value,Minutes:+$('#sh-interval').value,UnmeteredOnly:$('#sh-meter').checked,IPv6:$('#sh-ipv6').checked};await rpc('shield-options','',JSON.stringify(opts));shieldSince=Date.now();await refresh();return shieldHome()}
 case 'save':case 'clear':case 'open':
  preserve();await rpc('shield-'+a,'',JSON.stringify({Site:siteDraft,Primary:primaryDraft,Backup:backupDraft}));
  if(a==='open')return;
  if(a==='clear'){primaryDraft='';backupDraft='';siteDraft=''}
  await refresh();shieldRoute();notify(a==='clear'?t('Очищено','Cleared'):t('Сохранено','Saved'));return;
 }
}
let checkingSchedule=false;
async function scheduledSuite(){
 if(checkingSchedule||!state||shieldRunning||!(state.Settings.Shield?.Minutes>0)||Date.now()-shieldSince<state.Settings.Shield.Minutes*60000)return;
 checkingSchedule=true;
 try{if(state.Settings.Shield.UnmeteredOnly&&await rpc('shield-metered'))return;await shieldRun('suite',true)}catch{}finally{checkingSchedule=false}
}
setInterval(scheduledSuite,60000);

