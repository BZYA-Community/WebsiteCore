"""Check the signed-in site navigation, its unread badge and the community links on desktop and mobile.

The interface is light only, so a dark system setting must leave it unchanged.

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
from urllib.parse import parse_qs, urlsplit

from playwright.sync_api import expect, sync_playwright

WEB = Path(__file__).resolve().parents[1]


class StaticHandler(SimpleHTTPRequestHandler):
    def log_message(self, *_args):
        pass


def fixture(route, base):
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
    elif parsed.path == "/v1/identity":
        data = {"permissions": ["post.view"]}
    elif parsed.path == "/v1/site/profile":
        data = {"default_msg_loop_interval": 600000, "trusted_external_domains": ["github.com"]}
    route.fulfill(json={"code": 0, "data": data})


def check_community_links(owner, chinese=False):
    links = (
        ("Report a bug", "BUG反馈", os.environ.get("SIDEBAR_TEST_ISSUES_URL", "https://github.com/BZYA-Community/WebsiteCore/issues")),
        ("Service status", "服务状态", os.environ.get("SIDEBAR_TEST_STATUS_URL", "https://status.aiyf.org.cn/")),
    )
    # The phone index lies over the home page, which carries the same links.
    community = owner.get_by_role("navigation", name="社区链接" if chinese else "Community links", exact=True)
    expect(community).to_have_count(1)
    community.scroll_into_view_if_needed()
    expect(community.get_by_role("link")).to_have_count(2)
    expect(community.locator("svg")).to_have_count(0)
    for english, chinese_name, destination in links:
        link = community.get_by_role("link", name=chinese_name if chinese else english, exact=True)
        expect(link).to_be_visible()
        expect(link).to_have_attribute("target", "_blank")
        expect(link).to_have_attribute("rel", "noopener noreferrer")
        expected = urlsplit(destination)
        trusted = expected.scheme == "https" and (expected.hostname == "github.com" or expected.hostname.endswith(".github.com"))
        if trusted:
            expect(link).to_have_attribute("href", destination)
        else:
            expect(link).to_have_attribute("href", re.compile(r"#/external-link\?"))
            warning = urlsplit(link.get_attribute("href")).fragment.partition("?")[2]
            assert parse_qs(warning)["url"] == [destination]


def check_light_only(page, item, mode):
    """Samples the shell while the system theme flips: nothing may recolour, hide or detach."""
    read = """item => {
        const icon = item.querySelector('svg');
        const s = getComputedStyle(icon);
        return { icon: s.color, label: getComputedStyle(item).color, visibility: s.visibility, opacity: s.opacity,
                 connected: icon.isConnected, body: getComputedStyle(document.body).color,
                 shell: getComputedStyle(document.querySelector('.app')).backgroundColor };
    }"""
    before = item.evaluate(read)
    page.emulate_media(color_scheme=mode)
    expect(page.locator("html")).to_have_css("color-scheme", "light")
    expect(page.locator("html")).to_have_css("background-color", "rgb(255, 255, 255)")
    expect(page.locator(".dark")).to_have_count(0)
    page.wait_for_timeout(400)
    after = item.evaluate(read)
    assert after == before, f"{mode}: the shell changed with the system theme: {before} -> {after}"
    assert after["connected"] and after["visibility"] == "visible" and after["opacity"] == "1"
    assert after["icon"] == after["label"], f"{mode}: the Messages icon and label have different colours"


def run_case(browser, base, count, selected):
    context = browser.new_context(viewport={"width": 1366, "height": 900}, service_workers="block", color_scheme="light")
    context.add_init_script("""localStorage.setItem('PAOPAO_TOKEN', 'fixture-token');
        localStorage.setItem('PAOPAO_LOCALE', 'en'); localStorage.setItem('PAOPAO_THEME', 'dark');""")

    context.route("**/*", lambda route: fixture(route, base))

    def stream(socket):
        def authenticated(message):
            assert json.loads(message) == {"token": "fixture-token"}
            socket.send(json.dumps({"count": count}))
        socket.on_message(authenticated)
    context.route_web_socket("**/v1/user/messages/stream", stream)
    page = context.new_page()
    page.goto(base + ("/#/messages" if selected else "/#/"))
    if not selected and not count:
        check_community_links(page.locator(".app-main"))
    nav = page.locator(".nav")
    expect(page.locator(".tabs")).to_have_count(0)
    expect(nav.get_by_role("switch")).to_have_count(0)
    item = nav.get_by_role("link", name=re.compile("^Messages")).first
    expect(item).to_be_visible()
    badge = item.locator("b")
    expect(badge).to_have_count(int(count > 0))
    if count:
        expect(badge).to_have_text(str(count))
        expect(item).to_have_accessible_name(f"Messages {count}")
    expect(nav.locator("[aria-current=page]")).to_have_count(1)
    if selected:
        expect(item).to_have_attribute("aria-current", "page")
        # No section of the main navigation is current, so its line is out of sight.
        expect(nav.locator(".nav-line")).to_have_css("opacity", "0")
    else:
        expect(item).not_to_have_attribute("aria-current", "page")
        # The line settles under the current section.
        page.wait_for_function("""() => {
            const line = document.querySelector('.nav-line').getBoundingClientRect();
            const item = document.querySelector('.nav-main [aria-current=page]').getBoundingClientRect();
            return Math.abs(line.left - item.left) < 1 && Math.abs(line.width - item.width) < 1;
        }""")
    page.mouse.move(700, 500)
    page.wait_for_timeout(700)
    for mode in ("dark", "light"):
        check_light_only(page, item, mode)
        expect(badge).to_have_count(int(count > 0))
    context.close()


def run_guest_mobile(browser, base):
    context = browser.new_context(viewport={"width": 375, "height": 660}, service_workers="block", locale="zh-CN")
    try:
        context.add_init_script("localStorage.setItem('PAOPAO_LOCALE', 'zh-CN')")
        context.route("**/*", lambda route: fixture(route, base))
        page = context.new_page()
        page.goto(base + "/#/")
        expect(page.locator(".nav")).to_have_count(0)
        page.locator(".tabs").get_by_role("button", name="更多", exact=True).click()
        sheet = page.get_by_role("dialog")
        expect(sheet.get_by_role("button", name="登录", exact=True)).to_be_visible()
        check_community_links(sheet, chinese=True)
        last_link = sheet.get_by_role("link", name="服务状态", exact=True)
        last_link.scroll_into_view_if_needed()
        expect(last_link).to_be_in_viewport()
    finally:
        context.close()


if __name__ == "__main__":
    dist = Path(os.environ.get("PLAYWRIGHT_WEB_DIST") or WEB / "dist")
    server = ThreadingHTTPServer(("127.0.0.1", 0), partial(StaticHandler, directory=dist))
    Thread(target=server.serve_forever, daemon=True).start()
    try:
        with sync_playwright() as p:
            browser = p.chromium.launch(executable_path=os.environ.get("CHROMIUM_EXECUTABLE"))
            for selected in (False, True):
                for count in (0, 3):
                    run_case(browser, f"http://127.0.0.1:{server.server_port}", count, selected)
            run_guest_mobile(browser, f"http://127.0.0.1:{server.server_port}")
            print("PASS light-only navigation, unread badge and community links for signed-in desktop and guest mobile.")
    finally:
        server.shutdown()
