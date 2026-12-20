"""GTK window and Wayland layer surface. Only the embedded document can issue requests."""
import json
import sys
import threading
import gi
gi.require_version("Gtk", "3.0")
gi.require_version("WebKit2", "4.1")
from gi.repository import Gtk, Gdk, Gio, GLib, WebKit2
document, mode = json.loads(sys.stdin.readline())
panel = mode == "true"
layer = None
if panel:
    try:
        gi.require_version("GtkLayerShell", "0.1")
        from gi.repository import GtkLayerShell
        if GtkLayerShell.is_supported():
            layer = GtkLayerShell
    except (ImportError, ValueError):
        pass
app = Gtk.Application(application_id="io.github.flow.Panel" if panel else "io.github.flow.Desktop",
                      flags=Gio.ApplicationFlags.FLAGS_NONE)

def on_activate(app):
    old = app.get_active_window()
    if old:
        if panel:
            old.get_child().evaluate_javascript("window.dismiss()", -1, None, None, None, None, None)
        else:
            old.present()
        return
    win = Gtk.ApplicationWindow(application=app, title="Flow")
    win.set_icon_name("flow")
    win.set_default_size(438 if panel else 482, 490 if panel else 560)
    if layer:
        win.set_decorated(False)
        win.set_resizable(False)
        win.set_app_paintable(True)
        visual = win.get_screen().get_rgba_visual()
        if visual:
            win.set_visual(visual)
        layer.init_for_window(win)
        layer.set_namespace(win, "flow")
        layer.set_layer(win, layer.Layer.OVERLAY)
        layer.set_keyboard_mode(win, layer.KeyboardMode.ON_DEMAND)
        for edge, gap in [(layer.Edge.TOP, 7), (layer.Edge.RIGHT, 12)]:
            layer.set_anchor(win, edge, True)
            layer.set_margin(win, edge, gap)
    manager = WebKit2.UserContentManager()
    view = WebKit2.WebView.new_with_user_content_manager(manager)
    view.set_background_color(Gdk.RGBA(0.08, 0.085, 0.12, 0 if layer else 1))
    view.get_settings().set_enable_developer_extras(False)
    view.connect("context-menu", lambda *_: True)
    def message(_, result):
        data = result.get_js_value().to_string()
        if data == "dismiss" and panel:
            win.close()
        elif len(data) < 16384:
            print(data, flush=True)
    manager.connect("script-message-received::flow", message)
    manager.register_script_message_handler("flow")
    def deliver(line):
        if win.get_visible():
            view.evaluate_javascript("window.receive("+line+")", -1, None, None, None, None, None)
        return False
    def receive():
        for line in sys.stdin:
            GLib.idle_add(deliver, line)
        GLib.idle_add(win.close)
    threading.Thread(target=receive, daemon=True).start()
    win.add(view)
    view.load_html(document, "about:blank")
    win.show_all()
    win.present()

app.connect("activate", on_activate)
sys.exit(app.run(["flow"]))
