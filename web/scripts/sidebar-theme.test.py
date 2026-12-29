"""Check sidebar theme transitions, reduced motion and community links.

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
    context = browser.new_context(viewport={"width": 1366, "height": 900}, service_workers="block",
                                  color_scheme="light", reduced_motion="no-preference")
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


def run_guest_motion(browser, base):
    context = browser.new_context(viewport={"width": 1366, "height": 900}, service_workers="block",
                                  reduced_motion="reduce")
    try:
        context.route("**/*", lambda route: fixture(route, base))
        page = context.new_page()
        # Keep the real feed skeleton and topic spinner visible until we release both requests.
        pending = []
        page.route(re.compile(r"/v1/(posts|tags)\?"), lambda route: pending.append(route))
        page.goto(base + "/#/")
        skeleton = page.locator(".n-skeleton").first
        spinner = page.locator(".rightbar-wrap .n-base-loading").first
        expect(skeleton).to_be_visible()
        expect(spinner).to_be_visible()

        def check_static_loading():
            expect(skeleton).to_have_css("animation-name", "none")
            expect(spinner.locator(".n-base-loading__container")).to_have_css("animation-name", "none")
            # SVG SMIL motion is not reported by document.getAnimations().
            ring = spinner.locator("circle")
            expect(ring).to_be_visible()
            expect(spinner.locator("g")).to_have_css("transform", "none")
            expect(ring).to_have_css("transform", "none")
            expect(ring).to_have_css("stroke-dashoffset", "100%")

        # Changes must take effect in the open tab, including on SVG animations.
        check_static_loading()
        page.emulate_media(reduced_motion="no-preference")
        expect(skeleton).not_to_have_css("animation-name", "none")
        expect(spinner.locator("g")).not_to_have_css("transform", "none")
        page.emulate_media(reduced_motion="reduce")
        check_static_loading()
        for route in pending:
            fixture(route, base)
        expect(skeleton).to_be_hidden()
        expect(spinner).to_be_hidden()

        # The dialog and mask are teleported outside the app root.
        page.evaluate("""() => {
            window.motionEvents = [];
            for (const event of ['animationstart', 'transitionrun'])
                document.addEventListener(event, e => motionEvents.push(e.animationName || e.propertyName));
        }""")
        errors = []
        page.on("console", lambda msg: errors.append(msg.text) if msg.type == "error" else None)
        trigger = page.locator('.guest-wrap button[aria-haspopup="dialog"]')
        trigger.click()
        dialog = page.locator(".language-dialog")
        expect(dialog).to_be_visible()
        page.keyboard.press("Escape")
        expect(dialog).to_have_count(0)
        expect(trigger).to_be_focused()
        assert not errors, errors
        events = page.evaluate("window.motionEvents")
        assert not events, f"unexpected guest motion: {events}"
    finally:
        context.close()


def run_guest_mobile(browser, base):
    context = browser.new_context(viewport={"width": 375, "height": 660}, service_workers="block",
                                  locale="zh-CN", reduced_motion="reduce")
    try:
        context.add_init_script("localStorage.setItem('PAOPAO_LOCALE', 'zh-CN')")
        context.route("**/*", lambda route: fixture(route, base))
        page = context.new_page()
        page.goto(base + "/#/")
        errors = []
        page.on("console", lambda msg: errors.append(msg.text) if msg.type == "error" else None)
        trigger = page.get_by_role("button", name="打开导航菜单", exact=True)
        trigger.click()
        expect(page.locator(".sidebar-wrap").get_by_role("button", name="登录", exact=True)).to_be_visible()
        check_community_links(page, chinese=True)
        last_link = page.get_by_role("link", name="IRC 频道", exact=True)
        last_link.scroll_into_view_if_needed()
        expect(last_link).to_be_in_viewport()
        page.keyboard.press("Escape")
        expect(page.locator(".sidebar-wrap")).to_have_count(0)
        expect(trigger).to_be_focused()
        assert not errors, errors
    finally:
        context.close()


if __name__ == "__main__":
    dist = Path(os.environ.get("PLAYWRIGHT_WEB_DIST") or WEB / "dist")
    # Chromium requests many lazy-loaded chunks together on a cold guest visit.
    ThreadingHTTPServer.request_queue_size = 128
    server = ThreadingHTTPServer(("127.0.0.1", 0), partial(StaticHandler, directory=dist))
    Thread(target=server.serve_forever, daemon=True).start()
    try:
        with sync_playwright() as p:
            browser = p.chromium.launch(executable_path=os.environ.get("CHROMIUM_EXECUTABLE"))
            for selected in (False, True):
                for count in (0, 3):
                    run_case(browser, f"http://127.0.0.1:{server.server_port}", count, selected)
            run_guest_motion(browser, f"http://127.0.0.1:{server.server_port}")
            run_guest_mobile(browser, f"http://127.0.0.1:{server.server_port}")
            print("PASS sidebar theme transitions, reduced motion and community links.")
    finally:
        server.shutdown()
