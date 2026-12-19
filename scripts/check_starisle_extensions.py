"""Opt-in isolated end-to-end checks for moderated social content, reports and authoring."""

import os

from test_starisle import service


def social(b):
    call = b.call
    for actor in (
        "writer",
        "reader",
        "operator",
        "observer",
        "reviewer",
        "authoradmin",
        "teacher",
        "admin",
    ):
        b.login(actor)

    def send(text):
        return call(
            "authoradmin",
            "post",
            dict(
                contents=[dict(type=2, sort=1, content=text)],
                tags=[],
                users=[],
                visibility=0,
            ),
        )

    def updates(actor):
        return call(actor, "community/updates")

    call(None, "community/updates", denied=True)
    post = send("A short peer discussion for the class")
    assert post["audit_status"] == 0
    assert not call("reader", "community/feed")["items"]
    tasks = call("observer", "admin/audit/posts?status=0")["list"]
    task = tasks[0]["review_task"]
    assert task["ai_required"] and task["assignee_id"] == 0
    assert updates("authoradmin")["pending"] == 1
    assert not updates("reader")["reviews"]
    assert not updates("reviewer")["reviews"].get("posts")
    call(None, "admin/audit/manual", denied=True)
    call("reader", "admin/audit/manual", denied=True)
    for actor in ("observer", "operator", "reviewer"):
        assert call(actor, "admin/audit/manual") == {"items": [], "total": 0}
    call("reviewer", "admin/audit/manual?filter=history", denied=True)
    history = call("observer", "admin/audit/manual?filter=history")
    assert history["total"] == 1 and history["items"][0]["task"]["ai_required"]
    assert not history["items"][0]["can_decide"]
    b.review("uncertain")
    manual = call("reviewer", "admin/audit/manual?filter=handoff")
    assert manual["total"] == 1 and manual["items"][0]["can_decide"]
    assert (
        manual["items"][0]["category"] == "post"
        and "short peer" in manual["items"][0]["text"]
    )
    assert not call("observer", "admin/audit/manual")["items"][0]["can_decide"]
    assert not call("operator", "admin/audit/manual?filter=profile")["total"]
    call("reviewer", "admin/audit/manual?filter=invalid", denied=True)
    assert updates("authoradmin")["decision"] == "ai_handoff"
    assert updates("reviewer")["reviews"]["posts"] == 1
    assert not updates("observer")["reviews"].get("posts")
    task = call("observer", "admin/audit/posts?status=0")["list"][0]["review_task"]
    assert (
        task["handoff_reason"]
        and not task["ai_required"]
        and task["assignee_id"] == 104
    )
    decide = dict(
        post_id=post["id"],
        task_id=task["id"],
        revision=task["revision"],
        action="approve",
        reason="Reviewed in isolated test",
    )
    call("observer", "admin/audit/post", decide, denied=True)
    call("reviewer", "admin/audit/post", decide)
    assert call("reader", "community/feed")["items"][0]["id"] == post["id"]
    assert updates("authoradmin")["decision"] == "approve"
    assert updates("authoradmin")["pending"] == 0
    assert not updates("reviewer")["reviews"].get("posts")
    assert call("authoradmin", "community/wallet")["balance"] == 0
    closed = call("observer", "admin/audit/manual?filter=history")["items"][0]
    assert closed["outcome"] == "approve" and not closed["can_decide"]
    print("PASS: post by exempt author held, escalated, assigned and manually approved")
    comment = call(
        "reader",
        "post/comment",
        dict(
            post_id=post["id"],
            contents=[dict(type=2, sort=1, content="Where did you find the data?")],
            users=[],
        ),
    )
    assert comment["audit_status"] == 0
    b.review("approve")
    reply = call(
        "writer",
        "post/comment/reply",
        dict(
            comment_id=comment["id"],
            at_user_id=102,
            content="We did the survey in class.",
        ),
    )
    assert reply["audit_status"] == 0
    b.review("approve")
    inbox = "admin/community/reports"
    report = "community/report"
    moderate = "admin/community/report"

    def complain(kind, target, who="reader", denied=False):
        return call(
            who,
            report,
            dict(
                kind=kind, target_id=target, category="privacy", details="Please check."
            ),
            denied=denied,
        )

    def remove(kind, target, who="reader"):
        complain(kind, target, who)
        complain(kind, target, who)
        rows = call("operator", inbox)
        assert rows["total"] == 1
        row = rows["items"][0]
        assert (
            row["kind"] == kind
            and "reporter_id" not in row
            and "fingerprint" not in row
        )
        if kind in ("comment", "reply"):
            assert row["reference_kind"] == "post" and row["reference_id"] == post["id"]
            assert bool(row.get("child")) == (kind == "reply")
        elif kind == "column_comment":
            assert row["reference_kind"] == "article" and row["reference_id"] == article["id"]
        patch = dict(id=row["id"], action="remove", resolution="Test removal")
        call("reviewer", moderate, patch, denied=True)
        assert call("operator", moderate, patch)["state"] == "removed"
        call("operator", moderate, patch, denied=True)
        assert not call("operator", inbox)["items"]
        complain(kind, target, who, True)

    for actor in ("reader", "reviewer", "observer"):
        call(actor, inbox, denied=True)
    complain("post", post["id"], "admin")
    assert (
        updates("admin")["my_reports"] == 1
        and not updates("admin")["reviews"]["reports"]
    )
    assert (
        updates("operator")["reviews"]["reports"] == 1
        and not updates("operator")["my_reports"]
    )
    submitted = call("admin", inbox)["items"][0]
    assert submitted["submitted_by_me"] and "reporter_id" not in submitted
    resolution = dict(
        id=submitted["id"],
        action="dismiss",
        resolution="Reviewed by a separate operator",
    )
    call("admin", moderate, resolution, denied=True)
    call("operator", moderate, resolution)
    assert (
        not updates("admin")["my_reports"]
        and not updates("operator")["reviews"]["reports"]
    )
    print(
        "PASS: own report visible with recusal, counts scoped to pending actionable work"
    )
    complain("user", 102, "reader", True)
    complain("user", 101)
    ticket = call("operator", inbox)["items"][0]
    call(
        "operator",
        moderate,
        dict(id=ticket["id"], action="remove", resolution="No account deletion"),
        denied=True,
    )
    call(
        "operator",
        moderate,
        dict(id=ticket["id"], action="dismiss", resolution="Reviewed"),
    )
    remove("reply", reply["id"])
    remove("comment", comment["id"], "writer")
    remove("post", post["id"])
    print(
        "PASS: reply/comment/post/user reports, deduplication, permission isolation and removal"
    )
    article = call(
        "writer",
        "column/submit",
        dict(
            kind="article",
            title="Independent findings",
            category="note",
            body="A few observations",
            tags=[],
        ),
    )["item"]
    b.review("approve")
    row = call(
        "reader",
        "column/comment",
        dict(
            column_id=article["id"],
            contents=[dict(type=2, sort=1, content="test of a moderated comment")],
            parent_id=0,
            at_user_id=0,
        ),
    )["item"]
    assert row["audit_status"] == 0
    b.review("approve")
    remove("column_comment", row["id"], "writer")
    remove("article", article["id"])
    for kind in ("project", "paper"):
        work = call(
            "writer",
            "project",
            dict(
                kind=kind,
                title="An experiment in " + kind,
                subject=3,
                intro="Results and protocol " + kind,
                tags=["ML"],
            ),
        )
        b.review("approve")
        remove(kind, work["id"])
    assert not call("reader", "community/feed")["items"]
    print("PASS: column comments, article, project and paper report actions")
    direct = send("A versioned moderation test")
    b.review("approve")
    key = dict(kind="post", target_id=direct["id"])
    result = call("operator", moderate, dict(**key, action="inspect"))
    patch = dict(**key, action="remove", resolution="Operator action")
    call("operator", moderate, dict(**patch, version="stale"), denied=True)
    call("operator", moderate, dict(**patch, version=result["version"]))
    print("PASS: confirmation binds to current target version")



def authoring(b):
    from copy import deepcopy
    import json

    call = b.call
    group = call("teacher", "course/groups")["groups"][0]["id"]

    def exam():
        return dict(
            revision=0,
            threshold=60,
            questions=[
                dict(
                    question="Q" + str(n),
                    choices=["A", "B", "C"],
                    solution=n,
                    explanation="feedback" + str(n),
                )
                for n in (1, 2, 3)
            ],
        )

    topic = dict(
        module="入门",
        title="基础阅读",
        kind="read",
        intro="## A\n" + "资料 " * 900,
        minutes=7,
        attachments=[],
    )
    data = dict(
        title="编排和测验",
        group_id=group,
        intro="简介",
        lessons=[
            topic,
            dict(
                module="实践",
                title="课后练习",
                kind="quiz",
                attachments=[],
                quiz=exam(),
            ),
        ],
        final=dict(exam(), points=40, bonus=70, certificate="结课证书"),
    )
    url = "admin/course/edition"
    call("reader", url, data, denied=True)
    result = call("teacher", url, data)
    cid = result["id"]
    read = url + "?course_id=" + str(cid)
    state = "course/checkpoints?course_id=" + str(cid)
    call("reader", read, denied=True)
    saved = call("teacher", read)
    assert (
        saved["version"]
        and saved["lessons"][1]["quiz"]["questions"][2]["solution"] == 3
    )
    assert saved["lessons"][0]["module"] == "入门"
    public = call("reader", state)
    assert len(public["items"][0]["questions"]) == 3 and not any(
        x in json.dumps(public) for x in ("solution", "feedback", "explanation")
    )
    changed = deepcopy(saved)
    changed["title"] = "should roll back"
    changed["lessons"][1]["quiz"]["questions"][1]["choices"] = ["B", "B"]
    call("teacher", url, changed, denied=True)
    assert call("operator", read)["version"] == saved["version"]
    call("teacher", url, dict(saved, lessons=saved["lessons"][:1]), denied=True)
    assert call("teacher", read)["version"] == saved["version"]
    q, final = public["items"]
    call(
        "reader",
        "course/answer",
        dict(course_id=cid, checkpoint_id=q["id"], revision=1, answers=[1, 2, 1]),
        denied=True,
    )
    call("reader", "course/library", dict(course_id=cid, action="enroll"))
    args = dict(course_id=cid, checkpoint_id=q["id"], revision=1, answers=[1, 2, 1])
    call("reader", "course/answer", dict(args, answers=[1]), denied=True)
    call("reader", "course/answer", dict(args, checkpoint_id=final["id"]), denied=True)
    call("teacher", "course/answer", args, denied=True)
    grade = call("reader", "course/answer", dict(args, answers=[3, 3, 1]))
    assert not grade["passed"] and "explanations" not in grade
    grade = call("reader", "course/answer", args)
    assert (
        grade["score"] == 66
        and grade["passed"]
        and len(grade["explanations"]) == 3
        and grade["awarded"] == 5
    )
    assert not call("reader", "course/answer", args)["awarded"]
    unit = public["resources"][0]
    call(
        "reader",
        "course/library",
        dict(
            course_id=cid,
            lesson_id=unit["lesson_id"],
            revision=unit["revision"],
            action="complete",
        ),
    )
    passed = call("reader", "course/answer", dict(args, checkpoint_id=final["id"]))
    assert passed["passed"] and passed["awarded"] == 110
    saved["lessons"].reverse()
    call("teacher", url, saved)
    call("teacher", url, saved, denied=True)
    assert call("reader", state)["passed"] == 2
    updated = call("teacher", read)
    updated["lessons"][0]["quiz"]["threshold"] = 100
    call("teacher", url, updated)
    assert call("reader", state)["passed"] == 1
    updated = call("teacher", read)
    removed = updated["lessons"].pop(0)
    updated.pop("final")
    call("teacher", url, dict(updated, removed=[removed["id"]], remove_quizzes=[0]))
    assert call("reader", state)["lessons"] == 1 and not call("reader", state)["items"]
    print(
        "PASS: atomic course publishing, modules, private keys, grading, versioning, removal and progress"
    )


def events(b):
    import time

    call = b.call
    save = "admin/community/program"
    now = int(time.time())
    data = dict(
        title="实验室开放日",
        category="共学",
        location="线上",
        organizer="AI 课程组",
        summary="一起了解实验室",
        mode="online",
        audience="中学生",
        description="## 活动说明\n" + "课程 " * 2100,
        more_url="https://example.org/events",
        agenda=[
            dict(time="13:00", title="参观实验室", speaker="老师", detail="参观路线")
        ],
        starts_on=now + 86400,
        ends_on=now + 92000,
        opens_on=now - 3600,
        closes_on=now + 600,
        points=110,
        capacity=1,
    )
    call("reader", save, data, denied=True)
    for override in (
        dict(opens_on=now + 5000),
        dict(closes_on=now + 93000),
        dict(capacity=-1),
        dict(more_url="javascript:void(0)"),
        dict(agenda=[dict(title=" ")]),
        dict(images=[dict(slot=1, url="https://example.org/a.jpg")]),
    ):
        call("operator", save, {**data, **override}, denied=True)
    program = call("operator", save, data)
    read = "community/programs?id=" + str(program["id"])

    def load():
        return call("reader", read)["items"][0]

    event = load()
    assert event["agenda"] == data["agenda"] and event["mode"] == "online"
    join = "community/participation"
    key = dict(program_id=event["id"], action="join")
    call("reader", join, key)
    call("reader", join, key)
    call("writer", join, key, denied=True)
    assert load()["participants"] == 1
    event["capacity"] = 2
    call("operator", save, event)
    call("operator", save, event, denied=True)
    call("writer", join, key)
    event = load()
    assert event["participants"] == 2
    call("operator", save, dict(event, capacity=1), denied=True)
    call("writer", join, dict(key, action="leave"))
    call("operator", save, dict(event, closes_on=now - 1))
    call("writer", join, key, denied=True)
    event = load()
    assert event["joined"] and event["participants"] == 1
    call("operator", save, dict(event, opens_on=now + 200, closes_on=now + 400))
    call("writer", join, key, denied=True)
    print(
        "PASS: program agenda, operator permissions, stale edits, capacity and registration deadlines"
    )


def custom_badges(b):
    call = b.call
    b.login("groupadmin")
    groups = {x["key"]: x for x in call("operator", "admin/identity/groups")["groups"]}
    badge = "admin/identity/badge"
    teacher = groups["smoke_teacher"]
    values = dict(
        id=teacher["id"],
        mode="custom",
        badge=dict(label="授课老师", color="#0c6c87", priority=87),
    )
    original = call("teacher", "identity")
    for name in ("admin", "groupadmin", "reader", "teacher"):
        call(name, badge, values, denied=True)
    call("operator", badge, dict(values, operator=True), denied=True)
    for field, value in (
        ("color", "url(bad)"),
        ("label", " "),
        ("label", "a" * 25),
        ("priority", 101),
    ):
        call(
            "operator",
            badge,
            dict(values, badge={**values["badge"], field: value}),
            denied=True,
        )
    call("operator", badge, values)
    call("operator", badge, values, denied=True)
    updated = call("teacher", "identity")
    style = updated["user"]["badge_style"]
    assert style["label"] == "授课老师" and style["color"] == "#0C6C87"
    assert (
        updated["permissions"] == original["permissions"]
        and updated["user"]["community_role"] == "teacher"
    )
    assert call("reader", "community/person?id=103")["user"]["badge_style"] == style
    call(
        "operator",
        badge,
        dict(id=teacher["id"], expected=style, mode="hidden", badge=dict(priority=86)),
    )
    assert call("teacher", "identity")["user"]["badge_style"]["hidden"]
    assert call("reader", "community/person?id=103")["can_chat"]
    g = groups["admin"]
    op = dict(
        id=g["id"],
        operator=True,
        mode="custom",
        expected=g.get("operator_badge"),
        badge=dict(label="运维团队", color="#885588", priority=100),
    )
    call("operator", badge, op)
    assert call("operator", "identity")["user"]["badge_style"]["label"] == "运维团队"
    assert (
        call("admin", "identity")["user"].get("badge_style", {}).get("label")
        != "运维团队"
    )
    # A name like "teacher" is not a private-message credential.
    call("operator", badge, dict(values, id=groups["smoke_writer"]["id"]))
    assert not call("reader", "community/person?id=101")["can_chat"]
    call("writer", "user/chat/send", dict(user_id=102, content="test"), denied=True)
    print(
        "PASS: operator-only color/label, stale writes, hidden and non-authorizing badges"
    )


def main():
    os.environ["STARISLE_SOCIAL_CHECK"] = "1"
    with service() as b:
        social(b)
        authoring(b)
        events(b)
        custom_badges(b)
        print("Checks passed", b.requests)


if __name__ == "__main__":
    main()
