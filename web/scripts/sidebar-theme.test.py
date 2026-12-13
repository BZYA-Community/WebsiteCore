"""Check sidebar theme transitions and community links on desktop and mobile.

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


def check_community_links(page, chinese=False):
    links = (
        ("Report a bug", "BUG反馈", os.environ.get("SIDEBAR_TEST_ISSUES_URL", "https://github.com/BZYA-Community/WebsiteCore/issues")),
        ("Service status", "服务状态", os.environ.get("SIDEBAR_TEST_STATUS_URL", "https://status.aiyf.org.cn/")),
        ("IRC channel", "IRC 频道", os.environ.get("SIDEBAR_TEST_IRC_URL", "https://web.libera.chat/#starisle")),
    )
    community = page.get_by_role("navigation", name="社区链接" if chinese else "Community links", exact=True)
    owner = page.locator(".sidebar-wrap" if chinese else ".rightbar-wrap")
    expect(owner.get_by_role("navigation", name="社区链接" if chinese else "Community links", exact=True)).to_have_count(1)
    expect(community.get_by_role("link")).to_have_count(3)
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
        check_community_links(page)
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


def run_guest_mobile(browser, base):
    context = browser.new_context(viewport={"width": 375, "height": 660}, service_workers="block", locale="zh-CN")
    try:
        context.add_init_script("localStorage.setItem('PAOPAO_LOCALE', 'zh-CN')")
        context.route("**/*", lambda route: fixture(route, base))
        page = context.new_page()
        page.goto(base + "/#/")
        page.get_by_role("button", name="打开导航菜单", exact=True).click()
        expect(page.locator(".sidebar-wrap").get_by_role("button", name="登录", exact=True)).to_be_visible()
        check_community_links(page, chinese=True)
        last_link = page.get_by_role("link", name="IRC 频道", exact=True)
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
            print("PASS sidebar theme transitions and community links for signed-in desktop and guest mobile.")
    finally:
        server.shutdown()
