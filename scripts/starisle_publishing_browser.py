"""Offline browser regressions for author controls, verification and delegated group administration."""

from playwright.sync_api import expect

from check_starisle_extensions import author_content


def captcha_modal_check(app):
    p = app.login("writer")
    app.go(p, "home", ".compose-button")
    # Exercise the provider's body portal and cancellation without contacting a live service.
    p.route(
        "**/v1/site/profile*",
        lambda route: route.fulfill(
            json={
                "code": 0,
                "data": {
                    "write_captcha": {
                        "region": "cn",
                        "prefix": "test",
                        "post_scene_id": "post",
                        "comment_scene_id": "comment",
                    }
                },
            }
        ),
    )
    p.evaluate("""() => {
        window.initAliyunCaptcha = (o) => {
            const panel = document.createElement('button');
            panel.id = 'test-challenge';
            panel.textContent = '人机验证 · 取消';
            panel.style.cssText = 'position:fixed;top:50%;left:50%;transform:translate(-50%,-50%);width:290px;height:160px;z-index:2147483647';
            panel.onclick = () => o.onClose('userDismiss');
            document.querySelector(o.button).onclick = () => document.body.append(panel);
            o.getInstance({ destroyCaptcha(){ panel.remove(); } });
        };
    }""")

    p.locator(".compose-button").click()
    p.locator(".composer textarea").fill("我想分享一段学习笔记。")
    p.locator(".composer .publish-foot button").click()
    p.locator("#test-challenge").wait_for()
    app.shot(p, "challenge")
    expect(p.locator(".composer")).to_be_hidden()
    assert p.evaluate(
        "document.elementFromPoint(innerWidth/2,innerHeight/2).id==='test-challenge'"
    )
    p.locator("#test-challenge").click()
    expect(p.locator(".composer textarea")).to_have_value("我想分享一段学习笔记。")
    expect(p.locator(".composer .publish-foot button")).to_be_enabled()
    app.shot(p, "restored")
    p.locator(".composer .publish-foot button").click()
    p.locator(".write-captcha-cancel").click()
    expect(p.locator(".composer textarea")).to_be_visible()
    p.evaluate("()=>{window.initAliyunCaptcha=o=>o.onError()}")
    p.locator(".composer .publish-foot button").click()
    expect(p.locator(".composer .publish-foot button")).to_be_enabled()
    expect(p.locator(".composer textarea")).to_have_value("我想分享一段学习笔记。")
    p.unroute("**/v1/site/profile*")
    p.locator(".composer .publish-foot button").click()
    expect(p.locator(".composer")).to_have_count(0)


def remove(p, row, abort=False):
    row.locator(".own-delete").first.click()
    dlg = p.locator(".flag-form")
    expect(dlg).to_be_visible()
    expect(dlg.locator("textarea,select")).to_have_count(0)
    if abort:
        dlg.locator(".btn.border").click()
        expect(row).to_be_visible()
        return
    dlg.locator(".btn.primary").click()
    expect(dlg).to_have_count(0)
    expect(row).to_have_count(0)


def author_delete_check(b, app):
    post, comment, reply, article, column, child, question, answer = author_content(b)
    reader = app.login("reader")
    writer = app.login("writer")
    app.go(reader, f"posts/{post}", ".comment-group")
    row = reader.locator(f'[data-comment-id="c-{comment}"]')
    expect(row.locator(".flag-report")).to_have_count(0)
    expect(row.locator(".own-delete")).to_be_visible()
    app.shot(reader, "author")
    remove(reader, row, abort=True)
    b.call(
        "writer",
        "post",
        dict(
            contents=[dict(type=2, sort=1, content="一条待审动态")],
            tags=[],
            users=[],
            visibility=0,
        ),
    )
    app.go(writer, "home?tab=mine", ".own-post")
    app.shot(writer, "my-controls")
    remove(writer, writer.locator(".own-post"))
    assert b.send(control="review", verdict="approve")["calls"] == 0
    note = writer.locator(".activity-card").filter(has_text="按时间进行分组")
    expect(note.locator(".own-delete")).to_be_visible()
    note.locator(".comment-origin").click()
    expect(writer.locator(f'[data-comment-id="r-{reply}"]')).to_be_focused()
    expect(
        writer.locator(
            f'[data-comment-id="c-{comment}"] > .reply-main > .who .own-delete'
        )
    ).to_have_count(0)
    remove(writer, writer.locator(f'[data-comment-id="r-{reply}"]'))
    remove(reader, row)
    app.learn(writer, "learn/901/911", ".core-classroom h1")
    writer.locator(".class-discuss").click()
    expect(writer.locator(".comment-group")).to_be_visible()
    writer.locator(".comment-group button").filter(has_text="回复").last.click()
    row = writer.locator(f'[data-comment-id="r-{answer}"]')
    expect(row).to_be_visible()
    app.shot(writer, "course-reply")
    remove(writer, row)
    expect(writer.locator(".class-comments")).to_be_visible()
    app.learn(reader, "learn/901/911", ".core-classroom h1")
    reader.locator(".class-discuss").click()
    remove(reader, reader.locator(f'[data-comment-id="c-{question}"]'))
    app.go(
        writer, f"columns/{article}?comment=r-{child}", f'[data-comment-id="r-{child}"]'
    )
    remove(writer, writer.locator(f'[data-comment-id="r-{child}"]'))

    app.go(reader, f"columns/{article}", ".comment-group")
    remove(reader, reader.locator(f'[data-comment-id="c-{column}"]'))
    expect(reader.locator(".comment-group")).to_have_count(0)
    assert b.call("reader", "column/comments?id=" + str(article))["total"] == 0
    app.go(writer, f"columns/{article}", ".story .own-delete")
    writer.locator(".story .own-delete").first.click()
    writer.locator(".flag-form .btn.primary").click()
    expect(
        writer.locator(".column-list,.columns .empty,.columns .core-empty").first
    ).to_be_visible()
    app.go(writer, "profile?tab=submissions", ".submission-row")
    for kind in ["project", "paper"]:
        sub = writer.locator(".submission-row").filter(has_text=kind)
        remove(writer, sub)
    app.go(writer, f"posts/{post}", ".post-page .own-delete,.own-delete")
    writer.locator(".own-delete").first.click()
    writer.locator(".flag-form .btn.primary").click()
    expect(writer.locator(".status-rail")).to_be_visible()


def group_owner_check(app):
    p = app.login("teacher")
    app.go(p, "manage?tab=groups", ".add-group")
    expect(p.locator(".group-seal").first).to_be_visible()
    app.shot(p, "groups")
    p.locator("[data-key=member] .btn.border").last.click()
    f = p.locator(".group-form")
    expect(f.locator("[name=description]")).to_have_value(
        "完成联系方式验证后，成员自动继承。"
    )
    app.shot(p, "member")
    f.locator(".btn.border").last.click()
    p.locator(".add-group").click()
    f.locator("[name=groupName]").fill("超级审核员")
    f.locator("[name=description]").fill("复核举报并处理社区内容")
    f.locator("[name=badgeMode]").select_option("custom")
    f.locator("[name=badgeLabel]").fill("超级审核员")
    f.locator("[name=badgeHex]").fill("#0B6B87")
    f.locator("[name=badgePriority]").fill("96")
    expect(f.locator(".seal-preview .identity")).to_contain_text("超级审核员")
    app.shot(p, "custom")
    for key in ["audit.view_all", "content.review", "content.manage"]:
        f.locator(f"input[value='{key}']").check()
    expect(f.locator("input[value='identity.manage']")).to_have_count(0)
    expect(f.locator(".grant-list")).to_contain_text("可信私信联系人")
    app.shot(p, "choices")
    f.locator(".btn.primary").click()
    app.shot(p, "confirm")
    f.locator(".btn.primary").click()
    expect(p.locator(".group-created")).to_contain_text("超级审核员")
    app.shot(p, "created")
    custom = p.locator(".admin-row").filter(has_text="超级审核员").last
    key = custom.get_attribute("data-key")
    custom.locator(".add-member").click()
    expect(p.locator(".requested")).to_contain_text("超级审核员")
    p.locator(".access-search [name=user_id]").fill("@reader")
    p.locator(".access-search .btn").click()
    box = p.locator("[data-group='" + key + "']")
    expect(box).to_be_checked()
    expect(p.locator(".selection input").first).to_be_checked()
    app.shot(p, "assign")
    p.set_viewport_size({"width": 375, "height": 762})
    p.locator(".access-search .btn").click()
    expect(box).to_be_in_viewport()
    expect(box).to_be_checked()
    app.shot(p, "mobile-assign")
    p.set_viewport_size({"width": 1158, "height": 848})
    p.locator(".selection .btn.primary").click()
    app.shot(p, "verify")
    p.locator(".confirm-access").click()
    expect(p.locator(".access-info .effective")).to_contain_text("人工审核")
    expect(p.locator(".access-info .grants").first).to_contain_text("超级审核员")
    app.shot(p, "granted")
    p.set_viewport_size({"width": 390, "height": 844})
    app.shot(p, "mobile-granted")
    app.go(p, "manage?tab=groups", ".add-group")
    expect(p.locator("[data-key=member]")).to_be_visible()
    app.shot(p, "mobile-groups")
    custom.locator(".btn.border").last.click()
    app.shot(p, "mobile-group-edit")
    op = app.login("operator")
    app.go(op, "manage?tab=access", ".access-search")
    expect(op.locator(".management [href*='tab=groups']")).to_have_count(0)
    op.locator(".access-search [name=user_id]").fill("@reader")
    op.locator(".access-search .btn").click()
    expect(op.locator(".access-info")).to_contain_text("reader")
    expect(op.locator(".edit-access")).to_have_count(0)
    app.shot(op, "operator")
    app.go(op, "settings?tab=account", ".self-access")
    op.locator(".self-access summary").click()
    op.locator(".self-access").scroll_into_view_if_needed()
    app.shot(op, "settings")
    reader = app.login("reader")
    expect(reader.locator(".status-person .identity").first).to_have_attribute(
        "aria-label", "超级审核员"
    )
    app.shot(reader, "badge")
    expect(reader.locator(".status-person .identity .icon").first).to_have_css(
        "color", "rgb(11, 107, 135)"
    )
