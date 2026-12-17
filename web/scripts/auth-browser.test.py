"""Browser regression for the auth dialog. Run against the built web/dist."""

import asyncio
from functools import partial
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
import json
import os
from pathlib import Path
from threading import Thread
from urllib.parse import urlsplit

from playwright.async_api import async_playwright, expect


WEB = Path(__file__).resolve().parents[1]


class StaticHandler(SimpleHTTPRequestHandler):
    def log_message(self, *_args):
        pass


def empty_feed():
    return {"list": [], "topics": [], "count": 0,
            "pager": {"total_rows": 0, "page": 1, "page_size": 12}}


async def api_reply(route, data=None, *, code=0, status=200):
    await route.fulfill(status=status, json={"code": code, "data": {} if data is None else data})


def field(scope, label):
    """The input itself. Its labelled group shares the accessible name."""
    return scope.locator(f'input[aria-label="{label}"]')


async def open_sign_in(page, width):
    """Wide screens keep sign-in in the top navigation; phones reach it through the More tab."""
    if width <= 821:
        await page.locator(".tabs").get_by_role("button", name="更多", exact=True).click()
        await page.locator(".index").get_by_role("button", name="登录", exact=True).click()
    else:
        await page.locator(".nav-signin").click()
    dialog = page.locator(".auth-card")
    await expect(dialog).to_be_visible()
    # Only the window's own entrance; the water and the loading line keep moving.
    await page.wait_for_function("!document.querySelector('.auth-card').getAnimations().some(a => a.playState === 'running')")
    return dialog


async def settled(dialog):
    """One step slides out while the next slides in; wait until only one is left."""
    await expect(dialog.locator(".auth-step")).to_have_count(1)


async def auth_fixture_page(context, base, fixture):
    await context.add_init_script('localStorage.setItem("PAOPAO_LOCALE", "zh-CN")')

    async def handle_request(route):
        url = urlsplit(route.request.url)
        if f"{url.scheme}://{url.netloc}" != base:
            await route.abort()
        elif url.path.startswith("/v1/"):
            await fixture(route, url.path)
        else:
            await route.continue_()

    await context.route("**/*", handle_request)
    await context.route_web_socket(base.replace("http", "ws", 1) + "/v1/user/messages/stream",
                                  lambda ws: ws.on_message(lambda _: ws.send('{"count":0,"whisper_count":0}')))
    page = await context.new_page()
    page.set_default_timeout(6000)
    return page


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
            body["data"] = {"allow_user_register": True, "github_oauth_available": True, "codeberg_oauth_available": True,
                            "totp_available": True, "passkey_available": True}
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
        await expect(page.locator(".app-main")).to_be_visible()
        await page.add_style_tag(content=".app-main { min-height: 150vh; }")
        background = page.locator(".app-main")
        before_open = await background.bounding_box()
        dialog = await open_sign_in(page, width)
        after_open = await background.bounding_box()
        assert max(abs(before_open[key] - after_open[key]) for key in ("x", "width")) <= 0.5, {
            "viewport": width, "before": before_open, "open": after_open,
        }
        assert await page.evaluate("getComputedStyle(document.body).overflowY") == "hidden"
        await field(dialog, "用户名").fill("auth-fixture")
        await field(dialog, "密码").fill("OnlySynthetic42")
        await expect(field(dialog, "用户名")).to_have_attribute("autocomplete", "username")
        await expect(field(dialog, "密码")).to_have_attribute("autocomplete", "current-password")
        sign_in = dialog.get_by_role("button", name="登录", exact=True)
        alternatives = [dialog.get_by_role("button", name=name, exact=True)
                        for name in ("使用 GitHub 登录", "使用 Codeberg 登录", "使用通行密钥登录")]
        for alternative in alternatives:
            await expect(alternative).to_be_enabled()
        user_input = field(dialog, "用户名")
        await dialog.get_by_role("button", name="关闭", exact=True).wait_for()
        before = await user_input.bounding_box()
        await sign_in.click()
        await asyncio.wait_for(submitted.wait(), timeout=5)
        await expect(page.locator('[role="dialog"]')).to_have_count(1)
        bounds = await dialog.bounding_box()
        # Signing in takes the whole window at every width, up to the reserved scrollbar gutter.
        assert abs(bounds["x"]) <= 0.5 and abs(bounds["y"]) <= 0.5, bounds
        assert abs(bounds["width"] - after_open["width"]) <= 0.5 and abs(bounds["height"] - 780) <= 0.5, bounds
        await expect(dialog).to_have_attribute("aria-busy", "true")
        loading_button = dialog.locator("button.is-loading")
        await expect(loading_button).to_have_count(1)
        await expect(loading_button).to_have_text("登录")
        for alternative in alternatives:
            await expect(alternative).to_be_disabled()
        pending = await user_input.bounding_box()
        assert abs(before["y"] - pending["y"]) <= 1, (before, pending)

        reply.set()
        await expect(page.get_by_text("账号安全功能暂不可用。", exact=True)).to_be_visible()
        await expect(dialog).to_have_attribute("aria-busy", "false")
        for alternative in alternatives:
            await expect(alternative).to_be_enabled()
        await expect(dialog.get_by_role("button", name="关闭", exact=True)).to_be_visible()
        await expect(user_input).to_have_value("auth-fixture")
        await sign_in.click()
        await expect(field(dialog, "验证器验证码或恢复码")).to_be_visible()
        await expect(page.locator(".auth-card")).to_have_count(1)
        await dialog.get_by_role("button", name="返回登录").click()
        await settled(dialog)
        await expect(user_input).to_be_visible()
        await dialog.get_by_role("button", name="关闭", exact=True).click()
        await page.wait_for_function("getComputedStyle(document.body).overflowY !== 'hidden'")
        after_close = await background.bounding_box()
        assert max(abs(before_open[key] - after_close[key]) for key in ("x", "width")) <= 0.5, {
            "viewport": width, "before": before_open, "closed": after_close,
        }
        print(f"Auth dialog: {width}px {color_scheme}, stable background, pending login, retry and two-step transition passed.")
    finally:
        reply.set()
        await context.close()


async def check_phone_and_first_password(browser, base):
    context = await browser.new_context(viewport={"width": 320, "height": 780}, locale="zh-CN")
    phone_verified = has_password = False
    submitted = asyncio.Event()
    reject_code = asyncio.Event()
    password_submissions = []
    protected_reads = []

    async def fixture(route, path):
        nonlocal phone_verified, has_password
        if path == "/v1/site/profile":
            await api_reply(route, {"account_verify_mode": "email", "contact_verification_available": True,
                                    "phone_verification_available": True, "codeberg_oauth_available": True})
        elif path == "/v1/auth/codeberg/finish":
            await api_reply(route, {"mode": "signup", "token": "oauth-fixture"})
        elif path == "/v1/user/info":
            token = "rotated-fixture" if has_password else "oauth-fixture"
            assert route.request.headers.get("authorization") == f"Bearer {token}"
            await api_reply(route, {"id": 1, "username": "cbfixture", "nickname": "论坛昵称",
                                    "email": "e***@fixture.invalid", "phone": "13***00" if phone_verified else "",
                                    "contact_verified": phone_verified, "phone_verified": phone_verified,
                                    "oauth_phone_required": True, "has_password": has_password,
                                    "permissions": ["post.view", "profile.edit"] if phone_verified else ["post.view"]})
        elif path in {"/v1/user/github", "/v1/user/codeberg"}:
            protected_reads.append((path, phone_verified))
            await api_reply(route)
        elif path == "/v1/user/contact/code":
            assert route.request.post_data_json == {"mode": "phone", "address": "13800000000"}
            await api_reply(route)
        elif path == "/v1/user/contact/verify":
            assert route.request.post_data_json == {"mode": "phone", "address": "13800000000", "code": "654321"}
            phone_verified = True
            await api_reply(route)
        elif path == "/v1/user/security/password/code":
            assert phone_verified and route.request.post_data_json == {}
            await api_reply(route)
        elif path == "/v1/user/security/password":
            password_submissions.append(route.request.post_data_json)
            if route.request.post_data_json["code"] == "000000":
                submitted.set()
                await reject_code.wait()
                await api_reply(route, code=23003, status=400)
            else:
                has_password = True
                await api_reply(route, {"token": "rotated-fixture"})
        else:
            await api_reply(route, empty_feed())

    page = await auth_fixture_page(context, base, fixture)
    try:
        await page.goto(base + "/#/codeberg-auth", wait_until="domcontentloaded")
        pane = page.locator(".set-pane")
        await expect(field(pane, "手机号验证")).to_be_visible()
        await expect(field(pane, "邮箱验证")).to_have_count(0)
        await page.goto(base + "/#/messages")
        await page.wait_for_url(base + "/#/setting?onboarding=phone")
        assert protected_reads == [], "restricted accounts must not bootstrap private features"
        await field(pane, "手机号验证").fill("13800000000")
        await pane.get_by_role("button", name="发送验证码", exact=True).click()
        await field(pane, "验证码").fill("654321")
        await pane.get_by_role("button", name="验证并绑定", exact=True).click()
        await expect(pane.get_by_text("13***00", exact=True)).to_be_visible()
        await page.goto(base + "/#/messages")
        await page.wait_for_url(base + "/#/messages")
        assert not has_password, "phone verification unlocks the regular account without requiring a password"
        await page.goto(base + "/#/setting?section=profile")
        await expect(pane.get_by_text("论坛昵称", exact=True)).to_be_visible()
        await expect(field(pane, "昵称")).to_have_count(0)
        await page.goto(base + "/#/setting")
        await page.locator(".set-row").filter(has_text="设置密码").click()
        await expect(field(pane, "旧密码")).to_have_count(0)
        await field(pane, "新密码").fill("ForumFixture42")
        await field(pane, "重复密码").fill("ForumFixture42")
        await pane.get_by_role("button", name="发送验证码", exact=True).click()
        await field(pane, "验证码").fill("000000")
        save = pane.get_by_role("button", name="设置密码", exact=True)
        await expect(save).to_be_enabled()
        await pane.locator("form").evaluate("form => { form.requestSubmit(); form.requestSubmit(); }")
        await asyncio.wait_for(submitted.wait(), timeout=5)
        await expect(pane.locator("button.is-loading")).to_have_text("设置密码")
        reject_code.set()
        await expect(page.get_by_text("验证码无效或已过期，请重试。", exact=True)).to_be_visible()
        await expect(field(pane, "新密码")).to_have_value("ForumFixture42")
        await field(pane, "验证码").fill("123456")
        await save.click()
        await page.goto(base + "/#/setting")
        await expect(page.locator(".set-row").filter(has_text="两步验证")).to_be_visible()
        assert password_submissions == [{"password": "ForumFixture42", "code": code} for code in ("000000", "123456")]
        assert await page.evaluate('localStorage.getItem("PAOPAO_TOKEN")') == "rotated-fixture"
        print("Codeberg phone-only onboarding, restricted routing, optional password and duplicate retry passed.")
    finally:
        reject_code.set()
        await context.close()


async def check_auth_subdialog_dismissal(browser, base):
    context = await browser.new_context(viewport={"width": 1280, "height": 780}, locale="zh-CN")

    async def fixture(route, path):
        if path == "/v1/site/profile":
            await api_reply(route, {"allow_user_register": True, "password_recovery_available": True,
                                    "write_captcha": {"region": "cn", "prefix": "fixture", "login_enabled": True}})
        elif path == "/v1/identity":
            await api_reply(route, {"permissions": ["post.view"]})
        else:
            await api_reply(route, empty_feed())

    page = await auth_fixture_page(context, base, fixture)
    try:
        await page.goto(base + "/#/", wait_until="domcontentloaded")
        trigger = page.locator(".nav-signin")
        dialog = await open_sign_in(page, 1280)

        for action, label in (("忘记密码？", "账号绑定的手机号"),):
            await dialog.get_by_role("button", name=action, exact=True).click()
            await expect(field(dialog, label)).to_be_visible()
            await dialog.get_by_role("button", name="关闭", exact=True).click()
            await expect(dialog).to_have_count(0)
            await expect(page.locator(".auth-under")).to_have_count(0)
            await page.wait_for_function("getComputedStyle(document.body).overflowY !== 'hidden'", timeout=3_000)
            await trigger.focus()
            await expect(trigger).to_be_focused()
            await open_sign_in(page, 1280)
            await expect(field(dialog, "用户名")).to_be_visible()
        print("Closing password recovery releases the overlay, scroll lock, and focus.")
    finally:
        await context.close()


async def check_password_recovery(browser, base):
    context = await browser.new_context(viewport={"width": 320, "height": 780}, locale="zh-CN")
    reset_submitted = asyncio.Event()
    reset_reply = asyncio.Event()
    code_requests = []
    proof_requests = []
    resets = []

    async def fixture(route, path):
        if path == "/v1/site/profile":
            await api_reply(route, {"password_recovery_available": True, "allow_user_register": True})
        elif path == "/v1/identity":
            await api_reply(route, {"permissions": ["post.view"]})
        elif path == "/v1/auth/password/recovery/code":
            code_requests.append(route.request.post_data_json)
            await api_reply(route)
        elif path == "/v1/auth/password/recovery/verify":
            proof_requests.append(route.request.post_data_json)
            if route.request.post_data_json == {"username": "fixture", "phone": "13800000000", "code": "123456"}:
                await api_reply(route, {"ticket": "recovery-proof-fixture"})
            else:
                await api_reply(route, code=23003, status=400)
        elif path == "/v1/auth/password/recovery/reset":
            resets.append(route.request.post_data_json)
            if len(resets) == 1:
                reset_submitted.set()
                await reset_reply.wait()
                await api_reply(route)
            else:
                await api_reply(route, code=23003, status=400)
        else:
            await api_reply(route, empty_feed())

    page = await auth_fixture_page(context, base, fixture)
    try:
        await page.goto(base + "/#/", wait_until="domcontentloaded")
        dialog = await open_sign_in(page, 320)
        await dialog.get_by_role("button", name="忘记密码？", exact=True).click()
        await expect(dialog.get_by_role("heading", name="找回密码", exact=True).last).to_be_visible()
        await settled(dialog)
        for phone in ("13800000001", "13800000000"):
            await field(dialog, "用户名").fill("fixture")
            await field(dialog, "账号绑定的手机号").fill(phone)
            await dialog.get_by_role("button", name="发送验证码", exact=True).click()
            await expect(dialog.get_by_text("如果用户名与已绑定的手机号一致，你会收到短信验证码。", exact=True)).to_be_visible()
            await field(dialog, "验证码").fill("123456")
            await dialog.locator("form").evaluate("form => { form.requestSubmit(); form.requestSubmit(); }")
            if phone.endswith("1"):
                await expect(page.get_by_text("验证码无效或已过期，请重试。", exact=True)).to_be_visible()
                await expect(field(dialog, "新密码")).to_have_count(0)
                await dialog.get_by_role("button", name="返回填写账号信息", exact=True).click()
        await field(dialog, "新密码").fill("RecoveryFixture42")
        await field(dialog, "重复密码").fill("RecoveryFixture42")
        await dialog.locator("form").evaluate("form => { form.requestSubmit(); form.requestSubmit(); }")
        await asyncio.wait_for(reset_submitted.wait(), timeout=5)
        await expect(dialog).to_have_attribute("aria-busy", "true")
        reset_reply.set()
        await expect(field(dialog, "用户名")).to_have_value("fixture")
        await expect(dialog.get_by_role("button", name="重置密码", exact=True)).to_have_count(0)
        assert code_requests == [{"username": "fixture", "phone": phone} for phone in ("13800000001", "13800000000")]
        assert proof_requests == [{**request, "code": "123456"} for request in code_requests]
        assert resets == [{"ticket": "recovery-proof-fixture", "password": "RecoveryFixture42"}]
        assert await page.evaluate('localStorage.getItem("PAOPAO_TOKEN")') is None
        print("Password recovery hides account matches until SMS proof, de-duplicates verification, and returns to sign-in.")
    finally:
        reset_reply.set()
        await context.close()


async def check_settings_surfaces(browser, base, color_scheme, width=1280):
    context = await browser.new_context(viewport={"width": width, "height": 780}, locale="zh-CN",
                                        color_scheme=color_scheme)
    await context.add_init_script('localStorage.setItem("PAOPAO_TOKEN", "settings-style-fixture")')

    async def fixture(route, path):
        if path == "/v1/user/info":
            await api_reply(route, {"id": 1, "username": "fixture", "nickname": "设置用户",
                                    "has_password": True, "permissions": ["post.view"]})
        else:
            await api_reply(route, empty_feed())

    page = await auth_fixture_page(context, base, fixture)
    try:
        await page.goto(base + "/#/", wait_until="domcontentloaded")
        # The router listens for hash changes only once the first page has rendered.
        await expect(page.locator("#main h1").first).to_be_visible(timeout=12000)
        # The interface is light in every system theme.
        await expect(page.locator("html")).to_have_css("background-color", "rgb(255, 255, 255)")

        shell = page.locator("html, body, .app")
        read_backgrounds = "nodes => nodes.map(node => getComputedStyle(node).backgroundColor)"
        before_setting = await shell.evaluate_all(read_backgrounds)
        # Same SPA session: the settings chunk must not restyle the persistent shell.
        await page.evaluate("location.hash = '/setting'")
        await expect(page.locator(".set-index .s-list").first).to_be_visible(timeout=12000)
        assert await shell.evaluate_all(read_backgrounds) == before_setting
        overflow = await page.evaluate("document.documentElement.scrollWidth > innerWidth")
        icon_axes = await page.locator(".set-row .s-row-title").evaluate_all("nodes => nodes.map(el => el.getBoundingClientRect().left)")
        assert max(icon_axes) - min(icon_axes) <= 1 and not overflow, (width, icon_axes)

        pane = page.locator(".set-pane")
        for row, control in (("密码", ".s-input"), ("语言", '.language-options [role="radio"]')):
            await page.locator(".set-row").filter(has=page.locator(".s-row-title").get_by_text(row, exact=True)).click()
            await expect(pane.locator(control).first).to_be_visible()
            assert await shell.evaluate_all(read_backgrounds) == before_setting, (color_scheme, row)
            assert not await page.evaluate("document.documentElement.scrollWidth > innerWidth"), (width, row)
            if width <= 821:
                await page.evaluate("location.hash = '/setting'")
                await expect(page.locator(".set-index")).to_be_visible()

        if color_scheme == "dark" and width > 821:
            await page.goto(base + "/#/setting?section=language")
            await pane.get_by_role("radio", name="English", exact=True).click()
            await expect(page.locator(".set-row").filter(has_text="Language").filter(has_text="English")).to_be_visible()
            assert await shell.evaluate_all(read_backgrounds) == before_setting
        for route in ("/topic", "/"):
            await page.evaluate("route => { location.hash = route; }", route)
            await expect(page.locator(".set-index")).to_have_count(0)
            await expect(page.locator("#main")).to_be_visible(timeout=12000)
            assert await shell.evaluate_all(read_backgrounds) == before_setting
        print(f"Settings {width}px {color_scheme}: aligned rows and stable shell across navigation.")
    finally:
        await context.close()


async def check_frontend_retirement(browser, base):
    context = await browser.new_context(viewport={"width": 1280, "height": 780}, locale="zh-CN")
    await context.add_init_script('localStorage.setItem("PAOPAO_TOKEN", "retirement-fixture")')
    retired_requests = []

    async def fixture(route, path):
        if path == "/v1/user/info":
            await api_reply(route, {"id": 1, "username": "fixture", "nickname": "测试用户",
                                    "permissions": ["post.view", "profile.edit"]})
        elif path == "/v1/site/profile":
            await api_reply(route, {"copyright_left": "为世界上所有美好而战！"})
        else:
            if path.startswith(("/v1/user/ui-bundle", "/v1/user/ui-config", "/v1/ui-bundle/")):
                retired_requests.append(path)
            await api_reply(route, empty_feed())

    page = await auth_fixture_page(context, base, fixture)
    try:
        await page.goto(base + "/#/personal-frontend", wait_until="domcontentloaded")
        await expect(page).to_have_url(base + "/#/")
        await expect(page.locator("#main h1").first).to_be_visible(timeout=12000)
        await expect(page.get_by_text("为世界上所有美好而战！")).to_have_count(0)
        await page.evaluate("location.hash = '/setting?onboarding=frontend'")
        await expect(page.locator(".set-index .s-list").first).to_be_visible(timeout=12000)
        titles = await page.locator(".set-row .s-row-title").all_inner_texts()
        assert "语言" in titles and not {"外观", "自定义前端"} & set(titles), titles
        assert not retired_requests, retired_requests
        print("Retired custom frontends and appearance no longer load; old frontend bookmarks open the home page.")
    finally:
        await context.close()


async def check_plain_composer_input(browser, base):
    context = await browser.new_context(viewport={"width": 1280, "height": 780}, locale="zh-CN")
    await context.add_init_script('localStorage.setItem("PAOPAO_TOKEN", "composer-fixture")')

    async def fixture(route, path):
        if path == "/v1/user/info":
            await api_reply(route, {"id": 1, "username": "fixture", "permissions": ["post.view", "post.create"]})
        else:
            await api_reply(route, empty_feed())

    page = await auth_fixture_page(context, base, fixture)
    try:
        await page.goto(base + "/#/compose-md", wait_until="domcontentloaded")
        editor = page.locator(".cm-content").first
        await expect(editor).to_be_visible(timeout=12000)
        for phrase in ("Never Gonna Give You Up", "毕业旅行", "(・ᴗ・)"):
            await editor.fill(phrase)
            await expect(editor).to_have_text(phrase)
            await expect(page).to_have_url(base + "/#/compose-md")
        print("Former trigger phrases stay plain text in the Markdown composer.")
    finally:
        await context.close()


async def main():
    dist = Path(os.environ.get("PLAYWRIGHT_WEB_DIST") or WEB / "dist")
    with ThreadingHTTPServer(("127.0.0.1", 0), partial(StaticHandler, directory=dist)) as server:
        Thread(target=server.serve_forever, daemon=True).start()
        try:
            async with async_playwright() as playwright:
                browser = await playwright.chromium.launch(headless=True,
                    executable_path=os.environ.get("PLAYWRIGHT_CHROMIUM_EXECUTABLE"))
                try:
                    base = f"http://127.0.0.1:{server.server_port}"
                    await check_dialog(browser, base, 320, "dark")
                    await check_dialog(browser, base, 1280, "light")
                    await check_phone_and_first_password(browser, base)
                    await check_auth_subdialog_dismissal(browser, base)
                    await check_password_recovery(browser, base)
                    for color_scheme in ("light", "dark"):
                        await check_settings_surfaces(browser, base, color_scheme)
                    await check_settings_surfaces(browser, base, "dark", width=375)
                    await check_frontend_retirement(browser, base)
                    await check_plain_composer_input(browser, base)
                finally:
                    await browser.close()
        finally:
            server.shutdown()


if __name__ == "__main__":
    asyncio.run(main())
