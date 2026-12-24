const suiteNames=['Apple','YouTube','Discord','GitHub'];
function stageLetter(row){
 const r=row.System;
 if([51,58,60,77,90,91].includes(r.Code))return 'C';
 if(mark(r,row.Target.Expected))return 'O';
 if(r.Code===6)return 'D';
 if(r.Code===7)return 'T';
 if(r.Code===35)return 'L';
 if(r.HTTP>0)return 'H';
 return 'X'
}
function sampleCode(report){
 if(!report)return '';const v=suiteNames.map(name=>report.Rows.find(r=>r.Target.Name===name));
 if(v.some(x=>!x))return '';
 return 'FLOW1-'+Math.floor(report.Time/60)+'-'+v.map(stageLetter).join('')
}
function parseCode(code,now=Math.floor(Date.now()/60000)){
 const m=/^FLOW1-([0-9]{8})-([ODTLHCX]{4})$/.exec(code.trim());
 return m&&now>=Number(m[1])&&now-Number(m[1])<=15?m[2]:null
}
let chosenServer='';
async function extras(a){
 const fresh=parseCode(sampleCode(currentSuite));
 switch(a){
 case 'share':{
 const code=sampleCode(currentSuite);
 dialog(t('Сравнить и поделиться','Compare and share'),'<p>'+t('Код содержит только минуту проверки и четыре признака доступности. IP-адреса, домены пользователя, настройки и ключи не включены. Срок 15 минут. Ничего не отправляется автоматически.','Codes contain only the check minute and four status letters. No IP addresses, custom sites, settings or keys. Valid for 15 minutes. Nothing is sent automatically.')+'</p><div class="card">'+uiInput('sh-copy',t('Твой код (выдели и скопируй)','Your code (select to copy)'),fresh?code:'')+uiInput('sh-other',t('Код другого устройства','Code from another device'),'','FLOW1-…')+'</div><div class="actions">'+act('Сравнить','Compare','compare')+act('Официальные сводки','Official status','bulletins')+'</div><h3>'+t('Необязательный сервер статистики','Optional community server')+'</h3><p class="muted">'+t('Сервер видит IP подключения. При отправке передаются только четыре бита сбоев; за 15 минут показываются итоги минимум трёх отчётов. Адрес сервера не сохраняется.','The server sees your connection IP. Submitting sends only four failure bits; a 15-minute summary requires at least three reports. Its address is not saved.')+'</p>'+uiInput('sh-server',t('Адрес сервера','Server address'),chosenServer,'https://…')+'<div class="actions">'+act('Читать итоги','Read totals','totals')+act('Отправить четыре результата','Submit four results','submit')+act('Назад','Back','home')+'</div>');
 $('#sh-copy').readOnly=true;return}
 case 'compare':{
  const other=parseCode($('#sh-other').value);
  if(!fresh||!other){notify(t('Нужны два действительных кода моложе 15 минут.','Both codes must be valid and at most 15 minutes old.'));return}
  const match=suiteNames.filter((_,i)=>fresh[i]!=='O'&&fresh[i]===other[i]),elsewhere=suiteNames.filter((_,i)=>fresh[i]!=='O'&&other[i]==='O');
  dialog(t('Сравнение кодов','Code comparison'),'<p>'+t('Сбой на том же этапе: ','Same failure stage: ')+(match.join(', ')||'—')+'</p><p>'+t('В другом отчёте работают: ','Working elsewhere: ')+(elsewhere.join(', ')||'—')+'</p>'+act('Назад','Back','share'));return}
 case 'bulletins':{
 const ticket=modalID;const d=await rpc('shield-bulletins');if(ticket!==modalID)return;
 dialog(t('Официальные сводки','Official status'),Object.entries(d).map(([n,val])=>'<p>'+esc(n)+': '+(val==='ok'?t('нет открытых инцидентов','no open incidents'):val==='incident'?t('есть инцидент или обслуживание','incident or maintenance'):t('нет подтверждённого ответа','no confirmed response'))+'</p>').join('')+act('Назад','Back','share'));return}
 case 'totals':case 'submit':{
 chosenServer=$('#sh-server').value.trim();
 if(a==='submit'&&!fresh){notify(t('Сначала повтори общую проверку.','Run a fresh full check first.'));return}
 const ticket=modalID,flags=a==='submit'?Array.from(fresh,v=>v==='O'?'0':'1').join(''):'';
 const d=await rpc('shield-'+a,'',JSON.stringify({Server:chosenServer,Flags:flags}));if(ticket!==modalID)return;
 dialog(t('Общая статистика','Community statistics'),(d.count===0?'<p>'+t('Пока меньше трёх отчётов.','Fewer than three reports.')+'</p>':suiteNames.map((n,i)=>'<p>'+n+': '+d.failures[i]+' / '+d.count+'</p>').join(''))+act('Назад','Back','share'));return}
 }
}

