// Optional offline UI smoke test on a Mac checkout. This tests WebKit, not the GTK/Wayland host.
import AppKit
import WebKit
let app = NSApplication.shared
app.setActivationPolicy(.accessory)
let config = WKWebViewConfiguration()
config.websiteDataStore = .nonPersistent()
let v=WKWebView(frame:NSRect(x:0,y:0,width:438,height:490),configuration:config)
let w=NSWindow(contentRect:NSRect(x:-6000,y:-6000,width:438,height:490),styleMask:[.borderless],backing:.buffered,defer:false)
w.contentView=v
func fail(_ s:String)->Never{print("FAIL: "+s);exit(1)}
func source(_ name:String)->String{try! String(contentsOfFile:name,encoding:.utf8)}
let scripts=["shield.js","community.js","knowledge.js"].map(source).joined(separator:"\n")
var html=source("ui.html").replacingOccurrences(of:"/* SHIELD_SCRIPT */",with:scripts)
let fake="""
window.calls=[];
function mock(q){
 calls.push(q.Action);
 const row=(Name)=>({Target:{Name,Expected:200},System:{HTTP:200,DNS:.01,TCP:.03,TLS:.04,Code:0,Address:'192.0.2.1'},Secure:{HTTP:200,Code:0},Provider:'Quad9'});
 let Data=true;
 if(q.Action==='scan')Data={Version:'2.0.0',Auto:false,Settings:{Language:'ru',Paths:{},Shield:{}},Apps:{happ:{Installed:false},tg:{Installed:false},zap:{Installed:false}}};
 if(q.Action==='shield-suite')Data={Time:Math.floor(Date.now()/1000),Rows:['Apple','YouTube','Discord','GitHub'].map(row)};
 if(q.Action==='shield-site')Data={Time:Math.floor(Date.now()/1000),Rows:[row('example.org')]};
 receive({ID:q.ID,Data})
}
"""
html=html.replacingOccurrences(of:"'use strict';",with:"'use strict';"+fake)
.replacingOccurrences(of:"@PLATFORM@",with:"linux")
.replacingOccurrences(of:"@MODE@",with:"panel")
.replacingOccurrences(of:"window.webkit.messageHandlers.flow.postMessage(JSON.stringify(q))",with:"mock(q)")
let code="""
if(!document.querySelector('[data-do=shield-home]'))return 'starting';
document.querySelector('[data-do=shield-home]').click();
if(!document.querySelector('[data-do=shield-suite]'))return 'no suite';
await shieldActionUI('suite');
if(!document.querySelector('#modal').innerText.includes('GitHub'))return 'no report';
await shieldActionUI('share');
if(!parseCode(document.querySelector('#sh-copy').value))return 'no code';
document.querySelector('#sh-other').value=document.querySelector('#sh-copy').value;
await shieldActionUI('compare');
if(!document.querySelector('#modal').innerText.includes('Сравнение кодов'))return 'compare failed';
await shieldActionUI('form');
document.querySelector('#shield-site').value='https://example.org/foo?x=y';
await shieldActionUI('site');
if(!document.querySelector('#modal').innerText.includes('example.org'))return 'site report missing';
explainShield('dns');
if(!document.querySelector('#modal').innerText.includes('Контрольный адрес доступен'))return 'explanation missing';
knowledge();if(document.querySelectorAll('[data-do=article]').length!==14)return 'article list';
return 'ok '+window.calls.join(',')
"""
var tries=0
func check(){
 tries+=1
 v.callAsyncJavaScript(code,arguments:[:],in:nil,in:.page){res in
 switch res{case .failure(let e):fail(String(describing:e));case .success(let value):
 let text=value as? String ?? "-"
 if text=="starting" && tries<24{DispatchQueue.main.asyncAfter(deadline:.now()+0.25){check()};return}
 if !text.hasPrefix("ok "){fail(text)}
 print(text);exit(0)
 }
 }
}
v.loadHTMLString(html,baseURL:nil)
DispatchQueue.main.asyncAfter(deadline:.now()+0.5){check()}
DispatchQueue.main.asyncAfter(deadline:.now()+18){fail("timeout")}
app.run()

