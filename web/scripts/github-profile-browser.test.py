"""Check GitHub README badge flow and contribution images against the built frontend."""
from functools import partial
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
import os
from pathlib import Path
from threading import Thread
from urllib.parse import urlsplit

from playwright.sync_api import expect, sync_playwright

DIST = Path(os.environ.get("PLAYWRIGHT_WEB_DIST") or Path(__file__).resolve().parents[1] / "dist")
CALENDAR = "https://ghchart.rshah.org/fixture"
README = f"""# Fixture

![Python](https://img.shields.io/badge/Python-blue)
![C++](https://img.shields.io/badge/C%2B%2B-blue)
![Godot](https://img.shields.io/badge/Godot-blue)

## Contributions

[![Contribution calendar]({CALENDAR})](https://github.com/fixture?tab=overview)

![Blocked picture](https://unknown.invalid/badge.svg)
![Blocked chart path](https://ghchart.rshah.org/assets/unapproved.svg)

First line  
Second line
"""

class Handler(SimpleHTTPRequestHandler):
    def log_message(self, *_args):
        pass


def run(browser, base, width):
    with browser.new_context(viewport={"width": width, "height": 900}, service_workers="block") as context:
        unsafe_requests = []

        def intercept(route):
            url = urlsplit(route.request.url)
            if f"{url.scheme}://{url.netloc}" != base:
                if route.request.url == CALENDAR or url.hostname == "img.shields.io":
                    size = 740 if route.request.url == CALENDAR else 72
                    route.fulfill(content_type="image/svg+xml", body=(
                        f'<svg xmlns="http://www.w3.org/2000/svg" width="{size}" height="20">'
                        f'<rect width="{size}" height="20" fill="green"/></svg>'
                    ))
                else:
                    if url.hostname in ("unknown.invalid", "ghchart.rshah.org"):
                        unsafe_requests.append(route.request.url)
                    route.abort()
                return
            if not url.path.startswith("/v1/"):
                return route.continue_()
            data = {"list": [], "topics": [], "permissions": ["post.view"],
                    "pager": {"total_rows": 0, "page": 1, "page_size": 12}}
            if url.path == "/v1/user/profile":
                data = {"id": 1, "username": "fixture", "nickname": "Fixture", "status": 1, "github_linked": True}
            if url.path == "/v1/user/github-profile":
                data = {"login": "fixture", "readme": README,
                        "readme_base": "https://github.com/fixture/fixture/blob/main/"}
            route.fulfill(json={"code": 0, "data": data})

        context.route("**/*", intercept)
        page = context.new_page()
        page.goto(base + "/#/u?s=fixture", wait_until="domcontentloaded")
        preview = page.locator(".github-profile-readme .md-editor-preview")
        expect(preview).to_be_visible(timeout=12000)
        badges = preview.locator('img[src^="https://img.shields.io/"]')
        expect(badges).to_have_count(3)
        page.wait_for_function("""() => [...document.querySelectorAll('img[src^="https://img.shields.io/"]')]
            .every(img => img.complete && img.naturalWidth > 0)""")
        positions = badges.evaluate_all("""nodes => nodes.map(n => {
            const r = n.getBoundingClientRect(); return [r.left, r.top];
        })""")
        assert len({round(y) for _, y in positions}) == 1, positions
        assert positions[0][0] < positions[1][0] < positions[2][0], positions
        calendar = preview.get_by_role("img", name="Contribution calendar")
        calendar.scroll_into_view_if_needed()
        expect(calendar).to_have_attribute("src", CALENDAR)
        expect(calendar).to_have_attribute("referrerpolicy", "no-referrer")
        page.wait_for_function("url => [...document.images].some(i => i.src === url && i.complete && i.naturalWidth > 0)", arg=CALENDAR)
        assert calendar.evaluate("n => n.getBoundingClientRect().width <= n.closest('.github-profile-readme').clientWidth")
        expect(preview.get_by_role("img", name="Blocked picture")).to_have_count(0)
        expect(preview.get_by_role("img", name="Blocked chart path")).to_have_count(0)
        expect(preview.locator("p").filter(has_text="First line").locator("br")).to_have_count(1)
        assert not unsafe_requests, unsafe_requests
        print(f"PASS {width}px: badges inline, linked calendar scales, explicit breaks and image restrictions retained.")


if __name__ == "__main__":
    with ThreadingHTTPServer(("127.0.0.1", 0), partial(Handler, directory=DIST)) as server:
        Thread(target=server.serve_forever, daemon=True).start()
        try:
            with sync_playwright() as p:
                browser = p.chromium.launch(executable_path=os.environ.get("CHROMIUM_EXECUTABLE"))
                for width in (1280, 375):
                    run(browser, f"http://127.0.0.1:{server.server_port}", width)
                browser.close()
        finally:
            server.shutdown()
