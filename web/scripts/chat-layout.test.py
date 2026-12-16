"""Browser regression test: a read-only chat must not cover its last message.

Run after building the web app: python scripts/chat-layout.test.py
The test serves the local bundle and mocks API responses; it doesn't use a live site.
"""

import argparse
from functools import partial
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from threading import Thread
from urllib.parse import parse_qs, urlsplit

from playwright.sync_api import expect, sync_playwright

WEB = Path(__file__).resolve().parents[1]
DIST = WEB / "dist"
TIP = "This conversation is read-only."
LATEST = "Latest message must remain fully visible"
SENDING_CONTACT = "Writable Contact"
READONLY_CONTACT = "Read-only Contact"

USER = {"id": 1, "username": "viewer", "nickname": "Viewer", "permissions": ["profile.edit"], "identity_groups": []}


class QuietHandler(SimpleHTTPRequestHandler):
    def log_message(self, *_args):
        pass


def contact(user_id, name):
    return {"user_id": user_id, "username": name, "nickname": name,
            "avatar": "", "last_time": 1700000000, "last_content": "Latest preview", "unread": 0}


READONLY = contact(2, READONLY_CONTACT)
WRITABLE = contact(3, SENDING_CONTACT)


def exercise(context, base, width):
    context.add_init_script("""
        localStorage.setItem('PAOPAO_TOKEN', 'fixture-token');
        localStorage.setItem('PAOPAO_LOCALE', 'en');
    """)

    def respond(route):
        url = urlsplit(route.request.url)
        if not route.request.url.startswith(f"{base}/"):
            route.abort()
            return
        if not url.path.startswith("/v1/"):
            route.continue_()
            return
        data = {}
        if url.path == "/v1/site/profile":
            data = {"default_msg_loop_interval": 600000}
        elif url.path == "/v1/user/info":
            data = USER
        elif url.path == "/v1/user/chat/contacts":
            data = {"system": {}, "contacts": [READONLY, WRITABLE]}
        elif url.path == "/v1/user/chat/history":
            user_id = parse_qs(url.query).get("user_id", ["0"])[0]
            peer = {"2": READONLY, "3": WRITABLE}.get(user_id)
            data = {
                "messages": [], "total_rows": 0, "can_send": False,
                "can_send_tip": "System notifications do not accept replies.",
            } if peer is None else {
                "messages": [
                    {"id": i, "sender_id": peer["user_id"], "content": LATEST if i == 20 else f"Earlier message {i}\nA second line makes the conversation scroll.",
                     "type": 4, "timestamp": 1700000000 + i, "seen": True}
                    for i in range(1, 21)
                ],
                "peer": peer,
                "total_rows": 20,
                "can_send": peer is WRITABLE,
                "can_send_tip": TIP if peer is READONLY else "",
            }
        elif url.path == "/v1/identity":
            data = {"permissions": ["profile.edit"]}
        route.fulfill(json={"code": 0, "data": data})

    context.route("**/*", respond)
    page = context.new_page()
    page.set_default_timeout(7000)
    page.goto(f"{base}/#/messages")
    chat = page.locator(".chat")
    chat.get_by_text(READONLY_CONTACT, exact=True).click()
    alert = page.locator(".chat-tip")
    expect(alert).to_have_text(TIP)
    expect(chat.locator("textarea")).to_be_hidden()
    latest = chat.locator(".say-plane", has_text=LATEST)
    expect(latest).to_be_visible()
    scroller = chat.locator(".thread-scroll")
    assert scroller.evaluate("(el) => el.scrollHeight > el.clientHeight"), "fixture must require scrolling"
    scroller.evaluate("(el) => { el.scrollTop = el.scrollHeight; }")
    alert_box = alert.bounding_box()
    latest_box = latest.bounding_box()
    scroll_box = scroller.bounding_box()
    assert alert_box and latest_box and scroll_box
    assert latest_box["y"] >= scroll_box["y"] - 1, "latest message is outside the scroll pane"
    assert latest_box["y"] + latest_box["height"] <= scroll_box["y"] + scroll_box["height"] + 1, "latest message is clipped"
    assert latest_box["y"] + latest_box["height"] <= alert_box["y"] + 1, "latest message overlaps warning"
    assert scroll_box["y"] + scroll_box["height"] <= alert_box["y"] + 1, "warning covers chat scrolling region"
    assert alert_box["y"] + alert_box["height"] <= page.evaluate("innerHeight") + 1, f"warning is outside viewport: {alert_box}, scroller: {scroll_box}, window: {page.evaluate('innerHeight')}"

    if width <= 821:
        chat.locator(".thread-back").click()
    chat.get_by_text(SENDING_CONTACT, exact=True).click()
    expect(alert).to_have_count(0)
    expect(chat.locator("textarea")).to_be_visible()
    print(f"PASS {width}px: read-only warning leaves room for latest message; writable room retains composer")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--chromium", help="Optional path to system Chromium")
    parser.add_argument("--dist", type=Path, default=DIST, help="Built web bundle to serve")
    args = parser.parse_args()
    assert (args.dist / "index.html").is_file(), "Build the web bundle first"
    with ThreadingHTTPServer(("127.0.0.1", 0), partial(QuietHandler, directory=args.dist)) as server:
        Thread(target=server.serve_forever, daemon=True).start()
        base = f"http://127.0.0.1:{server.server_port}"
        with sync_playwright() as playwright:
            browser = playwright.chromium.launch(executable_path=args.chromium)
            for width in (1366, 390):
                context = browser.new_context(viewport={"width": width, "height": 844})
                try:
                    exercise(context, base, width)
                finally:
                    context.close()
            browser.close()
        server.shutdown()


if __name__ == "__main__":
    main()
