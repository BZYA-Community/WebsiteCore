"""Real auth endpoints and a browser, with only the GitHub issuer simulated."""

import json
from pathlib import Path
from urllib.parse import parse_qs, urlencode, urlsplit

from playwright.sync_api import expect

from starisle_auth_browser import enroll_authenticator
from starisle_browser import ORIGIN


def github_check(b, app):
    page = app.page()
    authorizations = []
    finish_responses = []

    def issuer(route):
        req = route.request
        url = urlsplit(req.url)
        if url.hostname == "github.com":
            assert req.method == "GET" and url.path == "/login/oauth/authorize"
            args = parse_qs(url.query)
            assert args["client_id"] == ["smoke-client"]
            assert not {"scope", "client_secret"}.intersection(args)
            assert args["code_challenge_method"] == ["S256"]
            callback = args["redirect_uri"][0]
            assert callback == ORIGIN + "/v1/auth/github/callback"
            authorizations.append(1)
            query = urlencode(
                {"code": args["code_challenge"][0], "state": args["state"][0]}
            )
            route.fulfill(
                content_type="text/html",
                body="<script>location.replace("
                + json.dumps(callback + "?" + query)
                + ")</script>",
            )
            return
        if url.netloc != "starisle.test" or not (
            url.path.startswith("/v1/auth/github/")
            or url.path == "/v1/user/github/start"
        ):
            route.fallback()
            return
        headers = {
            k: v
            for k, v in req.all_headers().items()
            if k in ("content-type", "authorization", "origin", "cookie", "accept")
        }
        target = url.path + ("?" + url.query if url.query else "")
        res = b.request(target, req.method, headers, req.post_data_buffer or b"")
        reply = {"cache-control": "no-store"}
        if res["cookie"]:
            assert "HttpOnly" in res["cookie"] and "Secure" in res["cookie"]
            reply["set-cookie"] = res["cookie"]
        if url.path.endswith("/callback"):
            assert res["status"] == 303 and res["location"] == "/#/github-auth"
            # A synthetic 303 may escape Playwright routing. Navigate only to
            # the exact handoff returned by the server, still inside this page.
            route.fulfill(
                content_type="text/html",
                body='<script>location.replace("/#/github-auth")</script>',
            )
            return
        if url.path.endswith("/finish"):
            assert b"smoke-issuer-only" not in res["body"]
            assert b"hidden@example" not in res["body"]
            assert b"private-location" not in res["body"]
            finish_responses.append(json.loads(res["body"]))
        route.fulfill(
            status=res["status"],
            content_type=res["type"],
            headers=reply,
            body=res["body"],
        )

    page.route("**/*", issuer)
    app.go(page, "login?mode=register&next=/courses", ".github-login")
    button = page.locator(".github-login")
    button.click()
    expect(page.locator("#agreement-hint")).to_be_visible()
    page.locator("#accepted").check()
    button.click()
    expect(page.locator(".login-form select")).to_be_focused()
    page.locator(".login-form select").select_option("teen")
    button.click()
    guardian = page.locator(".login-form [type=checkbox]").first
    expect(guardian).to_be_focused()
    assert not authorizations
    guardian.check()
    app.shot(page, "github-registration")
    button.click()
    panel = page.locator(".contact-verification")
    expect(panel.locator("[name=address]")).to_be_visible()
    assert len(authorizations) == 1
    assert finish_responses[-1]["data"]["mode"] == "signup"
    assert page.url.endswith("verify=/settings") or page.url.endswith(
        "verify=%2Fsettings"
    )
    cookies = page.context.cookies(ORIGIN)
    assert [c["name"] for c in cookies] == ["__Host-starisle"]
    assert cookies[0]["httpOnly"] and cookies[0]["secure"]
    expect(panel.locator("[name=password]")).to_have_count(0)
    expect(page.locator(".add-key")).to_have_count(0)
    expect(page.locator(".rail-user small")).to_have_text(
        "@" + page.locator(".rail-user strong").inner_text().strip()
    )
    app.shot(page, "github-phone")
    panel.locator("[name=address]").fill("+8613800000002")
    panel.locator(".send-code").click()
    expect(panel.locator("[role=status]")).to_be_visible()
    panel.locator("[name=code]").fill("123456")
    panel.locator("button[type=submit]").click()
    form = page.locator(".profile-edit")
    expect(form.locator("[name=display]")).to_have_value("星屿同学")
    expect(form.locator("[name=bio]")).to_have_value("Studying robotics")
    expect(form.locator("[name=github]")).to_have_value("github-fixture")
    expect(form.locator("[name=website]")).to_have_value("https://example.org/robotics")
    app.shot(page, "github-suggestions")
    form.locator("[name=bio]").fill("My own profile")
    form.locator("[name=readme]").fill("## My README\n\n- Markdown")
    form.locator(".save-profile .btn.primary").click()
    expect(form.locator("[role=status]")).to_be_visible()
    assert not page.evaluate("sessionStorage.getItem('starisle.github.draft')")
    app.go(page, "profile?view=public", ".profile-header")
    expect(page.locator(".profile-header")).not_to_contain_text("My own profile")
    expect(page.locator(".profile-readme")).to_have_count(0)
    app.go(page, "settings?tab=account", ".github-settings")
    expect(page.locator(".github-settings")).to_contain_text("github-fixture")
    expect(page.locator(".github-settings .btn.border")).to_have_count(0)
    app.shot(page, "github-linked")
    page.locator(".logout").click()
    app.go(page, "login?next=/settings", ".github-login")
    page.locator("#accepted").check()
    button.click()
    expect(form.locator("[name=bio]")).to_have_value("My own profile")
    expect(form.locator(".github-suggestion")).to_have_count(0)
    assert len(authorizations) == 2
    assert finish_responses[-1]["data"]["mode"] == "signin"
    assert "profile" not in finish_responses[-1]["data"]
    assert not page.evaluate(
        "() => [sessionStorage,localStorage].some(s => JSON.stringify(s).includes('smoke-issuer-only'))"
    )
    print(
        "PASS: GitHub consent, signup, phone verification, editable suggestions, review and returning user"
    )

    app.go(page, "settings?tab=account", ".github-settings")
    account = page.locator(".github-settings")
    expect(account.locator("button[role=switch]")).to_be_visible()

    # Only the numeric GitHub avatar is eligible. Serve a repository fixture
    # and verify the switch without contacting any CDN.
    page.route(
        "https://avatars.githubusercontent.com/u/723456",
        lambda route: route.fulfill(
            content_type="image/png",
            body=(
                Path(__file__).resolve().parents[1]
                / "web/public/icons/apple-touch-icon.png"
            ).read_bytes(),
        ),
    )
    toggle = account.locator("button[role=switch]")
    toggle.click()
    expect(toggle).to_have_attribute("aria-checked", "true")
    expect(page.locator(".rail-user img")).to_have_attribute(
        "src", "https://avatars.githubusercontent.com/u/723456"
    )
    toggle.click()
    expect(toggle).to_have_attribute("aria-checked", "false")
    expect(page.locator(".rail-user img")).not_to_have_attribute(
        "src", "https://avatars.githubusercontent.com/u/723456"
    )
    account.locator("button.text-link").click()
    proof = page.locator(".github-proof")
    proof.locator("input[type=password]").first.fill(b.password)
    proof.locator("input[type=password]").last.fill(b.password)
    # Registration just sent a code, so the real server cooldown still applies.
    expect(proof.locator(".text-link")).to_be_disabled()
    expect(proof.locator(".text-link")).to_be_enabled(timeout=70000)
    proof.locator(".text-link").click()
    expect(proof.locator(".text-link")).to_contain_text("s)")
    proof.locator("input[autocomplete=one-time-code]").fill("123456")
    proof.locator(".btn.primary").click()
    expect(account.locator(".btn.border")).to_have_text("解除绑定")
    expect(page.locator(".add-key")).to_be_visible()
    account.locator(".btn.border").click()
    proof.locator("input[type=password]").fill(b.password)
    proof.locator(".btn.primary").click()
    expect(page.locator(".login-form [name=username]")).to_be_visible()

    # Existing user: the same GitHub identity can be linked only after a real
    # password check and may not overwrite their Starisle display name.
    page.locator("[name=username]").fill("reader")
    page.locator("[name=password]").fill(b.password)
    page.locator("#accepted").check()
    page.locator(".login-form .btn.large").click()
    expect(page.locator(".status-rail")).to_be_visible()
    app.go(page, "settings?tab=account", ".github-settings .btn.border")
    account.locator(".btn.border").click()
    proof.locator("input[type=password]").fill(b.password)
    proof.locator(".btn.primary").click()
    expect(form.locator(".github-suggestion")).to_be_visible()
    expect(form.locator("[name=display]")).to_have_value("reader")
    expect(form.locator("[name=github]")).to_have_value("github-fixture")
    form.locator(".github-suggestion button").click()
    expect(form.locator("[name=github]")).to_have_value("")
    expect(page.locator(".rail-user small")).to_have_text("@reader")
    assert finish_responses[-1]["data"]["mode"] == "bind"
    assert len(authorizations) == 3
    app.go(page, "settings?tab=account", ".github-settings")
    expect(account).to_contain_text("github-fixture")
    backup = enroll_authenticator(app, page)
    app.go(page, "login?next=https://invalid.example/", ".github-login")
    page.locator("#accepted").check()
    button.click()
    page.locator(".github-callback [name=second-factor]").fill(backup[0])
    result = finish_responses[-1]["data"]
    assert result.get("two_factor_ticket") and not result.get("token")
    assert not page.evaluate("sessionStorage.getItem('starisle.session.v1')")
    page.locator(".github-callback .btn.large").click()
    expect(page.locator(".status-rail")).to_be_visible()
    expect(page.locator(".rail-user small")).to_have_text("@reader")
    assert page.url.endswith("#/home")
    assert len(authorizations) == 4
    print(
        "PASS: GitHub avatar preference, initial password, unlink, bind, second factor and local redirects"
    )
