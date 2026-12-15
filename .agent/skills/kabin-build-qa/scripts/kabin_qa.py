#!/usr/bin/env python3
"""
Kabin Build QA Runner
---------------------
Tests the built Kabin frontend (`frontend/dist`) and optionally the built Windows
binary (`build/bin/kabin.exe`) in complete isolation without touching running
source code or user data (%LOCALAPPDATA%/Kabin/kabin.db).

Detects subtle micro-bugs (1px horizontal overflow, silent text clipping,
interactive control overlap, offscreen controls, tiny hit targets, low contrast,
i18n/template leaks, IME/Shift+Enter/draft-preservation regressions, console/network
errors) and generates annotated screenshot evidence + report.json + report.html.
"""

from __future__ import annotations

import argparse
import ctypes
import functools
import http.server
import html
import json
import os
import shutil
import socket
import subprocess
import sys
import tempfile
import threading
import time
from datetime import datetime
from pathlib import Path
from typing import Any

from PIL import Image, ImageDraw, ImageFont, ImageGrab
from playwright.sync_api import sync_playwright

SCRIPT_DIR = Path(__file__).resolve().parent
BRIDGE_MOCK_PATH = SCRIPT_DIR / "bridge_mock.js"
DOM_AUDITOR_PATH = SCRIPT_DIR / "dom_auditor.js"

SEVERITY_COLORS = {
    "high": (220, 38, 38, 255),      # Red
    "medium": (217, 119, 6, 255),    # Amber
    "low": (37, 99, 235, 255),       # Blue
}


class QuietHandler(http.server.SimpleHTTPRequestHandler):
    def log_message(self, format: str, *args: Any) -> None:
        pass


def find_free_port() -> int:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
        s.bind(("127.0.0.1", 0))
        return int(s.getsockname()[1])


def start_dist_server(dist_dir: Path) -> tuple[http.server.ThreadingHTTPServer, int]:
    port = find_free_port()
    handler = functools.partial(QuietHandler, directory=str(dist_dir))
    server = http.server.ThreadingHTTPServer(("127.0.0.1", port), handler)
    thread = threading.Thread(target=server.serve_forever, daemon=True)
    thread.start()
    return server, port


def annotate_screenshot(
    raw_path: Path,
    evidence_path: Path,
    findings: list[dict[str, Any]],
    scenario_title: str,
) -> str:
    """Draw numbered bounding boxes around offending DOM elements for visual evidence."""
    img = Image.open(raw_path).convert("RGBA")
    overlay = Image.new("RGBA", img.size, (0, 0, 0, 0))
    draw = ImageDraw.Draw(overlay)
    font = ImageFont.load_default()

    idx = 0
    for f in findings:
        rect = f.get("rect")
        if not rect or rect.get("w", 0) <= 0 or rect.get("h", 0) <= 0:
            continue
        idx += 1
        sev = f.get("severity", "medium")
        color = SEVERITY_COLORS.get(sev, SEVERITY_COLORS["medium"])
        fill = (color[0], color[1], color[2], 32)
        x, y, w, h = rect["x"], rect["y"], rect["w"], rect["h"]
        x2, y2 = min(img.width - 1, x + w), min(img.height - 1, y + h)
        x1, y1 = max(0, x), max(0, y)
        if x2 <= x1 or y2 <= y1:
            continue
        draw.rectangle([x1, y1, x2, y2], outline=color, fill=fill, width=2)
        badge = f"#{idx} {f.get('category', '')}"
        bx, by = x1, max(0, y1 - 16)
        bw = min(img.width - bx, len(badge) * 6 + 10)
        draw.rectangle([bx, by, bx + bw, by + 15], fill=color)
        draw.text((bx + 4, by + 2), badge, fill=(255, 255, 255, 255), font=font)

    combined = Image.alpha_composite(img, overlay).convert("RGB")
    # Add bottom footer banner with summary
    banner_h = 28
    out = Image.new("RGB", (combined.width, combined.height + banner_h), (24, 24, 27))
    out.paste(combined, (0, 0))
    bdraw = ImageDraw.Draw(out)
    summary = f"QA Evidence: {scenario_title} | {len(findings)} finding(s)"
    bdraw.text((10, combined.height + 8), summary, fill=(244, 244, 245), font=font)
    out.save(evidence_path)
    return evidence_path.name


def launch_browser(p: Any):
    """Launch Edge (WebView2 engine) or Chrome/Chromium in headless mode with WebGL."""
    launch_args = [
        "--disable-gpu-sandbox",
        "--enable-webgl",
        "--ignore-gpu-blocklist",
    ]
    for channel in ("msedge", "chrome"):
        try:
            return p.chromium.launch(channel=channel, headless=True, args=launch_args), channel
        except Exception:
            continue
    return p.chromium.launch(headless=True, args=launch_args), "chromium"


def run_native_exe_smoke(exe_path: Path, screenshots_dir: Path) -> dict[str, Any]:
    """Launch built kabin.exe in an isolated temp LOCALAPPDATA & WebView2 dir."""
    result: dict[str, Any] = {
        "exe": str(exe_path),
        "exists": exe_path.exists(),
        "status": "skipped",
        "evidence": None,
        "detail": "",
    }
    if not exe_path.exists():
        result["status"] = "failed"
        result["detail"] = f"Executable not found: {exe_path}"
        return result

    tmp_local = Path(tempfile.mkdtemp(prefix="kabin-qa-local-"))
    tmp_wv2 = Path(tempfile.mkdtemp(prefix="kabin-qa-wv2-"))
    proc = None
    try:
        env = os.environ.copy()
        env["LOCALAPPDATA"] = str(tmp_local)
        env["WEBVIEW2_USER_DATA_FOLDER"] = str(tmp_wv2)
        proc = subprocess.Popen([str(exe_path)], env=env)
        time.sleep(4.0)
        rc = proc.poll()
        if rc is not None:
            result["status"] = "failed"
            result["detail"] = f"Process exited prematurely with code {rc}"
            return result

        # Try capturing native window screenshot on Windows
        shot_name = "00_native_exe_smoke.png"
        shot_path = screenshots_dir / shot_name
        captured = False
        if sys.platform == "win32":
            try:
                user32 = ctypes.windll.user32
                hwnd = None

                EnumWindowsProc = ctypes.WINFUNCTYPE(ctypes.c_bool, ctypes.c_void_p, ctypes.c_void_p)
                pid_target = proc.pid

                def enum_cb(h, _):
                    nonlocal hwnd
                    pid = ctypes.c_ulong()
                    user32.GetWindowThreadProcessId(h, ctypes.byref(pid))
                    if pid.value == pid_target and user32.IsWindowVisible(h):
                        hwnd = h
                        return False
                    return True

                user32.EnumWindows(EnumWindowsProc(enum_cb), 0)
                if hwnd:
                    from ctypes import wintypes
                    rect = wintypes.RECT()
                    user32.GetWindowRect(hwnd, ctypes.byref(rect))
                    if rect.right > rect.left and rect.bottom > rect.top:
                        img = ImageGrab.grab(bbox=(rect.left, rect.top, rect.right, rect.bottom))
                        img.save(shot_path)
                        captured = True
            except Exception as e:
                result["detail"] = f"Process alive (PID {proc.pid}); window grab note: {e}"

        result["status"] = "passed"
        if not result["detail"]:
            result["detail"] = f"Native build started cleanly in isolated sandbox (PID {proc.pid})"
        if captured:
            result["evidence"] = shot_name
    except Exception as e:
        result["status"] = "failed"
        result["detail"] = str(e)
    finally:
        if proc and proc.poll() is None:
            proc.terminate()
            try:
                proc.wait(timeout=3)
            except Exception:
                proc.kill()
        shutil.rmtree(tmp_local, ignore_errors=True)
        shutil.rmtree(tmp_wv2, ignore_errors=True)
    return result


def generate_html_report(report: dict[str, Any], out_dir: Path) -> Path:
    rows = []
    for sc in report["scenarios"]:
        status_cls = "pass" if sc["passed"] and not sc["findings"] else ("warn" if sc["passed"] else "fail")
        findings_html = ""
        if sc["findings"]:
            items = []
            for i, f in enumerate(sc["findings"], 1):
                items.append(
                    f"<li><span class='sev sev-{html.escape(f['severity'])}'>{html.escape(f['severity'].upper())}</span> "
                    f"<b>#{i} [{html.escape(f['category'])}]</b> {html.escape(f['message'])} "
                    f"<code>{html.escape(f.get('selector', ''))}</code></li>"
                )
            findings_html = "<ul class='findings'>" + "".join(items) + "</ul>"
        assertions_html = ""
        if sc["assertions"]:
            a_items = []
            for a in sc["assertions"]:
                icon = "PASS" if a["ok"] else "FAIL"
                a_items.append(f"<li class='{'ok' if a['ok'] else 'bad'}'>[{icon}] {html.escape(a['name'])}: {html.escape(a.get('detail', ''))}</li>")
            assertions_html = "<ul class='assertions'>" + "".join(a_items) + "</ul>"

        img_rel = f"screenshots/{sc['evidence_image']}"
        rows.append(f"""
        <section class="card {status_cls}">
          <div class="card-head">
            <h2>{html.escape(sc['name'])}</h2>
            <span class="badge {status_cls}">{sc['viewport']['width']}x{sc['viewport']['height']} | {len(sc['findings'])} finding(s)</span>
          </div>
          {assertions_html}
          {findings_html}
          <a href="{html.escape(img_rel)}" target="_blank">
            <img src="{html.escape(img_rel)}" alt="{html.escape(sc['name'])}" loading="lazy" />
          </a>
        </section>
        """)

    native = report.get("native_smoke")
    native_html = ""
    if native:
        n_img = f"<a href='screenshots/{html.escape(native['evidence'])}' target='_blank'><img src='screenshots/{html.escape(native['evidence'])}' /></a>" if native.get("evidence") else ""
        native_html = f"""
        <section class="card {'pass' if native['status'] == 'passed' else 'fail'}">
          <div class="card-head">
            <h2>Native Binary Smoke Check</h2>
            <span class="badge">{html.escape(native['status'].upper())}</span>
          </div>
          <p>{html.escape(native.get('detail', ''))} (<code>{html.escape(native.get('exe', ''))}</code>)</p>
          {n_img}
        </section>
        """

    errors_html = ""
    if report["runtime_errors"]:
        e_items = "".join(f"<li><code>{html.escape(e)}</code></li>" for e in report["runtime_errors"])
        errors_html = f"<section class='card fail'><h2>Runtime / Console / Network Errors ({len(report['runtime_errors'])})</h2><ul>{e_items}</ul></section>"

    doc = f"""<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <title>Kabin Build QA Report — {html.escape(report['timestamp'])}</title>
  <style>
    body {{ font-family: system-ui, -apple-system, sans-serif; background: #f5f3ee; color: #1f2937; margin: 0; padding: 24px; }}
    header {{ max-width: 1200px; margin: 0 auto 24px; background: #133135; color: #f8fafc; padding: 20px 24px; border-radius: 12px; }}
    header h1 {{ margin: 0 0 8px; font-size: 22px; }}
    .meta {{ font-size: 13px; opacity: 0.9; display: flex; gap: 18px; flex-wrap: wrap; }}
    main {{ max-width: 1200px; margin: 0 auto; display: grid; gap: 20px; }}
    .card {{ background: #fff; border-radius: 12px; padding: 18px; border: 1px solid #e5e7eb; box-shadow: 0 1px 3px rgba(0,0,0,0.05); }}
    .card.fail {{ border-left: 5px solid #dc2626; }}
    .card.warn {{ border-left: 5px solid #d97706; }}
    .card.pass {{ border-left: 5px solid #16a34a; }}
    .card-head {{ display: flex; justify-content: space-between; align-items: center; gap: 12px; margin-bottom: 10px; }}
    .card-head h2 {{ margin: 0; font-size: 17px; }}
    .badge {{ font-size: 12px; font-weight: 600; padding: 4px 10px; border-radius: 999px; background: #e5e7eb; }}
    .findings, .assertions {{ margin: 8px 0 14px; padding-left: 20px; font-size: 13px; }}
    .assertions li.ok {{ color: #15803d; }}
    .assertions li.bad {{ color: #dc2626; font-weight: 600; }}
    .sev {{ display: inline-block; padding: 1px 6px; border-radius: 4px; color: #fff; font-size: 11px; font-weight: 700; }}
    .sev-high {{ background: #dc2626; }}
    .sev-medium {{ background: #d97706; }}
    .sev-low {{ background: #2563eb; }}
    img {{ max-width: 100%; border-radius: 8px; border: 1px solid #d1d5db; margin-top: 8px; }}
    code {{ background: #f3f4f6; padding: 1px 5px; border-radius: 4px; font-size: 12px; }}
  </style>
</head>
<body>
  <header>
    <h1>Kabin Build QA &amp; Micro-Bug Evidence Report</h1>
    <div class="meta">
      <span>Timestamp: {html.escape(report['timestamp'])}</span>
      <span>Engine: {html.escape(report['browser_engine'])}</span>
      <span>Total Findings: {report['summary']['total_findings']} (High: {report['summary']['high']}, Medium: {report['summary']['medium']}, Low: {report['summary']['low']})</span>
      <span>Failed Assertions: {report['summary']['failed_assertions']}</span>
      <span>Runtime Errors: {len(report['runtime_errors'])}</span>
    </div>
  </header>
  <main>
    {errors_html}
    {native_html}
    {"".join(rows)}
  </main>
</body>
</html>"""
    report_html = out_dir / "report.html"
    report_html.write_text(doc, encoding="utf-8")
    return report_html


def run_qa(args: argparse.Namespace) -> int:
    repo_root = Path(args.repo).resolve()
    dist_dir = (repo_root / args.dist).resolve() if not Path(args.dist).is_absolute() else Path(args.dist).resolve()
    if not (dist_dir / "index.html").exists():
        print(f"ERROR: Built frontend not found at {dist_dir / 'index.html'}. Run `npm.cmd run build` in frontend first.", file=sys.stderr)
        return 2

    ts = datetime.now().strftime("%Y%m%d_%H%M%S")
    if args.out:
        out_dir = Path(args.out).resolve()
    else:
        out_dir = Path(tempfile.gettempdir()) / "kabin-qa-reports" / ts
    screenshots_dir = out_dir / "screenshots"
    screenshots_dir.mkdir(parents=True, exist_ok=True)

    bridge_js = BRIDGE_MOCK_PATH.read_text(encoding="utf-8")
    auditor_js = DOM_AUDITOR_PATH.read_text(encoding="utf-8")

    server, port = start_dist_server(dist_dir)
    base_url = f"http://127.0.0.1:{port}/"
    runtime_errors: list[str] = []
    scenarios: list[dict[str, Any]] = []
    browser_engine = "unknown"

    try:
        with sync_playwright() as p:
            browser, browser_engine = launch_browser(p)
            context = browser.new_context(viewport={"width": 1280, "height": 820}, device_scale_factor=1)
            context.add_init_script(bridge_js)
            context.add_init_script(auditor_js)

            page = context.new_page()
            page.on("pageerror", lambda err: runtime_errors.append(f"pageerror: {err}"))
            page.on("console", lambda msg: runtime_errors.append(f"console.error: {msg.text}") if msg.type == "error" else None)
            page.on("response", lambda res: runtime_errors.append(f"http {res.status}: {res.url}") if res.status >= 400 else None)

            def capture_and_audit(sc_id: str, name: str, assertions: list[dict[str, Any]], check_contrast: bool = True) -> None:
                page.wait_for_timeout(350)
                audit = page.evaluate(f"window.__KABIN_QA_AUDIT__({{ checkContrast: {'true' if check_contrast else 'false'} }})")
                raw_path = screenshots_dir / f"{sc_id}.png"
                page.screenshot(path=str(raw_path), full_page=False)
                findings = audit["findings"]
                if findings or any(not a["ok"] for a in assertions):
                    ev_path = screenshots_dir / f"{sc_id}_evidence.png"
                    ev_name = annotate_screenshot(raw_path, ev_path, findings, name)
                else:
                    ev_name = raw_path.name
                scenarios.append({
                    "id": sc_id,
                    "name": name,
                    "viewport": audit["viewport"],
                    "passed": all(a["ok"] for a in assertions),
                    "assertions": assertions,
                    "findings": findings,
                    "raw_image": raw_path.name,
                    "evidence_image": ev_name,
                })

            # Scenario 1: Welcome & Default Desktop (1280x820)
            page.goto(base_url, wait_until="networkidle")
            page.wait_for_selector(".app-shell", timeout=10000)
            a1 = [
                {"name": "Sidebar rendered", "ok": page.locator("aside.sidebar").is_visible(), "detail": "aside.sidebar visible"},
                {"name": "Prompt composer rendered", "ok": page.locator("textarea").first.is_visible(), "detail": "composer textarea visible"},
            ]
            capture_and_audit("01_welcome_desktop", "Welcome & Default Desktop (1280x820)", a1)

            # Scenario 2: Keyboard Search (Ctrl+K & Escape)
            page.keyboard.press("Control+k")
            page.wait_for_timeout(200)
            search_input = page.locator("#sidebar-search input")
            search_visible = search_input.is_visible()
            if search_visible:
                search_input.fill("Audit")
                page.wait_for_timeout(150)
            match_count = page.locator("#sidebar-content .sidebar-conversation-row").count()
            page.keyboard.press("Escape")
            page.wait_for_timeout(200)
            search_closed = not search_input.is_visible()
            a2 = [
                {"name": "Ctrl+K opens search", "ok": search_visible, "detail": "search input visible"},
                {"name": "Search filters conversations", "ok": match_count >= 1, "detail": f"matches={match_count}"},
                {"name": "Escape closes search", "ok": search_closed, "detail": "search hidden after Escape"},
            ]
            capture_and_audit("02_keyboard_search", "Sidebar Search (Ctrl+K & Escape)", a2)

            # Scenario 3: Conversation History & Markdown/Codeblock Stress
            conv_row = page.locator(".sidebar-conversation-row button.sidebar-item").first
            conv_row.click()
            page.wait_for_timeout(400)
            has_table = page.locator("table").count() > 0
            a3 = [
                {"name": "Conversation markdown rendered", "ok": has_table, "detail": "markdown table present"},
            ]
            capture_and_audit("03_conversation_markdown", "Conversation Markdown & Long Content Stress", a3)

            # Scenario 4: Prompt Composer Shift+Enter, IME Composition & Error Draft Preservation
            textarea = page.locator("textarea").first
            textarea.click()
            textarea.fill("Line one")
            textarea.press("Shift+Enter")
            textarea.type("Line two")
            val_after_shift = textarea.input_value()
            shift_ok = "\n" in val_after_shift

            # Test IME composition Enter must NOT send
            before_sends = page.evaluate("window.__KABIN_QA_SEND_COUNT__")
            page.evaluate("""() => {
              const ta = document.querySelector('textarea');
              ta.dispatchEvent(new CompositionEvent('compositionstart', { bubbles: true }));
              ta.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', isComposing: true, bubbles: true }));
              ta.dispatchEvent(new CompositionEvent('compositionend', { bubbles: true }));
            }""")
            after_ime_sends = page.evaluate("window.__KABIN_QA_SEND_COUNT__")
            ime_ok = after_ime_sends == before_sends

            # Inject SendPrompt failure and verify draft is preserved
            page.evaluate("window.__KABIN_QA_INJECT_SEND_ERROR__ = true")
            textarea.press("Enter")
            page.wait_for_timeout(350)
            preserved = "Line one" in textarea.input_value()
            page.evaluate("window.__KABIN_QA_INJECT_SEND_ERROR__ = false")
            a4 = [
                {"name": "Shift+Enter inserts newline", "ok": shift_ok, "detail": repr(val_after_shift)},
                {"name": "IME Enter does not send", "ok": ime_ok, "detail": f"sends {before_sends}->{after_ime_sends}"},
                {"name": "Draft preserved on Send failure", "ok": preserved, "detail": f"draft={textarea.input_value()!r}"},
            ]
            capture_and_audit("04_composer_keyboard_error", "Composer Keyboard, IME & Error Draft Preservation", a4)

            # Scenario 5: Agents & CLI Setup Modal + Escape
            page.locator("button.sidebar-clis").click()
            page.wait_for_timeout(400)
            agents_open = page.locator("h1, h2").filter(has_text="Agent").count() > 0 or page.locator(".workspace-shell[data-view='agents']").count() > 0
            a5 = [
                {"name": "Agents view opened", "ok": agents_open, "detail": "agents view active"},
            ]
            capture_and_audit("05_agents_view", "Agent Profiles View", a5)

            # Scenario 6: Office 3D View
            page.locator("nav.workspace-nav button").nth(1).click()
            page.wait_for_timeout(700)
            canvas_count = page.locator("canvas").count()
            a6 = [
                {"name": "Office 3D canvas mounted", "ok": canvas_count >= 1, "detail": f"canvas_count={canvas_count}"},
            ]
            capture_and_audit("06_office_3d", "Office 3D View & Canvas Health", a6)

            # Scenario 7: Activity Drawer & Compact Viewport (900x650)
            page.locator("nav.workspace-nav button").nth(0).click()
            page.wait_for_timeout(300)
            act_btn = page.locator(".workspace-actions button.activity-toggle").first
            if act_btn.is_visible():
                act_btn.click()
                page.wait_for_timeout(300)
            page.set_viewport_size({"width": 900, "height": 650})
            page.wait_for_timeout(300)
            a7 = [
                {"name": "Compact viewport 900x650 rendered", "ok": page.locator(".app-shell").is_visible(), "detail": "900x650"},
            ]
            capture_and_audit("07_activity_compact_900x650", "Activity Drawer at Compact 900x650", a7)

            # Close activity drawer before min-window test
            if act_btn.is_visible() and act_btn.get_attribute("aria-expanded") == "true":
                act_btn.click()
                page.wait_for_timeout(200)

            # Scenario 8: Vietnamese Locale + Min Window (720x540)
            lang_select = page.locator(".sidebar-language button, .sidebar-language select").first
            if lang_select.is_visible():
                lang_select.click()
                page.wait_for_timeout(150)
                vi_opt = page.get_by_text("Tiếng Việt").first
                if vi_opt.is_visible():
                    vi_opt.click()
                    page.wait_for_timeout(250)
            page.set_viewport_size({"width": 720, "height": 540})
            page.wait_for_timeout(350)
            vi_active = page.get_by_text("Trò chuyện").count() > 0 or page.get_by_text("Cuộc trò chuyện mới").count() > 0
            a8 = [
                {"name": "Vietnamese locale active", "ok": vi_active, "detail": "VI strings rendered"},
            ]
            capture_and_audit("08_vi_min_window_720x540", "Vietnamese Locale at Min Window (720x540)", a8)

            browser.close()
    finally:
        server.shutdown()

    native_smoke = None
    if args.smoke_exe:
        exe_path = (repo_root / args.exe).resolve() if not Path(args.exe).is_absolute() else Path(args.exe).resolve()
        native_smoke = run_native_exe_smoke(exe_path, screenshots_dir)

    all_findings = [f for s in scenarios for f in s["findings"]]
    summary = {
        "total_scenarios": len(scenarios),
        "total_findings": len(all_findings),
        "high": sum(1 for f in all_findings if f["severity"] == "high"),
        "medium": sum(1 for f in all_findings if f["severity"] == "medium"),
        "low": sum(1 for f in all_findings if f["severity"] == "low"),
        "failed_assertions": sum(1 for s in scenarios for a in s["assertions"] if not a["ok"]),
        "runtime_errors": len(runtime_errors),
    }

    report = {
        "timestamp": ts,
        "dist_dir": str(dist_dir),
        "browser_engine": browser_engine,
        "summary": summary,
        "runtime_errors": runtime_errors,
        "native_smoke": native_smoke,
        "scenarios": scenarios,
    }
    report_json = out_dir / "report.json"
    report_json.write_text(json.dumps(report, indent=2, ensure_ascii=False), encoding="utf-8")
    report_html = generate_html_report(report, out_dir)

    print(json.dumps({
        "report_json": str(report_json),
        "report_html": str(report_html),
        "summary": summary,
        "native_smoke": native_smoke,
    }, indent=2, ensure_ascii=False))

    has_critical = summary["failed_assertions"] > 0 or summary["runtime_errors"] > 0 or (native_smoke and native_smoke["status"] == "failed")
    return 1 if has_critical else 0


def main() -> int:
    parser = argparse.ArgumentParser(description="Kabin Build QA & Micro-Bug Evidence Runner")
    parser.add_argument("--repo", default=str(Path(__file__).resolve().parents[4]), help="Path to Kabin repo root")
    parser.add_argument("--dist", default="frontend/dist", help="Path to built frontend dist directory")
    parser.add_argument("--exe", default="build/bin/kabin.exe", help="Path to built kabin.exe for smoke check")
    parser.add_argument("--smoke-exe", action="store_true", help="Also run isolated native kabin.exe smoke check")
    parser.add_argument("--out", default="", help="Output directory for report and screenshot evidence")
    args = parser.parse_args()
    return run_qa(args)


if __name__ == "__main__":
    raise SystemExit(main())
