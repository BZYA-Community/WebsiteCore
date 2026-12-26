# -*- coding: utf-8 -*-
"""侧栏830px视口重叠验证: 按站点能力计算菜单数量，用户卡片不得压在菜单上."""
import json
import os
import urllib.request

from playwright.sync_api import sync_playwright

BASE = os.environ.get("WEBSITE_BASE_URL", "http://127.0.0.1:8008").rstrip("/")
API_BASE = os.environ.get("WEBSITE_API_URL", BASE).rstrip("/")
SHOTS = os.path.join(os.path.dirname(os.path.abspath(__file__)), "shots")

def login(username, password):
    r = urllib.request.Request(API_BASE + "/v1/auth/login", method="POST")
    r.add_header("Content-Type", "application/json")
    d = json.dumps({"username": username, "password": password}).encode()
    with urllib.request.urlopen(r, d) as resp:
        body = json.loads(resp.read())
    assert body["code"] == 0, body
    return body["data"]["token"]

def site_capabilities():
    with urllib.request.urlopen(API_BASE + "/v1/site/profile") as resp:
        return json.loads(resp.read())["data"]

def expected_menu_count(site, subject, signed_in):
    # The columns link is public. The rest follow the sidebar's route permissions.
    permissions = set(subject.get("permissions") or [])

    def can(*keys):
        return bool(subject.get("is_operator") or permissions.intersection(keys))

    count = 1
    if can("post.view"):
        count += 2 + int(bool(site.get("projects_enabled")))
    if site.get("courses_enabled") and can("course.catalog"):
        count += 1
    if signed_in:
        count += 2  # Profile and settings
        count += sum((
            can("image_host.upload"), can("profile.edit"), can("community.interact"),
            can("site.manage"), can("user.manage", "identity.manage"),
            can("content.review", "audit.view_all"),
        ))
    return count

def measure(page):
    return page.evaluate("""() => {
        const menu = document.querySelector('.sidebar-wrap .n-menu');
        const items = [...menu.querySelectorAll('.n-menu-item')];
        const last = items[items.length - 1];
        const card = document.querySelector('.sidebar-wrap .user-wrap');
        const r = (el) => { const b = el.getBoundingClientRect(); return {top: b.top, bottom: b.bottom, left: b.left, right: b.right}; };
        return {
            count: items.length,
            labels: items.map(i => i.innerText.trim()),
            lastItem: r(last),
            card: r(card),
            menuScrollable: menu.scrollHeight > menu.clientHeight,
            menuOverflow: menu.scrollHeight - menu.clientHeight,
            vh: window.innerHeight,
        };
    }""")

def main():
    os.makedirs(SHOTS, exist_ok=True)
    username = os.environ.get("SIDEBAR_TEST_USERNAME", "")
    password = os.environ.get("SIDEBAR_TEST_PASSWORD", "")
    token = os.environ.get("PAOPAO_TOKEN", "")
    if not token and username and password:
        token = login(username, password)
    capabilities = site_capabilities()
    endpoint = "/v1/user/info" if token else "/v1/identity"
    fails = 0
    with sync_playwright() as p:
        browser = p.chromium.launch()
        for w, h, name in [(1280, 830, "830px"), (1280, 900, "900px"), (1280, 740, "740px-紧凑")]:
            ctx = browser.new_context(viewport={"width": w, "height": h})
            if token:
                ctx.add_init_script("localStorage.setItem('PAOPAO_TOKEN', '%s')" % token)
            page = ctx.new_page()
            with page.expect_response("**" + endpoint) as session:
                page.goto(BASE + "/", wait_until="domcontentloaded")
            subject = session.value.json()["data"]
            expected_count = expected_menu_count(capabilities, subject, bool(token))
            page.wait_for_selector(".sidebar-wrap .user-wrap", timeout=10000)
            page.wait_for_timeout(800)
            m = measure(page)
            gap = round(m["card"]["top"] - m["lastItem"]["bottom"], 1)
            overlap = m["card"]["top"] < m["lastItem"]["bottom"] - 0.5
            ok_count = m["count"] == expected_count
            print("[%s] vh=%d 菜单项=%d %s | 最后菜单(%s) bottom=%.0f 卡片 top=%.0f 间距=%+s %s | 菜单可滚动=%s(溢出%dpx)" % (
                name, m["vh"], m["count"], "OK" if ok_count else "≠%d!" % expected_count,
                m["labels"][-1] if m["labels"] else "?", m["lastItem"]["bottom"], m["card"]["top"],
                gap, "重叠!" if overlap else "无重叠",
                m["menuScrollable"], m["menuOverflow"]))
            if overlap or not ok_count:
                fails += 1
            page.screenshot(path=os.path.join(SHOTS, "sidebar_%d.png" % h))
            ctx.close()
        browser.close()
    print("RESULT:", "FAIL" if fails else "ALL PASS")
    if fails:
        raise SystemExit(1)

if __name__ == "__main__":
    main()
