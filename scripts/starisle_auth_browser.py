"""Password recovery and two-step login over the actual HTTP and UI paths."""

import base64
import hmac
import time

from playwright.sync_api import expect


def authenticator_code(seed):
    """Emulate a standard authenticator for a freshly enrolled test account."""
    key = base64.b32decode(seed + "=" * (-len(seed) % 8))
    step = int(time.time()) // 30
    digest = hmac.digest(key, step.to_bytes(8, "big"), "sha1")
    offset = digest[-1] & 15
    number = int.from_bytes(digest[offset : offset + 4], "big") & 0x7FFFFFFF
    return f"{number % 1000000:06d}"


def enroll_authenticator(app, p):
    app.go(p, "settings?tab=account", ".authenticator button")
    p.locator(".authenticator button").click()
    form = p.locator(".factor-form")
    form.locator("[name=current-password]").fill(app.b.password)
    form.locator(".primary").click()
    expect(form.locator(".factor-qr")).to_be_visible()
    expect(form.locator(".factor-qr path")).to_have_count(1)
    form.locator("summary").click()
    key = form.locator("details code").inner_text()
    form.locator("[name=enroll-code]").fill(authenticator_code(key))
    form.locator(".primary").click()
    codes = p.locator(".recovery-codes")
    expect(codes.locator("li")).to_have_count(8)
    backup = codes.locator("code").all_inner_texts()
    assert len(set(backup)) == 8
    assert p.evaluate("""() => !sessionStorage.getItem('starisle.session.v1')""")
    assert p.evaluate(
        """values => values.every(value =>
        !JSON.stringify(sessionStorage).includes(value) &&
        !JSON.stringify(localStorage).includes(value) && !location.href.includes(value))
    """,
        [key, *backup],
    )
    expect(codes.locator("button")).to_be_disabled()
    codes.locator("[type=checkbox]").check()
    codes.locator("button").click()
    expect(p.locator(".login-form input[name=username]")).to_be_visible()
    return backup


def phone_form(p, phone):
    p.locator("[name=phone]").fill(phone)
    p.locator(".send-sms").click()
    expect(p.locator(".sms-hint[role=status]")).to_be_visible()
    expect(p.locator(".send-sms")).to_be_disabled()
    p.locator("[name=sms]").fill("123456")


def phone_security_check(b, app):
    """The isolated driver has phone delivery off and its own TOTP key."""
    writer = app.login("writer")
    saved = enroll_authenticator(app, writer)
    app.shot(writer, "auth-methods")
    writer.locator(".login-methods a").last.click()
    phone_form(writer, "+8613800000101")
    expect(writer.locator(".login-form .btn.large")).to_be_disabled()
    app.shot(writer, "auth-sms")
    writer.locator("#accepted").check()
    writer.locator(".login-form .btn.large").click()
    proof = writer.locator("[name=second-factor]")
    expect(proof).to_be_visible()
    assert not writer.evaluate("sessionStorage.getItem('starisle.session.v1')")
    b.call(
        None, "auth/sms/login", {"phone": "13800000101", "code": "123456"}, denied=True
    )
    app.shot(writer, "auth-verification")
    proof.fill(saved[0])
    writer.locator(".login-form .btn.large").click()
    expect(writer.locator(".status-rail")).to_be_visible()
    app.go(writer, "settings?tab=account", ".authenticator")
    app.shot(writer, "auth-settings")
    writer.locator(".authenticator button").click()
    form = writer.locator(".factor-form")
    form.locator("[name=current-password]").fill(b.password)
    form.locator("[name=disable-code]").fill(saved[1])
    form.locator(".primary").click()
    expect(writer.locator(".login-methods")).to_be_visible()
    b.login("writer")
    assert not b.call("writer", "user/security")["totp_enabled"]
    print(
        "PASS: authenticator enrollment, SMS with a second factor, code consumption, disable"
    )

    reader = app.login("reader")
    saved = enroll_authenticator(app, reader)
    reader.locator(".login-form [name=username]").fill("reader")
    reader.locator(".forgot-link").click()
    reader.set_viewport_size({"width": 390, "height": 844})
    expect(reader.locator(".recovery-form input[name=username]")).to_have_value(
        "reader"
    )
    phone_form(reader, "13800000102")
    app.shot(reader, "auth-recovery-mobile")
    with reader.expect_response("**/auth/password/recovery/verify") as verify:
        reader.locator(".recovery-form .btn.large").click()
    grant = verify.value.json()["data"]
    assert grant["totp_required"]
    expect(reader.locator("[name=second-factor]")).to_be_visible()
    new_password = "A1" + b.password[2:][::-1]
    reset = dict(ticket=grant["ticket"], password=new_password)
    b.call(None, "auth/password/recovery/reset", reset, denied=True)
    b.call(
        None,
        "auth/password/recovery/reset",
        dict(**reset, code="not-a-code"),
        denied=True,
    )
    app.shot(reader, "auth-recovery-second-factor")
    reader.locator("[name=new-password]").fill(new_password)
    reader.locator("[name=repeat-password]").fill(new_password)
    assert not app.errors, app.errors
    reader.locator("[name=second-factor]").fill("not-a-code")
    with reader.expect_response("**/auth/password/recovery/reset") as rejected:
        reader.locator(".recovery-form .btn.large").click()
    assert rejected.value.status == 400 and rejected.value.json()["code"] == 23201
    expect(reader.locator(".recovery-form [role=alert]")).to_contain_text("动态码无效")
    # The harness records both the API error and Chromium's corresponding
    # network message. Only this intentional rejection is expected.
    expected = [
        "POST /v1/auth/password/recovery/reset: HTTP 400",
        "POST /v1/auth/password/recovery/reset: code 23201",
    ]
    network_error = "Failed to load resource: the server responded with a status of 400 (Bad Request)"
    assert app.errors in (expected, expected + [network_error]), app.errors
    app.errors.clear()
    assert reader.locator("[name=new-password]").input_value() == new_password
    reader.locator("[name=second-factor]").fill(saved[0])
    reader.locator(".recovery-form .btn.large").click()
    expect(reader.locator(".login-form [role=status]")).to_contain_text("密码已重置")
    b.call(
        None, "auth/password/recovery/reset", dict(**reset, code=saved[1]), denied=True
    )
    b.login("reader", denied=True)
    challenge = b.call(
        None, "auth/login", dict(username="reader", password=new_password)
    )
    assert challenge.get("two_factor_ticket") and not challenge.get("token")
    b.call(
        None,
        "auth/totp",
        dict(ticket=challenge["two_factor_ticket"], code=saved[0]),
        denied=True,
    )
    reader.locator("[name=password]").fill(new_password)
    reader.locator("#accepted").check()
    reader.locator(".login-form .btn.large").click()
    reader.locator("[name=second-factor]").fill(saved[1])
    reader.locator(".login-form .btn.large").click()
    expect(reader.locator(".feed-head")).to_be_visible()
    assert not app.errors, app.errors
    print(
        "PASS: recovery with TOTP, no SMS-only reset, single-use ticket, no automatic session, new password"
    )

    b.call(None, "auth/sms/code", dict(phone="13800000114"))
    b.call(None, "auth/sms/code", dict(phone="13800000999"))
    time.sleep(0.25)
    b.call(
        None, "auth/sms/login", dict(phone="13800000999", code="123456"), denied=True
    )
    b.call(
        None,
        "auth/password/recovery/verify",
        dict(username="member", phone="13800000114", code="123456"),
        denied=True,
    )
    sms = b.call(None, "auth/sms/login", dict(phone="13800000114", code="123456"))
    assert sms.get("token") and not sms.get("two_factor_ticket")
    print("PASS: SMS without TOTP, unbound phone and cross-purpose rejection")
