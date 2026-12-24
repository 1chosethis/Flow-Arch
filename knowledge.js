const helpTopics=[
 ['Как подключить Telegram?','How do I connect Telegram?','Запусти TG WS Proxy, открой его карточку, выбери «Открыть в Telegram» и подтверди в клиенте.','Start TG WS Proxy, open its card, choose Open in Telegram and confirm in Telegram.'],
 ['Что значит «Прокси готов»?','What does “Ready” mean?','Порт слушает TG WS Proxy. Это не доказывает, что Telegram уже использует его. Открой чат и повтори проверку.','The port is owned by TG WS Proxy. This does not prove Telegram is using it. Open a chat and check again.'],
 ['После смены ключа','After changing a proxy key','Подключи Telegram заново через карточку прокси. Не присылай ссылку с ключом в отчёте.','Reconnect Telegram using the proxy card. Never include the link containing the key in a report.'],
 ['Порт занят','Port in use','Flow отличает TG WS Proxy от другого процесса, слушающего тот же порт. Сверь порт в клиенте и настройках Flow.','Flow distinguishes TG WS Proxy from another owner of the port. Compare the port in the client and Flow settings.'],
 ['Что такое fallback?','What does fallback mean?','Это попытка запасного соединения. Одна запись не доказывает сбой; проверь доступность в самом приложении.','It means a backup connection was attempted. One entry alone does not prove a failure; test the app itself.'],
 ['Не грузятся фото','Photo downloads','Открой текстовый чат и фото в Telegram. Если текст работает, а фото нет, сообщи об этой разнице без приватной ссылки.','Try a text chat and a photo in Telegram. Report if only the photo fails, without sharing private links.'],
 ['Журнал прокси','Proxy logs','Открой журнал в самом TG WS Proxy. Перед передачей удали ключ, адрес подписки и личные данные.','Open the log in TG WS Proxy. Remove keys, subscription URLs and personal data before sharing.'],
 ['VPN и служба Zapret','VPN and the Zapret service','Статус службы и сетевой маршрут различаются. Flow не останавливает службу автоматически при подключении VPN.','Service state and network route are different. Flow does not stop the service automatically when a VPN connects.'],
 ['Изменение конфигурации','Configuration changes','Не меняй несколько настроек одновременно. После изменения проверь сервис в его приложении и сравни результат с предыдущей проверкой.','Change one setting at a time. Check the service in its own app and compare with the previous report.'],
 ['Что такое IPSet?','What is an IP set?','Это список адресов для выбранных правил сети. Наличие списка не доказывает, что конкретный запрос прошёл.','It is a collection of IP addresses used in network rules. Having a list does not prove a request succeeded.'],
 ['Списки и исключения','Lists and exceptions','Путь к спискам зависит от установки Zapret. Flow не правит эти файлы; сохрани копию перед ручной правкой.','List locations depend on your Zapret installation. Flow does not edit these files; keep a backup before manual changes.'],
 ['Голос Discord','Discord voice','Ответ Discord API не проверяет звук или голосовой трафик. Сделай тест в голосовых настройках Discord.','An API reply does not test audio or voice traffic. Use Discord voice settings to test it.'],
 ['Видео YouTube','YouTube playback','HTTP 204 подтверждает доступ к контрольному адресу, но не к видеопотоку. Проверь воспроизведение в браузере.','HTTP 204 confirms the control URL, not a video stream. Test playback in the browser.'],
 ['Автозапуск Flow и службы','Flow and service startup','Flow запускается при входе через XDG Autostart. Это не включает системную службу Zapret. Их состояния независимы.','Flow starts at sign-in through XDG Autostart; it does not enable the Zapret system service. The two settings are independent.']
];
function knowledge(i) {
 if(!Number.isInteger(i)||i<0||i>=helpTopics.length){dialog(t('Справочник','Help library'),'<div class="card">'+helpTopics.map((a,j)=>row(t(a[0],a[1]),'article',String(j))).join('')+'</div>');return}
 const a=helpTopics[i];dialog(t(a[0],a[1]),'<p>'+t(a[2],a[3])+'</p>'+btn(t('Все темы','All topics'),'knowledge'))
}
function explainShield(q){
 if(!shieldReport)return dialog('Flow Shield','<p>'+t('В этом окне ещё нет проверки сети. Сначала собери измерения.','No network report in this window yet. Run a check first.')+'</p>'+act('Проверить сеть','Check network','suite'));
 const alias={GitHub:/github|гитхаб/i,YouTube:/youtube|ютуб/i,Discord:/discord|дискорд/i,Apple:/apple|эппл/i};
 const matches=shieldReport.Rows.filter(r=>alias[r.Target.Name]?.test(q)||q.includes(r.Target.Name.toLowerCase()));
 const rows=matches.length?matches:shieldReport.Rows;
 dialog(t('Что показала проверка','What the last check found'),'<p>'+new Date(shieldReport.Time*1000).toLocaleTimeString()+'</p>'+rows.map(r=>'<p><strong>'+esc(r.Target.Name)+'</strong>: '+esc(summaryOf(r.System))+'. '+(mark(r.System,r.Target.Expected)?t('Контрольный адрес доступен. Это не гарантирует, что работает всё приложение.','The control URL is reachable. This does not guarantee that the whole app works.'):mark(r.Secure,r.Target.Expected)?t('С выбранным DNS ответ получен, а с обычным нет. Сравни DNS в другой сети.','The selected resolver worked where the normal request failed. Compare DNS on another network.'):t('Оба пути не дали ожидаемого ответа. Сравни этапы в отчёте или проверь официальную сводку.','Neither path produced the expected result. Compare the stages or check official status.'))+'</p>').join('')+'<div class="actions">'+act('Измерения','Measurements','report')+act('Официальные сводки','Official status','bulletins')+'</div>')
}

