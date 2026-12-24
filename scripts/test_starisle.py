# /// script
# requires-python = ">=3.10"
# dependencies = ["playwright"]
# ///
"""Offline Starisle smoke. Run with the dedicated loopback database described in docs.
The driver is compiled as a Go test binary; no test routes or keys ship in the service.
"""

import argparse
import base64
import json
import os
import secrets
import subprocess
import tempfile
import time
from contextlib import contextmanager
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]


class Bridge:
    def __init__(
        self, binary, contact_mode="", github=False, auth=False, identity_owner=False
    ):
        self.password = "Q9" + secrets.token_hex(6)
        timeout = "8m"
        self.proc = subprocess.Popen(
            [
                str(binary),
                "-test.run=^TestCommunityBrowserPipe$",
                "-test.timeout=" + timeout,
            ],
            cwd=ROOT / "internal/servants/web",
            stdin=subprocess.PIPE,
            stdout=subprocess.PIPE,
            env={
                **os.environ,
                "STARISLE_SMOKE": "1",
                "STARISLE_SMOKE_CONTACT": contact_mode,
                "STARISLE_SMOKE_GITHUB": "1" if github else "",
                "STARISLE_SMOKE_AUTH": "1" if auth else "",
                "STARISLE_SMOKE_IDENTITY_OWNER": "1" if identity_owner else "",
                "STARISLE_SMOKE_PASSWORD": self.password,
                # Never inherit persistence in automated checks.
                "STARISLE_LOOPBACK": "",
            },
        )
        self.tokens = {}
        self.requests = 0
        info = self._receive()
        assert info["ready"]
        self.review_mode = info.get("review_mode", "fixture")

    def _receive(self):
        diagnostics = []
        for line in self.proc.stdout:
            if line.startswith(b"SMOKE "):
                return json.loads(line[6:])
            if b"FAIL:" in line or b"_test.go:" in line or line.startswith(b"panic:"):
                diagnostics.append(line.decode("utf-8", "replace").strip())
        raise RuntimeError("Pipe stopped. " + " ".join(diagnostics[-4:]))

    def send(self, **args):
        self.proc.stdin.write(json.dumps(args).encode() + b"\n")
        self.proc.stdin.flush()
        return self._receive()

    def request(self, url, method, headers, data):
        self.requests += 1
        result = self.send(
            method=method,
            url=url,
            headers=headers,
            body=base64.b64encode(data).decode(),
        )
        result["body"] = base64.b64decode(result["body"] or "")
        return result

    def call(self, user, path, payload=None, *, denied=False, method=None):
        headers = {"Content-Type": "application/json"}
        if user:
            headers["Authorization"] = "Bearer " + self.tokens[user]
        response = self.request(
            "/v1/" + path,
            method or ("POST" if payload is not None else "GET"),
            headers,
            json.dumps(payload).encode() if payload is not None else b"",
        )
        status = response["status"]
        assert status < 500, (user, path, status)
        assert "application/json" in response["type"], (path, status, response["type"])
        if path.startswith("community/"):
            assert "no-store" in response["cache"]
        result = json.loads(response["body"])
        success = status == 200 and result["code"] == 0
        assert success != denied, (
            user,
            path,
            status,
            result["code"],
            result.get("msg", ""),
        )
        return result.get("data")

    def login(self, name, *, denied=False):
        result = self.call(
            None,
            "auth/login",
            {"username": name, "password": self.password},
            denied=denied,
        )
        if not denied:
            self.tokens[name] = result["token"]

    def review(self, verdict, pending=0, images=0):
        result = self.send(control="review", verdict=verdict)
        assert result == {"pending": pending, "calls": 1, "images": images}, (
            verdict,
            result,
        )

    def close(self):
        if self.proc.poll() is None:
            self.send(control="stop")
        self.proc.stdin.close()
        self.proc.stdout.read()
        assert self.proc.wait(timeout=15) == 0, (
            "Go smoke driver reported a cleanup failure"
        )


@contextmanager
def service(contact_mode="", *, github=False, auth=False, identity_owner=False):
    with tempfile.TemporaryDirectory(prefix="websitecore-smoke-") as tmp:
        binary = os.environ.get("STARISLE_SMOKE_BINARY")
        if not binary:
            binary = Path(tmp) / ("bridge.exe" if os.name == "nt" else "bridge")
            subprocess.run(
                ["go", "test", "-c", "-o", binary, "./internal/servants/web"],
                cwd=ROOT,
                check=True,
            )
        bridge = Bridge(
            binary,
            contact_mode,
            github=github,
            auth=auth,
            identity_owner=identity_owner,
        )
        try:
            yield bridge
        finally:
            bridge.close()


def browser_session_flow(b):
    """A completed login can be resumed by the browser without extending it."""
    origin = "https://starisle.test"
    headers = {
        "Authorization": "Bearer " + b.tokens["writer"],
        "Content-Type": "application/json",
        "Origin": origin,
    }
    result = b.request("/v1/auth/session", "POST", headers, b'{"remember":true}')
    assert result["status"] == 200 and result["cache"] == "no-store"
    assert b.tokens["writer"].encode() not in result["body"]
    assert all(
        item in result["cookie"]
        for item in (
            "__Host-starisle=",
            "HttpOnly",
            "Secure",
            "SameSite=Lax",
            "Expires=",
        )
    )
    tag = json.loads(result["body"])["data"]["tag"]
    same_tab = {
        "Authorization": "Session " + tag,
        "Cookie": result["cookie"].split(";", 1)[0],
        "Origin": origin,
    }
    identity = b.request("/v1/identity", "GET", same_tab, b"")
    assert identity["status"] == 200
    assert (
        json.loads(identity["body"])["data"]["user"]["id"]
        == b.call("writer", "identity")["user"]["id"]
    )
    logout = b.request("/v1/auth/session/logout", "POST", same_tab, b"")
    assert logout["status"] == 200 and "Max-Age=0" in logout["cookie"]
    print("OK: browser login exchange, identity and sign-out")


def roles(b):
    call = b.call
    permissions = {}
    for name in (
        "writer",
        "reader",
        "teacher",
        "reviewer",
        "siteadmin",
        "groupadmin",
        "operator",
        "authoradmin",
        "observer",
        "memberadmin",
        "admin",
        "visitor",
        "member",
    ):
        b.login(name)
        permissions[name] = set(call(name, "identity")["permissions"])
    b.login("restricted", denied=True)
    assert call("visitor", "identity")["needs_contact_verification"]
    for user in (None, "member", "operator"):
        assert "needs_contact_verification" not in call(user, "identity")
    assert (
        "column.publish" in permissions["writer"]
        and "column.publish" not in permissions["reader"]
    )
    assert (
        "column.publish" in permissions["member"]
        and "column.publish" not in permissions["visitor"]
    )
    assert (
        "course.manage_own" in permissions["teacher"]
        and "course.manage" not in permissions["teacher"]
    )
    assert "content.review" in permissions["reviewer"]
    for name in ("memberadmin", "siteadmin", "groupadmin", "admin", "observer"):
        assert "content.review" not in permissions[name], name
        call(
            name,
            "admin/audit/post",
            {"task_id": 1, "revision": 1, "post_id": 1, "action": "approve"},
            denied=True,
        )
    assert "audit.view_all" in permissions["observer"]
    assert "content.publish_unreviewed" in permissions["authoradmin"]
    for name in ("teacher", "reader", "reviewer", "observer", "siteadmin"):
        call(name, "admin/identity/groups", denied=True)
    groups = {
        x["key"]: x["id"] for x in call("groupadmin", "admin/identity/groups")["groups"]
    }
    call(
        "groupadmin",
        "admin/user/identity",
        {"user_id": 102, "group_ids": [groups["admin"]]},
        denied=True,
    )
    call(
        "memberadmin",
        "admin/user/identity",
        {"user_id": 102, "group_ids": []},
        denied=True,
    )
    call(None, "community/wallet", denied=True)
    call("visitor", "community/wallet", {"action": "checkin"}, denied=True)
    call("reader", "community/wallet", {"action": "earn", "amount": 9999}, denied=True)
    assert not call(None, "community/feed")["items"]
    assert call("writer", "community/person?id=102")["user"]["username"] == "reader"
    call("reader", "community/person?id=108", denied=True)
    print(
        "OK: real password/JWT, guest, member, custom groups, separated administrators and restricted account"
    )
    return groups


def managed_access(b, groups):
    call = b.call
    inspect = "admin/identity/access?user_id="
    grant = "admin/user/identity"
    for role in (
        "reader",
        "writer",
        "reviewer",
        "observer",
        "teacher",
        "siteadmin",
        None,
    ):
        call(role, inspect + "102", denied=True)
    roster = call("memberadmin", inspect + "104")
    assert not roster["editable"] and roster["assignable_ids"] == []
    assert "content.review" in roster["permissions"]
    site_admin = call("operator", inspect + "105")
    assert (
        groups["smoke_review"] in site_admin["group_ids"]
        and "content.review" not in site_admin["permissions"]
    )
    assert not call("operator", inspect + "107")["editable"]
    assert not call("groupadmin", inspect + "106")["editable"]
    assert not call("groupadmin", inspect + "105")["editable"]
    member = call("groupadmin", inspect + "102")
    assert member["editable"] and groups["admin"] not in member["assignable_ids"]
    assert groups["smoke_writer"] in member["assignable_ids"]
    assert not {"email", "phone", "password", "salt", "ip"}.intersection(member["user"])
    update = dict(
        user_id=102,
        group_ids=member["group_ids"] + [groups["smoke_writer"]],
        expected_policy=member["revision"],
    )
    call("groupadmin", grant, dict(update, group_ids=[groups["admin"]]), denied=True)
    call("groupadmin", grant, update)
    assert "column.publish" in call("reader", "identity")["permissions"]
    call("groupadmin", grant, dict(update, group_ids=member["group_ids"]), denied=True)
    current = call("groupadmin", inspect + "102")
    assert (
        current["revision"] != member["revision"]
        and "column.publish" in current["permissions"]
    )
    call(
        "groupadmin",
        grant,
        dict(
            update, group_ids=member["group_ids"], expected_policy=current["revision"]
        ),
    )
    assert "column.publish" not in call("reader", "identity")["permissions"]
    print(
        "OK: effective privileges, group scope, admin separation, stale form rejected and immediate grant/revocation"
    )


def publication_flow(b):
    call = b.call
    payload = {
        "kind": "paper",
        "title": "Observation notes",
        "subject": 3,
        "intro": "# Setup\nA short experiment",
        "tags": ["Vision"],
    }
    call("reader", "project", payload, denied=True)
    call(
        "writer",
        "project",
        dict(payload, url="http://example.invalid/study"),
        denied=True,
    )
    call(
        "writer",
        "project",
        dict(payload, intro="", url="https://github.com/owner/paper"),
        denied=True,
    )
    call("writer", "project", dict(payload, subject=7), denied=True)
    work = call("writer", "project", payload)
    assert work["kind"] == "paper" and work["audit_status"] == 0
    target = f"project?id={work['id']}"
    call("reader", target, denied=True)
    assert not call("operator", "community/feed")["items"]
    tasks = call("observer", "admin/audit/posts?status=0")["list"]
    assert len(tasks) == 1
    task = tasks[0]["review_task"]
    assert task["ai_required"] and task["assignee_id"] == 0
    for actor in ("reviewer", "operator", "observer"):
        call(
            actor,
            "admin/audit/post",
            {
                "post_id": work["post_id"],
                "task_id": task["id"],
                "revision": task["revision"],
                "action": "approve",
            },
            denied=True,
        )
    b.review("outage", pending=1)
    assert not call("reader", "community/feed")["items"]
    assert call("writer", "community/wallet")["balance"] == 0
    b.review("retry")
    assert call("reader", target)["project"]["title"] == payload["title"]
    assert call("reader", "community/feed?kind=work")["items"][0]["subject"] == 3
    assert call("writer", "community/wallet")["balance"] == 350
    assert len(call("reader", "community/feed")["items"]) == 1
    action = {"kind": "paper", "id": work["id"]}
    for operation in ("like", "like", "share", "share"):
        call("reader", "community/feedback", {**action, "action": operation})
    assert call("writer", "community/wallet")["balance"] == 375
    assert call("reader", "community/wallet")["balance"] == 0
    call("reader", "community/feedback", {**action, "action": "dislike"})
    assert not call("reader", "community/feed")["items"]
    assert call("reader", "community/feed?view=hidden")["items"][0]["id"] == work["id"]
    assert call("writer", "community/wallet")["balance"] == 365
    assert not call("writer", "community/feed?view=hidden")["items"]
    call("reader", "community/feedback", {**action, "action": "neutral"})
    assert len(call("reader", "community/feed")["items"]) == 1
    edit = dict(
        payload,
        id=work["id"],
        url="https://example.invalid/study",
        intro="Second edition",
    )
    for invalid in [
        dict(edit, url="http://example.invalid/study"),
        dict(edit, intro=""),
        dict(edit, kind="project"),
        dict(edit, kind="", url="http://example.invalid/legacy"),
    ]:
        call("writer", "project/update", invalid, denied=True)
    assert call("reader", target)["project"]["intro"] == payload["intro"]
    call("writer", "project/update", edit)
    call("reader", target, denied=True)
    assert not call("reader", "community/feed")["items"]
    b.review("approve")
    assert call("reader", target)["project"]["intro"] == edit["intro"]
    assert call("writer", "community/wallet")["balance"] == 365
    post = call(
        "authoradmin", "project", {**payload, "kind": "project", "title": "A prototype"}
    )
    assert post["audit_status"] == 0
    b.review("reject")
    call("reader", f"project?id={post['id']}", denied=True)
    assert call("authoradmin", "community/wallet")["balance"] == 0
    entry = {
        "kind": "article",
        "title": "Notebook",
        "category": "note",
        "body": "## First version\nFindings",
        "tags": ["ML", "ml"],
    }
    call("reader", "column/submit", entry, denied=True)
    call("authoradmin", "column/submit", dict(entry, category="wrong"), denied=True)
    result = call("authoradmin", "column/submit", entry)["item"]
    assert result["submission"]["audit_status"] == 0
    endpoint = f"column?id={result['id']}"
    call("reader", endpoint, denied=True)
    b.review("malformed", pending=1)
    call("reader", endpoint, denied=True)
    b.review("retry")
    assert call("reader", endpoint)["item"]["tags"] == ["ML"]
    topics = "community/feed?view=topics&limit=1&tag="
    # The older paper must be found before the page is sliced. A rejected
    # project with the same tag must not enter the result, even for an operator.
    for name in ("reader", "operator"):
        page = call(name, topics + "vision")
        assert [row["kind"] for row in page["items"]] == ["paper"]
        assert not page["has_more"]
        assert not call(name, topics + "vis")["items"]
    assert call("reader", topics + "ml")["items"][0]["id"] == result["id"]
    updated = {
        **entry,
        "id": result["id"],
        "expected_submission": result["submission_id"],
        "body": "## Revised\nNew findings",
        "tags": ["RAG"],
        "category": "guide",
    }
    call("authoradmin", "column/submit", updated)
    assert call("reader", endpoint)["item"]["body"] == entry["body"]
    assert (
        call("reader", "community/feed?kind=article")["items"][0]["category"] == "note"
    )
    b.review("approve")
    assert call("reader", endpoint)["item"]["body"] == updated["body"]
    assert not call("reader", topics + "ML")["items"]
    assert call("reader", topics + "RAG")["items"][0]["kind"] == "article"
    assert (
        call("reader", "community/feed?kind=article")["items"][0]["category"] == "guide"
    )
    assert call("authoradmin", "community/wallet")["balance"] == 50
    print(
        "OK: AI hold, manual bypass denied, provider failure and retry, rejection, version isolation, votes and author points"
    )


def learning(b):
    call = b.call
    now = int(time.time())
    program = dict(
        title="青年项目交流",
        category="讨论",
        location="线上",
        description="公开项目展示",
        starts_on=now - 3600,
        ends_on=now + 3600,
        points=100,
    )
    edit, roster = "admin/community/program", "admin/community/roster?program_id="
    for user in ("teacher", "writer", "siteadmin", "reviewer"):
        call(user, edit, program, denied=True)
    call("operator", edit, dict(program, points=400), denied=True)
    p = call("operator", edit, program)
    pid = p["id"]
    assert call(None, "community/programs")["items"][0]["id"] == pid
    call(None, "community/programs?mine=true", denied=True)
    call("teacher", roster + str(pid), denied=True)
    call("operator", edit, dict(p, points=150), denied=True)
    act = "community/participation"
    confirm = dict(program_id=pid, action="confirm", user_id=102, points=900)
    call("operator", act, confirm, denied=True)
    call("reader", act, dict(program_id=pid, action="join", user_id=101), denied=True)

    def wallet():
        return call("reader", "community/wallet")["balance"]

    before = wallet()
    for _ in range(2):
        assert call("reader", act, dict(program_id=pid, action="join"))["joined"]
    assert wallet() == before
    assert call("reader", "community/programs?mine=true")["items"][0]["joined"]
    assert len(call("operator", roster + str(pid))["items"]) == 1
    call("reviewer", act, confirm, denied=True)
    call("operator", act, dict(confirm, user_id=107), denied=True)
    for _ in range(2):
        assert call("operator", act, confirm)["attended"]
    call("reader", act, dict(program_id=pid, action="leave"), denied=True)
    assert wallet() == before + 100
    assert call("reader", "community/programs")["items"][0]["attended"]
    assert not call("writer", "community/programs")["items"][0]["attended"]

    save, answer = "admin/course/checkpoint", "course/answer"
    check = dict(
        course_id=901,
        lesson_id=911,
        question="应使用什么数据检验泛化能力？",
        choices=["训练集", "独立的测试集"],
        solution=2,
    )
    final = dict(check, lesson_id=0, certificate="视觉模型评估结课证书")
    call("reader", save, check, denied=True)
    call("reviewer", save, check, denied=True)
    call("teacher", save, dict(check, course_id=902, lesson_id=912), denied=True)
    call("teacher", save, dict(check, lesson_id=912), denied=True)
    call("teacher", save, dict(check, solution=3), denied=True)
    call("teacher", save, dict(check, points=99), denied=True)
    lesson = call("teacher", save, check)
    call("teacher", save, check, denied=True)
    exam = call("teacher", save, final)

    def shelf(who):
        catalog = call(who, "course/list?page=1&page_size=20")["list"]
        return next(c["shelf"] for c in catalog if c["id"] == 901)

    shelf_url = "course/library"
    saved = dict(course_id=901, action="save")
    visit = dict(course_id=901, action="open", lesson_id=911)
    call(None, shelf_url, saved, denied=True)
    call("visitor", shelf_url, saved, denied=True)
    call("reader", shelf_url, dict(visit, lesson_id=912), denied=True)
    call("reader", shelf_url, dict(visit, action="finish"), denied=True)
    for _ in range(2):
        call("reader", shelf_url, saved)
    assert shelf("reader")["saved"] and not shelf("reader")["started"]
    assert not shelf("writer")["saved"]
    enroll = dict(course_id=901, action="enroll")
    call(None, shelf_url, enroll, denied=True)
    call("visitor", shelf_url, enroll, denied=True)
    call("reader", shelf_url, dict(enroll, lesson_id=911), denied=True)
    call("reader", shelf_url, visit, denied=True)
    assert not shelf("reader")["started"]
    call("reader", shelf_url, enroll)
    assert shelf("reader")["started"] and not shelf("reader")["passed"]
    call("reader", shelf_url, visit)
    call("reader", shelf_url, enroll)
    state = shelf("reader")
    assert (
        state["started"]
        and state["saved"]
        and state["last_lesson_id"] == 911
        and state["certificate"]
    )
    assert state["lessons"] == 1 and not state["completed"] and not state["passed"]
    assert call("reader", "community/dashboard")["courses"][0]["next_id"] == 911
    call("reader", shelf_url, dict(saved, action="unsave"))
    assert (
        not shelf("reader")["saved"]
        and shelf("reader")["started"]
        and not shelf("writer")["started"]
    )
    print(
        "OK: course bookmark, explicit enrollment, resume, no credit for visits, actor/lesson isolation"
    )

    def get():
        return call("reader", "course/checkpoints?course_id=901")

    assert get()["lessons"] == 1 and get()["passed"] == 0
    assert (
        "solution" not in json.dumps([get(), lesson, exam]) and len(get()["items"]) == 2
    )
    attempt = dict(
        course_id=901, checkpoint_id=lesson["id"], revision=1, choice=2, points=500
    )
    finish = dict(attempt, checkpoint_id=exam["id"])
    call("reader", answer, finish, denied=True)
    call("teacher", answer, attempt, denied=True)
    call("reader", answer, dict(attempt, course_id=902), denied=True)
    assert not call("reader", answer, dict(attempt, choice=1))["passed"]
    assert wallet() == before + 100
    for payload, award in [(attempt, 5), (finish, 90)]:
        result = call("reader", answer, payload)
        assert result["passed"] and result["awarded"] == award
        assert call("reader", answer, payload)["awarded"] == 0
    assert get()["passed"] == 1 and all(c["passed_on"] for c in get()["items"])
    assert wallet() == before + 195
    dashboard = call("reader", "community/dashboard")
    resume = dashboard["courses"][0]
    assert resume["id"] == 901 and resume["passed"] == resume["lessons"] == 1
    assert resume["awarded_on"] > 0 and resume["certificate"]
    assert shelf("reader")["completed"] and not shelf("writer")["completed"]
    revised = call(
        "teacher",
        save,
        dict(check, revision=1, solution=1, choices=list(reversed(check["choices"]))),
    )
    assert revised["revision"] == 2 and get()["passed"] == 0
    assert not shelf("reader")["completed"]
    resume = call("reader", "community/dashboard")["courses"][0]
    assert (
        resume["next_id"] == 911
        and not resume["awarded_on"]
        and not resume["certificate"]
    )
    call("reader", answer, attempt, denied=True)
    call("reader", answer, finish, denied=True)
    assert call("reader", answer, dict(attempt, revision=2, choice=1))["awarded"] == 0
    assert wallet() == before + 195
    print(
        "OK: attendance, isolated course editing, stale revisions, no leaked answers, no skipped tests or repeated points"
    )


def teams_and_chat(b, groups):
    call = b.call
    change = "community/team/change"
    send = "user/chat/send"
    team = "community/team"
    history = "user/chat/history?user_id="
    contacts = "community/directory?scope=contact"

    def ids(rows):
        return [x["id"] for x in rows["people"]]

    assert not call(None, "community/person?id=103")["can_chat"]
    assert call("writer", "community/person?id=103")["can_chat"]
    assert not call("writer", "community/person?id=102")["can_chat"]
    call("reader", "user/follow", dict(user_id=101))
    assert call("reader", "community/person?id=101")["user"]["is_following"]
    followed = call("reader", "community/feed?view=following")["items"]
    assert followed and all(c["author_id"] == 101 for c in followed)
    assert call("reader", "community/dashboard")["following"] == len(followed)
    call("reader", "user/unfollow", dict(user_id=101))
    assert not call("reader", "community/person?id=101")["user"]["is_following"]
    assert 103 in ids(call("writer", contacts)) and 112 in ids(call("writer", contacts))
    assert not set(ids(call("writer", contacts))) & {101, 102, 104, 108, 110, 113}
    assert ids(call("writer", "community/directory?scope=authors&q=reader")) == [102]
    assert ids(call("writer", "community/directory?scope=authors&q=rea")) == []
    call("reader", "community/directory?scope=authors&q=writer", denied=True)
    call(None, team, denied=True)
    for peer in [101, 102, 104, 108, 110, 114]:
        call("writer", send, dict(user_id=peer, content="test"), denied=True)
        call("writer", history + str(peer), denied=True)
    call("writer", send, dict(user_id=103, content="请问可以指导这次项目吗？"))
    call("writer", send, dict(user_id=103, content="还未回复"), denied=True)
    assert not call("writer", history + "103")["can_send"]
    assert call("teacher", "user/chat/contacts")["contacts"][0]["unread"] == 1
    assert call("teacher", "community/updates")["whispers"] == 1
    assert call("reader", "community/updates")["whispers"] == 0
    assert len(call("teacher", history + "101")["messages"]) == 1
    assert call("teacher", "community/updates")["whispers"] == 0
    assert not call("reviewer", history + "103")["messages"]
    call("teacher", send, dict(user_id=101, content="可以，请发一下项目计划。"))
    assert call("writer", history + "103")["can_send"]
    call("writer", send, dict(user_id=103, content="好的。"))
    call("reader", send, dict(user_id=112, content="请教活动时间"))
    call("admin", send, dict(user_id=102, content="请查看日程"))
    assert len(call("reader", history + "112")["messages"]) == 2
    for staff in ("teacher", "admin"):
        call(staff, send, dict(user_id=114, content="第一条通知"))
        assert call(staff, history + "114")["can_send"]
        call(staff, send, dict(user_id=114, content="补充说明"))
        assert len(call(staff, history + "114")["messages"]) == 2
    print(
        "OK: staff-only conversations, no peers, no self-DM, read receipts, first-message limit and private history"
    )

    paper = dict(
        kind="paper",
        title="指令微调中的数据构造",
        intro="比较几种不同采样方法。",
        creator_role="first",
    )
    for entries in [
        [(102, "invalid")],
        [(102, "author"), (102, "second")],
        [(101, "author")],
        [(108, "author")],
        [(102, "owner")],
    ]:
        call(
            "writer",
            "project",
            dict(paper, invites=[dict(user_id=u, role=r) for u, r in entries]),
            denied=True,
        )
    assert not any(
        x["title"] == paper["title"]
        for x in call("writer", "community/submissions")["items"]
    )
    item = call(
        "writer",
        "project",
        dict(
            paper,
            invites=[
                dict(user_id=102, role="second"),
                dict(user_id=103, role="author"),
            ],
        ),
    )
    pid = item["id"]

    def data(user):
        return call(user, team + "?project_id=" + str(pid))

    def seats():
        row = call("member", "project?id=" + str(pid))["project"]
        return {x["user"]["id"]: x["role"] for x in row["members"]}

    def act(who, action, denied=False, **kw):
        return call(
            who, change, dict(action=action, project_id=pid, **kw), denied=denied
        )

    assert not data("reader")["invitations"]
    b.review("approve")
    assert 102 not in seats() and len(data("writer")["invitations"]) == 2
    assert not data("member")["invitations"] and not data("admin")["invitations"]
    second = data("reader")["invitations"][0]["id"]
    coauthor_invite = data("teacher")["invitations"][0]["id"]
    act("admin", "accept", True, invite_id=second)
    act("reader", "invite", True, user_id=114, role="author")
    act("reader", "accept", invite_id=second, role="first", user_id=103)
    act("reader", "accept", True, invite_id=second)

    act("teacher", "accept", invite_id=coauthor_invite)
    projects = call("reader", "community/feed?view=contributed")["items"]
    assert pid in [row["id"] for row in projects]
    assert call("reader", "community/dashboard")["projects"] == len(projects)
    assert seats() == {101: "first", 102: "second", 103: "author"}
    call("reader", send, dict(user_id=101, content="同组也不允许"), denied=True)
    act("writer", "invite", user_id=114, role="second")
    act("writer", "invite", True, user_id=114, role="author")
    inv = data("member")["invitations"][0]["id"]
    act("member", "accept", invite_id=inv)
    assert seats()[114] == seats()[102] == "second"
    act("member", "role", True, role="first")
    act("member", "leave")
    act("writer", "invite", user_id=114, role="first")
    act("member", "accept", invite_id=data("member")["invitations"][0]["id"])
    assert seats()[114] == seats()[101] == "first"
    act("member", "leave")
    act("writer", "invite", user_id=114, role="author")
    act("member", "decline", invite_id=data("member")["invitations"][0]["id"])
    act("writer", "invite", user_id=114, role="author")
    act("member", "accept", True, invite_id=inv)
    act("writer", "withdraw", invite_id=data("member")["invitations"][0]["id"])
    assert not data("member")["invitations"]
    act("reader", "remove", True, user_id=103)
    act("reader", "leave")
    act("writer", "role", role="second")
    act("writer", "invite", user_id=102, role="first")
    act("reader", "accept", invite_id=data("reader")["invitations"][0]["id"])
    assert seats()[101] == "second" and seats()[102] == "first"
    call(
        "operator",
        "admin/user/identity",
        dict(user_id=103, group_ids=[groups["smoke_read"]]),
    )
    call("teacher", send, dict(user_id=101, content="撤销老师权限后"), denied=True)
    call("writer", history + "103", denied=True)
    act("writer", "remove", user_id=103)
    assert 103 not in seats()
    print(
        "OK: private moderated invitations, atomic validation, roles, attribution, consent, revocation and teacher revocation"
    )


def operations_flow(b, groups):
    """Keep authority, material progress, taxonomy and spends server-owned."""
    call = b.call
    labels = "admin/community/label"
    items = "admin/community/reward"
    settle = "admin/community/order"
    try_claim = "community/redeem"
    title = dict(scope="subject", name="语音识别", active=True)
    reward = dict(
        name="Book", category="merch", cost=30, active=True, stock=1, per_user=1
    )
    for who in ("reader", "teacher", "reviewer", "groupadmin", "siteadmin", None):
        call(who, labels, title, denied=True)
        call(who, items, reward, denied=True)
        call(who, "admin/community/rewards", denied=True)
        call(who, settle, dict(id=1, state="fulfilled"), denied=True)
    for who in ("reader", "reviewer", "writer", None):
        call(who, "admin/course/materials", denied=True)
    assert call("teacher", "identity")["user"]["badge"] == "teacher"
    assert call("operator", "identity")["user"]["badge"] == "admin"
    assert call("writer", "identity")["user"]["badge"] == "verified"
    # A badge is a display hint. It does not grant administrative actions.
    grant = dict(
        key="trial_reward_admin",
        name="兑换管理员",
        permissions=["rewards.manage", "taxonomy.manage"],
    )
    call("groupadmin", "admin/identity/groups", grant, denied=True)
    call("operator", "admin/identity/groups", grant)
    gid = next(
        row["id"]
        for row in call("operator", "admin/identity/groups")["groups"]
        if row["key"] == grant["key"]
    )
    current = call("operator", "admin/identity/access?user_id=103")["group_ids"]
    set_groups = "admin/user/identity"
    call("operator", set_groups, dict(user_id=103, group_ids=current + [gid]))
    assert call("teacher", "identity")["user"]["badge"] == "admin"
    call("teacher", "admin/identity/groups", denied=True)
    label = call("teacher", labels, title)
    call("teacher", labels, title, denied=True)
    call("operator", labels, dict(label, scope="topic"), denied=True)
    call(
        "operator",
        labels,
        dict(scope="unexpected", name="test", active=True),
        denied=True,
    )
    call("operator", labels, dict(scope="topic", name="#", active=True), denied=True)
    first = call("teacher", items, reward)
    call("operator", set_groups, dict(user_id=103, group_ids=current))
    assert call("teacher", "identity")["user"]["badge"] == "teacher"
    call("teacher", items, dict(first, active=False), denied=True)
    call("teacher", labels, dict(label, active=False), denied=True)
    subject = int(label["code"])
    work = dict(
        kind="project",
        subject=subject,
        title="新方向的项目",
        intro="对照模型与手动标注的误差",
        tags=["自定义"],
    )
    post = call("writer", "project", work)
    assert post["audit_status"] == 0
    b.review("approve")
    revised = call("operator", labels, dict(label, active=False))
    call("operator", labels, dict(label, active=True), denied=True)
    call("writer", "project", dict(work, title="已停用"), denied=True)
    assert any(
        i["code"] == str(subject) and not i["active"] and i["scope"] == "subject"
        for i in call("reader", "community/labels")["items"]
    )
    assert any(
        i["subject"] == subject
        for i in call("reader", "community/feed?kind=project")["items"]
    )
    assert call("operator", labels, dict(revised, active=True))["code"] == str(subject)

    # Exercise newly assigned codes (including mixed locales), not just seed keys.
    def add_category(scope, name):
        return call("operator", labels, dict(scope=scope, name=name, active=True))

    topic = add_category("topic", "模型可解释性")
    assert topic in call("reader", "community/labels")["items"]
    call("operator", labels, dict(topic, active=False))
    assert not any(
        x["id"] == topic["id"] for x in call("reader", "community/labels")["items"]
    )

    column = add_category("article", "实验手记")
    article = dict(
        kind="article",
        title="看懂一次推理",
        body="## 结果记录\n如图，平均耗时减少了。",
        category=column["code"],
    )
    call("authoradmin", "column/submit", article)
    b.review("approve")
    assert any(
        x.get("category") == column["code"]
        for x in call("reader", "community/feed?kind=article")["items"]
    )
    call("operator", labels, dict(column, active=False))
    call("authoradmin", "column/submit", dict(article, title="分类不可用"), denied=True)

    event = add_category("program", "圆桌讨论")
    now = int(time.time())
    dialog = dict(
        title="开放圆桌",
        category=event["code"],
        location="线上",
        starts_on=now + 3600,
        ends_on=now + 7200,
    )
    scheduled = call("operator", "admin/community/program", dialog)
    assert scheduled["category"] == event["code"]
    call("operator", labels, dict(event, active=False))
    call("operator", "admin/community/program", dialog, denied=True)
    # Renaming or retiring a category must not orphan its existing event.
    assert any(
        x["id"] == scheduled["id"] and x["category"] == event["code"]
        for x in call(None, "community/programs")["items"]
    )

    # Confirmed spending, replay protection, generation checks and refunds.
    def balance(user):
        return call(user, "community/wallet")["balance"]

    before = balance("reader")
    assert before >= 30
    claim = dict(
        item_id=first["id"],
        request_key="first-request-key-0001",
        revision=first["revision"],
    )
    call("reader", try_claim, dict(claim, request_key="x"), denied=True)
    call("member", try_claim, claim, denied=True)
    order = call("reader", try_claim, claim)
    assert call("reader", try_claim, claim)["id"] == order["id"]
    assert (
        balance("reader") == before - 30
        and not call("writer", "community/rewards")["orders"]
    )
    call(
        "reader",
        try_claim,
        dict(claim, request_key="second-request-key-002"),
        denied=True,
    )
    call("writer", try_claim, claim, denied=True)
    call("operator", items, dict(first, stock=0), denied=True)
    cancel = dict(id=order["id"], state="cancelled")
    call("reader", settle, cancel, denied=True)
    call("operator", settle, cancel)
    call("operator", settle, cancel, denied=True)
    assert (
        call("reader", try_claim, claim)["state"] == "cancelled"
        and balance("reader") == before
    )
    off = call("operator", items, dict(first, active=False))
    assert not call("reader", "community/rewards")["items"]
    call("operator", items, dict(first, cost=1), denied=True)
    on = call("operator", items, dict(off, active=True, cost=35))
    call("writer", try_claim, claim, denied=True)
    next_order = call("writer", try_claim, dict(claim, revision=on["revision"]))
    assert next_order["cost"] == 35
    call("operator", settle, dict(id=next_order["id"], state="fulfilled"))
    call("operator", settle, dict(id=next_order["id"], state="cancelled"), denied=True)
    # Completion is never a grading shortcut and does not grant points.
    tracked = "course/library"
    mark = dict(course_id=902, lesson_id=912, action="complete", revision=1)
    call("reader", tracked, dict(mark, course_id=901, lesson_id=911), denied=True)
    call("reader", tracked, dict(mark, course_id=901), denied=True)
    call("reader", tracked, dict(mark, revision=2), denied=True)
    call("reader", tracked, dict(mark, videos=[{}]), denied=True)
    call("reader", tracked, mark, denied=True)
    call("reader", tracked, dict(action="enroll", course_id=902))
    call("reader", tracked, mark)
    call("reader", tracked, mark)

    def finished(who):
        return call(who, "course?id=902")["course"]["shelf"]["completed"]

    assert finished("reader") and not finished("writer") and balance("reader") == before
    detail = call("reader", "community/dashboard")
    assert next(x for x in detail["courses"] if x["id"] == 902)["passed"] == 1
    patch = dict(
        course_id=902, id=912, title="另一种标题", intro="先明确验证目标。", sort=2
    )
    call("operator", "admin/course/lesson/update", patch)
    assert finished("reader")
    call("operator", "admin/course/lesson/update", dict(patch, intro="新的阅读内容。"))
    call("reader", tracked, mark, denied=True)
    assert not finished("reader")
    print(
        "OK: operational grants, badge priority, active labels, redemption replay, refunds and ungraded progress"
    )


def revocation(b, groups):
    b.call(
        "operator",
        "admin/user/identity",
        {"user_id": 101, "group_ids": [groups["smoke_read"]]},
    )
    assert "column.publish" not in b.call("writer", "identity")["permissions"]
    b.call(
        "writer",
        "column/submit",
        {"kind": "article", "title": "Outdated form", "body": "draft"},
        denied=True,
    )
    b.call(
        "writer",
        "project",
        {"kind": "project", "title": "Old form", "intro": "demo"},
        denied=True,
    )
    print("OK: existing JWT immediately loses posting grants on revocation")


def seed_resources(bridge, video):
    """Submit a two-lesson course through the same signed-upload APIs as Studio."""
    if not video.is_file() or video.stat().st_size > 2 << 20:
        raise ValueError("Expected the bundled short lesson")
    call = bridge.call
    teacher = "teacher"
    payload = dict(
        group_id=801,
        teacher_id=103,
        title="感知机与夜灯 · 视频和讲义",
        intro="看一次预测，再下载输入与权重对照表。",
        teacher_intro="",
    )
    course_id = call(teacher, "admin/course", payload)["id"]
    notes = "信号,输入,权重\n天黑,1,0.6\n有人经过,1,0.5\n".encode("utf-8-sig")
    for sort, (title, intro, kind, name, mime, data) in enumerate(
        (
            (
                "沿着网络追踪一次预测",
                "看两个输入如何共同决定一盏灯的开关。",
                "video",
                "lesson.webm",
                "video/webm",
                video.read_bytes(),
            ),
            (
                "输入与权重对照表",
                "用表格查看视频中的输入信号与权重。",
                "file",
                "weights.csv",
                "text/csv",
                notes,
            ),
        ),
        1,
    ):
        spec = dict(
            name=name,
            mime_type=mime,
            kind="resource" if kind == "video" else "attachment",
            size=len(data),
        )
        upload = call(teacher, "admin/course/upload/init", spec)
        assert upload["method"] == "PUT" and upload["upload_url"].startswith(
            "/v1/course/upload/"
        )
        res = bridge.request(upload["upload_url"], "PUT", {"Content-Type": mime}, data)
        assert 200 <= res["status"] < 300, (name, res["status"])
        stored = call(
            teacher,
            "admin/course/upload/complete",
            dict(attachment_id=upload["attachment_id"]),
        )
        attachment = {key: stored[key] for key in ("attachment_id", "name", "kind")}
        call(
            teacher,
            "admin/course/lesson",
            dict(
                course_id=course_id,
                title=title,
                intro=intro,
                kind=kind,
                sort=sort,
                minutes=1,
                attachments=[attachment],
            ),
        )
    return course_id


def add_video(b, path):
    if path.stat().st_size > 2 << 20 or path.suffix.lower() != ".webm":
        raise ValueError("Expected a small WebM lesson")
    assert b.send(
        control="lesson-clip", body=base64.b64encode(path.read_bytes()).decode()
    )["ready"]
    if "teacher" not in b.tokens:
        b.login("teacher")
    return b.call(
        "teacher",
        "admin/course/checkpoint",
        {
            "course_id": 903,
            "lesson_id": 913,
            "question": "两个信号都出现时，加权和是多少？",
            "choices": ["1.1", "0.5"],
            "solution": 1,
        },
    )


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--web-dir", type=Path)
    parser.add_argument("--video", type=Path)
    parser.add_argument(
        "--artifacts",
        type=Path,
        help="Save screenshots from the isolated test accounts",
    )
    parser.add_argument("--browser-only", action="store_true")
    args = parser.parse_args()
    if args.video and not args.web_dir:
        parser.error("--video requires --web-dir")
    if args.browser_only and not args.web_dir:
        parser.error("--browser-only requires --web-dir")
    if not args.browser_only:
        with service() as b:
            groups = roles(b)
            browser_session_flow(b)
            managed_access(b, groups)
            publication_flow(b)
            learning(b)
            operations_flow(b, groups)
            teams_and_chat(b, groups)
            revocation(b, groups)
            print(f"PASS: {b.requests} in-process HTTP requests")
    if args.web_dir:
        from starisle_auth_browser import phone_security_check
        from starisle_github_browser import github_check
        from starisle_landing_browser import landing_check
        from starisle_profile_browser import overview_check
        from starisle_browser import (
            browser_session_check,
            browser_smoke,
            collaboration_check,
            contact_check,
            chromium,
            markdown_check,
            navigation_check,
            operations_check,
            passkey_check,
            workspace_check,
        )

        with (
            service(contact_mode="phone", auth=True) as b,
            chromium(b, args.web_dir, args.artifacts) as app,
        ):
            landing_check(app)
            passkey_check(app)
        with service() as b, chromium(b, args.web_dir, args.artifacts) as app:
            navigation_check(b, app)
        with service() as b, chromium(b, args.web_dir, args.artifacts) as app:
            browser_session_check(app)
        with service() as b, chromium(b, args.web_dir, args.artifacts) as app:
            overview_check(b, app)
        with (
            service(contact_mode="phone", auth=True) as b,
            chromium(b, args.web_dir, args.artifacts) as app,
        ):
            phone_security_check(b, app)
        with (
            service(contact_mode="phone", github=True, auth=True) as b,
            chromium(b, args.web_dir, args.artifacts) as app,
        ):
            github_check(b, app)
        for mode in ("phone", "email"):
            with (
                service(contact_mode=mode) as b,
                chromium(b, args.web_dir, args.artifacts) as app,
            ):
                contact_check(b, app, mode)
        with service() as b:
            browser_smoke(b, args.web_dir, args.artifacts)
        with service() as b:
            collaboration_check(b, args.web_dir, args.artifacts)
        with service() as b, chromium(b, args.web_dir, args.artifacts) as app:
            operations_check(b, app)
        with service() as b, chromium(b, args.web_dir, args.artifacts) as app:
            markdown_check(app, args.video)
            workspace_check(app)
            print(
                f"PASS: Markdown, saved drafts, locale and conflicts, {len(app.shots)} page checks"
            )
        if args.video:
            from starisle_browser import playback_check, materials_check

            with service() as b, chromium(b, args.web_dir, args.artifacts) as app:
                materials_check(b, app, args.video)
            with service() as b, chromium(b, args.web_dir, args.artifacts) as app:
                playback_check(b, app, add_video(b, args.video))

        from starisle_browser import alerts_and_badges

        os.environ["STARISLE_SOCIAL_CHECK"] = "1"
        with service() as b, chromium(b, args.web_dir, args.artifacts) as app:
            alerts_and_badges(b, app)
            print(
                f"PASS: {b.requests} notification requests, {len(app.shots)} page checks"
            )

        from starisle_publishing_browser import (
            author_delete_check,
            captcha_modal_check,
            group_owner_check,
        )

        with (
            service(identity_owner=True) as b,
            chromium(b, args.web_dir, args.artifacts) as app,
        ):
            group_owner_check(app)
            print(
                f"PASS: {b.requests} exclusive policy requests, {len(app.shots)} page checks"
            )
        with service() as b, chromium(b, args.web_dir, args.artifacts) as app:
            author_delete_check(b, app)
            print(
                f"PASS: {b.requests} withdrawal requests, {len(app.shots)} page checks"
            )
        with service() as b, chromium(b, args.web_dir, args.artifacts) as app:
            captcha_modal_check(app)
            print("PASS: popup visible over the composer, cancel, error and retry")


if __name__ == "__main__":
    main()
