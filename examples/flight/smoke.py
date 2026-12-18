"""Browser regression for the isolated synthetic flight study."""

import os
from pathlib import Path

from playwright.sync_api import expect, sync_playwright


def exercise(page):
    errors, requests = [], []
    page.on("pageerror", lambda exc: errors.append(str(exc)))

    def reject(route):
        requests.append(route.request.url)
        route.abort()

    page.route("http://**/*", reject)
    page.route("https://**/*", reject)
    page.add_init_script("""
      window.SpeechRecognition = class {
        start() { window.testRec = this; }
        stop() { this.onend(); }
        abort() { window.aborted = true; }
      };
    """)
    html = Path(__file__).resolve().parents[2] / "dist" / "Darkmatter-Flight.html"
    page.goto(html.as_uri())
    page.set_default_timeout(12000)
    element = page.locator
    press = page.keyboard.press
    expect(element("#name")).not_to_have_text("Find a module", timeout=12000)
    for key in ("w", "a", "s", "d", "q", "e", "ArrowUp", "ArrowDown"):
        page.keyboard.down(key)
        page.evaluate("() => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(() => r(true))))")
        page.keyboard.up(key)
    expect(element("#panel")).to_be_hidden()
    press("r")
    page.evaluate("() => new Promise(r => requestAnimationFrame(() => r(true)))")
    press("f")
    expect(element("#mode")).to_have_text("LOCKED")
    press("Escape")
    press("b")
    press("Enter")
    press("ArrowRight")
    expect(element("#panel")).to_contain_text("domain/graph")
    expect(element("#panel")).to_contain_text("kernel/cache")
    press("Enter")
    press("Escape")
    expect(element("#name")).to_have_text("domain/metrics")

    press("Meta+a")
    expect(element("#act")).to_have_value("Steer")
    element("#input").fill("Only for metrics")
    press("Escape")
    press("b")
    press("ArrowDown")
    press("Enter")
    press("k")
    expect(element("#input")).to_have_value("")
    element("#input").fill("Investigate metrics and cache")
    expect(element("#save")).to_be_disabled()
    element("#input").fill("Reproduce bug 142 twice")
    expect(element("#dst")).to_have_value("domain/metrics")
    press("Enter")
    press("b")
    expect(element("#panel")).to_contain_text("Reproduce bug 142 twice")
    press("Escape")
    press("k")
    element(".example").first.click()
    press("Enter")
    press("b")
    expect(element("#panel")).to_contain_text("Add a todo")
    press("Escape")

    press(",")
    element('[data-t="4"]').click()
    element('[data-agent="1"]').fill("Sample model")
    element('[data-t="1"]').click()
    element("#modelname").fill("Studio")
    element("#addr").fill("http://example.org/api")
    element("#newmodel button").click()
    expect(element("#bad")).to_contain_text("unique")
    element("#addr").fill("https://example.org/api")
    element("#newmodel button").click()
    expect(element("#preview")).to_contain_text("Studio")
    element("#worker").select_option("0")
    element('[data-t="2"]').click()
    element("#allow").click()

    def speech(text):
        page.evaluate("t => window.testRec.onresult({results:[[{transcript:t}]]})", text)

    press("Space")
    speech("ask the agent to check the gateway")
    press("Space")
    expect(element("#dst")).to_have_value("api/gateway")
    press("Escape")
    page.keyboard.down("Space")
    page.wait_for_timeout(370)  # Exceed the hold threshold.
    speech("Explain the import cycle in metrics")
    page.keyboard.up("Space")
    expect(element("#act")).to_have_value("Ask")
    press("Enter")
    first = "Read AGENTS.md and resolve the Decapod task."
    expect(element("#stream")).to_contain_text(first)
    element("#newRoute").select_option("2")
    # Wait for the next step to start so cancellation has partial output.
    expect(element("#stream .green")).to_contain_text("Check")
    element("#switch").click()
    expect(element("#stream")).to_contain_text("CANCELLED · TURN 1")
    expect(element("#live")).to_contain_text("Turn 2")
    expect(element("#title")).to_contain_text("Run 01")
    press("Escape")
    press("Space")
    speech("switch to MLX")
    press("Space")
    expect(element("#newRoute")).to_have_value("0")
    element("#switch").click()
    expect(element("#live")).to_contain_text("Turn 3")
    expect(element("#title")).to_contain_text("Run 01")
    expect(element("#stream")).to_contain_text("TURN 3")
    assert element("#stream").inner_text().count(first) == 1
    press("Escape")
    press("Space")
    page.evaluate("window.dispatchEvent(new Event('blur'))")
    assert page.evaluate("window.aborted")
    expect(element("#tele")).to_have_text("")
    page.reload()
    expect(element("#mic")).to_have_text("Voice off")
    expect(element("#name")).not_to_have_text("Find a module")
    press("b")
    expect(element("#panel")).not_to_contain_text("Reproduce bug 142 twice")
    assert not errors, errors
    assert not requests, requests


if __name__ == "__main__":
    with sync_playwright() as pw:
        browser = pw.chromium.launch(
            executable_path=os.getenv("CHROMIUM_PATH"),
            args=["--enable-unsafe-swiftshader"],
        )
        try:
            exercise(browser.new_page(viewport={"width": 1080, "height": 720}))
            print("Flight browser regression passed")
        finally:
            browser.close()
