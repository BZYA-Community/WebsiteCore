"""Browser regression for the auth dialog. Run against the built web/dist."""

import asyncio
from functools import partial
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
import os
from pathlib import Path
from threading import Thread
from urllib.parse import urlsplit

from playwright.async_api import async_playwright, expect


WEB = Path(__file__).resolve().parents[1]


class StaticHandler(SimpleHTTPRequestHandler):
    def log_message(self, *_args):
        pass


async def check_dialog(browser, base, width, color_scheme):
    context = await browser.new_context(viewport={"width": width, "height": 780},
                                        locale="zh-CN", color_scheme=color_scheme)
    await context.add_init_script('localStorage.setItem("PAOPAO_LOCALE", "zh-CN")')
    page = await context.new_page()
    page.set_default_timeout(6000)
    submitted = asyncio.Event()
    reply = asyncio.Event()
    login_count = 0

    async def fixture(route):
        nonlocal login_count
        url = urlsplit(route.request.url)
        if f"{url.scheme}://{url.netloc}" != base:
            await route.abort()
            return
        if not url.path.startswith("/v1/"):
            await route.continue_()
            return

        status, body = 200, {"code": 0, "data": {"list": [], "topics": [], "count": 0,
                                                 "pager": {"total_rows": 0, "page": 1, "page_size": 12}}}
        if url.path == "/v1/site/profile":
            body["data"] = {"allow_user_register": True, "github_oauth_available": True, "totp_available": True}
        elif url.path == "/v1/identity":
            body["data"] = {"permissions": ["post.view"]}
        elif url.path == "/v1/user/info":
            body["data"] = {"id": 0}
        elif url.path == "/v1/auth/login":
            login_count += 1
            if login_count == 1:
                submitted.set()
                await reply.wait()
                status, body = 503, {"code": 23202}
            else:
                body["data"] = {"two_factor_ticket": "synthetic-two-factor-ticket"}
        await route.fulfill(status=status, json=body)

    await context.route("**/*", fixture)
    try:
        await page.goto(base + "/#/", wait_until="domcontentloaded")
        await page.get_by_role("button", name="登录", exact=True).first.click()
        dialog = page.locator(".auth-card")
        await expect(dialog).to_be_visible()
        await dialog.get_by_placeholder("请输入用户名").fill("auth-fixture")
        await dialog.get_by_placeholder("请输入账户密码").fill("OnlySynthetic42")
        sign_in = dialog.get_by_role("button", name="登录", exact=True)
        user_input = dialog.get_by_placeholder("请输入用户名")
        await dialog.get_by_role("button", name="close").wait_for()
        await expect(dialog).to_have_css("transform", "none")
        before = await user_input.bounding_box()
        await sign_in.click()
        await asyncio.wait_for(submitted.wait(), timeout=5)
        # Before the fix an inner card with negative margin protrudes above the dialog.
        protrusions = await dialog.evaluate("""dialog => [...dialog.querySelectorAll('.n-card')]
            .map(card => Math.round(card.getBoundingClientRect().top - dialog.getBoundingClientRect().top))""")
        assert not protrusions, f"Expected one dialog surface, inner card top offsets: {protrusions}px"
        bounds = await dialog.bounding_box()
        assert bounds["x"] >= 12 - 0.5 and bounds["x"] + bounds["width"] <= width - 12 + 0.5, bounds
        await expect(dialog).to_have_attribute("aria-busy", "true")
        pending = await user_input.bounding_box()
        assert abs(before["y"] - pending["y"]) <= 1, (before, pending)

        reply.set()
        await expect(page.get_by_text("账号安全功能暂不可用。", exact=True)).to_be_visible()
        await expect(dialog).to_have_attribute("aria-busy", "false")
        await expect(dialog.get_by_role("button", name="close")).to_be_visible()
        await expect(user_input).to_have_value("auth-fixture")
        await sign_in.click()
        await expect(dialog.get_by_placeholder("验证器验证码或恢复码")).to_be_visible()
        await expect(page.locator(".auth-card")).to_have_count(1)
        await dialog.get_by_role("button", name="返回登录").click()
        await expect(user_input).to_be_visible()
        print(f"Auth dialog: {width}px {color_scheme}, pending login, retry and two-step transition passed.")
    finally:
        reply.set()
        await context.close()


async def main():
    with ThreadingHTTPServer(("127.0.0.1", 0), partial(StaticHandler, directory=WEB / "dist")) as server:
        Thread(target=server.serve_forever, daemon=True).start()
        try:
            async with async_playwright() as playwright:
                browser = await playwright.chromium.launch(headless=True,
                    executable_path=os.environ.get("PLAYWRIGHT_CHROMIUM_EXECUTABLE"))
                try:
                    base = f"http://127.0.0.1:{server.server_port}"
                    await check_dialog(browser, base, 320, "dark")
                    await check_dialog(browser, base, 1280, "light")
                finally:
                    await browser.close()
        finally:
            server.shutdown()


if __name__ == "__main__":
    asyncio.run(main())
