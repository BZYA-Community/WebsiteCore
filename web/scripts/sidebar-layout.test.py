"""Guest controls in the site navigation and the phone menu must stay visible and work in either language."""
import argparse
import json
import os
from pathlib import Path
from urllib.parse import urlsplit

from playwright.sync_api import sync_playwright

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('--base', default='http://127.0.0.1:8008')
parser.add_argument('--output', default='custom/verification/sidebar-layout')
parser.add_argument('--browser-channel', default='msedge' if os.name == 'nt' else None)
args = parser.parse_args()
assert urlsplit(args.base).hostname in {'localhost', '127.0.0.1', '::1'}
output = Path(args.output)
output.mkdir(parents=True, exist_ok=True)

with sync_playwright() as p:
    browser = p.chromium.launch(channel=args.browser_channel, headless=True,
                                executable_path=os.environ.get('CHROMIUM_EXECUTABLE'))
    for locale in ['en', 'zh-CN']:
        for width, register in [(887, True), (1366, True), (390, True), (887, False), (390, False)]:
            context = browser.new_context(viewport={'width': width, 'height': 844}, color_scheme='light')
            context.add_init_script('localStorage.removeItem("PAOPAO_TOKEN"); localStorage.setItem("PAOPAO_LOCALE", ' + json.dumps(locale) + ');')
            def site_profile(route):
                response = route.fetch()
                body = response.json()
                body['data']['allow_user_register'] = register
                route.fulfill(response=response, json=body)
            context.route('**/v1/site/profile', site_profile)
            page = context.new_page()
            page.goto(args.base.rstrip('/') + '/#/', wait_until='networkidle')
            # Wide and medium screens show the top navigation, phones a full-screen index behind "More".
            phone = width <= 821
            sign_in = {'en': 'Sign In', 'zh-CN': '登录'}
            sign_up = {'en': 'Sign Up', 'zh-CN': '注册'}
            language = {'en': 'Language', 'zh-CN': '语言'}
            if phone:
                assert page.locator('.nav').count() == 0
                page.locator('.tabs').get_by_role('button', name='More' if locale == 'en' else '更多', exact=True).click()
                guest = page.get_by_role('dialog')
            else:
                assert page.locator('.tabs').count() == 0
                guest = page.locator('.nav')
            names = [sign_in[locale], language[locale]]
            if phone:
                assert guest.get_by_role('button', name=sign_up[locale], exact=True).count() == int(register)
                names += [sign_up[locale]] * register
            controls = [guest.get_by_role('button', name=name, exact=True) for name in names]
            for control in controls:
                control.wait_for()
                handle = control.element_handle()
                # Check the contents, not just the buttons: overflow:hidden can mask a cut icon.
                page.wait_for_function("""([button, owner]) => {
                    const panel = owner.getBoundingClientRect();
                    const r = button.getBoundingClientRect();
                    const content = button.querySelector('.s-btn-body').getBoundingClientRect();
                    const top = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2);
                    return r.left >= panel.left && r.right <= panel.right && r.top >= panel.top && r.bottom <= panel.bottom &&
                        r.left >= 0 && r.right <= innerWidth && r.bottom <= innerHeight && r.height >= 32 &&
                        content.left >= r.left - 1 && content.right <= r.right + 1 && button.contains(top);
                }""", arg=[handle, guest.element_handle()])
            boxes = [box for box in guest.locator('.s-btn' if phone else 'button, a').evaluate_all("""all => all
                .filter(el => el.offsetWidth && !el.parentElement.closest('button, a'))
                .map(el => { const r = el.getBoundingClientRect(); return { left: r.left, right: r.right, top: r.top, bottom: r.bottom }; })""")]
            assert len(boxes) >= len(controls)
            assert all(a['right'] <= b['left'] + 1 or b['right'] <= a['left'] + 1 or a['bottom'] <= b['top'] + 1 or b['bottom'] <= a['top'] + 1
                       for i, a in enumerate(boxes) for b in boxes[i + 1:]), f'guest actions should not overlap: {boxes}'
            guest.screenshot(path=str(output / f'guest-{locale}-{width}-{register}.png'))
            other = 'zh-CN' if locale == 'en' else 'en'
            guest.get_by_role('button', name=language[locale], exact=True).click()
            page.get_by_role('menuitem', name='简体中文' if locale == 'en' else 'English', exact=True).click()
            page.wait_for_function('document.documentElement.lang === ' + json.dumps(other))
            guest.get_by_role('button', name=sign_in[other], exact=True).click()
            page.locator('input[autocomplete~="username"], input[type=password]').first.wait_for()
            # The wide navigation leaves registration to the sign-in window.
            create = {'en': 'Create an account', 'zh-CN': '创建账号'}[other]
            assert page.get_by_role('dialog').get_by_text(create, exact=True).count() == int(register)
            print(f'PASS {locale} {width}px registration={register}: controls visible, language switches, sign-in opens', flush=True)
            context.close()
    browser.close()
