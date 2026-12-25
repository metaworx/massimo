# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
"""My settings → Appearance: a scheme changes the page's colours, the mode
sets data-theme, the editor applies live and keeps a saved scheme in the
browser, its hex fields take what is typed, and Export downloads the
scheme document and Import reads it back, both under the page's
Content-Security-Policy. What is stored is the browser context's, so
nothing is left for the next test."""
import json
import re
from pathlib import Path

import pytest

from helpers import CONTRAST_SCHEME, HEX_BAD, HEX_LABEL, NOT_A_SCHEME, SAVED, choose_dots, named_buttons, scroll_width, show_view, wait_until, animations_done, ax_name, hold_transitions, settled, slide_choice, slide_look, transitions_at

# Appearance's title row, which holds its menu ⋯ with Customise…, Export and Import….
TITLE_ROW = "#appearance .dev-group"


def css_var(page, name):
    return page.evaluate(f"getComputedStyle(document.documentElement).getPropertyValue('{name}').trim()")


def test_schemes_editor_export_import(page, case, tmp_path):
    width, lang = case.width, case.lang
    show_view(page, "prefs")
    bg = lambda: css_var(page, "--bg")
    stored = lambda: page.evaluate("JSON.parse(localStorage.getItem('massimo.schemes'))")
    default_bg = bg()
    sel = page.locator("#scheme-select")
    assert sel.locator("option").count() >= 3, "built-in schemes in the choice"
    sel.select_option("contrast")
    assert bg() == "#ffffff" and bg() != default_bg, "a scheme changes the computed --bg"
    assert sel.locator("option:checked").inner_text() == CONTRAST_SCHEME[lang], f"scheme named in {lang}"
    assert page.evaluate("localStorage.getItem('massimo.scheme')") == "contrast", "scheme stored"
    mode = page.locator("#theme-select")
    slide_choice(mode, "dark")
    assert page.evaluate("document.documentElement.dataset.theme") == "dark", "mode dark sets data-theme"
    assert bg() == "#000000", "the dark set in dark mode"
    assert page.evaluate("localStorage.getItem('massimo.theme')") == "dark", "mode stored"
    slide_choice(mode, "system")
    assert not page.evaluate("document.documentElement.hasAttribute('data-theme')"), "mode system removes data-theme"
    choose_dots(page.locator(TITLE_ROW), "#scheme-customise")
    editor = page.locator("#scheme-editor")
    assert editor.is_visible() and editor.locator("input[type=color]").count() == 40, "editor with a colour input per token and set"
    assert editor.locator(".contrast.ok").count() == 16, "contrast badges, all ok for a built-in scheme: seven backgrounds and the icons' amber, twice"
    assert editor.locator("#scheme-delete").is_disabled(), "no Delete for a built-in scheme"
    named_buttons(page, "the scheme editor")
    scheme_hex(page, lang)
    page.locator("#scheme-light-bg").fill("#112233")
    assert bg() == "#112233", "the editor applies live"
    assert editor.locator(".contrast.bad").count() == 1, "a bad contrast is graded"
    assert scroll_width(page) <= width, "no horizontal scroll with the editor"
    page.locator("#scheme-name").fill("Test scheme")
    editor.locator("button.primary").click()
    assert sel.input_value() == "custom:Test scheme", "Save as chooses the saved scheme"
    assert page.locator("#scheme-msg").inner_text() == SAVED[lang], f"saved message in {lang}"
    kept = stored()
    assert len(kept) == 1 and kept[0]["name"] == "Test scheme" and kept[0]["light"]["bg"] == "#112233" \
        and len(kept[0]["light"]) == 20 and len(kept[0]["dark"]) == 20, "the scheme is in the browser"
    assert not editor.locator("#scheme-delete").is_disabled(), "Delete for the user's scheme"
    with page.expect_download() as dl:
        choose_dots(page.locator(TITLE_ROW), "#scheme-export")
    doc = json.loads(Path(dl.value.path()).read_text())
    assert dl.value.suggested_filename == "massimo-scheme-test-scheme.json", "export file name"
    assert doc.get("format") == "massimo-scheme/1" and doc.get("name") == "Test scheme" and doc["light"]["bg"] == "#112233" \
        and len(doc["light"]) == 20 and len(doc["dark"]) == 20 and doc["dark"]["bg"] == "#000000", "export is the scheme document"
    editor.locator("#scheme-delete").click()
    question = editor.locator(".confirm-box")
    asked = page.evaluate("t('appearance.deleteAsk', { name: 'Test scheme' })")
    assert question.locator(".confirm-text").inner_text() == asked, "Delete asks, naming the scheme"
    question.locator(".confirm-no").click()
    assert question.count() == 0 and sel.input_value() == "custom:Test scheme", "Cancel keeps the scheme"
    editor.locator("#scheme-delete").click()
    question.locator(".confirm-yes").click()
    assert sel.input_value() == "massimo" and bg() == default_bg and editor.is_hidden(), "Delete goes back to the default"
    assert page.evaluate("localStorage.getItem('massimo.schemes')") is None, "nothing stored after Delete"
    doc["name"] = "Round trip"
    del doc["dark"]["bg"]
    doc["light"]["nope"] = "#123456"
    good = tmp_path / "scheme.json"
    good.write_text(json.dumps(doc))
    page.locator("#scheme-file").set_input_files(str(good))
    assert wait_until(page, "state.settings.scheme === 'custom:Round trip'", 5), "Import chooses the imported scheme"
    assert bg() == "#112233", "Import round-trips the colours"
    assert stored()[0]["dark"]["bg"] == "#151514", "a missing token takes the default"
    assert "nope" not in stored()[0]["light"], "an unknown token is ignored"
    bad = tmp_path / "bad.json"
    bad.write_text('{"hello": 1}')
    page.locator("#scheme-file").set_input_files(str(bad))
    msg = page.locator("#scheme-msg")
    assert wait_until(page, "document.getElementById('scheme-msg').classList.contains('bad')", 5) \
        and msg.inner_text() == NOT_A_SCHEME[lang], f"a bad file shows a message in {lang}"
    assert page.evaluate("state.settings.scheme") == "custom:Round trip", "a bad file changes nothing"
    choose_dots(page.locator(TITLE_ROW), "#scheme-customise")
    assert editor.is_visible() and scroll_width(page) <= width, "no horizontal scroll with the editor open on the imported scheme"
    editor.locator(".actions-right button").click()
    assert editor.is_hidden(), "Close hides the editor"
    sel.select_option("massimo")
    assert bg() == default_bg, "back to the default scheme"
    show_view(page, "tiles")


def scheme_hex(page, lang):
    """The editor's hex fields: a value typed without the # applies, #ABC
    is widened to #aabbcc, a value that is not a colour is refused and
    the colour stays, Escape puts the field back, and the picker writes
    the field. The badge, or its empty place, comes before the colour,
    so the colour inputs and the hex fields of a set line up. Run with
    the editor open on the high-contrast scheme; the next steps of
    test_schemes_editor_export_import grade the colours it leaves."""
    line = lambda: css_var(page, "--line")
    hex_field = page.locator("#scheme-light-line-hex")
    picker = page.locator("#scheme-light-line")
    msg = page.locator("#scheme-hex-msg")
    assert hex_field.get_attribute("aria-label") == HEX_LABEL[lang], f"hex field labelled in {lang}"
    hex_field.fill("ff0000")
    assert line() == "#ff0000" and picker.input_value() == "#ff0000", "ff0000 typed without # applies live"
    hex_field.press("Tab")
    assert hex_field.input_value() == "#ff0000", "the hex field is normalised on change"
    hex_field.fill("#ABC")
    hex_field.press("Tab")
    assert hex_field.input_value() == "#aabbcc" and line() == "#aabbcc", "#ABC becomes #aabbcc"
    hex_field.fill("nope")
    hex_field.press("Tab")
    assert hex_field.get_attribute("aria-invalid") == "true" and line() == "#aabbcc" and picker.input_value() == "#aabbcc", \
        "nope is refused and the colour stays"
    assert msg.is_visible() and msg.inner_text() == HEX_BAD[lang], f"refused hex explained in {lang}"
    hex_field.focus()
    hex_field.press("Escape")
    assert hex_field.input_value() == "#aabbcc" and hex_field.get_attribute("aria-invalid") is None and msg.is_hidden(), \
        "Escape puts the hex field back"
    picker.fill("#123456")
    assert hex_field.input_value() == "#123456" and line() == "#123456", "the picker writes the hex field"
    for i, mode in enumerate(("light", "dark")):
        cols = page.evaluate("""(i) => [...document.querySelectorAll('#scheme-editor .scheme-set')[i].querySelectorAll('.scheme-row')]
            .map((r) => {
              const x = (sel) => Math.round(r.querySelector(sel).getBoundingClientRect().left * 10) / 10;
              return {badge: x('.contrast'), colour: x('input[type=color]'), hex: x('.scheme-hex'),
                      real: !r.querySelector('.contrast').classList.contains('none')};
            })""", i)
        assert len(cols) == 20 and any(c["real"] for c in cols) and any(not c["real"] for c in cols) \
            and len({c["colour"] for c in cols}) == 1 and len({c["hex"] for c in cols}) == 1 \
            and len({c["badge"] for c in cols}) == 1 and all(c["badge"] < c["colour"] < c["hex"] for c in cols), \
            f"badge column first, colours and hex fields aligned in the {mode} set"
    mark = page.locator("#scheme-light-warn-mark").locator("xpath=ancestor::*[contains(@class, 'scheme-row')]").locator(".contrast")
    assert mark.get_attribute("class") == "contrast ok" and "3" < mark.inner_text(), \
        "the icons' amber graded by its contrast on a tile, at 3 for a graphic"


# A mark drawn for the test as the parts' Mark draws it (icon.tsx: the
# svg's classes, the use's, keepBlink with the key), a function in the page.
DRAW_MARK = """(key) => {
  const s = iconEl("mark-x", "ni mark-sign tone-bad");
  s.firstChild.setAttribute("class", "mark x");
  keepBlink(s.firstChild, key);
  return s;
}"""

# The animation of such a mark: its name and how often it runs.
MARK_ANIMATION = """() => {
  const s = (""" + DRAW_MARK + """)();
  document.body.appendChild(s);
  const st = getComputedStyle(s.querySelector("use.mark"));
  const out = [st.animationName, st.animationIterationCount];
  s.remove();
  return out;
}"""


def test_blinking_signs(page, case):
    """Blinking signs: as the system, the marks blink unless the device
    asks for reduced motion; On blinks always, At first five times, Off
    never; the choice is kept as the other settings are, and a mark drawn
    again goes on blinking where it was."""
    show_view(page, "prefs")
    sel = page.locator("#blink-select")
    assert sel.input_value() == "system" and sel.locator("option").count() == 4, "as the system, of four choices"
    assert page.evaluate(MARK_ANIMATION) == ["markblink", "infinite"], "the system's normal motion: the marks blink"
    page.emulate_media(reduced_motion="reduce")
    assert wait_until(page, "!document.documentElement.classList.contains('blink-on')", 5), "the system's change followed"
    assert page.evaluate(MARK_ANIMATION)[0] == "none", "reduced motion: no blinking"
    sel.select_option("first")
    assert page.evaluate(MARK_ANIMATION) == ["markblink", "5"], "at first: five times"
    assert page.evaluate("localStorage.getItem('massimo.blink')") == "first", "the choice kept"
    sel.select_option("off")
    assert page.evaluate(MARK_ANIMATION)[0] == "none", "off: never"
    sel.select_option("on")
    assert page.evaluate(MARK_ANIMATION) == ["markblink", "infinite"], "on: always, reduced motion or not"
    delay = page.evaluate("""async () => {
      const draw = """ + DRAW_MARK + """;
      const a = draw("test:the same sign");
      await new Promise((r) => setTimeout(r, 400));
      const b = draw("test:the same sign");
      return [a.querySelector("use.mark").style.animationDelay, b.querySelector("use.mark").style.animationDelay];
    }""")
    assert delay[0] in ("0s", "-0s") and float(delay[1].rstrip("s")) <= -0.3, f"drawn again, it goes on where it was ({delay})"
    sel.select_option("system")
    page.emulate_media(reduced_motion="no-preference")
    assert page.evaluate("localStorage.getItem('massimo.blink')") is None, "as the system is the default, not stored"


# My settings' sliding switches, by the setting's key in state.settings.
SWITCHES = {"theme": "#theme-select", "readingSpeed": "#reading-speed-select", "toastShown": "#toast-shown-select"}


def whole(group, what):
    """The switch's labels are whole and its filled part, once measured, lies on the chosen one."""
    assert animations_done(group.page, ".slide-choice"), f"{what}: the glide ends"
    look = slide_look(group)
    assert look["shown"] and look["cut"] == [], f"{what}: every label whole: {look}"
    assert look["measured"] and look["off"] <= 1, f"{what}: the filled part lies on the chosen label: {look}"
    return look


def test_the_sliding_switches_are_radio_groups(page):
    """The mode, the reading speed and "Shown in full" are groups of radio buttons, each named by its row's words and its options by
    theirs: one Tab stop, the arrow keys choose, with a focus ring, and the choice is stored under the keys it had."""
    show_view(page, "prefs")
    for key, sel in SWITCHES.items():
        group = page.locator(sel)
        assert group.get_attribute("role") == "radiogroup" and ax_name(page, sel) == page.locator(f"{sel}-label").inner_text(), \
            f"{key}: a radio group, named by its row"
        assert ax_name(page, f"{sel} input") == group.locator("label").first.inner_text(), f"{key}: an option is named by its label alone"
        assert group.locator("input[type=radio]").count() == 3
        whole(group, key)
        explains = page.locator(f".field:has({sel}) > button.help-btn").get_attribute("aria-controls")
        assert explains and page.locator(f".field:has({sel}) > p#{explains}.help-text").count() == 1, f"{key}: its help's button and text in its row"
    speed = page.locator("#reading-speed-select")
    assert slide_look(speed)["glide"] is False and slide_choice(speed) == "medium"
    speed.locator("input:checked").focus()
    page.keyboard.press("ArrowRight")
    assert slide_choice(speed) == "slow" and page.evaluate("localStorage.getItem('massimo.readingSpeed')") == "slow"
    ring = speed.locator("input:checked").evaluate("(e) => [e.matches(':focus-visible'), getComputedStyle(e).outlineStyle]")
    assert ring == [True, "solid"], f"a focus ring on the chosen option: {ring}"
    whole(speed, "after an arrow")
    page.keyboard.press("ArrowLeft")
    page.keyboard.press("ArrowLeft")
    assert slide_choice(speed) == "fast" and page.evaluate("state.settings.readingSpeed") == "fast"
    page.keyboard.press("Tab")
    assert not speed.evaluate("(e) => e.contains(document.activeElement)"), "the group is one Tab stop"
    speed.locator("input[value=medium]").check()
    whole(speed, "after a tap")
    # a size change with no tap: the filled part follows it, at once
    page.set_viewport_size({"width": 1100, "height": 900})
    slide_choice(speed, "slow")
    assert whole(speed, "wide")["rows"] == 1 and slide_look(speed)["glide"], "one row, glided to"
    page.set_viewport_size({"width": 260, "height": 900})  # too narrow for three options in one row in any language
    ok, look = settled(page, lambda: slide_look(speed), lambda look: look["rows"] > 1 and look["off"] is not None and look["off"] <= 1)
    assert ok, f"the filled part follows the narrower row: {look}"
    assert look["glide"] is False, f"and does not glide there: {look}"


def test_the_filled_part_glides_between_two_drawings_of_the_labels(page):
    """Nothing moves at the first drawing; a choice glides, the labels underneath staying in the plain colour and the filled part
    carrying its own copy in the accent's, so that no moment of the glide mixes them; with less motion it jumps."""
    page.emulate_media(reduced_motion="no-preference")
    show_view(page, "prefs")
    group = page.locator("#reading-speed-select")
    fill = group.locator(".slide-fill")
    assert slide_look(group)["glide"] is False, "no motion at the first drawing"
    assert fill.evaluate("(e) => e.getAnimations().length") == 0
    # where the filled part's left edge is, out of the inset() as CSS shortens it: its fourth side, else its second, else its first
    left = lambda: fill.evaluate("""(e) => { const s = getComputedStyle(e).clipPath.slice(6).split(' round ')[0].split(' ').map(parseFloat);
        return s[3] ?? s[1] ?? s[0]; }""")
    start = left()
    hold_transitions(page, "#reading-speed-select")
    slide_choice(group, "slow")
    assert wait_until(page, "window.__held.length > 0", 5), "the glide started and is held"
    assert transitions_at(page, 0.5) == 1, "the filled part glides"
    halfway = left()
    colours = group.evaluate("""(el) => {
      const root = getComputedStyle(document.documentElement), probe = document.createElement('i');
      el.append(probe);
      const named = (name) => { probe.style.color = `var(--${name})`; return getComputedStyle(probe).color; };
      const got = { labels: [...el.querySelectorAll(':scope > .slide-opt')].map((l) => [getComputedStyle(l).color, getComputedStyle(l).backgroundColor]),
        fill: [getComputedStyle(el.querySelector('.slide-fill')).color, getComputedStyle(el.querySelector('.slide-fill')).backgroundColor],
        fg: named('fg'), accent: named('accent'), accentFg: named('accent-fg') };
      probe.remove();
      return got;
    }""")
    assert colours["labels"] == [[colours["fg"], "rgba(0, 0, 0, 0)"]] * 3, f"the labels keep the plain colours: {colours}"
    assert colours["fill"] == [colours["accentFg"], colours["accent"]], f"the filled part has the accent's pair: {colours}"
    transitions_at(page, 1)
    end = left()
    assert start < halfway < end, f"between the two places halfway: {start}, {halfway}, {end}"
    page.emulate_media(reduced_motion="reduce")
    assert fill.evaluate("(e) => getComputedStyle(e).transitionDuration") == "0s", "no motion where less is asked for"


def test_the_chosen_label_is_filled_itself_where_nothing_is_measured(page):
    """In a hidden panel, and where the browser has no ResizeObserver, the filled part is not drawn and the chosen label is filled
    itself; shown again it is measured again, without motion."""
    show_view(page, "prefs")
    group = page.locator("#reading-speed-select")
    filled = lambda: group.evaluate("""(el) => [getComputedStyle(el.querySelector('.slide-fill')).visibility,
        getComputedStyle(el.querySelector(':scope > .slide-opt.on')).backgroundColor !== 'rgba(0, 0, 0, 0)']""")
    assert filled() == ["visible", False]
    group.evaluate("(el) => { el.closest('.field').style.display = 'none'; }")
    assert wait_until(page, "!document.querySelector('#reading-speed-select').classList.contains('measured')", 5), "hidden: not measured"
    assert filled() == ["hidden", True]
    group.evaluate("(el) => { el.closest('.field').style.display = ''; }")
    assert wait_until(page, "document.querySelector('#reading-speed-select').classList.contains('measured')", 5), "shown: measured"
    assert whole(group, "shown again")["glide"] is False
    # an ancestor that scales it: the place is in the switch's own pixels all the same
    own = page.viewport_size
    page.set_viewport_size({"width": 1100, "height": 900})  # room to zoom in without another row
    inset = lambda: [float(v) for v in re.findall(r"[\d.]+(?=px)", group.locator(".slide-fill").evaluate("(e) => e.style.clipPath.split(' round ')[0]"))]
    plain = {value: slide_choice(group, value) and inset() for value in ("fast", "medium")}
    group.evaluate("(el) => { el.closest('.field').style.transform = 'scale(0.6)'; el.closest('.field').style.zoom = '1.25'; }")
    for value, want in plain.items():
        slide_choice(group, value)
        got = inset()
        assert len(got) == len(want) and all(abs(a - b) <= 1 for a, b in zip(got, want)), f"{value}: scaled, the same place: {got}, {want}"
    group.evaluate("(el) => { el.closest('.field').style.transform = el.closest('.field').style.zoom = ''; }")
    page.set_viewport_size(own)
    page.evaluate("() => { window.__observer = ResizeObserver; window.ResizeObserver = undefined; }")
    slide_choice(group, "slow")
    assert filled() == ["hidden", True] and slide_look(group)["measured"] is False, "no ResizeObserver: the label itself"
    page.evaluate("() => { window.ResizeObserver = window.__observer; }")


@pytest.mark.cases("390-en")
def test_the_sliding_switches_at_320_px_in_every_language(page):
    """At 320 px, in all six languages, at the browser's text size and at twice it, every label of My settings' switches is whole,
    labels that do not fit in one row taking more rows, and the filled part follows; at the usual size the page does not scroll
    sideways."""
    show_view(page, "prefs")
    page.set_viewport_size({"width": 320, "height": 3000})  # tall: the page's sticky bar covers no switch, at twice the text size either
    rows = []
    for lang in page.locator("#lang-select option").evaluate_all("(o) => o.map((x) => x.value).filter((v) => v !== 'auto')"):
        page.locator("#lang-select").select_option(lang)
        assert wait_until(page, f"document.documentElement.lang === {lang!r}", 5), lang
        for size in ("", "200%"):
            page.evaluate("(size) => { document.documentElement.style.fontSize = size; }", size)
            for key, sel in SWITCHES.items():
                group = page.locator(sel)
                for value in group.locator("input").evaluate_all("(o) => o.map((x) => x.value)"):
                    chosen = slide_choice(group, value)
                    rows.append(whole(group, f"{lang} {size or '100%'} {key} {chosen}")["rows"])
            if not size:
                assert scroll_width(page) <= 320, f"{lang}: no horizontal scroll"
    assert max(rows) > 1, "some labels take more than one row here"
    assert len(rows) == 6 * 2 * 9
