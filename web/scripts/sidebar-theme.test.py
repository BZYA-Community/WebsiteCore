"""Check sidebar icon colours through OS light/dark changes.

After building the frontend, run with Python Playwright and Chromium:
    python scripts/sidebar-theme.test.py
Uses a local static server and fake API data only.
"""
from functools import partial
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
import json
import os
import re
from pathlib import Path
from threading import Thread
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright

WEB = Path(__file__).resolve().parents[1]


class StaticHandler(SimpleHTTPRequestHandler):
    def log_message(self, *_args):
        pass


def check_icon(page, item, mode):
    item.evaluate("""item => {
        const icon = item.querySelector('.n-menu-item-content__icon svg');
        const wrapper = item.querySelector('.n-menu-item-content__icon');
        window.sidebarThemeSamples = [];
        window.sidebarThemeSamplingDone = false;
        const start = performance.now();
        const sample = () => {
            const s = getComputedStyle(icon);
            window.sidebarThemeSamples.push({
                icon: s.color, wrapper: getComputedStyle(wrapper).color,
                visibility: s.visibility, opacity: s.opacity, connected: icon.isConnected
            });
            if (performance.now() - start < 650) requestAnimationFrame(sample);
            else window.sidebarThemeSamplingDone = true;
        };
        sample();
    }""")
    page.emulate_media(color_scheme=mode)
    expect(page.locator(".app-container")).to_have_class(
        re.compile(r"\bdark\b") if mode == "dark" else re.compile(r"^(?!.*\bdark\b).*$")
    )
    expect(page.locator("html")).to_have_css("color-scheme", mode)
    if mode == "dark":
        expect(page.locator("body")).to_have_css("background-color", "rgb(23, 23, 23)")
    page.wait_for_function("window.sidebarThemeSamplingDone")
    samples = page.evaluate("window.sidebarThemeSamples")
    assert all(s["connected"] and s["visibility"] == "visible" and s["opacity"] == "1" for s in samples)
    assert len({s["wrapper"] for s in samples}) >= 3, f"{mode}: expected intermediate menu colours"
    for sample in samples:
        assert sample["icon"] == sample["wrapper"], (
            f"{mode}: Messages icon skipped the menu's colour transition: {sample}"
        )


def run_case(browser, base, count, selected):
    context = browser.new_context(viewport={"width": 1366, "height": 900}, service_workers="block", color_scheme="light")
    context.add_init_script("""localStorage.setItem('PAOPAO_TOKEN', 'fixture-token');
        localStorage.setItem('PAOPAO_LOCALE', 'en'); localStorage.setItem('PAOPAO_THEME', 'dark');""")

    def fixture(route):
        parsed = urlsplit(route.request.url)
        if f"{parsed.scheme}://{parsed.netloc}" != base:
            return route.abort()
        if not parsed.path.startswith("/v1/"):
            return route.continue_()
        data = {"list": [], "topics": [], "extral_topics": [], "messages": [],
                "pager": {"total_rows": 0, "page": 1, "page_size": 12}, "count": 0}
        if parsed.path == "/v1/user/info":
            data = {"id": 1, "username": "fixture", "nickname": "Fixture",
                    "permissions": ["post.view", "profile.edit"], "identity_groups": []}
        elif parsed.path == "/v1/site/profile":
            data = {"default_msg_loop_interval": 600000}
        route.fulfill(json={"code": 0, "data": data})

    context.route("**/*", fixture)

    def stream(socket):
        def authenticated(message):
            assert json.loads(message) == {"token": "fixture-token"}
            socket.send(json.dumps({"count": count}))
        socket.on_message(authenticated)
    context.route_web_socket("**/v1/user/messages/stream", stream)
    page = context.new_page()
    page.goto(base + ("/#/messages" if selected else "/#/"))
    expect(page.locator(".app-container")).to_have_class(re.compile(r"^(?!.*\bdark\b).*$"))
    expect(page.locator(".nav-title-card").get_by_role("switch")).to_have_count(0)
    item = page.locator(".sidebar-wrap .n-menu-item").filter(has_text="Messages").first
    expect(item).to_be_visible()
    expect(item.locator(".n-badge-sup")).to_have_count(int(count > 0))
    active_item = item.locator(".n-menu-item-content--selected")
    expect(active_item).to_have_count(int(selected))
    for mode in ("dark", "light"):
        check_icon(page, item, mode)
        expect(item.locator(".n-badge-sup")).to_have_count(int(count > 0))
    context.close()


if __name__ == "__main__":
    server = ThreadingHTTPServer(("127.0.0.1", 0), partial(StaticHandler, directory=WEB / "dist"))
    Thread(target=server.serve_forever, daemon=True).start()
    try:
        with sync_playwright() as p:
            browser = p.chromium.launch(executable_path=os.environ.get("CHROMIUM_EXECUTABLE"))
            for selected in (False, True):
                for count in (0, 3):
                    run_case(browser, f"http://127.0.0.1:{server.server_port}", count, selected)
            print("PASS sidebar icon follows OS theme transitions, with or without unread messages.")
    finally:
        server.shutdown()
