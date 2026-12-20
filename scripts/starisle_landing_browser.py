"""Regression checks for the landing page on phones."""

from playwright.sync_api import expect


def landing_check(app):
    page = app.browser.new_page(
        viewport={"width": 390, "height": 844},
        locale="zh-CN",
        has_touch=True,
        is_mobile=True,
        reduced_motion="no-preference",
    )
    app.pages.append(page)
    page.route("**/*", app.route)
    page.on("pageerror", lambda exc: app.errors.append(str(exc)[:170]))
    page.on(
        "console",
        lambda msg: (
            app.errors.append(msg.text[:150])
            if msg.type in ("error", "warning")
            else None
        ),
    )
    app.go(page, "", ".showcase.guided")
    assert page.locator(".landing").evaluate(
        "el => getComputedStyle(el).animationName === 'none'"
    )
    assert page.locator(".sky-text h1").evaluate(
        "el => getComputedStyle(el).opacity === '1'"
    )
    stage = page.locator(".showcase")
    height = stage.evaluate("el => el.offsetHeight")
    for i in range(8):
        page.locator(".pause-sky").tap()
        expect(page.locator(".pause-sky")).to_have_attribute(
            "aria-pressed", "true" if i % 2 == 0 else "false"
        )
        assert stage.evaluate("el => el.offsetHeight") == height
        assert page.locator(".first-line span").evaluate_all(
            "spans => spans.every(el => getComputedStyle(el).opacity === '1')"
        )
    page.set_viewport_size({"width": 1158, "height": 848})
    page.locator(".pause-sky").click()
    for language in ("en", "zh-CN"):
        page.locator(".visitor-actions button.action").click()
        expect(page.locator("html")).to_have_attribute("lang", language)
        assert page.locator(".first-line span").evaluate_all(
            "spans => spans.length > 0 && spans.every(el => getComputedStyle(el).opacity === '1')"
        )
    page.locator(".pause-sky").click()
    page.evaluate("""() => {
        window.overlap = false;
        window.scenes = [];
        const sample = () => {
            const drawings = document.querySelectorAll('.explore-figure .drawing');
            if (drawings.length !== 1 || document.querySelectorAll('.feature-view.current').length !== 1) window.overlap = true;
            const shape = drawings[0]?.dataset.shape;
            if (shape !== window.scenes.at(-1)) window.scenes.push(shape);
            requestAnimationFrame(sample);
        };
        sample();
    }""")
    for width, height in [(390, 844), (320, 568), (768, 1024), (1158, 848)]:
        page.set_viewport_size({"width": width, "height": height})
        page.wait_for_function(
            """() => {
          const shell = document.querySelector('.showcase-shell')
          return Math.abs(parseFloat(shell.style.getPropertyValue('--scene-height')) - shell.offsetHeight) < 1
            && getComputedStyle(shell).position === 'sticky'
        }""",
            timeout=4000,
        )
        for i in (0, 1, 2, 1, 0):
            page.evaluate(
                """i=>{
                const stage = document.querySelector('.showcase'), shell = stage.querySelector('.showcase-shell');
                const start = scrollY + stage.getBoundingClientRect().top - parseFloat(getComputedStyle(shell).top);
                const span = stage.offsetHeight - shell.offsetHeight;
                scrollTo({top:start+(i+.5)*span/3,behavior:'instant'});
            }""",
                i,
            )
            shape = ("book", "blocks", "world")[i]
            expect(page.locator(".drawing")).to_have_attribute("data-shape", shape)
            expect(page.locator(".scene-switch button").nth(i)).to_have_attribute(
                "aria-pressed", "true"
            )
            if width == 390 and "landing-" + shape not in app.shots:
                page.wait_for_function(
                    "() => getComputedStyle(document.querySelector('.drawing')).opacity > .98"
                )
                app.shot(page, "landing-" + shape)
        assert page.evaluate("document.documentElement.scrollWidth <= innerWidth + 1")
    page.evaluate("scrollTo(0, document.body.scrollHeight)")
    page.locator(".partner-menu > button").click()
    expect(page.locator("#co-op-list")).to_be_visible()
    assert page.locator("#co-op-list").evaluate(
        "el => Number(getComputedStyle(el).zIndex) > 0"
    )
    page.keyboard.press("Escape")
    page.set_viewport_size({"width": 844, "height": 390})
    expect(page.locator(".showcase.guided")).to_have_count(0)
    page.locator(".scene-switch button").nth(1).tap()
    expect(page.locator(".drawing")).to_have_attribute("data-shape", "blocks")
    page.locator(".explore-figure").tap()
    expect(page.locator(".explore-figure")).to_have_attribute("aria-pressed", "true")
    page.emulate_media(reduced_motion="reduce")
    page.set_viewport_size({"width": 390, "height": 844})
    expect(page.locator(".showcase.guided")).to_have_count(0)
    page.locator(".scene-switch button").last.tap()
    expect(page.locator(".drawing")).to_have_attribute("data-shape", "world")
    assert not page.evaluate("window.overlap")
    assert page.evaluate("window.scenes.slice(0,5)") == [
        "book",
        "blocks",
        "world",
        "blocks",
        "book",
    ]
    print(
        "PASS: single-scene phone landing, forward/reverse, tabs, landscape and reduced motion"
    )
    page.close()
