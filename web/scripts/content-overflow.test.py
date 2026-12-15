"""Browser regression against the production frontend, using a local fixture API."""
import os
from functools import partial
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from threading import Thread
from urllib.parse import parse_qs, urlsplit

from playwright.sync_api import expect, sync_playwright

WEB = Path(__file__).resolve().parents[1]
WORD = "UnbrokenFixtureWord" * 85
TITLE = "LongUnbrokenFixtureTitle" * 8
FORMULA = "$$\n" + " + ".join(f"x_{{{i}}}" for i in range(80)) + "\n$$"
USER = {"id": 1, "nickname": "Test User", "username": "fixture", "avatar": ""}
COMMENT = {
    "id": 1, "post_id": 1, "user_id": 1, "user": USER, "contents": [{"id": 1, "type": 2, "content": "Parent comment"}],
    "created_on": 1700000000,
    "replies": [{"id": 2, "user": USER, "user_id": 1, "content": WORD, "created_on": 1700000000}],
}
PAGE = {"list": [COMMENT], "pager": {"page": 1, "page_size": 20, "total_rows": 1}}


class QuietHandler(SimpleHTTPRequestHandler):
    def log_message(self, *_args):
        pass


def fixtures(route, base):
    if not route.request.url.startswith(base + "/"):
        return route.abort()
    url = urlsplit(route.request.url)
    path = url.path
    project = parse_qs(url.query).get("id") == ["1"]
    if not path.startswith("/v1/"):
        return route.continue_()
    data = {
        "/v1/site/profile": {"projects_enabled": True, "courses_enabled": True},
        "/v1/identity": {"permissions": ["post.view", "course.view", "course.catalog"]},
        "/v1/post": {"id": 1, "user_id": 1, "user": USER, "tags": "项目" if project else "",
                     "contents": [{"type": 1, "content": TITLE, "id": 1}]},
        "/v1/column": {"item": {"id": 1, "kind": "article", "user": USER, "title": "Fixture column",
                                "summary": WORD, "body": FORMULA, "attachments": []}},
        "/v1/course": {"course": {"id": 1, "title": TITLE, "teacher": USER}},
        "/v1/course/lessons": {"lessons": [{"id": 2, "title": TITLE, "attachments": []}]},
        "/v1/post/comments": PAGE,
        "/v1/column/comments": {"items": [COMMENT], "total": 1},
        "/v1/course/comments": PAGE,
    }.get(path, {"list": [], "topics": [], "extral_topics": [], "count": 0})
    return route.fulfill(json={"code": 0, "data": data})


def no_page_overflow(page):
    assert page.evaluate("document.documentElement.scrollWidth <= innerWidth + 1")


def text_fits(loc):
    expect(loc).to_be_visible()
    assert loc.evaluate("(el) => el.scrollWidth <= el.clientWidth + 1"), loc


def check_reply(page):
    ellipsis = page.locator("#reply-2 .n-ellipsis")
    expect(ellipsis).to_have_text(WORD)
    page.evaluate("document.fonts.ready.then(() => true)")
    collapsed = ellipsis.evaluate("(el) => el.offsetHeight")
    ellipsis.click()
    page.wait_for_function("(h) => document.querySelector('#reply-2 .n-ellipsis').offsetHeight > h", arg=collapsed)
    no_page_overflow(page)
    ellipsis.click(position={"x": 3, "y": 3})
    page.wait_for_function("(h) => document.querySelector('#reply-2 .n-ellipsis').offsetHeight === h", arg=collapsed)


def main():
    server = ThreadingHTTPServer(("127.0.0.1", 0), partial(QuietHandler, directory=WEB / "dist"))
    Thread(target=server.serve_forever, daemon=True).start()
    base = f"http://127.0.0.1:{server.server_port}"
    try:
        with sync_playwright() as p:
            browser = p.chromium.launch(executable_path=os.environ.get("CHROMIUM_EXECUTABLE"))
            for width in (1366, 375):
                page = browser.new_page(viewport={"width": width, "height": 900})
                page.route("**/*", lambda route: fixtures(route, base))
                page.goto(base + "/#/post?id=1")
                text_fits(page.locator(".project-summary h1"))
                check_reply(page)
                page.goto(base + "/#/post?id=2")
                check_reply(page)
                page.goto(base + "/#/columns?view=read&id=1")
                text_fits(page.locator(".column-summary"))
                formula = page.locator(".column-content .katex-display")
                expect(formula).to_be_visible()
                assert formula.evaluate("(el) => el.scrollWidth > el.clientWidth")
                assert formula.evaluate("(el) => { el.scrollLeft = 50; return el.scrollLeft > 0; }")
                no_page_overflow(page)
                check_reply(page)
                page.goto(base + "/#/course?id=1&lesson=2")
                text_fits(page.locator(".course-name"))
                text_fits(page.locator(".watch-heading h1"))
                page.locator("#course-tab-questions").click()
                check_reply(page)
                print(f"PASS {width}px overflow and nested-reply interactions", flush=True)
                page.close()
    finally:
        server.shutdown()
        server.server_close()


if __name__ == "__main__":
    main()
