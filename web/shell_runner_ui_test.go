package web

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestShellRunnerUIContract(t *testing.T) {
	t.Parallel()
	nodeBin, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not installed")
	}

	tmpDir := t.TempDir()
	appJSPath := filepath.Join(tmpDir, "app.js")
	if err := os.WriteFile(appJSPath, AppJS(), 0o600); err != nil {
		t.Fatalf("write app.js: %v", err)
	}
	appCSSPath := filepath.Join(tmpDir, "app.css")
	if err := os.WriteFile(appCSSPath, AppCSS(), 0o600); err != nil {
		t.Fatalf("write app.css: %v", err)
	}

	script := `
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");

const appSrc = fs.readFileSync(process.argv[1], "utf8");
const cssSrc = fs.readFileSync(process.argv[2], "utf8");
const i18nSrc = fs.readFileSync(path.join(process.cwd(), "i18n.js"), "utf8");

assert.ok(cssSrc.includes(".md-run-btn"), "CSS defines .md-run-btn");
assert.ok(!cssSrc.includes("box-shadow: 0 0 0 2.5px var(--shell-stop-ring)"), ".md-run-btn.is-running must not draw a blue focus ring");
assert.ok(cssSrc.includes("transform: translateY(-0.65px);"), ".md-run-svg applies optical vertical alignment nudge");
assert.ok(cssSrc.includes(".md-shell-runner"), "CSS defines .md-shell-runner");
assert.ok(cssSrc.includes("overflow-y: auto;") && cssSrc.includes("overflow-x: auto;") && cssSrc.includes("overscroll-behavior: contain;"), "CSS allows free vertical/horizontal scrolling on .md-shell-out with overscroll-behavior: contain");
assert.ok(cssSrc.includes("font: 11.5px/1.55 var(--mono);"), "CSS sets compact 11.5px monospace font on .md-shell-out");
assert.ok(appSrc.includes("followBottom") && appSrc.includes("<= 24"), "app.js uses 24px sticky-bottom threshold for shell streaming");

for (const key of [
  '"md.runCode": "运行"', '"md.runCode": "Run"',
  '"md.stopCode": "停止"', '"md.stopCode": "Stop"',
  '"md.rerunCode": "重跑"', '"md.rerunCode": "Rerun"',
  '"md.shellStopped": "已停止 · {dur}"', '"md.shellStopped": "Stopped · {dur}"',
]) {
  assert.ok(i18nSrc.includes(key), "i18n missing " + key);
}

const s = appSrc.indexOf("  function renderCodeBlock(");
assert.ok(s >= 0, "missing renderCodeBlock");
const e = appSrc.indexOf("  function renderMdGallery(", s);
assert.ok(e > s, "missing renderMdGallery");
const rcbSlice = appSrc.slice(s, e);
assert.ok(rcbSlice.includes("data-run-code"), "renderCodeBlock renders data-run-code");
assert.ok(rcbSlice.indexOf("runBtnHtml") < rcbSlice.indexOf("data-copy-code"), "run button is to the left of copy button");
assert.ok(rcbSlice.includes("/^(?:bash|sh|zsh|shell)$/"), "only bash/sh/zsh/shell get run button");
`

	cmd := exec.Command(nodeBin, "-e", script, appJSPath, appCSSPath)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("TestShellRunnerUIContract failed: %v\n%s", err, string(out))
	}
}
