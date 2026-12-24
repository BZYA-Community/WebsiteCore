"""Browser -> built Vue application -> Go HTTP router -> PostgreSQL and Redis.
The browser makes normal same-origin requests. No listener, real user data, cloud
account, third-party service, prepaid API or copied token is needed.
"""

import json
import secrets
import re
from pathlib import Path
import time
from contextlib import contextmanager
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright

ORIGIN = "https://starisle.test"
STATIC = {
    "/": ("index.html", "text/html; charset=UTF-8"),
    "/app.js": ("app.js", "application/javascript; charset=UTF-8"),
    "/app.css": ("app.css", "text/css; charset=UTF-8"),
    "/manifest.json": ("manifest.json", "application/manifest+json"),
    "/sw.js": ("sw.js", "text/javascript"),
    "/favicon.ico": ("favicon.ico", "image/x-icon"),
    "/icon.svg": ("icon.svg", "image/svg+xml"),
    "/logo.png": ("logo.png", "image/png"),
    "/icons/apple-touch-icon.png": ("apple-touch-icon.png", "image/png"),
    **{
        f"/icons/{name}.png": (f"icons/{name}.png", "image/png")
        for name in (
            "favicon-96x96",
            "web-app-manifest-192x192",
            "web-app-manifest-512x512",
        )
    },
    "/apple-touch-icon.png": ("apple-touch-icon.png", "image/png"),
}


class BrowserApp:
    def __init__(self, bridge, browser, root, output=None):
        self.b = bridge
        self.browser = browser
        self.assets = {
            path: ((root / f).read_bytes(), mime) for path, (f, mime) in STATIC.items()
        }
        assert b'content="service"' in self.assets["/"][0], (
            "Build the same-origin --service client first"
        )
        self.output = output
        if output:
            output.mkdir(exist_ok=True, parents=True)
        self.errors, self.shots = [], []
        self.pages = []

    def route(self, route):
        req = route.request
        url = urlsplit(req.url)
        if url.scheme != "https" or url.netloc != "starisle.test":
            self.errors.append("External request blocked")
            route.abort()
            return
        if url.path in self.assets and req.method == "GET":
            body, mime = self.assets[url.path]
            route.fulfill(body=body, content_type=mime)
            return
        if not (
            url.path.startswith("/v1/")
            or (
                req.method == "GET"
                and (
                    url.path.startswith("/oss/smoke/public/")
                    or (
                        (
                            url.path == "/oss/smoke/attachment/course/lesson-smoke.webm"
                            or url.path.startswith(
                                "/oss/smoke/attachment/course/resources/"
                            )
                        )
                        and url.query
                    )
                )
            )
        ):
            self.errors.append(f"Unexpected asset {url.path}")
            route.abort()
            return
        target = url.path + (("?" + url.query) if url.query else "")
        # Forward browser credentials unchanged, never inject a test identity.
        headers = {
            k: v
            for k, v in req.all_headers().items()
            if k.lower()
            in (
                "authorization",
                "cookie",
                "content-type",
                "accept",
                "origin",
                "referer",
                "range",
                "sec-fetch-site",
            )
        }
        res = self.b.request(target, req.method, headers, req.post_data_buffer or b"")
        if res["status"] >= 400:
            self.errors.append(f"{req.method} {url.path}: HTTP {res['status']}")
        if "application/json" in res["type"]:
            code = json.loads(res["body"]).get("code")
            if code:
                self.errors.append(f"{req.method} {url.path}: code {code}")
        route.fulfill(
            status=res["status"],
            body=res["body"],
            content_type=res["type"],
            headers={
                "cache-control": res["cache"] or "no-store",
                **({"set-cookie": res["cookie"]} if res.get("cookie") else {}),
                **({"content-range": res["range"]} if res.get("range") else {}),
                **({"accept-ranges": res["accept"]} if res.get("accept") else {}),
            },
        )

    def page(self):
        context = self.browser.new_context(
            viewport={"width": 1165, "height": 901},
            locale="zh-CN",
            timezone_id="Asia/Shanghai",
            reduced_motion="reduce",
            service_workers="block",
            permissions=["clipboard-write", "clipboard-read"],
        )
        context.route("**/*", self.route)
        p = context.new_page()
        self.pages.append(p)
        p.set_default_timeout(5000)
        p.on("pageerror", lambda e: self.errors.append(str(e)[:240]))
        p.on(
            "console",
            lambda msg: (
                self.errors.append(msg.text[:160])
                if msg.type in ("error", "warning")
                else None
            ),
        )
        return p

    def login(self, name):
        p = self.page()
        self.go(p, "login?next=/home", ".login-form")
        p.locator(".login-form [name=username]").fill(name)
        p.locator(".login-form [name=password]").fill(self.b.password)
        expect(p.locator(".login-form .btn.large")).to_be_disabled()
        p.locator("#accepted").check()
        p.locator(".login-form .btn.large").click()
        expect(p.locator(".status-rail")).to_be_visible()
        expect(
            p.locator(".status-person > div a[href$=profile] strong").first
        ).to_contain_text(name)
        return p

    @staticmethod
    def go(p, target, ready):
        if p.url == ORIGIN + "/#/" + target:
            p.reload()
        else:
            p.goto(ORIGIN + "/#/" + target)
        p.locator(ready).first.wait_for()
        p.evaluate("document.fonts.ready")

    def learn(self, p, target, ready):
        cid = target.split("/")[1]
        self.go(
            p,
            target,
            f'.enroll-preview[data-course-id="{cid}"] .course-enroll, .core-classroom[data-course-id="{cid}"]',
        )
        if p.locator(".enroll-preview").count():
            expect(p.locator(".progress, video")).to_have_count(0)
            p.locator(".course-enroll").click()
        p.locator(ready).first.wait_for()
        p.evaluate("document.fonts.ready")

    def shot(self, p, name):
        # Cards can be mounted but still inert beneath the list placeholder.
        expect(
            p.locator(".collection[aria-busy=true], .preview-loading")
        ).to_have_count(0)
        p.evaluate("document.fonts.ready")
        assert p.evaluate("document.documentElement.scrollWidth <= innerWidth + 1"), (
            "overflow",
            name,
        )
        assert not p.locator("a a, button a, a button").count(), (
            "nested control",
            name,
        )
        assert name not in self.shots, ("duplicate browser check", name)
        if self.output:
            p.screenshot(path=self.output / f"{name}.png", animations="disabled")
        self.shots.append(name)
        assert not self.errors, self.errors

    def publish(self, p, kind, title, text):
        path = {
            "paper": "projects/new?type=paper",
            "project": "projects/new",
            "article": "write",
        }[kind]
        self.go(p, path, ".write-title")
        p.locator(".write-title").fill(title)
        p.locator(".write-body").fill(text)
        p.locator(".publish-story").click()
        expect(p.locator(".submission-row").filter(has_text=title)).to_contain_text(
            "AI 审核中"
        )
        assert not self.errors, self.errors


@contextmanager
def chromium(b, root, output):
    with sync_playwright() as pw:
        browser = pw.chromium.launch()
        app = BrowserApp(b, browser, root, output)
        try:
            yield app
            assert not app.errors, app.errors
        except Exception:
            for i, p in enumerate(app.pages):
                # Only test pages. Never log request headers, credentials, cookies or JWTs.
                if p.is_closed():
                    continue
                print(
                    "At",
                    p.url.split("#/")[-1][:80],
                    p.locator(".toast, [role=alert]").all_text_contents(),
                )
                if output:
                    p.screenshot(
                        path=output / f"failure-{i}.png",
                        animations="disabled",
                        mask=[p.locator("[type=password]")],
                        timeout=3500,
                    )
            print("Browser diagnostics:", app.errors[:8])
            raise
        finally:
            browser.close()


def browser_session_check(app):
    """Independent tabs share login, logout and account changes, never drafts."""
    first = app.page()
    app.go(first, "login", ".login-form")
    context = first.context
    second = context.new_page()
    second.set_default_timeout(6000)
    app.go(second, "login", ".login-form")
    expect(first.locator("#remember")).to_be_checked()
    expect(first.locator("#accepted")).not_to_be_checked()

    def submit(page, name, remember):
        page.locator("[name=username]").fill(name)
        page.locator("[name=password]").fill(app.b.password)
        page.locator("#remember").set_checked(remember)
        page.locator("#accepted").check()
        page.locator(".login-form .btn.large").click()
        for tab in (first, second):
            expect(tab.locator(".rail-user strong").first).to_contain_text(name)
            assert tab.evaluate("""() => {
                const key = 'starisle.session.v1'
                return !localStorage.getItem(key) && !sessionStorage.getItem(key) &&
                   !document.cookie.includes('starisle') &&
                   !!localStorage.getItem('starisle.browser.v1')
            }""")
        cookies = context.cookies(ORIGIN)
        assert len(cookies) == 1
        cookie = cookies[0]
        assert cookie["name"] == "__Host-starisle" and cookie["httpOnly"]
        assert cookie["secure"] and cookie["sameSite"] == "Lax"
        assert (cookie["expires"] > 0) == remember

    submit(first, "writer", True)
    first.reload()
    expect(first.locator(".status-rail")).to_be_visible()
    app.go(first, "write", ".write-title")
    first.locator(".write-title").fill("writer-only draft")
    first.locator(".write-body").fill("draft body")
    first.wait_for_function(
        """() => Object.entries(localStorage).some(([k,v]) =>
            k.startsWith('starisle.workspace.') && v.includes('writer-only draft'))"""
    )
    fresh = context.new_page()
    fresh.goto(ORIGIN + "/")
    expect(fresh.locator(".rail-user strong").first).to_contain_text("writer")
    expect(fresh).to_have_url(ORIGIN + "/#/home")
    # Re-entering a bookmarked /#/ can notify the router without a reload.
    app.go(fresh, "profile", ".profile-header")
    fresh.goto(ORIGIN + "/#/")
    expect(fresh).to_have_url(ORIGIN + "/#/home")
    expect(fresh.locator(".status-rail")).to_be_visible()
    app.go(fresh, "#academies", ".landing #academies")
    fresh.locator(".footer-line a[href$='#/']").click()
    expect(fresh).to_have_url(ORIGIN + "/#/")
    expect(fresh.locator(".landing .hero")).to_be_visible()
    fresh.close()
    app.go(second, "settings?tab=account", ".settings .logout")
    second.locator(".settings .logout").click()
    for tab in (first, second):
        expect(tab.locator(".login-form")).to_be_visible()
    assert not context.cookies(ORIGIN)
    submit(second, "reader", False)
    expect(first.locator(".write-title")).to_have_count(0)
    app.go(first, "home", ".status-rail")
    expect(first.locator(".rail-user strong").first).to_contain_text("reader")
    app.go(first, "settings?tab=account", ".settings .logout")
    first.locator(".settings .logout").click()
    for tab in (first, second):
        expect(tab.locator(".login-form")).to_be_visible()
    submit(first, "writer", False)
    app.go(first, "write", ".write-title")
    expect(first.locator(".write-title")).to_have_value("writer-only draft")
    second.close()
    first.close()
    print("PASS: same-browser login, new tab, reopen URL, logout and draft isolation")


def navigation_check(b, app):
    b.login("writer")
    b.call(
        "writer",
        "project",
        {
            "kind": "paper",
            "title": "Observation notes",
            "subject": 3,
            "intro": "A short experiment",
            "tags": ["Vision"],
        },
    )
    b.review("approve")
    page = app.login("reader")
    page.emulate_media(reduced_motion="no-preference")
    page.locator(".post-genre button").filter(has_text="Vision").click()
    expect(page.locator(".topic-panel .active")).to_contain_text("Vision")
    expect(page.locator("[data-kind=paper]")).to_contain_text("Observation notes")
    for path, ready in (
        ("projects", ".works"),
        ("settings", ".settings"),
        ("messages", ".mail-shell"),
    ):
        page.locator(f'.site-rail nav a[href="#/{path}"]').click()
        expect(page.locator(ready)).to_be_visible()
        assert page.locator("#content > .enter").evaluate(
            "el => getComputedStyle(el).animationName === 'appear' && el.getBoundingClientRect().top === 0"
        )
    page.locator(".site-rail .brand").click()
    expect(page).to_have_url(ORIGIN + "/#/home")
    page.set_viewport_size({"width": 390, "height": 844})
    expect(page.locator(".mobile .brand")).to_have_attribute("href", "#/home")
    # At this height the operator's extra entries used to shift by 64px
    # when the daily check-in moved from the sidebar to the dashboard.
    operator = app.login("operator")
    operator.set_viewport_size({"width": 1158, "height": 901})
    expect(operator.locator(".status-rail .daily-inline")).to_be_visible()
    nav = operator.locator(".site-rail nav a")
    positions = "links => links.map(a => a.getBoundingClientRect().top)"
    initial = nav.evaluate_all(positions)
    operator.locator('.site-rail nav [href="#/settings"]').click()
    expect(operator.locator(".rail-bottom .study-streak")).to_be_visible()
    assert nav.evaluate_all(positions) == initial
    operator.locator('.site-rail nav [href="#/points"]').click()
    expect(operator.locator(".wallet")).to_be_visible()
    expect(operator.locator(".rail-bottom .study-streak")).not_to_be_visible()
    assert nav.evaluate_all(positions) == initial
    print("PASS: paper topic link, stable navigation and signed-in home")


def passkey_check(app):
    """Enroll and use an ephemeral Chromium authenticator through the real routes."""
    from starisle_auth_browser import enroll_authenticator

    p = app.login("member")
    cdp = p.context.new_cdp_session(p)
    cdp.send("WebAuthn.enable")
    device = {
        "options": {
            "protocol": "ctap2",
            "transport": "internal",
            "hasResidentKey": True,
            "hasUserVerification": True,
            "isUserVerified": True,
            "automaticPresenceSimulation": True,
        }
    }
    original = cdp.send("WebAuthn.addVirtualAuthenticator", device)
    app.go(p, "settings?tab=account", ".add-key")
    p.locator(".add-key").click()
    form = p.locator(".passkey-form")
    form.locator("[name=keyLabel]").fill("Browser smoke")
    form.locator("[name=password]").fill(app.b.password)
    form.locator(".primary").click()
    keys = p.locator(".credentials strong")
    expect(keys).to_have_text("Browser smoke")
    p.locator(".rename-key").click()
    form.locator("[name=password]").fill(app.b.password)
    expect(form.locator(".primary")).to_be_disabled()
    form.locator("[name=keyLabel]").fill("Laptop")
    form.locator(".primary").click()
    expect(keys).to_have_text("Laptop")

    # Cancel the system prompt. The original credential must still sign in.
    p.evaluate("""() => {
        navigator.credentials.create = async () => {
            delete navigator.credentials.create;
            throw new DOMException('Cancelled', 'NotAllowedError');
        };
    }""")
    p.locator(".replace-key").click()
    form.locator("[name=password]").fill(app.b.password)
    form.locator(".primary").click()
    expect(form.locator("[role=alert]")).to_be_visible()
    form.locator(".border").click()
    expect(keys).to_have_text("Laptop")
    p.locator(".settings .logout").click()

    requests = []

    def record_request(req):
        if "/auth/passkey/" in req.url:
            requests.append(urlsplit(req.url).path)

    p.on("request", record_request)
    p.set_viewport_size({"width": 390, "height": 844})
    button = p.locator(".passkey-login")
    consent = p.locator("#accepted")
    hint = p.locator("#agreement-hint")
    button.click()
    expect(hint).to_be_visible()
    expect(consent).to_be_focused()
    expect(consent).not_to_be_checked()
    assert consent.evaluate("""el => {
        const center = node => {
            const rect = node.getBoundingClientRect();
            return rect.top + rect.height / 2;
        };
        return Math.abs(center(el) - center(el.labels[0])) <= 1;
    }""")
    app.shot(p, "passkey-consent")
    consent.check()
    expect(hint).to_have_count(0)
    assert not requests, "No challenge before explicit login with consent"
    button.click()
    expect(p.locator(".feed-head")).to_be_visible()
    assert requests == ["/v1/auth/passkey/start", "/v1/auth/passkey/finish"]
    app.go(p, "settings?tab=account", ".credentials strong")
    expect(p.locator(".credentials small")).to_contain_text("上次使用")
    app.shot(p, "passkey-used")
    backup = enroll_authenticator(app, p)
    consent.check()
    with p.expect_response("**/auth/passkey/finish") as login:
        button.click()
    result = login.value.json()["data"]
    assert result.get("two_factor_ticket") and not result.get("token")
    p.locator("[name=second-factor]").fill(backup[0])
    assert not p.evaluate("sessionStorage.getItem('starisle.session.v1')")
    p.locator(".login-form .btn.large").click()
    expect(p.locator(".feed-head")).to_be_visible()
    # Complete replacement on a different virtual device with the second factor enabled.
    app.go(p, "settings?tab=account", ".replace-key")
    cdp.send("WebAuthn.removeVirtualAuthenticator", original)
    cdp.send("WebAuthn.addVirtualAuthenticator", device)
    p.locator(".replace-key").click()
    form.locator("[name=keyLabel]").fill("New device")
    form.locator("[name=password]").fill(app.b.password)
    expect(form.locator(".primary")).to_be_disabled()
    form.locator("[name=code]").fill(backup[1])
    form.locator(".primary").click()
    expect(consent).to_be_visible()
    consent.check()
    button.click()
    p.locator("[name=second-factor]").fill(backup[2])
    p.locator(".login-form .btn.large").click()
    expect(p.locator(".feed-head")).to_be_visible()
    app.go(p, "settings?tab=account", ".credentials strong")
    expect(keys).to_have_text(["New device"])
    p.locator(".remove-key").click()
    form.locator("[name=password]").fill(app.b.password)
    form.locator("[name=code]").fill(backup[3])
    form.locator(".primary").click()
    expect(consent).to_be_visible()
    print(
        "PASS: passkey rename, cancellation, sign-in, replacement and removal with 2FA"
    )


def contact_check(b, app, mode):
    """Exercise contact enrollment with the local delivery stub and real permissions."""
    phone = mode == "phone"
    p = app.page()
    if not phone:
        p.set_viewport_size({"width": 390, "height": 844})
    # Profile cache entries outlive the temporary PostgreSQL schema.
    name = "stu" + secrets.token_hex(4) if phone else "visitor"
    target = "login?mode=register&next=/courses" if phone else "login"
    app.go(p, target, ".login-form")
    p.locator(".login-form [name=username]").fill(name)
    p.locator(".login-form [name=password]").fill(b.password)
    if phone:
        p.locator(".login-form select").select_option("teen")
        expect(p.locator(".login-form [type=checkbox]:not(#remember)")).to_have_count(2)
        p.locator(".login-form [type=checkbox]").first.check()
    p.locator("#accepted").check()
    p.locator(".login-form .btn.large").click()
    if not phone:
        expect(p.locator(".verification-hint")).to_be_visible()
        app.shot(p, "contact-welcome")
        app.go(p, "courses", ".contact-verification")
    panel = p.locator(".contact-verification")
    address = panel.locator("[name=address]")
    send = panel.locator(".send-code")
    password = panel.locator("[name=password]")
    submit = panel.locator("button[type=submit]")
    expect(address).to_be_visible()
    expect(password).to_have_count(int(phone))
    expect(send).to_be_disabled()
    b.login(name)
    before = b.call(name, "identity")
    assert before["needs_contact_verification"]
    assert "course.view" not in before["permissions"]
    app.shot(p, "contact-" + mode)
    if phone:
        p.set_viewport_size({"width": 390, "height": 844})
        app.shot(p, "contact-mobile-phone")
    contact = "+8613800000001" if phone else "student@example.invalid"
    address.fill(contact)
    send.click()
    expect(panel.locator("[role=status]")).to_be_visible()
    expect(send).to_be_disabled()
    panel.locator("[name=code]").fill("123456")
    if phone:
        expect(submit).to_be_disabled()
        b.call(
            name,
            "user/contact/verify",
            {"mode": mode, "address": contact, "code": "123456", "password": "wrong"},
            denied=True,
        )
        assert b.call(name, "identity")["needs_contact_verification"]
        password.fill(b.password)
    submit.click()
    expect(p.locator(".course-catalog")).to_be_visible()
    expect(p.locator(".course-card").first).to_be_visible()
    app.shot(p, "contact-verified-" + mode)
    after = b.call(name, "identity")
    assert not after.get("needs_contact_verification")
    assert {"course.view", "message.initiate"} <= set(after["permissions"])
    assert not {"phone", "email", "password"}.intersection(after["user"])
    app.go(p, "settings?tab=account", ".settings-inner")
    expect(panel).to_have_count(0)
    assert contact not in p.url
    assert contact not in p.locator("body").inner_text()
    assert not p.evaluate(
        "(s) => [localStorage,sessionStorage].some(db => JSON.stringify(db).includes(s))",
        contact,
    )
    print(f"PASS: {mode} verification, permissions refreshed and course resumed")


def markdown_check(app, video):
    """Render authored content, local media and literal HTML through the real editor."""
    p = app.login("writer")
    app.go(p, "write", ".write-title")
    expect(p.locator('button[data-key="bold"] svg.icon path').first).to_have_attribute(
        "d", re.compile("^M")
    )
    p.locator(".write-title").fill("模型评估记录")
    body = p.locator(".write-body")
    body.fill(
        "# 评估方法\n\n"
        "> **准确率** 与 *召回率*\n下一行\n\n"
        "3. 训练\n4. 验证\n\n"
        "|指标|值|\n|:---|---:|\n|准确率|95%|\n\n"
        "~~旧结果~~、`<sample>`、<i>原文</i> 和 $x^2$\n\n$$x+y$$\n\n"
        "[文档](https://example.org/docs) ![远程图片](https://example.org/image.png)\n\n"
        "```python\nprint('a < b')\n```\n"
    )
    files = {
        "image": Path(__file__).resolve().parents[1]
        / "web/public/icons/apple-touch-icon.png",
        "file": {"name": "notes.txt", "mimeType": "text/plain", "buffer": b"notes"},
    }
    if video:
        files["video"] = video
    for index, (kind, source) in enumerate(files.items(), 1):
        body.press("Control+End")
        with p.expect_file_chooser() as chooser:
            p.locator(f'[data-key="{kind}"]').click()
        chooser.value.set_files(source)
        expect(body).to_have_value(re.compile(f"#asset-{index}"))
    p.locator(".preview-toggle").click()
    preview = p.locator(".draft-preview .rich-copy")
    expect(preview.locator("h2")).to_have_text("评估方法")
    expect(preview.locator("blockquote strong")).to_have_text("准确率")
    expect(preview.locator("blockquote em")).to_have_text("召回率")
    expect(preview.locator("blockquote br")).to_have_count(1)
    expect(preview.locator("ol")).to_have_attribute("start", "3")
    expect(preview.locator("td").last).to_have_css("text-align", "right")
    expect(preview.locator("s")).to_have_text("旧结果")
    expect(preview.locator("p > code")).to_have_text("<sample>")
    expect(preview.locator("pre code.language-python")).to_contain_text("a < b")
    expect(preview).to_contain_text("<i>原文</i>")
    expect(preview.locator("i")).to_have_count(0)
    expect(preview.locator(".katex")).to_have_count(2)
    expect(preview.locator(".katex-display")).to_be_visible()
    link = preview.get_by_role("link", name="文档")
    expect(link).to_have_attribute("href", "https://example.org/docs")
    expect(link).to_have_attribute("target", "_blank")
    expect(link).to_have_attribute("rel", "noopener noreferrer nofollow")
    expect(preview).to_contain_text("远程图片")
    expect(preview.locator("img")).to_have_count(1)
    expect(preview.locator(".attached-image")).to_have_attribute(
        "src", re.compile("^blob:")
    )
    expect(preview.locator(".attached-file")).to_have_attribute("download", "notes.txt")
    if video:
        expect(preview.locator("video[controls]")).to_have_attribute(
            "src", re.compile("^blob:")
        )
    app.shot(p, "writer-markdown")
    p.close()


def workspace_check(app):
    """Upgrade a signed-in v1 workspace, then protect a newer edit from a second tab."""
    p = app.login("writer")
    title = "保留这份草稿"
    markdown = "## 研究记录\n\n<b>文本</b> 与 $x^2$"
    uid = p.evaluate("localStorage.getItem('starisle.browser.v1').split('.')[0]")
    assert uid and int(uid) > 0
    key = f"starisle.workspace.v1.{uid}"
    legacy = {
        "lang": "zh",
        "role": "member",
        "student": {},
        "admin": {},
        "labs": {},
        "member": {
            "articleDraft": {
                "title": title,
                "body": markdown,
                "category": "note",
                "tags": ["实验"],
                "updated": 1700000000000,
            },
            "notes": {"11/1": "旧笔记"},
            "watched": {"11/2": [[0, 12]]},
        },
    }
    p.evaluate("([k, v]) => localStorage.setItem(k, JSON.stringify(v))", [key, legacy])
    p.reload()
    p.locator(".rail-bottom .language").click()
    expect(p.locator("html")).to_have_attribute("lang", "en")
    app.go(p, "write", ".write-title")
    expect(p.locator(".write-title")).to_have_value(title)
    expect(p.locator(".share-note")).to_contain_text("will be public")
    body = p.locator(".write-body")
    expect(body).to_have_value(markdown)
    bold = p.locator('[data-key="bold"]')
    expect(bold).to_have_attribute("title", "Bold")
    body.press("Control+End")
    bold.click()
    expect(body).to_have_value(re.compile(r"\*\*.+\*\*$"))
    p.locator('[data-key="undo"]').click()
    expect(body).to_have_value(markdown)
    expect(p.locator(".publish-story")).to_be_enabled()
    app.shot(p, "writer-restored")
    p.locator(".preview-toggle").click()
    preview = p.locator(".draft-preview .rich-copy")
    expect(preview.locator(".katex")).to_be_visible()
    expect(preview).to_contain_text("<b>文本</b>")
    expect(preview.locator("b")).to_have_count(0)
    expect(p.locator(".draft-preview .story-tags")).to_contain_text("实验")
    p.set_viewport_size({"width": 390, "height": 820})
    app.shot(p, "writer-mobile-preview")
    p.locator(".preview-toggle").click()
    p.locator(".write-title").fill(title + " v2")
    p.reload()
    expect(p.locator(".write-title")).to_have_value(title + " v2")
    expect(p.locator("html")).to_have_attribute("lang", "en")

    def snapshot():
        return p.evaluate("k => JSON.parse(localStorage.getItem(k))", key)

    saved = snapshot()
    for field in ("notes", "watched"):
        assert saved["member"][field] == legacy["member"][field]
    p.set_viewport_size({"width": 320, "height": 700})
    app.shot(p, "writer-narrow")
    p.set_viewport_size({"width": 390, "height": 820})
    other = p.context.new_page()
    try:
        other.goto(ORIGIN + "/#/")
        saved["member"]["articleDraft"]["title"] = "另一个标签页的新内容"
        other.evaluate(
            "([k, v]) => localStorage.setItem(k, JSON.stringify(v))", [key, saved]
        )
        body.fill("本页的编辑不能覆盖另一页")
        expect(p.locator(".storage-warning")).to_be_visible()
        expect(p.locator(".publish-story")).to_be_disabled()
        assert snapshot() == saved
    finally:
        other.close()
    app.shot(p, "writer-conflict")


def browser_smoke(b, root, output):
    with chromium(b, root, output) as app:
        guest = app.page()
        app.go(guest, "", ".landing #academies")
        app.shot(guest, "landing")
        writer = app.login("writer")
        reader = app.login("reader")
        app.publish(
            writer,
            "paper",
            "小样本学习中的数据划分",
            "## 实验设置\n测试集与训练集相互独立。",
        )
        app.shot(writer, "submission")
        app.go(reader, "projects", ".works .empty")
        expect(reader.locator(".project-tile")).to_have_count(0)
        observer = app.login("observer")
        app.go(observer, "review", ".core-empty")
        expect(observer.locator(".review-row")).to_have_count(0)
        expect(observer.locator(".manual-tools")).to_contain_text("AI 转交")
        expect(observer.locator(".approve")).to_have_count(0)
        app.shot(observer, "ai-review")
        app.go(observer, "review?tab=history", ".decision-log .log-link")
        expect(observer.locator(".decision-log")).to_contain_text("AI 审核中")
        expect(observer.locator(".log-link")).to_contain_text("小样本学习中的数据划分")
        observer.locator(".log-link").click()
        expect(observer.locator(".review-detail")).to_contain_text("实验设置")
        expect(
            observer.locator(".review-detail .approve,.review-detail .reject")
        ).to_have_count(0)
        observer.locator(".return-link").click()
        expect(observer.locator(".decision-log .log-link")).to_be_visible()
        b.review("outage", pending=1)
        app.go(reader, "projects", ".works .empty")
        b.review("retry")
        observer.get_by_role("button", name="刷新", exact=True).click()
        expect(observer.locator(".decision-log .core-kind")).to_contain_text("已通过")
        expect(observer.locator(".decision-log")).not_to_contain_text("等待重试")
        expect(observer.locator(".decision-log")).not_to_contain_text("正在审核")
        app.shot(observer, "review-history")
        app.go(observer, "review", ".manual-tools")
        app.go(reader, "home", "[data-kind=paper]")
        print(
            "OK: guest, three real sign-ins, paper held on outage, read-only admin and AI retry"
        )
        app.shot(reader, "reader")
        paper = reader.locator("[data-kind=paper]")
        paper.locator(".reaction.like").click()
        expect(paper.locator(".reaction.like")).to_have_text("1")
        paper.locator(".card-more").click()
        paper.locator(".entry-share").click()
        reader.locator(".copy-link").click()
        expect(paper.locator(".entry-share")).to_have_text("1")
        reader.keyboard.press("Escape")
        assert "/#/projects/" in reader.evaluate("navigator.clipboard.readText()")
        app.go(writer, "points?tab=ledger", ".funds strong")
        expect(writer.locator(".funds strong")).to_have_text("375")
        app.shot(writer, "wallet")
        paper.locator(".card-dislike").click()
        expect(paper).to_have_count(0)
        app.go(reader, "home?tab=hidden", ".card-more")
        paper.locator(".card-more").click()
        expect(paper.locator(".card-dislike")).to_have_attribute("aria-pressed", "true")
        paper.locator(".card-dislike").click()
        expect(paper).to_have_count(0)
        app.go(reader, "home", "[data-kind=paper]")
        expect(paper.locator(".reaction.like")).to_have_attribute(
            "aria-pressed", "false"
        )
        paper.locator(".reaction.like").click()
        expect(paper.locator(".reaction.like")).to_have_text("1")
        app.go(reader, "settings?tab=prefs", ".personalization .switch")
        expect(reader.locator(".personalization .switch")).to_have_attribute(
            "aria-checked", "false"
        )
        reader.locator(".personalization .switch").click()
        expect(reader.locator(".personalization .switch")).to_have_attribute(
            "aria-checked", "true"
        )
        app.go(reader, "home", ".feed-utility")
        expect(reader.locator(".feed-utility")).to_contain_text("已开启")
        reader.locator(".status-rail .daily-inline .daily-claim").click()
        expect(
            reader.locator(".status-rail .daily-inline .streak-caption .claimed")
        ).to_contain_text("已打卡")
        expect(reader.locator(".status-rail .daily-inline .daily-line")).to_be_visible()
        app.shot(reader, "checked-in")
        print("OK: author +350+10+15, dislike, restore, opt-in ranking, daily quote")
        app.publish(writer, "project", "测试集检查工具", "避免重复使用训练样本。")
        b.review("reject")
        app.go(writer, "profile?tab=submissions", ".submission-row .returned")
        app.go(reader, "projects", "[data-kind=paper]")
        expect(reader.locator("[data-kind=project]")).to_have_count(0)
        app.publish(
            writer,
            "article",
            "如何记录实验结果",
            "## 记录方法\n固定随机种子，记录数据与指标。",
        )
        app.go(reader, "columns", ".columns .empty")
        b.review("approve")
        app.go(reader, "columns", "[data-kind=article]")
        reader.locator(".blog-line h2").click()
        expect(reader.locator(".story")).to_contain_text("固定随机种子")
        app.go(writer, "points", ".funds strong")
        expect(writer.locator(".funds strong")).to_have_text("425")
        app.go(writer, "home", ".compose-button")
        writer.locator(".compose-button").click()
        writer.locator(".composer .compose-option").first.click()
        writer.locator(".composer .topic-select input").fill("数据采样")
        writer.locator(".composer textarea").fill("今天试了分层抽样，欢迎讨论。")
        writer.locator(".composer .publish-foot button").click()
        expect(writer.locator(".composer")).to_have_count(0)
        expect(writer.locator(".own-post")).to_contain_text("分层抽样")
        expect(writer.locator(".own-post")).to_contain_text("审核中")
        app.go(reader, "home?tab=mine", ".personal-nav")
        expect(reader.locator(".own-post")).to_have_count(0)
        app.go(observer, "review", ".review-row")
        expect(observer.locator(".review-row")).to_contain_text("仅查看")
        expect(observer.locator(".approve")).to_have_count(0)
        observer.locator(".review-row .task-open").click()
        expect(observer.locator(".review-detail")).to_contain_text("分层抽样")
        expect(
            observer.locator(".review-detail .approve,.review-detail .reject")
        ).to_have_count(0)
        observer.locator(".return-link").click()
        expect(observer.locator(".review-row")).to_be_visible()
        reviewer = app.login("reviewer")
        app.go(reviewer, "review", ".approve")
        app.shot(reviewer, "assigned")
        reviewer.locator(".approve").click()
        reviewer.locator("dialog .btn.primary").click()
        expect(reviewer.locator(".core-empty")).to_be_visible()
        writer.locator(".activity-refresh").click()
        expect(writer.locator(".own-post")).to_have_count(0)
        expect(writer.locator("[data-kind=post]")).to_contain_text("分层抽样")
        # A rejected post stays private and the author gets the submitted reason.
        app.go(writer, "home", ".compose-button")
        writer.locator(".compose-button").click()
        writer.locator(".composer .compose-option").first.click()
        writer.locator(".composer .topic-select input").fill("提交记录")
        writer.locator(".composer textarea").fill("本条需要修改再发布。")
        writer.locator(".composer .publish-foot button").click()
        expect(writer.locator(".own-post")).to_contain_text("审核中")
        reviewer.get_by_role("button", name="刷新", exact=True).click()
        reviewer.locator(".review-row .btn.border").click()
        reviewer.locator("dialog textarea").fill("补充实验步骤")
        reviewer.locator("dialog .btn.primary").click()
        expect(reviewer.locator(".core-empty")).to_be_visible()
        writer.locator(".activity-refresh").click()
        expect(writer.locator(".own-post")).to_contain_text("未通过")
        expect(writer.locator(".own-post")).to_contain_text("补充实验步骤")
        app.shot(writer, "returned-post")
        app.go(reader, "home", "[data-kind=post]")
        expect(
            reader.locator(".feed-card").filter(has_text="修改再发布")
        ).to_have_count(0)
        app.shot(reader, "feed")
        reader.get_by_role("button", name="话题", exact=True).click()
        reader.locator(".topic-panel button").filter(has_text="数据采样").click()
        expect(reader.locator(".feed-card")).to_contain_text("分层抽样")
        reader.get_by_role("button", name="推荐", exact=True).click()
        reader.locator("[data-kind=paper] .reaction.comment").click()
        expect(reader.locator(".discussion")).to_be_visible()
        reader.locator(".discussion .comment-input textarea").fill("测试集如何划分？")
        reader.locator(".discussion .writing-actions .btn.primary").click()
        expect(reader.locator(".discussion .comment-input textarea")).to_have_value("")
        app.shot(reader, "drawer")
        reviewer.get_by_role("button", name="刷新", exact=True).click()
        expect(reviewer.locator(".review-row")).to_contain_text("测试集如何划分")
        reviewer.locator(".task-open").click()
        expect(reviewer.locator(".review-reading")).to_contain_text("测试集如何划分")
        context_link = reviewer.locator('.review-detail a[href*="#/projects/"]')
        expect(context_link).to_have_count(1)
        reviewer.locator(".approve").click()
        reviewer.locator("dialog .btn.primary").click()
        expect(reviewer.locator(".core-empty")).to_be_visible()
        # Verify the live drawer before any navigation could refresh it.
        comment = reader.locator(".discussion .comment-group").filter(
            has_text="测试集如何划分"
        )
        expect(comment).to_be_visible(timeout=11000)
        expect(comment).not_to_contain_text("审核中", timeout=11000)
        reader.keyboard.press("Escape")
        reader.locator("[data-kind=paper] .post-text").click()
        expect(reader.locator(".comment-group")).to_contain_text("测试集如何划分")
        reader.locator(".comment-group .person-link").first.click()
        expect(reader.locator(".profile-header")).to_contain_text("reader")
        app.go(reader, "home?tab=mine", ".activity-card")
        reader.locator(".member-links button").last.click()
        expect(reader.locator(".activity-card")).to_contain_text("测试集如何划分")
        app.shot(reader, "comment-activity")
        reader.locator(".activity-card .comment-origin").click()
        expect(reader.locator(".comment-group")).to_contain_text("测试集如何划分")
        app.go(reader, "review", ".profile")
        expect(reader.locator(".core-review")).to_have_count(0)
        print(
            "OK: returned project, approved article, manual assignment, reviewed comment, profile and unauthorized UI guard"
        )
        classroom_check(app, reader)
        program_check(app, reader)
        app.go(reader, "points?tab=ledger", ".funds strong")
        expect(reader.locator(".funds strong")).to_have_text("195")
        app.shot(reader, "learning-ledger")
        mobile_check(app, reader)
        reader.set_viewport_size({"width": 1158, "height": 901})
        profile_check(app, writer, reader, observer, reviewer)
        manager = app.login("groupadmin")
        member_link = ".profile a[href*='manage?tab=access&access=101']"
        app.go(manager, "members/101", member_link)
        manager.locator(member_link).click()
        expect(manager.locator(".access-info")).to_contain_text("writer")
        expect(manager.locator(".access-info .effective")).to_contain_text("投稿专栏")
        app.shot(manager, "access")
        expect(manager.locator(".edit-access")).to_have_count(0)
        limited = manager
        manager = app.login("operator")
        app.go(manager, "settings?access=101", ".edit-access")
        manager.locator(".edit-access").click()
        expect(manager.locator("[data-group=admin]")).to_be_enabled()
        manager.locator("[data-group=smoke_writer]").uncheck()
        manager.locator(".selection .btn.primary").click()
        expect(manager.locator("dialog")).to_contain_text("移除")
        manager.locator(".confirm-access").click()
        expect(manager.locator(".access-info .effective")).not_to_contain_text(
            "投稿专栏"
        )
        manager = limited
        app.go(manager, "settings?access=105", ".access-info")
        expect(manager.locator(".access-info")).to_contain_text("siteadmin")
        expect(manager.locator(".access-info .effective")).not_to_contain_text(
            "人工审核"
        )
        expect(manager.locator(".edit-access")).to_have_count(0)
        app.go(writer, "write", ".profile")
        expect(writer.locator(".profile a[href='#/write']")).to_have_count(0)
        print(
            "OK: no obsolete UI grant after role change, no nested controls or viewport overflow"
        )
        print(
            f"PASS: {b.requests} browser/API requests, {len(app.shots)} page checks, clean console"
        )


def profile_check(app, writer, reader, observer, reviewer):
    app.go(reader, "settings", ".profile-edit")
    expect(reader.locator(".profile-edit input[type=file]")).to_have_count(0)
    reader.locator("[name=display]").fill("银河读者")
    reader.locator(".save-profile .btn.primary").click()
    expect(reader.locator(".profile-edit [role=status]")).to_contain_text("已提交审核")
    app.go(writer, "members/102", ".profile-header")
    expect(writer.locator(".profile-header")).not_to_contain_text("银河读者")
    app.go(observer, "review", ".core-review")
    observer.get_by_role("button", name="刷新", exact=True).click()
    expect(observer.locator(".review-row")).to_contain_text("银河读者")
    expect(observer.locator(".approve")).to_have_count(0)
    app.go(reviewer, "review", ".core-review")
    reviewer.get_by_role("button", name="刷新", exact=True).click()
    expect(reviewer.locator(".review-row")).to_contain_text("银河读者")
    reviewer.locator(".approve").click()
    reviewer.locator("dialog .btn.primary").click()
    expect(reviewer.locator(".core-empty")).to_be_visible()
    app.go(writer, "members/102", ".profile-header")
    expect(writer.locator(".profile-header")).to_contain_text("银河读者")
    app.go(writer, "settings", ".profile-edit")
    writer.locator(".profile-edit input[type=file]").first.set_input_files(
        Path(__file__).resolve().parents[1] / "web/public/icons/apple-touch-icon.png"
    )
    expect(writer.locator(".visual-sample .people img")).to_be_visible()
    app.shot(writer, "avatar-preview")
    writer.locator(".save-profile .btn.primary").click()
    expect(writer.locator(".profile-edit [role=status]")).to_contain_text("已提交审核")
    reviewer.get_by_role("button", name="刷新", exact=True).click()
    expect(reviewer.locator(".review-avatar")).to_be_visible()
    expect(reviewer.locator(".approve")).to_be_visible()
    assert reviewer.locator(".review-avatar").evaluate(
        "el=>el.complete && el.naturalWidth>0"
    )
    app.shot(reviewer, "avatar-review")
    reviewer.locator(".review-row .actions .btn.border").click()
    reviewer.locator("dialog textarea").fill("请勿使用他人标识")
    reviewer.locator("dialog .btn.primary").click()
    expect(reviewer.locator(".core-empty")).to_be_visible()
    writer.reload()
    expect(writer.locator(".profile-edit")).to_be_visible()
    expect(writer.locator(".profile-edit .person-link img")).to_have_count(0)
    app.shot(writer, "profile-settings")
    print(
        "OK: private profile draft, nickname approval, avatar return, audit read-only"
    )


def classroom_check(app, reader):
    teacher = app.login("teacher")
    app.learn(teacher, "learn/902", ".core-classroom")
    expect(teacher.locator(".edit-quiz")).to_have_count(0)
    expect(teacher.locator(".site-rail, .workspace")).to_have_count(0)
    expect(teacher.locator(".learn-top")).to_be_visible()
    expect(teacher.locator(".outline-list")).to_be_visible()
    for path, name, question in [
        ("learn/901", "lesson", "用哪部分数据评价模型？"),
        ("learn/901/final", "final", "评估泛化性能应选择哪组数据？"),
    ]:
        app.learn(teacher, path, ".edit-quiz")
        teacher.locator(".edit-quiz").click()
        form = teacher.locator(".quiz-form")
        form.locator("[name=question]").fill(question)
        form.locator("[name=choice]").nth(0).fill("训练样本")
        form.locator("[name=choice]").nth(1).fill("独立测试样本")
        form.locator("[name=solution]").select_option("2")
        if name == "final":
            form.locator("[name=certificate]").fill("视觉模型评估 · 学习证明")
            app.shot(teacher, "teacher")
        form.locator(".btn.primary").click()
        expect(teacher.locator(".core-quiz")).to_contain_text(question)
    app.learn(reader, "learn/901/final", ".core-quiz")
    expect(reader.locator(".core-quiz")).to_contain_text("通过全部课节")
    expect(reader.locator(".edit-quiz, .grade")).to_have_count(0)
    app.go(reader, "courses", ".course-card")
    entry = reader.locator(".course-card").filter(has_text="视觉模型评估")
    expect(entry.locator(".save")).to_have_attribute("aria-pressed", "false")
    entry.locator(".save").click()
    expect(entry.locator(".save")).to_have_attribute("aria-pressed", "true")
    reader.reload()
    reader.locator(".menu-tabs button").nth(2).click()
    expect(reader.locator(".course-card")).to_have_count(1)
    expect(entry.locator(".cert-icon")).to_be_visible()
    app.shot(reader, "course-saved")
    entry.locator("h3").click()
    expect(reader.locator(".grade")).to_be_visible()
    expect(reader.locator(".site-rail,.workspace")).to_have_count(0)
    expect(reader.locator(".grade")).to_be_disabled()
    reader.locator(".class-notes").click()
    reader.locator("dialog textarea").fill("## Review data split")
    reader.keyboard.press("Escape")
    reader.locator(".class-discuss").click()
    expect(reader.locator("dialog .comment-thread")).to_be_visible()
    reader.keyboard.press("Escape")
    reader.locator("input[name=answer]").nth(0).check()
    reader.locator(".grade").click()
    expect(reader.locator(".core-quiz")).to_contain_text("再想一想")
    app.shot(reader, "quiz")
    reader.locator("input[name=answer]").nth(1).check()
    reader.locator(".grade").click()
    expect(reader.locator(".passed")).to_be_visible()
    reader.locator(".go-final").click()
    expect(reader.locator(".core-quiz legend")).to_contain_text("评估泛化性能")
    reader.locator("input[name=answer]").nth(1).check()
    reader.locator(".grade").click()
    expect(reader.locator(".core-certificate")).to_contain_text(
        "视觉模型评估 · 学习证明"
    )
    reader.reload()
    expect(reader.locator(".core-certificate")).to_be_visible()
    app.shot(reader, "certificate")
    reader.locator('.learn-top a[href="#/courses"]').first.click()
    reader.locator(".menu-tabs button").nth(1).click()
    expect(entry.locator(".course-track")).to_contain_text("100%")
    expect(entry.locator(".save")).to_have_attribute("aria-pressed", "true")
    app.shot(reader, "course-resume")
    entry.locator(".save").click()
    expect(entry.locator(".save")).to_have_attribute("aria-pressed", "false")
    app.go(teacher, "courses", ".course-card")
    expect(
        teacher.locator(".course-card").filter(has_text="视觉模型评估").locator(".save")
    ).to_have_attribute("aria-pressed", "false")
    app.go(reader, "points", ".funds strong")
    expect(reader.locator(".funds strong")).to_have_text("95")
    print(
        "OK: teaching scope, quiz editor, prerequisite, wrong answer, server grading, certificate & persistence"
    )


def program_check(app, reader):
    admin = app.login("operator")
    app.go(admin, "programs", ".create-program")
    admin.locator(".create-program").click()
    form = admin.locator(".program-editor")
    form.locator("[name=category]").select_option("共学")
    form.locator("[name=title]").fill("课程项目展示")
    form.locator("[name=location]").fill("线上")
    form.locator(".markdown-field textarea").fill("介绍一项可验证的实验。")
    for index, offset in enumerate((-3600, 3600)):
        stamp = time.gmtime(time.time() + 8 * 3600 + offset)
        form.locator("[type=datetime-local]").nth(index).fill(
            time.strftime("%Y-%m-%dT%H:%M", stamp)
        )
    form.locator("[name=points]").fill("100")
    icon = Path(__file__).resolve().parents[1] / "web/public/icons/apple-touch-icon.png"
    with admin.expect_response("**/v1/attachment") as upload:
        form.locator(".markdown-field [type=file]").set_input_files(str(icon))
    photo = upload.value.json()["data"]["content"]
    expect(form.locator(".inline-image")).to_be_enabled()
    form.locator(".publish-event").click()
    expect(admin.locator(".program-grid .program")).to_contain_text("课程项目展示")
    app.go(reader, "programs", ".program-grid .program")
    reader.locator(".program-primary").click()
    expect(reader.locator(".roster")).to_have_count(0)
    reader.locator(".join-program").click()
    expect(reader.locator(".join-program")).to_contain_text("取消报名")
    app.go(reader, "home", ".status-rail .agenda-entry")
    expect(reader.locator(".status-rail .agenda-entry")).to_contain_text("进行中")
    admin.locator(".program-primary").click()
    admin.locator(".roster").click()
    admin.locator(".confirm-attendance").click()
    expect(admin.locator("dialog .approved")).to_be_visible()
    app.go(reader, "programs?mine=1", ".program-grid .program")
    expect(reader.locator(".program-grid .program")).to_contain_text("已参加")

    # Reuse one harmless local asset in distinct slots. The cover is separate.
    app.b.login("operator")
    call = app.b.call
    item = call("operator", "community/programs")["items"][0]
    endpoint = "admin/community/program"
    images = [{"slot": n, "url": photo} for n in range(1, 102)]
    call("operator", endpoint, dict(item, images=images), denied=True)
    album = "\n".join(f"![图 {n}](#asset-{n})" for n in range(1, 101))
    call(
        "operator",
        endpoint,
        dict(item, images=images[:100], cover=photo, description=album),
    )
    target = f"programs/{item['id']}"
    app.go(admin, target + "/edit", ".inline-image")
    form.locator(".markdown-field [type=file]").set_input_files(str(icon))
    expect(form.locator("[role=alert]")).to_contain_text("100")
    app.go(reader, target, ".program-gallery")
    expect(reader.locator(".slide-strip img")).to_have_count(100)
    expect(reader.locator(".slide-actions span")).to_have_text("1 / 100")
    print("OK: program authoring, 100 images plus cover, attendance and wallet")


def mobile_check(app, p):
    for width in (390, 320):
        p.set_viewport_size({"width": width, "height": 820})
        for target, ready in [
            ("home", ".feed-card"),
            ("home?tab=mine", ".personal-nav"),
            ("projects", "[data-kind=paper]"),
            ("columns", "[data-kind=article]"),
            ("courses", ".course-card"),
            ("learn/901/final", ".core-certificate"),
            ("points?tab=rules", ".level-line"),
            ("programs", ".program-grid .program"),
            ("profile", ".profile-header"),
            ("settings", ".profile-edit"),
        ]:
            app.go(p, target, ready)
            app.shot(
                p,
                (
                    "mine"
                    if target == "home?tab=mine"
                    else target.split("/")[0].split("?")[0]
                )
                + f"-{width}",
            )


def enrollment_check(app, writer, reader):
    app.go(writer, "columns", ".interview-tag")
    writer.locator(".interview-tag").click()
    expect(writer.locator(".interview-tag")).to_have_attribute("aria-pressed", "true")
    app.go(reader, "courses", ".course-card")
    card = reader.locator(".course-card").filter(has_text="视觉模型评估")
    expect(card.locator(".course-track")).to_have_count(0)
    expect(reader.locator(".course-card").first).to_be_visible()
    expect(reader.locator(".preview-loading")).to_have_count(0)
    app.shot(reader, "courses-before-enrollment")
    card.locator("h3").click()
    expect(reader.locator(".enroll-preview")).to_be_visible()
    expect(reader.locator(".progress,video")).to_have_count(0)
    app.shot(reader, "course-syllabus")
    app.go(reader, "courses", ".course-card")
    expect(card.locator(".course-track")).to_have_count(0)
    card.locator(".course-enroll").click()
    expect(reader.locator(".core-classroom")).to_be_visible()
    app.go(reader, "courses", ".course-resume")
    expect(card.locator(".course-track")).to_contain_text("0%")
    expect(card.locator(".course-resume")).to_be_visible()
    expect(reader.locator(".preview-loading")).to_have_count(0)
    app.shot(reader, "courses-enrolled")
    card.locator(".course-resume").click()
    expect(reader.locator(".core-classroom")).to_be_visible()
    expect(reader.locator(".enroll-preview")).to_have_count(0)
    print("PASS: interview tag, enrollment, explicit progress and resume")


def collaboration_check(b, root, output):
    """Use distinct signed student and teacher contexts and a fresh fixture."""
    with chromium(b, root, output) as app:
        writer = app.login("writer")
        teacher = app.login("teacher")
        reader = app.login("reader")
        enrollment_check(app, writer, reader)
        app.go(writer, "messages", ".correspondent")
        expect(writer.locator(".mail-list")).not_to_contain_text("reader")
        app.shot(writer, "contacts")
        writer.get_by_label("私聊 teacher", exact=True).click()
        writer.locator(".mail-compose textarea").fill(
            "老师好，想请你帮忙看看这份论文的实验设计。"
        )
        writer.locator("button.send").click()
        expect(writer.locator(".waiting")).to_be_visible()
        app.go(teacher, "messages", ".correspondent .mail-info")
        recent = teacher.locator(".mail-info .open-chat").first
        expect(recent).to_have_attribute("href", "#/messages/101")
        expect(teacher.locator(".mail-meta b")).to_have_text("1")
        # A failed history read must leave the contact and its unread mark intact.
        teacher.route(
            "**/v1/user/chat/history?*",
            lambda route: route.fulfill(json={"code": 500, "msg": "请稍后重试"}),
            times=1,
        )
        requests = []

        def track_room(req):
            requests.append(urlsplit(req.url).path)

        teacher.on("request", track_room)
        recent.click()
        expect(teacher).to_have_url(ORIGIN + "/#/messages/101")
        expect(teacher.locator(".room-error [role=alert]")).to_be_visible()
        expect(teacher.locator(".mail-meta b")).to_have_text("1")
        expect(teacher.locator(".mail-compose textarea")).to_have_count(0)
        teacher.locator(".room-error button").click()
        expect(teacher.locator(".bubble")).to_contain_text("实验设计")
        expect(teacher.locator(".mail-meta b")).to_have_count(0)
        teacher.remove_listener("request", track_room)
        assert "/v1/identity" not in requests
        teacher.go_back()
        expect(teacher.locator(".mail-blank.initial")).to_be_visible()
        recent.press("Enter")
        expect(teacher.locator(".bubble")).to_contain_text("实验设计")
        teacher.locator(".mail-compose textarea").fill(
            "可以。先把对照组的结果补上，我们再看分析。"
        )
        teacher.locator(".send").click()
        expect(teacher.locator(".bubble")).to_have_count(2)
        writer.locator(".mail-refresh").click()
        expect(writer.locator(".bubble")).to_have_count(2)
        app.shot(writer, "messages")
        writer.evaluate("window.contacts = document.querySelector('.mail-list')")
        composer = writer.locator(".mail-compose textarea")
        composer.fill("给老师的草稿")
        other = writer.locator(".open-chat.text-link").first
        other.click()
        expect(composer).to_have_value("")
        expect(writer.locator(".bubble")).to_have_count(0)
        composer.fill("另一位联系人的草稿")
        writer.locator(".mail-info .open-chat").first.click()
        expect(composer).to_have_value("给老师的草稿")
        expect(writer.locator(".bubble")).to_have_count(2)
        assert writer.evaluate(
            "window.contacts === document.querySelector('.mail-list')"
        )
        composer.clear()
        writer.set_viewport_size({"width": 390, "height": 844})
        app.shot(writer, "messages-390")
        writer.locator(".mail-back").click()
        stamp = writer.locator(".mail-meta time").first
        expect(stamp).to_be_visible()
        box = stamp.bounding_box()
        writer.mouse.click(box["x"] + box["width"] / 2, box["y"] + box["height"] / 2)
        expect(writer.locator(".bubble")).to_have_count(2)
        writer.set_viewport_size({"width": 1165, "height": 901})
        app.go(reader, "members/101", ".profile-header")
        expect(reader.locator(".profile-chat")).to_have_count(0)
        app.go(writer, "projects/new?type=paper", ".write-title")
        expect(writer.locator(".share-note")).to_contain_text("审核通过后")
        writer.locator(".write-title").fill("一组可复现的实验")
        writer.locator(".write-body").fill("## 实验设计\n请结合图 1 理解这组测试。")
        writer.locator(".credit-editor .add-member").click()
        writer.locator(".select-credit").select_option("second")
        writer.locator(".lookup input").fill("reader")
        writer.locator(".lookup input").press("Enter")
        writer.locator(".invite-person").click()
        writer.locator(".add-member").click()
        writer.locator(".select-credit").select_option("author")
        writer.locator(".lookup input").fill("teacher")
        writer.locator(".lookup input").press("Enter")
        writer.locator(".invite-person").click()
        expect(writer.locator(".credit-row")).to_have_count(2)
        app.shot(writer, "team-editor")
        writer.locator("input[type=file]").first.set_input_files(
            Path(__file__).resolve().parents[1]
            / "web/public/icons/apple-touch-icon.png"
        )
        expect(writer.locator(".write-body")).to_have_value(re.compile("#asset-"))
        writer.locator(".publish-story").click()
        expect(
            writer.locator(".submission-row").filter(has_text="可复现")
        ).to_contain_text("AI 审核中")
        b.review("approve", images=1)
        for u in (teacher, reader):
            app.go(u, "messages?tab=invites", ".credit-invite")
            app.shot(
                u, "credit-invite-teacher" if u == teacher else "credit-invite-reader"
            )
            u.locator(".accept").click()
            expect(u.locator(".credit-invite")).to_have_count(0)
        app.go(writer, "projects", ".project-tile")
        writer.locator(".project-tile h3").filter(has_text="可复现").click()
        expect(writer.locator(".credit-line")).to_have_count(3)
        writer.locator(".gallery-main img").scroll_into_view_if_needed()
        writer.wait_for_function(
            "document.querySelector('.gallery-main img')?.naturalWidth===180"
        )
        app.shot(writer, "team-detail")
        app.go(writer, "write", ".write-title")
        writer.locator(".write-title").fill("图文实验")
        writer.locator(".write-body").fill("## 实验记录\n一个最小演示。")
        writer.locator("input[type=file]").first.set_input_files(
            Path(__file__).resolve().parents[1]
            / "web/public/icons/apple-touch-icon.png"
        )
        expect(writer.locator(".write-body")).to_have_value(re.compile("#asset-"))
        writer.locator(".publish-story").click()
        expect(
            writer.locator(".submission-row").filter(has_text="图文实验")
        ).to_contain_text("AI 审核中")
        b.review("approve", images=1)
        app.go(writer, "columns", ".blog-line")
        writer.locator(".blog-line h2").filter(has_text="图文实验").click()
        picture = writer.locator(".story .rich-copy .attached-image")
        picture.scroll_into_view_if_needed()
        assert (
            picture.evaluate("async i=>{await i.decode();return i.naturalWidth}") == 180
        )
        expect(writer.locator(".story .gallery-main")).to_have_count(0)
        app.shot(writer, "article-upload")
        for who in (reader, writer):
            app.go(who, "home?tab=mine", ".personal-nav")
            expect(who.locator(".personal-nav button").first).to_contain_text("1")
            who.locator(".personal-nav button").first.click()
            expect(who.locator(".personal-nav button").first).to_have_attribute(
                "aria-pressed", "true"
            )
            expect(who.locator(".feed-card")).to_have_count(1)
            expect(who.locator(".feed-card")).to_contain_text("一组可复现")
            app.shot(who, "my-collaborations" if who == reader else "my-publications")
        app.go(reader, "members/101", ".profile-follow")
        expect(reader.locator(".profile-chat")).to_have_count(0)
        reader.locator(".profile-follow").click()
        expect(reader.locator(".profile-follow")).to_have_attribute(
            "aria-pressed", "true"
        )
        app.go(reader, "home?tab=following", "[data-kind=paper]")
        expect(reader.locator(".feed-card")).to_have_count(2)
        app.go(reader, "members/101", ".profile-follow")
        expect(reader.locator(".profile-follow")).to_have_attribute(
            "aria-pressed", "true"
        )
        reader.locator(".profile-follow").click()
        expect(reader.locator(".profile-follow")).to_have_attribute(
            "aria-pressed", "false"
        )
        app.go(reader, "members/103", ".profile-chat")
        reader.locator(".profile-chat").click()
        expect(reader.locator(".mail-compose")).to_be_visible()
        print(
            f"PASS: {b.requests} team & message HTTP requests, {len(app.shots)} browser checks, clean console"
        )


def playback_check(b, app, q):
    # A valid answer alone may not release a lesson with required video.
    b.login("reader")
    b.login("writer")
    evidence = dict(
        ref_id=933,
        attachment_id=923,
        from_ms=0,
        to_ms=24000,
        duration_ms=24000,
        ended=True,
    )
    request = dict(
        course_id=903,
        checkpoint_id=q["id"],
        revision=q["revision"],
        choice=1,
        videos=[evidence],
    )

    def denied(**changes):
        b.call("reader", "course/answer", dict(request, **changes), denied=True)

    denied()
    denied(videos=[])
    b.call("reader", "course/attachment?id=933&download=true", denied=True)
    denied()
    p = app.login("reader")
    single = b.call("reader", "course?id=904")["course"]
    assert single["has_course_video"] and "video_url" not in single
    assert "attachment/course/" not in str(single)
    b.call(None, "course/video?id=904", denied=True)
    app.learn(p, "learn/904", ".core-classroom video")
    p.wait_for_function("document.querySelector('video').duration === 24")
    expect(p.locator(".site-rail,.grade,.complete-resource")).to_have_count(0)
    expect(p.locator(".course-recording")).to_have_count(1)
    app.shot(p, "legacy-recording")
    target = "learn/903/913"
    app.learn(p, target, ".core-classroom .watch-first")
    p.wait_for_function("document.querySelector('video')?.duration === 24")
    expect(p.locator(".watch-first")).to_be_visible()
    app.shot(p, "video-enter")
    v = p.locator("video")
    assert v.evaluate("v=>v.paused && !v.autoplay && v.preload==='metadata'")
    v.evaluate("v=>{v.playbackRate=4;return v.play()}")
    p.wait_for_function("document.querySelector('video').currentTime>3")
    v.evaluate("v=>v.pause()")
    p.wait_for_timeout(350)
    app.learn(p, target, ".core-classroom video")
    p.wait_for_function("document.querySelector('video').currentTime>=2")
    v.evaluate("v=>{v.currentTime=v.duration-1; v.playbackRate=4; return v.play()}")
    expect(p.locator(".coverage button")).to_be_visible()
    expect(p.locator(".watch-first")).to_be_visible()
    expect(p.locator(".grade")).to_have_count(0)
    app.shot(p, "video-skipped")
    for change in (
        dict(ended=False),
        dict(to_ms=2000),
        dict(from_ms=23000),
        dict(ref_id=934),
        dict(attachment_id=924),
    ):
        denied(videos=[dict(evidence, **change)])
    b.call("writer", "course/answer", request, denied=True)
    p.locator(".coverage button").click()
    expect(p.locator(".coverage")).to_contain_text("100%", timeout=12000)
    expect(p.locator(".watch-first")).to_have_count(0)
    p.locator(".core-quiz input").first.check()
    p.locator("button.grade").click()
    expect(p.locator(".passed")).to_be_visible()
    app.shot(p, "video-graded")
    assert b.call("reader", "course/answer", request)["awarded"] == 0
    p.set_viewport_size({"width": 320, "height": 780})
    app.go(p, target, ".passed")
    expect(p.locator(".coverage")).to_contain_text("100%")
    app.shot(p, "video-320")
    app.learn(p, "learn/901/911", ".core-classroom h1")
    expect(p.locator("video")).to_have_count(0)
    other = app.login("writer")
    app.learn(other, target, ".watch-first")
    expect(other.locator(".coverage")).to_contain_text("0%")
    ov = other.locator("video")
    ov.evaluate("v=>{v.playbackRate=8;return v.play()}")
    expect(other.locator(".coverage")).to_contain_text("100%", timeout=12000)
    other.locator(".core-quiz input").first.check()
    other.locator("button.grade").click()
    expect(other.locator(".passed")).to_be_visible()
    assert not app.errors, app.errors
    print(
        f"PASS: {b.requests} playback HTTP requests, {len(app.shots)} browser checks, clean console"
    )


def seed_program(b):
    # Minimal editable examples. All state changes go through the real application.
    b.login("teacher")
    b.login("operator")
    now = int(time.time())
    program = b.call(
        "operator",
        "admin/community/program",
        {
            "title": "项目交流会（测试）",
            "category": "共学",
            "location": "线上",
            "description": "用一个实验介绍你的项目。",
            "starts_on": now - 600,
            "ends_on": now + 86400,
            "points": 100,
        },
    )

    for who in ("writer", "reader"):
        b.login(who)
        b.call(
            who,
            "community/participation",
            dict(program_id=program["id"], action="join"),
        )

    confirmed = b.call(
        "operator",
        "community/participation",
        dict(program_id=program["id"], action="confirm", user_id=101),
    )
    assert confirmed["attended"]


def operations_check(b, app):
    seed_program(b)
    admin = app.login("operator")
    app.go(admin, "manage", ".management")
    expect(admin.locator(".management .menu-tabs a")).to_have_count(6)
    expect(admin.locator(".label-manager")).to_contain_text("AI 工程")

    def new_label(title):
        admin.locator(".new-label").click()
        admin.locator("dialog [name=name]").fill(title)
        admin.locator("dialog .btn.primary").click()
        expect(
            admin.locator(".label-manager .admin-row").filter(has_text=title)
        ).to_have_count(1)

    new_label("基础数学")
    app.shot(admin, "manage-courses")
    app.go(admin, "manage?tab=labels", ".label-manager [data-scope=subject]")
    new_label("语音识别")
    admin.locator("[data-scope=topic]").click()
    new_label("向量检索")
    app.shot(admin, "manage-topics")
    # Exempt users publish ordinary posts immediately. Even a mismatched
    # selection in Topics must not hide the result of an accepted submit.
    exempt = app.login("authoradmin")
    app.go(exempt, "home?tab=topics&topic=向量检索", ".compose-button")
    exempt.locator(".compose-button").click()
    exempt.locator(".composer .topic-select input").fill("阅读笔记")
    exempt.locator(".composer textarea").fill("把这份读书笔记分享给大家。")
    exempt.locator(".composer .publish-foot button").click()
    expect(exempt.locator(".personal-nav")).to_be_visible()
    expect(
        exempt.locator("[data-kind=post]").filter(has_text="读书笔记")
    ).to_have_count(1)
    expect(exempt.locator(".own-post")).to_have_count(0)
    app.shot(exempt, "post-direct")
    app.go(admin, "manage?tab=programs", ".manager-intro .btn.primary")
    admin.locator(".manager-intro .btn.primary").click()
    expect(admin.locator(".program-editor [name=category]")).to_be_visible()
    app.go(admin, "manage?tab=groups", ".add-group")
    expect(admin.locator("[data-key=smoke_teacher]")).to_be_visible()
    admin.locator(".add-group").click()
    form = admin.locator(".group-form")
    form.locator("[name=groupName]").fill("运营专员")
    form.locator("[name=key]").fill("custom_ops")
    form.locator("[value='rewards.manage']").check()
    form.locator("[value='taxonomy.manage']").check()
    app.shot(admin, "manage-newgroup")
    form.locator(".btn.primary").click()
    form.locator(".btn.primary").click()
    expect(admin.locator("[data-key=custom_ops]")).to_be_visible()
    app.shot(admin, "manage-groups")
    admin.locator("[data-key=custom_ops]").get_by_role(
        "button", name="编辑", exact=True
    ).click()
    expect(form.locator("[value='taxonomy.manage']")).to_be_checked()
    form.locator(".remove-group").click()
    form.locator(".btn.primary").click()
    expect(admin.locator("[data-key=custom_ops]")).to_have_count(0)
    app.go(admin, "manage?tab=rewards", ".new-reward")
    admin.locator(".new-reward").click()
    form = admin.locator(".reward-form")
    form.locator("[name=name]").fill("联调兑换品")
    form.locator("[name=cost]").fill("35")
    form.locator("[name=active]").check()
    form.locator("[name=picture]").set_input_files(
        str(
            Path(__file__).resolve().parents[1]
            / "web/public/icons/apple-touch-icon.png"
        )
    )
    expect(form.locator("img")).to_be_visible()
    form.locator(".btn.primary").click()
    expect(admin.locator(".reward-line")).to_contain_text("联调兑换品")
    expect(admin.locator(".reward-line img")).to_be_visible()
    app.shot(admin, "manage-reward-create")
    writer = app.login("writer")
    before = b.call("writer", "community/wallet")["balance"]
    app.go(writer, "points?tab=redeem", ".reward-line")
    expect(writer.locator(".redeem")).to_be_enabled()
    writer.locator(".redeem").click()
    expect(writer.locator("dialog")).to_contain_text("35")
    writer.locator(".reward-form .btn.primary").click()
    expect(writer.locator(".order-line")).to_contain_text("待处理")
    expect(writer.locator(".redeem")).to_be_disabled()
    expect(writer.locator(".funds strong")).to_have_text(str(before - 35))
    app.shot(writer, "reward-ordered")
    admin.locator(".refresh-orders").click()
    admin.locator(".cancel-order").click()
    admin.locator(".reward-form .btn.primary").click()
    expect(admin.locator(".order-line")).to_contain_text("积分已退回")
    expect(admin.locator(".reward-line")).to_contain_text("1 / 1")
    writer.reload()
    expect(writer.locator(".funds strong")).to_have_text(str(before))
    expect(writer.locator(".redeem")).to_be_enabled()
    writer.locator(".redeem").click()
    writer.locator(".reward-form .btn.primary").click()
    expect(writer.locator(".order-line")).to_have_count(2)
    admin.locator(".refresh-orders").click()
    admin.locator(".fulfill-order").click()
    admin.locator(".reward-form .btn.primary").click()
    expect(admin.locator(".order-line").first).to_contain_text("已发放")
    app.shot(admin, "manage-reward-orders")
    assert b.call("writer", "community/wallet")["balance"] == before - 35
    for target, ready in [
        ("manage?tab=labels", ".new-label"),
        ("manage?tab=rewards", ".reward-line"),
        ("manage?tab=groups", ".add-group"),
    ]:
        admin.set_viewport_size({"width": 390, "height": 844})
        app.go(admin, target, ready)
        app.shot(admin, "mobile-" + target.split("=")[-1])
    app.go(admin, "manage?tab=access", ".access-search")
    admin.locator(".access-search [name=user_id]").fill("@reader")
    admin.locator(".access-search .btn").click()
    expect(admin.locator(".access-info")).to_contain_text("reader")
    app.shot(admin, "mobile-access")
    app.go(writer, "manage", ".profile")
    expect(writer.locator(".management")).to_have_count(0)
    print(
        f"PASS: {b.requests} operations requests, {len(app.shots)} page checks including groups, labels, rewards and refunds"
    )


def materials_check(b, app, video):

    seed_program(b)
    from test_starisle import seed_resources

    video_path = video
    source = seed_resources(b, video_path)
    p = app.login("teacher")
    app.go(p, "studio/new", ".studio .details-edit")
    p.locator(".details-edit .pair-field input").first.fill("课堂资料编排")
    p.locator(".details-edit .pair-field textarea").first.fill("视频与讲义")
    p.locator(".studio .menu-tabs button").nth(1).click()
    for kind, title, file in [
        (
            "file",
            "输入记录",
            dict(
                name="notes.md", mimeType="text/markdown", buffer=b"sample material\n"
            ),
        ),
        ("video", "一次预测", str(video_path)),
    ]:
        p.locator(".new-unit").click()
        p.locator(".unit-type").select_option(kind)
        p.locator(".edit-unit .pair-field input").first.fill(title)
        picker = p.locator(".edit-unit [type=file]")
        if kind == "file":
            assert ".json" not in picker.get_attribute("accept")
            picker.set_input_files(
                dict(name="other.json", mimeType="application/json", buffer=b"{}")
            )
            expect(p.locator(".edit-unit")).to_contain_text("列出的文件格式")
            picker.evaluate("""input=>{
              const d=new DataTransfer();
              const file=new File(["sample"],"large.pdf",{type:"application/pdf"});
              // Exercise the browser size guard without allocating a 2 GiB fixture.
              Object.defineProperty(file,"size",{value:2**31+1});
              d.items.add(file);
              input.files=d.files;input.dispatchEvent(new Event("change",{bubbles:true}));
            }""")
            expect(p.locator(".edit-unit")).to_contain_text("单个课件不得超过 2 GiB")
        picker.set_input_files(file)
        expect(p.locator(".edit-unit")).to_contain_text(
            "notes.md" if kind == "file" else "lesson-1.webm"
        )
        p.locator(".edit-unit textarea").first.fill("课节说明")
    p.locator("[aria-label=上移]").click()
    p.locator(".new-unit").click()
    p.locator(".unit-type").select_option("file")
    p.locator(".edit-unit .pair-field input").first.fill("权重对照")
    p.locator("button.asset-select").click()
    expect(p.locator(".resource-line")).to_have_count(1)
    app.shot(p, "choose-material")
    p.locator(".resource-line .btn").click()
    expect(p.locator(".current-asset")).to_contain_text("weights.csv")
    p.locator(".edit-unit textarea").first.fill("查看对照表")
    app.shot(p, "lesson-file")
    p.locator(".studio .menu-tabs button").nth(3).click()
    p.locator(".template-edit input[type=checkbox]").check()
    p.locator(".template-edit .pair-field input").first.fill("课堂资料编排 · 结课证书")
    app.shot(p, "certificate-settings")
    p.locator(".publish-course").first.click()
    target = p.locator(".studio-list article").filter(has_text="课堂资料编排")
    expect(target).to_have_count(1)
    cid = int(
        target.locator("a[href*='/studio/']").get_attribute("href").split("/")[-1]
    )
    edition = b.call("teacher", f"admin/course/edition?course_id={cid}")
    assert edition[
        "completion_certificate"
    ] == "课堂资料编排 · 结课证书" and not edition.get("final")
    extra = b.call("teacher", f"admin/course/edition?course_id={source}")["lessons"][0][
        "attachments"
    ][0]
    edition["lessons"][0]["attachments"].append(extra)
    b.call("teacher", "admin/course/edition", edition)
    s = app.login("reader")
    app.learn(s, f"learn/{cid}", ".classroom video")
    expect(s.locator(".complete-resource")).to_be_disabled()
    before = b.call("reader", "community/wallet")["balance"]
    early = b.call("reader", f"course/checkpoints?course_id={cid}")["resources"]
    for state in early:
        b.call(
            "reader",
            "course/library",
            dict(
                course_id=cid,
                lesson_id=state["lesson_id"],
                action="complete",
                revision=state["revision"],
            ),
            denied=True,
        )
    player = s.locator(".classroom video")
    player.evaluate("v=>{v.volume=.36;v.playbackRate=3;return v.play()}")
    s.wait_for_function("document.querySelector('video').currentTime>2.3")
    # Simulate an expired local stream without waiting an hour or accessing OSS.
    # Reauthorization must reuse the player, keep playback settings and restore position.
    with s.expect_response(
        lambda r: "/v1/course/attachment?" in r.url and r.status == 200
    ):
        player.evaluate(
            "v=>{v.pause();v.dataset.recovery='same';v.dispatchEvent(new Event('error'))}"
        )
    s.wait_for_function("""() => {
        const v = document.querySelector('video')
        return v.dataset.recovery==='same' && !v.paused && v.currentTime>=1 && v.playbackRate===3
    }""")
    assert player.evaluate("v=>v.volume===.36")
    player.evaluate("v=>{v.playbackRate=8}")
    print("PASS: automatic playback reauthorization, continuity and settings")
    expect(s.locator(".lecture-parts [aria-current=step]")).to_contain_text("1")
    expect(s.locator(".reader")).not_to_contain_text(".webm")
    assert s.locator(".reader video").get_attribute("controlslist") == "nodownload"
    app.shot(s, "learner-video")
    expect(s.locator(".lecture-parts [aria-current=step]")).to_contain_text(
        "2", timeout=9000
    )
    expect(s.locator(".complete-resource")).to_be_disabled()
    s.wait_for_function(
        "!document.querySelector('video').paused && document.querySelector('video').currentTime>0.05"
    )
    assert s.locator("video").evaluate("v=>v.playbackRate===8 && v.volume===.36")
    app.shot(s, "playing-second")
    expect(s.locator(".complete-resource")).to_be_enabled(timeout=12000)
    s.locator(".complete-resource").click()
    expect(s.locator(".resource-finished")).to_be_visible()
    s.reload()
    expect(s.locator(".resource-finished")).to_be_visible()
    s.locator(".next-unit").click()
    for index, filename in enumerate(("notes.md", "weights.csv")):
        expect(s.locator(".reader")).to_contain_text(filename)
        expect(s.locator(".complete-resource")).to_be_disabled()
        if not index:
            app.shot(s, "learner-download")
        s.locator(".core-form button").filter(has_text=filename).click()
        expect(s.locator(".complete-resource")).to_be_enabled()
        s.locator(".complete-resource").click()
        expect(s.locator(".resource-finished")).to_be_visible()
        if not index:
            s.locator(".next-unit").click()
    expect(s.locator(".classroom")).to_contain_text("100%")
    assert not s.locator(".quiz-form").count()
    assert b.call("reader", "community/wallet")["balance"] == before
    shelf = b.call("reader", "course?id=" + str(cid))["course"]["shelf"]
    assert shelf["completed"] and shelf["passed"] == 3 and shelf["certificate"], shelf
    app.shot(s, "course-nonquiz")
    expect(s.locator(".core-certificate")).to_contain_text("课堂资料编排 · 结课证书")
    s.locator(".core-certificate a").click()
    expect(s.locator(".profile")).to_contain_text("课堂资料编排", timeout=9000)
    app.shot(s, "profile-certificate")
    print("files, ordering, playback, non-quiz persistence and points OK")
    print(f"PASS: {b.requests} material requests, {len(app.shots)} page checks")


def alerts_and_badges(b, app):
    for a in ("reader", "teacher", "writer", "operator", "admin", "reviewer"):
        b.login(a)
    op = app.login("operator")
    admin = app.login("admin")
    reviewer = app.login("reviewer")
    writer = app.login("writer")
    reader = app.login("reader")
    teacher = app.login("teacher")
    review = '.site-rail a[href*="/review"] .nav-counter'
    messages = '.site-rail a[href$="/messages"] .nav-counter'
    app.go(reviewer, "review?tab=posts", ".core-empty")
    app.go(admin, "review?tab=reports", ".report-inbox")
    app.go(op, "review?tab=reports", ".report-inbox")
    app.go(writer, "home", ".compose-button")
    writer.locator(".compose-button").click()
    writer.locator(".composer .compose-option").first.click()
    writer.locator(".composer .topic-select input").fill("课程讨论")
    writer.locator(".composer textarea").fill(
        "想请教大家如何开始学习人工智能，欢迎讨论。"
    )
    writer.locator(".composer .publish-foot button").click()
    expect(writer.locator(".own-post")).to_contain_text("审核中")
    b.review("uncertain")
    expect(reviewer.locator(review)).to_have_text("1", timeout=12000)
    expect(reviewer.locator(".approve")).to_be_visible()
    app.shot(reviewer, "manual-notification")
    reviewer.locator(".approve").click()
    reviewer.locator("dialog .btn.primary").click()
    expect(reviewer.locator(review)).to_have_count(0, timeout=10000)
    expect(writer.locator(".own-post")).to_have_count(0, timeout=10500)
    expect(writer.locator("[data-kind=post]")).to_contain_text("开始学习")
    post = b.call("reader", "community/feed")["items"][0]
    print(
        "PASS: AI handoff, manual assignment, live navigation counters and author feed"
    )
    b.call(
        "admin",
        "community/report",
        dict(
            kind="post",
            target_id=post["id"],
            category="privacy",
            details="请帮忙核查这一条动态",
        ),
    )
    expect(op.locator(review)).to_have_text("1", timeout=12000)
    expect(op.locator(".report-inbox .ticket")).to_have_count(1, timeout=9000)
    expect(admin.locator(".mine-report")).to_contain_text(
        "待其他管理员处理", timeout=10000
    )
    expect(admin.locator(review)).to_have_count(0)
    expect(admin.locator(".ticket button")).to_have_count(0)
    app.shot(admin, "submitted-report")
    app.shot(op, "report-alert")
    expect(op.locator(".ticket .report-original")).to_have_attribute(
        "href", "#/posts/" + str(post["id"])
    )
    op.locator(".ticket .report-original").click()
    expect(op.locator(".content")).to_contain_text("开始学习")
    app.go(op, "review?tab=reports", ".report-inbox .ticket")
    ticket = b.call("operator", "admin/community/reports")["items"][0]
    op.locator(".ticket button").first.click()
    reason = op.locator("dialog .resolve-form textarea")
    reason.fill("正在核对这条动态")
    b.call(
        "reader",
        "community/report",
        dict(kind="user", target_id=101, category="privacy", details="请核对公开资料"),
    )
    expect(op.locator(review)).to_have_text("2", timeout=12000)
    expect(reason).to_have_value("正在核对这条动态")
    op.keyboard.press("Escape")
    expect(op.locator(".report-inbox .ticket")).to_have_count(2, timeout=6500)
    other = next(
        item
        for item in b.call("operator", "admin/community/reports")["items"]
        if item["kind"] == "user"
    )
    b.call(
        "operator",
        "admin/community/report",
        dict(id=other["id"], action="dismiss", resolution="资料未涉及个人信息"),
    )
    print(
        "PASS: second report during an open decision preserves input and catches up on cancel"
    )
    b.call(
        "operator",
        "admin/community/report",
        dict(id=ticket["id"], action="dismiss", resolution="未涉及个人信息"),
    )
    expect(admin.locator(".report-inbox .ticket")).to_have_count(0, timeout=12000)
    print("PASS: reporter visibility, recusal, report-only alert, resolution")
    question = b.call(
        "reader",
        "post/comment",
        dict(
            post_id=post["id"],
            contents=[dict(type=2, sort=1, content="请问活动的地点？")],
            users=[],
        ),
    )
    b.review("approve")
    answer = b.call(
        "writer",
        "post/comment/reply",
        dict(comment_id=question["id"], at_user_id=102, content="本次会场尚未确定。"),
    )
    b.review("approve")
    for typ, target, prefix in (
        ("comment", question["id"], "c-"),
        ("reply", answer["id"], "r-"),
    ):
        b.call(
            "admin",
            "community/report",
            dict(
                kind=typ, target_id=target, category="other", details="请核对活动信息"
            ),
        )
        app.go(op, "review?tab=reports", ".ticket .report-original")
        anchor = op.locator(".ticket .report-original")
        key = prefix + str(target)
        expect(anchor).to_have_attribute("href", f"#/posts/{post['id']}?comment={key}")
        ticket = b.call("operator", "admin/community/reports")["items"][0]
        anchor.click()
        target_item = op.locator(f'[data-comment-id="{key}"]')
        expect(target_item).to_be_visible()
        expect(target_item).to_be_focused()
        b.call(
            "operator",
            "admin/community/report",
            dict(id=ticket["id"], action="dismiss", resolution="已核对原文"),
        )
    print("PASS: moderation links open and focus reported comments and nested replies")
    app.go(teacher, "messages/102", ".mail-compose")
    for n in ["欢迎参加这次活动。", "补充一下，下午两点开始。"]:
        teacher.locator(".mail-compose textarea").fill(n)
        teacher.locator("button.send").click()
        expect(teacher.locator(".bubble").last).to_contain_text(n)
    expect(reader.locator(messages)).to_have_text("2", timeout=12000)
    app.shot(reader, "whisper-alert")
    reader.locator('.site-rail a[href$="/messages"]').click()
    reader.locator(".mail-info .open-chat").first.click()
    expect(reader.locator(".bubble")).to_have_count(2)
    expect(reader.locator(messages)).to_have_count(0, timeout=9000)
    app.shot(reader, "read")
    print("PASS: consecutive teacher messages, unread count, receipt clears count")
    app.publish(writer, "article", "如何记录项目思路", "把调研的问题和思考写下来。")
    b.review("approve")
    expect(writer.locator(".submission-row .approved")).to_have_count(1, timeout=11000)
    print("PASS: article approved, no manual reload")
    app.go(op, "manage?tab=groups", ".add-group")
    op.locator("[data-key=smoke_teacher] .group-seal").click()
    d = op.locator(".seal-form")
    d.locator("[name=badgeLabel]").fill("指导教师")
    d.locator("[name=badgeHex]").fill("#055474")
    app.shot(op, "badge-editor")
    d.locator(".btn.primary").click()
    expect(op.locator("[data-key=smoke_teacher] .group-seal")).to_contain_text(
        "指导教师"
    )
    app.go(reader, "members/103", ".profile-header")
    seal = reader.locator('.profile-header .identity[title="指导教师"]').first
    expect(seal).to_be_visible()
    expect(seal.locator(".icon")).to_have_css("color", "rgb(5, 84, 116)")
    app.shot(op, "badge-list")
    op.set_viewport_size({"width": 390, "height": 844})
    app.shot(op, "badge-mobile")
    print("PASS: custom badge saved and reflected on public profile")
