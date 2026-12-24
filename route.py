"""Separate ephemeral GTK/WebKit window; no Flow bridge, direct retry or persistent profile."""
import json
import locale
import re
import sys
import subprocess
import threading
from urllib.parse import urlsplit

def allowed_navigation(uri):
    try:
        u = urlsplit(uri)
        host = u.hostname or ""
        if (u.scheme != "https" or u.username is not None or u.password is not None
                or ":" in u.netloc or "\\" in uri or any(ord(c) < 33 for c in uri)):
            return False
        parts = host.lower().rstrip(".").split(".")
        return (len(host) <= 253 and len(parts) > 1
                and re.fullmatch(r"[a-z][a-z0-9-]+", parts[-1]) is not None
                and parts[-1] not in {"local", "localhost", "test", "invalid", "internal", "home", "lan", "arpa", "onion"}
                and all(re.fullmatch(r"[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?", x) for x in parts))
    except (TypeError, ValueError):
        return False

def preflight_args(url, route):
    if route.startswith("socks5://"):
        route="socks5h://"+route[len("socks5://"):]
    return ["/usr/bin/curl","-q","--silent","--head","--proto","=https","--proxy",route,
            "--noproxy","","--connect-timeout","4","--max-time","7","--output","/dev/null","--",url]

class Retry:
    def __init__(self, backup):
        self.backup = backup
    def commit(self):
        self.backup = ""
    def take(self, network_failure):
        next_route = self.backup if network_failure else ""
        self.backup = ""
        return next_route

def run(config):
    import gi
    gi.require_version("Gtk", "3.0")
    gi.require_version("WebKit2", "4.1")
    from gi.repository import Gtk, WebKit2 as W, GLib, Gio
    site, primary, backup, language = config
    if language == "":
        language = (locale.getlocale()[0] or "en")[:2]
    msg = lambda ru, en: ru if language == "ru" else en
    url = "https://" + site + "/"
    if not allowed_navigation(url):
        raise ValueError("Invalid site")
    retry = Retry(backup)
    win = Gtk.Window(title="Flow · " + site)
    win.set_default_size(960, 640)
    box = Gtk.Box(orientation=Gtk.Orientation.VERTICAL)
    win.add(box)
    label = Gtk.Label()
    label.set_line_wrap(True)
    box.pack_start(label, False, False, 8)
    current = [None]
    timer = [0]
    def stop_timer():
        if timer[0]:
            GLib.source_remove(timer[0])
            timer[0] = 0
    def discard():
        stop_timer()
        old, current[0] = current[0], None
        if old:
            old.stop_loading()
            old.destroy()
    def load(proxy, alternate=False):
        discard()
        tag = msg("Резерв", "Backup") if alternate else msg("Основной", "Primary")
        label.set_text(tag + " · " + site)
        # Set CUSTOM before creating the view; no ignored hosts, no default network context.
        ctx = W.WebContext.new_ephemeral()
        ctx.set_network_proxy_settings(W.NetworkProxyMode.CUSTOM, W.NetworkProxySettings.new(proxy, []))
        ctx.set_tls_errors_policy(W.TLSErrorsPolicy.FAIL)
        view = W.WebView.new_with_context(ctx)
        current[0] = view
        settings = view.get_settings()
        for prop in ["enable-webrtc","enable-dns-prefetching","enable-html5-database","enable-hyperlink-auditing",
                     "javascript-can-open-windows-automatically","enable-media-stream","enable-developer-extras"]:
            if settings.find_property(prop):
                settings.set_property(prop, False)
        settings.set_property("enable-page-cache", False)
        def fail(network_failure, certificate=False):
            if current[0] is not view: return
            next_route = retry.take(network_failure)
            discard()
            if next_route:
                load(next_route, True)
            else:
                text = msg("Проверь сертификат и часы системы.", "Check certificates and the system clock.") if certificate else msg("Не удалось загрузить сайт через этот прокси.", "Could not load the site through this proxy.")
                label.set_text(tag + " · " + text + " " + msg("Прямое подключение отключено.", "Direct connection is disabled."))
        def changed(v, ev):
            if current[0] is v and ev == W.LoadEvent.COMMITTED:
                retry.commit()
                stop_timer()
                v.show()
        def failed(v, ev, uri, error):
            # Certificate and policy failures, cancellations and ambiguous errors never trigger fallback.
            if current[0] is v:
                codes = [getattr(Gio.IOErrorEnum, n) for n in ("TIMED_OUT","HOST_NOT_FOUND","HOST_UNREACHABLE",
                         "NETWORK_UNREACHABLE","CONNECTION_REFUSED","CONNECTION_CLOSED") if hasattr(Gio.IOErrorEnum,n)]
                network = any(error.matches(Gio.io_error_quark(), c) for c in codes)
                fail(network)
            return True
        def tls_failed(v,*args):
            if current[0] is v: fail(False, True)
            return True
        def timeout():
            timer[0] = 0
            if current[0] is view: fail(True)
            return False
        def policy(v, decision, kind):
            if kind == W.PolicyDecisionType.NAVIGATION_ACTION:
                target = decision.get_navigation_action().get_request().get_uri()
                if allowed_navigation(target): return False
            elif kind == W.PolicyDecisionType.RESPONSE:
                if decision.is_mime_type_supported(): return False
            decision.ignore()
            return True
        view.connect("decide-policy", policy)
        view.connect("load-changed", changed)
        view.connect("load-failed", failed)
        view.connect("load-failed-with-tls-errors", tls_failed)
        view.connect("permission-request", lambda v,req: (req.deny(),True)[1])
        view.connect("context-menu", lambda *_: True)
        ctx.connect("download-started", lambda _, download: download.cancel())
        box.pack_start(view, True, True, 0)
        # A bounded HEAD provides reliable network-vs-certificate error classification when
        # libsoup maps a proxy failure to a generic WebKit error. The view never tries direct.
        def after_probe(code):
            if current[0] is not view: return False
            if code != 0:
                fail(code in (5,6,7,28,52,55,56), code in (35,51,58,59,60,77,90,91))
            else:
                timer[0] = GLib.timeout_add_seconds(15, timeout)
                view.load_uri(url)
            return False
        def probe():
            try:
                code=subprocess.run(preflight_args(url,proxy),timeout=8,check=False,
                                    stdin=subprocess.DEVNULL,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL).returncode
            except subprocess.TimeoutExpired: code=28
            except OSError: code=-1
            GLib.idle_add(after_probe,code)
        threading.Thread(target=probe,daemon=True).start()
    win.connect("destroy", lambda *_: (discard(),Gtk.main_quit()))
    win.show_all()
    load(primary)
    Gtk.main()
if __name__ == "__main__":
    run(json.load(sys.stdin))

