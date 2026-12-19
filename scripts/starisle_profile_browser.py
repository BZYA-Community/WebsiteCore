"""Public profile checks against the production router and a disposable schema."""

from playwright.sync_api import expect


def overview_check(b, app):
    b.login("writer")
    b.login("reader")
    article = b.call(
        "writer",
        "column/submit",
        dict(
            kind="article",
            title="如何记录一次模型实验",
            category="note",
            body="先写下预期，再核对每一轮实际观察。",
            tags=["实验笔记"],
        ),
    )["item"]
    b.review("approve")
    project = b.call(
        "writer",
        "project",
        dict(
            kind="project",
            title="鸟鸣识别实验",
            subject=3,
            intro="比较不同采样率下的声音分类效果。",
            tags=["音频"],
        ),
    )
    b.review("approve")
    first = f"/columns/{article['id']}"
    second = f"/projects/{project['id']}"
    for name, paths in (
        ("reader", [first]),
        ("writer", [first, first]),
        ("writer", [first] * 7),
        ("writer", ["/projects/0"]),
    ):
        b.call(
            name, "community/profile", dict(visibility=dict(pins=paths)), denied=True
        )
    # Older clients save only the first pin.
    b.call("writer", "community/profile", dict(visibility=dict(pin=first)))
    writer = app.login("writer")
    reader = app.login("reader")
    app.go(writer, "profile", ".readme-link")
    writer.locator(".readme-link").click()
    form = writer.locator(".profile-edit")
    form.locator("[name=readme]").fill(
        "## 你好，我在研究声音分类\n\n记录实验过程，分享 **开源工具** 和复现笔记。\n\n"
        "- 最近在做：鸟鸣识别\n- 正在学习：信号处理"
    )
    form.locator(".readme-edit button").click()
    expect(form.locator(".readme-preview strong")).to_have_text("开源工具")
    app.shot(writer, "profile-readme-editor")
    form.locator(".save-profile .btn.primary").click()
    expect(form.locator("[role=status]")).to_contain_text("已提交审核")
    app.go(reader, "members/101", ".highlight-card")
    expect(reader.locator(".profile-readme")).to_have_count(0)
    expect(reader.locator(".highlight-card")).to_have_attribute("href", "#" + first)
    reviewer = app.login("reviewer")
    app.go(reviewer, "review", ".core-review")
    expect(reviewer.locator(".review-row")).to_contain_text("声音分类")
    reviewer.locator(".approve").click()
    reviewer.locator("dialog .btn.primary").click()
    expect(reviewer.locator(".core-empty")).to_be_visible()
    app.go(writer, "settings?tab=visibility", ".pins-edit select")
    pins = writer.locator(".pins-edit")
    expect(pins.locator("li")).to_have_count(1)
    pins.locator("select").select_option(second)
    expect(pins.locator("li")).to_have_count(2)
    pins.locator("li").last.locator("button").first.click()
    expect(pins.locator("li").first).to_contain_text("鸟鸣识别实验")
    app.shot(writer, "profile-pins")
    app.go(reader, "members/101", ".profile-readme")
    expect(reader.locator(".profile-readme strong")).to_have_text("开源工具")
    expect(reader.locator(".profile-readme a,.highlights .text-link")).to_have_count(0)
    expect(reader.locator(".highlight-card")).to_have_count(2)
    expect(reader.locator(".highlight-card").first).to_have_attribute(
        "href", "#" + second
    )
    days = reader.locator(".contribution-grid button")
    expect(days.first).to_be_visible()
    app.shot(reader, "profile-visitor")
    days.last.click()
    expect(reader.locator(".contribution-list a").first).to_be_visible()
    reader.locator(".contributions select").select_option(index=1)
    expect(reader.locator(".contribution-list")).to_have_count(0)
    reader.set_viewport_size({"width": 390, "height": 844})
    reader.locator(".contributions").scroll_into_view_if_needed()
    app.shot(reader, "profile-visitor-mobile")
    pins.locator("li").first.locator("button").last.click()
    expect(pins.locator("li")).to_have_count(1)
    app.go(writer, "profile", ".highlight-card")
    expect(writer.locator(".highlight-card")).to_have_count(1)
    app.shot(writer, "profile-owner")
    print(
        "PASS: reviewed README, ordered public pins, visibility, activity and mobile profiles"
    )
