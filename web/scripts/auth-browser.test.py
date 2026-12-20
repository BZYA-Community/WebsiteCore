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
        trigger = page.get_by_role("button", name="登录", exact=True).first
        await expect(trigger).to_be_visible()
        await page.add_style_tag(content=".main-wrap { min-height: 150vh; }")
        background = page.locator(".content-wrap")
        before_open = await background.bounding_box()
        await trigger.click()
        dialog = page.locator(".auth-card")
        await expect(dialog).to_be_visible()
        after_open = await background.bounding_box()
        assert max(abs(before_open[key] - after_open[key]) for key in ("x", "width")) <= 0.5, {
            "viewport": width, "before": before_open, "open": after_open,
        }
        assert await page.evaluate("getComputedStyle(document.documentElement).overflowY") == "hidden"
        await dialog.get_by_placeholder("请输入用户名").fill("auth-fixture")
        await dialog.get_by_placeholder("请输入账户密码").fill("OnlySynthetic42")
        sign_in = dialog.get_by_role("button", name="登录", exact=True)
        alternatives = [dialog.get_by_role("button", name=name, exact=True)
                        for name in ("使用 GitHub 登录", "使用 Codeberg 登录", "使用通行密钥登录")]
        for alternative in alternatives:
            await expect(alternative).to_be_enabled()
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
        loading_button = dialog.locator("button.n-button--loading")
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
        await expect(dialog.get_by_role("button", name="close")).to_be_visible()
        await expect(user_input).to_have_value("auth-fixture")
        await sign_in.click()
        await expect(dialog.get_by_placeholder("验证器验证码或恢复码")).to_be_visible()
        await expect(page.locator(".auth-card")).to_have_count(1)
        await dialog.get_by_role("button", name="返回登录").click()
        await expect(user_input).to_be_visible()
        await dialog.get_by_role("button", name="close").click()
        await page.wait_for_function("getComputedStyle(document.documentElement).overflowY !== 'hidden'")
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
        dialog = page.locator(".settings-dialog")
        await expect(dialog.get_by_label("手机号验证", exact=True)).to_be_visible()
        await expect(dialog.get_by_label("邮箱验证", exact=True)).to_have_count(0)
        await dialog.get_by_role("button", name="close").click()
        await page.wait_for_url(base + "/#/setting")
        await page.goto(base + "/#/messages")
        await page.wait_for_url(base + "/#/setting?onboarding=phone")
        assert protected_reads == [], "restricted accounts must not bootstrap private features"
        await dialog.get_by_label("手机号验证", exact=True).fill("13800000000")
        await dialog.get_by_role("button", name="发送验证码", exact=True).click()
        await dialog.get_by_label("验证码", exact=True).fill("654321")
        await dialog.get_by_role("button", name="验证并绑定", exact=True).click()
        await expect(dialog.get_by_text("13***00", exact=True)).to_be_visible()
        await dialog.get_by_role("button", name="close").click()
        await page.goto(base + "/#/messages")
        await page.wait_for_url(base + "/#/messages")
        assert not has_password, "phone verification unlocks the regular account without requiring a password"
        await page.goto(base + "/#/setting")
        await page.get_by_role("button", name="昵称 论坛昵称", exact=True).click()
        await expect(dialog.get_by_role("textbox")).to_have_count(0)
        await dialog.get_by_role("button", name="close").click()
        await page.get_by_role("button", name="设置密码", exact=True).click()
        await expect(dialog.get_by_label("旧密码", exact=True)).to_have_count(0)
        await dialog.get_by_label("新密码", exact=True).fill("ForumFixture42")
        await dialog.get_by_label("重复密码", exact=True).fill("ForumFixture42")
        await dialog.get_by_role("button", name="发送验证码", exact=True).click()
        await dialog.get_by_label("验证码", exact=True).fill("000000")
        save = dialog.get_by_role("button", name="设置密码", exact=True)
        await expect(save).to_be_enabled()
        await dialog.locator("form").evaluate("form => { form.requestSubmit(); form.requestSubmit(); }")
        await asyncio.wait_for(submitted.wait(), timeout=5)
        await expect(dialog.locator("button.n-button--loading")).to_have_text("设置密码")
        reject_code.set()
        await expect(page.get_by_text("验证码无效或已过期，请重试。", exact=True)).to_be_visible()
        await expect(dialog.get_by_label("新密码", exact=True)).to_have_value("ForumFixture42")
        await dialog.get_by_label("验证码", exact=True).fill("123456")
        await save.click()
        await expect(page.get_by_role("button", name="两步验证", exact=True)).to_be_visible()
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
            await api_reply(route, {"allow_user_register": True, "irc_login_configured": True,
                                    "irc_login_available": True, "password_recovery_available": True,
                                    "write_captcha": {"region": "cn", "prefix": "fixture", "login_enabled": True}})
        elif path == "/v1/identity":
            await api_reply(route, {"permissions": ["post.view"]})
        else:
            await api_reply(route, empty_feed())

    page = await auth_fixture_page(context, base, fixture)
    try:
        await page.goto(base + "/#/", wait_until="domcontentloaded")
        trigger = page.get_by_role("button", name="登录", exact=True).first
        dialog = page.locator(".auth-card")
        await trigger.click()

        for action, label in (("使用 Libera.Chat 登录", "Libera.Chat 注册账号名"),
                              ("忘记密码？", "账号绑定的手机号")):
            await dialog.get_by_role("button", name=action, exact=True).click()
            await expect(dialog.get_by_label(label, exact=True)).to_be_visible()
            await dialog.get_by_role("button", name="close").click()
            await expect(dialog).to_have_count(0)
            await expect(page.locator(".n-modal-mask")).to_have_count(0)
            await page.wait_for_function("getComputedStyle(document.documentElement).overflowY !== 'hidden'", timeout=3_000)
            await trigger.focus()
            await expect(trigger).to_be_focused()
            await trigger.click()
            await expect(dialog.get_by_placeholder("请输入用户名")).to_be_visible()
        print("Closing IRC and password recovery releases the overlay, scroll lock, and focus.")
    finally:
        await context.close()


async def check_irc_pending(browser, base):
    context = await browser.new_context(viewport={"width": 1280, "height": 780}, locale="zh-CN")
    submitted = asyncio.Event()
    pending_reply = asyncio.Event()
    challenge = "fixture-irc-code.browser-only-proof"
    command = "/msg ForumFixture AUTH fixture-irc-code"
    finish_submissions = []

    async def fixture(route, path):
        if path == "/v1/site/profile":
            await api_reply(route, {"irc_login_configured": True, "irc_login_available": True, "allow_user_register": True})
        elif path == "/v1/identity":
            await api_reply(route, {"permissions": ["post.view"]})
        elif path == "/v1/auth/irc/start":
            assert route.request.post_data_json == {"account": "irc-fixture"}
            await api_reply(route, {"challenge": challenge, "command": command, "bot_nick": "ForumFixture", "expires_in": 300})
        elif path == "/v1/auth/irc/finish":
            finish_submissions.append(route.request.post_data_json)
            if len(finish_submissions) == 1:
                submitted.set()
                await pending_reply.wait()
                await api_reply(route, {"pending": True})
            else:
                await api_reply(route, {"pending": False, "two_factor_ticket": "irc-stage-fixture"})
        elif path == "/v1/auth/totp":
            assert route.request.post_data_json == {"ticket": "irc-stage-fixture", "code": "123456"}
            await api_reply(route, {"token": "irc-session-fixture"})
        elif path == "/v1/user/info":
            assert route.request.headers.get("authorization") == "Bearer irc-session-fixture"
            await api_reply(route, {"id": 1, "username": "fixture", "nickname": "IRC 用户", "permissions": ["post.view"]})
        else:
            await api_reply(route, empty_feed())

    page = await auth_fixture_page(context, base, fixture)
    try:
        await page.goto(base + "/#/", wait_until="domcontentloaded")
        await page.get_by_role("button", name="登录", exact=True).first.click()
        dialog = page.locator(".auth-card")
        irc_button = dialog.get_by_role("button", name="使用 Libera.Chat 登录", exact=True)
        await expect(irc_button.locator('[aria-hidden="true"] svg')).to_be_visible()
        await irc_button.click()
        await dialog.get_by_label("Libera.Chat 注册账号名", exact=True).fill("irc-fixture")
        await dialog.get_by_role("button", name="生成验证指令", exact=True).click()
        shown_command = dialog.get_by_label("IRC 私聊指令", exact=True)
        await expect(shown_command).to_have_value(command)
        await expect(shown_command).to_have_attribute("readonly", "")
        assert "browser-only-proof" not in await dialog.inner_text()
        finish = dialog.get_by_role("button", name="我已发送", exact=True)
        await finish.evaluate("button => { button.click(); button.click(); }")
        await asyncio.wait_for(submitted.wait(), timeout=5)
        await expect(dialog).to_have_attribute("aria-busy", "true")
        pending_reply.set()
        await expect(page.get_by_text("机器人还没有收到匹配的私聊，请确认 IRC 账号已登录。", exact=True)).to_be_visible()
        await expect(shown_command).to_have_value(command)
        await finish.click()
        await expect(dialog.get_by_placeholder("验证器验证码或恢复码")).to_be_visible()
        assert await page.evaluate('localStorage.getItem("PAOPAO_TOKEN")') is None
        await dialog.get_by_placeholder("验证器验证码或恢复码").fill("123456")
        await dialog.get_by_role("button", name="验证", exact=True).click()
        await expect(dialog).not_to_be_visible()
        assert finish_submissions == [{"challenge": challenge}, {"challenge": challenge}]
        assert await page.evaluate('localStorage.getItem("PAOPAO_TOKEN")') == "irc-session-fixture"
        print("IRC private command, duplicate in-flight check and TOTP-before-session passed.")
    finally:
        pending_reply.set()
        await context.close()


async def check_irc_link_settings(browser, base):
    context = await browser.new_context(locale="zh-CN")
    await context.add_init_script('localStorage.setItem("PAOPAO_TOKEN", "irc-settings-fixture")')
    linked = {"account": "irc-fixture", "linked": True, "available": True, "can_unlink": True,
              "has_password": True, "totp_enabled": True}
    status = linked

    async def fixture(route, path):
        if path == "/v1/site/profile":
            await api_reply(route, {"irc_login_configured": True})
        elif path == "/v1/user/info":
            await api_reply(route, {"id": 1, "username": "fixture", "nickname": "IRC 用户",
                                    "permissions": ["post.view"]})
        elif path == "/v1/user/irc":
            await api_reply(route, status)
        else:
            await api_reply(route, empty_feed())

    page = await auth_fixture_page(context, base, fixture)
    try:
        await page.goto(base + "/#/setting", wait_until="domcontentloaded")
        row = page.get_by_role("button", name="Libera.Chat 账号", exact=True)
        dialog = page.locator(".settings-dialog")

        async def close_dialog():
            await dialog.get_by_role("button", name="close").click()
            await expect(dialog).not_to_be_visible()

        for totp_enabled in (True, False):
            status = {**linked, "totp_enabled": totp_enabled}
            await row.click()
            await expect(dialog.get_by_text("已绑定 irc-fixture", exact=True)).to_be_visible()
            await expect(dialog.get_by_text("请验证论坛身份以解除绑定。解除绑定后需要重新登录论坛。", exact=True)).to_be_visible()
            await expect(dialog.get_by_label("旧密码", exact=True)).to_have_count(0)
            await expect(dialog.get_by_label("当前密码", exact=True)).to_be_visible()
            await expect(dialog.get_by_label("验证器验证码或恢复码", exact=True)).to_have_count(int(totp_enabled))
            await expect(dialog.get_by_label("Libera.Chat 注册账号名", exact=True)).to_have_count(0)
            await close_dialog()

        status = {**linked, "can_unlink": False, "has_password": False}
        await row.click()
        await expect(dialog.get_by_text("请先在设置中设置论坛密码，再解除绑定。", exact=True)).to_be_visible()
        await expect(dialog.get_by_role("button", name="解除绑定", exact=True)).to_have_count(0)
        await close_dialog()

        status = {**linked, "linked": False, "can_unlink": False}
        await row.click()
        await expect(dialog.get_by_text("请输入 Libera.Chat 注册账号名并验证论坛身份。绑定后即可使用 IRC 登录。", exact=True)).to_be_visible()
        await expect(dialog.get_by_label("Libera.Chat 注册账号名", exact=True)).to_be_visible()
        await expect(dialog.get_by_role("button", name="生成验证指令", exact=True)).to_be_visible()
        print("IRC settings show operation-specific guidance and verification fields.")
    finally:
        await context.close()


async def check_password_recovery(browser, base, *, two_factor=False):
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
                grant = {"ticket": "recovery-proof-fixture"}
                if two_factor:
                    grant["totp_required"] = True
                await api_reply(route, grant)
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
        await page.get_by_role("button", name="登录", exact=True).first.click()
        dialog = page.locator(".auth-card")
        await dialog.get_by_role("button", name="忘记密码？", exact=True).click()
        for phone in ("13800000001", "13800000000"):
            await dialog.get_by_label("账户", exact=True).fill("fixture")
            await dialog.get_by_label("账号绑定的手机号", exact=True).fill(phone)
            await dialog.get_by_role("button", name="发送验证码", exact=True).click()
            await expect(dialog.get_by_text("如果用户名与已绑定的手机号一致，你会收到短信验证码。", exact=True)).to_be_visible()
            await dialog.get_by_label("验证码", exact=True).fill("123456")
            await dialog.locator("form").evaluate("form => { form.requestSubmit(); form.requestSubmit(); }")
            if phone.endswith("1"):
                await expect(page.get_by_text("验证码无效或已过期，请重试。", exact=True)).to_be_visible()
                await expect(dialog.get_by_label("新密码", exact=True)).to_have_count(0)
                await dialog.get_by_role("button", name="返回填写账号信息", exact=True).click()
        await dialog.get_by_label("新密码", exact=True).fill("RecoveryFixture42")
        await dialog.get_by_label("重复密码", exact=True).fill("RecoveryFixture42")
        factor = dialog.locator('input[autocomplete="one-time-code"]')
        if two_factor:
            await expect(dialog.get_by_role("button", name="重置密码", exact=True)).to_be_disabled()
            await factor.fill(" 345678 ")
        else:
            await expect(factor).to_have_count(0)
        await dialog.locator("form").evaluate("form => { form.requestSubmit(); form.requestSubmit(); }")
        await asyncio.wait_for(reset_submitted.wait(), timeout=5)
        await expect(dialog).to_have_attribute("aria-busy", "true")
        reset_reply.set()
        await expect(dialog.get_by_placeholder("请输入用户名")).to_have_value("fixture")
        await expect(dialog.get_by_role("button", name="重置密码", exact=True)).to_have_count(0)
        assert code_requests == [{"username": "fixture", "phone": phone} for phone in ("13800000001", "13800000000")]
        assert proof_requests == [{**request, "code": "123456"} for request in code_requests]
        expected = {"ticket": "recovery-proof-fixture", "password": "RecoveryFixture42"}
        if two_factor:
            expected["code"] = "345678"
        assert resets == [expected]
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

    async def assert_square(elements):
        radii = await elements.evaluate_all("nodes => nodes.map(node => getComputedStyle(node).borderRadius)")
        assert radii and all(radius == "0px" for radius in radii), (color_scheme, radii)

    page = await auth_fixture_page(context, base, fixture)
    try:
        await page.goto(base + "/#/", wait_until="domcontentloaded")
        await expect(page.locator(".nav-title-card")).to_be_visible(timeout=12000)
        if color_scheme == "dark":
            await expect(page.locator("body")).to_have_css("background-color", "rgb(23, 23, 23)")

        shell = page.locator("body, .app-container, .sidebar-wrap")
        read_backgrounds = "nodes => nodes.map(node => getComputedStyle(node).backgroundColor)"
        before_setting = await shell.evaluate_all(read_backgrounds)
        # Same SPA session: the settings chunk must not restyle the persistent shell.
        await page.evaluate("location.hash = '/setting'")
        await expect(page.locator(".settings-list").first).to_be_visible(timeout=12000)
        assert await shell.evaluate_all(read_backgrounds) == before_setting
        await assert_square(page.locator(".settings-list"))
        await assert_square(page.locator(".settings-row"))
        alignment = await page.evaluate("""() => {
            const x = el => el.getBoundingClientRect().left + parseFloat(getComputedStyle(el).paddingLeft);
            const axes = [...document.querySelectorAll('.settings-group h2, .settings-label')].map(x);
            if (innerWidth > 821) axes.push(x(document.querySelector('.settings-page .navbar')));
            return { spread: Math.max(...axes) - Math.min(...axes),
                     overflow: document.documentElement.scrollWidth > innerWidth };
        }""")
        assert alignment["spread"] <= 1 and not alignment["overflow"], (width, alignment)

        page_surfaces = page.locator("body, .app-container, .nav-title-card, .settings-list")
        page_colors = await page_surfaces.evaluate_all(read_backgrounds)
        await page_surfaces.evaluate_all("""surfaces => {
            const snapshot = () => surfaces.map(surface => getComputedStyle(surface).backgroundColor).join('|');
            const startingColors = snapshot();
            let changedColors = null;
            let frame = requestAnimationFrame(function sample() {
                const colors = snapshot();
                if (colors !== startingColors) changedColors = colors;
                else frame = requestAnimationFrame(sample);
            });
            window.finishSettingsColorProbe = () => {
                cancelAnimationFrame(frame);
                return changedColors;
            };
        }""")
        dialog = page.locator(".settings-dialog")
        mask = page.locator(".n-modal-mask")
        open_colors = []
        for row, control in (("密码", ".n-input"), ("语言 简体中文", ".language-options .n-button")):
            await page.get_by_role("button", name=row, exact=True).click()
            await expect(dialog).to_be_visible()
            await expect(dialog).to_have_css("opacity", "1")
            await expect(mask).to_be_visible()
            await expect(mask).to_have_css("opacity", "1")
            await expect(mask).to_have_css("background-color", "rgba(0, 0, 0, 0)")
            await assert_square(dialog)
            await assert_square(dialog.locator(control))
            visible_colors = await page_surfaces.evaluate_all(read_backgrounds)
            assert visible_colors == page_colors, (color_scheme, row, page_colors, visible_colors)
            open_colors.append(await dialog.evaluate("node => getComputedStyle(node).backgroundColor"))
            open_colors.append(await mask.evaluate("node => getComputedStyle(node).backgroundColor"))

            if row == "密码":
                await dialog.get_by_role("button", name="close").click()
            else:
                await page.mouse.click(8, 8)
            await expect(dialog).to_have_count(0)
            await expect(mask).to_have_count(0)
            await expect(page).to_have_url(base + "/#/setting")
            visible_colors = await page_surfaces.evaluate_all(read_backgrounds)
            assert visible_colors == page_colors, (color_scheme, row, page_colors, visible_colors)

        assert open_colors[:2] == open_colors[2:], (color_scheme, open_colors)
        if color_scheme == "dark":
            await page.get_by_role("button", name="语言 简体中文", exact=True).click()
            await dialog.get_by_role("button", name="English", exact=True).click()
            await expect(dialog).to_have_count(0)
            await expect(mask).to_have_count(0)
            await expect(page.get_by_role("button", name="Language English", exact=True)).to_be_visible()
            assert await page_surfaces.evaluate_all(read_backgrounds) == page_colors
        transient_colors = await page.evaluate("window.finishSettingsColorProbe()")
        assert transient_colors is None, (color_scheme, page_colors, transient_colors)
        for route in ("/topic", "/"):
            await page.evaluate("route => { location.hash = route; }", route)
            await expect(page.locator(".settings-page")).to_have_count(0)
            await expect(page.locator(".nav-title-card")).to_be_visible(timeout=12000)
            assert await shell.evaluate_all(read_backgrounds) == before_setting
        print(f"Settings {width}px {color_scheme}: aligned rows and stable shell across navigation.")
    finally:
        await context.close()


async def check_plain_composer_input(browser, base):
    context = await browser.new_context(viewport={"width": 1280, "height": 780})
    await context.add_init_script('localStorage.setItem("PAOPAO_TOKEN", "composer-fixture")')
    navigations = []

    async def fixture(route, path):
        if path == "/v1/user/info":
            await api_reply(route, {"id": 1, "username": "fixture", "permissions": ["post.view", "post.create"]})
        else:
            await api_reply(route, empty_feed())

    page = await auth_fixture_page(context, base, fixture)
    page.on("framenavigated", lambda frame: navigations.append(frame.url) if frame == page.main_frame else None)
    try:
        for route, selector in (("/", ".compose-wrap textarea"), ("/compose-md", ".compose-md-page-editor .cm-content")):
            await page.goto(base + "/#" + route, wait_until="domcontentloaded")
            editor = page.locator(selector).first
            await expect(editor).to_be_visible()
            start = len(navigations)
            for phrase in ("Never Gonna Give You Up", "毕业旅行", "(・ᴗ・)"):
                await editor.fill(phrase)
                if route == "/compose-md":
                    await expect(editor).to_have_text(phrase)
                else:
                    await expect(editor).to_have_value(phrase)
                await expect(page).to_have_url(base + "/#" + route)
            if route == "/compose-md":
                await page.wait_for_function("localStorage.getItem('paopao-md-draft') === '(・ᴗ・)'")
            assert navigations[start:] == [], navigations[start:]
        print("Former trigger phrases and user-entered emoticons remain plain text in both composers.")
    finally:
        await context.close()


async def check_collection_surfaces(browser, base, color_scheme, width):
    context = await browser.new_context(viewport={"width": width, "height": 780}, color_scheme=color_scheme)
    await context.add_init_script('localStorage.setItem("PAOPAO_TOKEN", "collection-fixture")')
    visited = []

    async def fixture(route, path):
        visited.append(path)
        if path == "/v1/user/info":
            await api_reply(route, {"id": 1, "username": "fixture", "nickname": "收藏用户",
                                    "permissions": ["post.view", "community.interact"]})
        elif path == "/v1/site/profile":
            await api_reply(route, {"projects_enabled": True, "copyright_left": "为世界上所有美好而战！"})
        else:
            await api_reply(route, empty_feed())

    page = await auth_fixture_page(context, base, fixture)
    try:
        expected_canvas = "rgb(23, 23, 23)" if color_scheme == "dark" else "rgb(255, 255, 255)"
        expected_surface = "rgb(33, 33, 33)" if color_scheme == "dark" else "rgb(255, 255, 255)"
        shell = page.locator(".app-container")
        list_surface = shell.locator(".main-content-wrap.n-list")
        transparent = "rgba(0, 0, 0, 0)"

        async def assert_shell():
            await expect(page.locator("body")).to_have_css("background-color", expected_canvas)
            await expect(shell).to_have_css("background-color", transparent)

        # Start directly on Collections as well as leave it in the same SPA session.
        await page.goto(base + "/#/collection", wait_until="domcontentloaded")
        await expect(page.locator(".collection-tabs")).to_be_visible()
        await expect(page.locator(".copyright-wrap").get_by_text("为世界上所有美好而战！")).to_have_count(0)
        await assert_shell()
        await expect(list_surface).to_have_css("background-color", expected_surface)
        await page.locator(".collection-tabs .n-tabs-tab").nth(1).click()
        await expect(page.locator(".project-empty")).to_be_visible()
        await assert_shell()
        await expect(list_surface).to_have_css("background-color", expected_surface)
        await page.locator(".collection-tabs .n-tabs-tab").first.click()
        await expect(page.locator(".empty-wrap")).to_be_visible()
        assert "/v1/user/collections" in visited and "/v1/projects" in visited

        for route in ("/topic", "/following", "/setting", "/", "/collection"):
            await page.evaluate("route => { location.hash = route; }", route)
            await expect(page).to_have_url(base + "/#" + route)
            if route == "/setting":
                await expect(page.locator(".settings-list").first).to_be_visible()
                await expect(page.locator(".settings-row").filter(has_text="头像")).to_have_text("头像")
            else:
                await expect(page.locator(".settings-list")).to_have_count(0)
                await expect(list_surface).to_have_css("background-color", expected_surface)
            await assert_shell()
        print(f"Collections {width}px {color_scheme}: matching surfaces across both tabs and five routes.")
    finally:
        await context.close()


async def check_frontend_retirement(browser, base):
    context = await browser.new_context(viewport={"width": 1280, "height": 780}, locale="zh-CN",
                                        color_scheme="dark")
    await context.add_init_script('localStorage.setItem("PAOPAO_TOKEN", "retirement-fixture")')
    retired_requests = []

    async def fixture(route, path):
        if path == "/v1/user/info":
            await api_reply(route, {"id": 1, "username": "fixture", "nickname": "测试用户",
                                    "permissions": ["post.view", "profile.edit"]})
        elif path.startswith(("/v1/user/ui-bundle", "/v1/user/ui-config", "/v1/ui-bundle/")):
            retired_requests.append(path)
            # Model a user who previously opted into both customizations.
            await api_reply(route, {"bundle": {"id": "old-bundle", "default_home": True},
                                    "config": {"version": 1, "surfaceStyle": "paper"}, "shared": True})
        else:
            await api_reply(route, empty_feed())

    page = await auth_fixture_page(context, base, fixture)
    try:
        await page.goto(base + "/#/personal-frontend", wait_until="domcontentloaded")
        await expect(page).to_have_url(base + "/#/")
        await expect(page.locator(".nav-title-card")).to_be_visible()
        await expect(page.locator(".app-container")).to_have_css("background-color", "rgba(0, 0, 0, 0)")
        await expect(page.locator("body")).to_have_css("background-color", "rgb(23, 23, 23)")
        await page.evaluate("location.hash = '/setting?onboarding=frontend'")
        await expect(page.locator(".settings-list").first).to_be_visible()
        await expect(page.locator(".settings-dialog")).to_have_count(0)
        await expect(page.get_by_role("button", name="自定义前端")).to_have_count(0)
        await expect(page.get_by_role("button", name="原版外观")).to_have_count(0)
        await expect(page.get_by_role("button", name="语言 简体中文")).to_be_visible()
        assert not retired_requests, retired_requests
        print("Retired custom ZIP and JSON appearance no longer load; old frontend bookmarks return to the standard forum.")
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
                    await check_irc_pending(browser, base)
                    await check_irc_link_settings(browser, base)
                    await check_password_recovery(browser, base)
                    await check_password_recovery(browser, base, two_factor=True)
                    for color_scheme in ("light", "dark"):
                        await check_settings_surfaces(browser, base, color_scheme)
                    await check_settings_surfaces(browser, base, "dark", width=375)
                    await check_frontend_retirement(browser, base)
                    await check_plain_composer_input(browser, base)
                    for mode in ("light", "dark"):
                        for width in (375, 1280):
                            await check_collection_surfaces(browser, base, mode, width)
                finally:
                    await browser.close()
        finally:
            server.shutdown()


if __name__ == "__main__":
    asyncio.run(main())
