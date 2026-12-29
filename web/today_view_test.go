package web

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestTodayViewContractsAndRuntime verifies the KISS Today view across
// web/ and docs/demo/: light text topbar toggle (no heavy dark capsule, zero
// vertical/horizontal jump), mobile collapsed entry, empty-section auto-hide,
// zero message count, row click to topic, quote-into-composer, compact date-row
// prev/next nav with no "tomorrow" button on today (zero Copy Brief clutter),
// on-demand Just-happened Needs-you filter pill, understated bottom summary
// prefill entry, and monochrome paw footer when wrapped up.
func TestTodayViewContractsAndRuntime(t *testing.T) {
	t.Parallel()

	appJS := string(AppJS())
	appCSS := string(AppCSS())
	htmlBytes, err := os.ReadFile("index.html")
	if err != nil {
		t.Fatalf("read web/index.html: %v", err)
	}
	htmlSrc := string(htmlBytes)
	i18nBytes, err := os.ReadFile("i18n.js")
	if err != nil {
		t.Fatalf("read web/i18n.js: %v", err)
	}
	i18nSrc := string(i18nBytes)

	demoDir := filepath.Join("..", "docs", "demo")
	demoHTMLBytes, err := os.ReadFile(filepath.Join(demoDir, "index.html"))
	if err != nil {
		t.Fatalf("read docs/demo/index.html: %v", err)
	}
	demoCSSBytes, err := os.ReadFile(filepath.Join(demoDir, "app.css"))
	if err != nil {
		t.Fatalf("read docs/demo/app.css: %v", err)
	}
	demoJSBytes, err := os.ReadFile(filepath.Join(demoDir, "app.js"))
	if err != nil {
		t.Fatalf("read docs/demo/app.js: %v", err)
	}
	demoMockBytes, err := os.ReadFile(filepath.Join(demoDir, "demo.js"))
	if err != nil {
		t.Fatalf("read docs/demo/demo.js: %v", err)
	}

	// 1. Static HTML & i18n & demo contracts
	for _, pair := range [][2]string{{"web/index.html", htmlSrc}, {"docs/demo/index.html", string(demoHTMLBytes)}} {
		label, src := pair[0], pair[1]
		for _, want := range []string{
			`id="tc-today-btn"`,
			`data-tc-today="1"`,
			`id="open-today-btn"`,
			`id="open-today-dot"`,
			`id="today-mob-bar"`,
			`id="today-pane"`,
			`id="td-eyebrow"`,
			`class="td-date-row"`,
			`id="td-date-title"`,
			`id="td-date-sub"`,
			`id="td-today-btn"`,
			`id="td-prev-btn"`,
			`id="td-next-btn"`,
			`class="td-nav-ico"`,
			`id="td-sec-recent"`,
			`id="td-cnt-recent"`,
			`id="td-recent-attn-filter"`,
			`data-td-filter-attn="1"`,
			`id="td-more-recent"`,
			`id="td-sec-done"`,
			`id="td-cnt-done"`,
			`id="td-more-done"`,
			`id="td-sec-timers"`,
			`id="td-cnt-timers"`,
			`id="td-more-timers"`,
			`id="td-empty"`,
			`id="td-quiet"`,
			`id="td-quiet-btn"`,
			`id="td-quiet-list"`,
			`id="td-paw-foot"`,
			`class="td-head-actions"`,
			`id="td-ask-summary-btn"`,
			`data-td-ask-summary="1"`,
		} {
			if !strings.Contains(src, want) {
				t.Fatalf("%s missing Today view markup %q", label, want)
			}
		}
		for _, removed := range []string{`id="td-atmo"`, `id="td-copy-btn"`, `id="td-copy-tip"`, `id="td-copy-lbl"`, `id="td-nav-sep"`, `class="td-head-r"`, `id="td-ask-foot"`, `today.copyBrief`} {
			if strings.Contains(src, removed) {
				t.Fatalf("%s must NOT contain removed markup %q", label, removed)
			}
		}
		askTopIdx := strings.Index(src, `id="td-ask-summary-btn"`)
		tdNavIdx := strings.Index(src, `class="td-nav"`)
		if askTopIdx < 0 || tdNavIdx <= askTopIdx {
			t.Fatalf("%s must place #td-ask-summary-btn left of .td-nav inside the Today date header", label)
		}
		mainIdx := strings.Index(src, `id="tc-main-btn"`)
		todayIdx := strings.Index(src, `id="tc-today-btn"`)
		sepIdx := strings.Index(src, `id="tc-main-sep"`)
		if mainIdx < 0 || todayIdx <= mainIdx || sepIdx <= todayIdx {
			t.Fatalf("%s must order #tc-main-btn -> #tc-today-btn -> #tc-main-sep", label)
		}
		openTodayIdx := strings.Index(src, `id="open-today-btn"`)
		openNotesIdx := strings.Index(src, `id="open-notes-btn"`)
		if openTodayIdx < 0 || openNotesIdx <= openTodayIdx {
			t.Fatalf("%s must place #open-today-btn directly left of #open-notes-btn", label)
		}
	}
	for _, want := range []string{
		`"today.tab": "今日"`,
		`"today.tab": "Today"`,
		`"today.backMainAria": "返回主对话"`,
		`"today.backMainAria": "Back to Main"`,
		`"today.prevDayAria": "前一天 · {date}"`,
		`"today.prevDayAria": "Previous day · {date}"`,
		`"today.nextDayAria": "后一天 · {date}"`,
		`"today.nextDayAria": "Next day · {date}"`,
		`"today.prevDayFallbackAria": "前一天"`,
		`"today.prevDayFallbackAria": "Previous day"`,
		`"today.nextDayFallbackAria": "后一天"`,
		`"today.nextDayFallbackAria": "Next day"`,
		`"today.filterNeedsYou": "只看等我 · {n}"`,
		`"today.filterNeedsYou": "Needs you · {n}"`,
		`"today.askSummary": "总结这一天"`,
		`"today.askSummary": "Summarize day"`,
		`"today.askSummaryPromptToday": "帮我总结今天（{date}）的核心进展、已收尾事项和待办。"`,
		`"today.askSummaryPromptToday": "Summarize today ({date}): key progress, wrapped-up items, and open to-dos."`,
		`"today.askSummaryPromptDay": "帮我总结 {date} 这一天的核心进展、已收尾事项和待办。"`,
		`"today.askSummaryPromptDay": "Summarize {date}: key progress, wrapped-up items, and open to-dos."`,
		`"today.secRecent": "刚发生"`,
		`"today.secDone": "已收尾"`,
		`"today.secDone": "Wrapped up"`,
		`"today.secRemaining": "今天还剩"`,
		`"today.subDone": "收尾了 {n} 项"`,
		`"today.subTimers": "还有 {n} 条定时"`,
		`"today.stRunning": "工作中"`,
		`"today.mobEntryDone": "今日已收尾 · {n} 项"`,
		`"side.mobTodayDone": "已收尾 {n} 项"`,
		`"today.pawWrapped": "今天收尾 {n} 项，可以安心收工了。"`,
		`"today.pawWrappedPast": "这一天共收尾 {n} 项。"`,
		`"today.showMore": "展开其余 {n} 项"`,
		`"today.showMoreStep": "再看 10 项（还有 {n} 项）"`,
		`"today.showMoreStep": "Show 10 more ({n} left)"`,
		`"today.showLess": "收起"`,
		`"today.cadenceOnce": "单次"`,
		`"today.cadenceRepeat": "例行"`,
		`"today.quietToggle": "另有 {n} 项静默巡检无事发生"`,
		`"today.quietToggle": "{n} more with nothing to report"`,
		`"today.err.rate_limit": "请求过于频繁，稍后会自动重试"`,
		`"today.err.rate_limit": "Rate limited — retrying shortly"`,
		`"today.quietReason.check_cmd": "检查脚本无新增输出"`,
		`"today.quietReason.check_cmd": "Checked — no changes"`,
		`"today.quietReason.recovered": "已恢复"`,
		`"today.quietReason.recovered": "Recovered"`,
	} {
		if !strings.Contains(i18nSrc, want) {
			t.Fatalf("web/i18n.js missing %q", want)
		}
	}
	for _, removedI18n := range []string{`"today.copyBrief"`, `"today.copyDayBrief"`, `"today.copied"`, `"today.copyFailed"`} {
		if strings.Contains(i18nSrc, removedI18n) {
			t.Fatalf("web/i18n.js must NOT retain removed Copy Brief key %s", removedI18n)
		}
	}
	for _, pair := range [][2]string{{"web/app.css", appCSS}, {"docs/demo/app.css", string(demoCSSBytes)}} {
		label, src := pair[0], pair[1]
		for _, want := range []string{
			"@keyframes today-fade-in { from { opacity: .45; } to { opacity: 1; } }",
			".today-pane.is-today-in { animation: today-fade-in .14s ease-out; }",
			"#v-collie.is-today-view #super-jump { display: none; }",
			"#v-collie.is-today-view #open-today-btn { display: none; }",
			"#v-collie.has-notes:not(.notes-left) .topic-crumb",
			".head-text-btn.today-head-btn { display: none; }",
			".head-text-btn.today-head-btn:not([hidden]) { display: inline-flex; }",
			".th-head-dot.today-head-dot {",
			".th-head-dot, .th-head-dot.today-head-dot, .np-tab-dot {",
			"--td-surface: var(--bg-2);",
			".today-mob-bar {",
			".td-date-row {",
			".td-date {\n  margin: 0;\n  font: 680 32px/1.12 var(--sans);",
			".td-nav-today {",
			".td-nav-btn[aria-disabled=\"true\"] {",
			".td-nav-ico {",
			"stroke-width: 1.5;",
			".td-filter-pill {",
			".td-filter-pill[aria-pressed=\"true\"] {",
			".td-head-actions {",
			".td-ask-btn {",
			".td-ask-btn:not([hidden]) + .td-nav::before {",
			"min-inline-size: 36px;\n    min-block-size: 36px;",
			".td-stream {",
			".td-stream-node {",
			".td-done-grid {",
			".td-done-card {",
			"border: 0;\n  background: var(--td-surface);\n  box-shadow: none;",
			".td-art-chip {",
			".td-art-chip.is-link {",
			".td-sched-ribbon {",
			".td-sched-bar {",
			".td-more-btn {",
			".td-anim-host {",
			"@supports (overflow-y: clip)",
			".td-anim-host > .td-anim-in-start {",
			".td-anim-host > .td-anim-in {",
			".td-anim-host > .td-anim-out {",
			".td-quiet-list.td-anim-zero {",
			"@starting-style {",
			"--td-live-glow:",
			"--td-live-glow-ring:",
			".td-live-flip {",
			".td-stream.td-live-stream::before {",
			"@keyframes td-live-glow {",
			".td-live-upd::after {",
			"html.is-bg .td-live-upd::after,",
			".td-live-upd::after { animation: none; opacity: 0; }",
			".td-live-upd::after { display: none; }",
			".td-quiet {",
			".td-quiet-btn {",
			".td-quiet-list {",
			".td-summary.is-err {",
			".td-paw-foot {",
			".td-paw-foot .td-paw-ico { color: var(--ok-fg); opacity: .82; }",
			"-webkit-line-clamp: 2;",
			".today-pane { padding: 16px 16px 10px; }",
			"#v-collie.has-notes:not(.is-collie-gliding) .today-pane {",
			".app:not(.has-drawer) #v-collie #super-composer {",
			"#v-collie.is-today-trans:not(.no-notes-anim) .notepane {",
			".td-skel {",
			".td-skel-row {",
			".td-skel-bar {",
			"#app #v-collie.is-today-view > .viewer.chatbg > :is(#super-thread, #super-working)",
			"content-visibility: hidden;",
			"@supports not (content-visibility: hidden)",
		} {
			if !strings.Contains(src, want) {
				t.Fatalf("%s missing Today CSS rule %q", label, want)
			}
		}
		for _, forbiddenRule := range []string{
			".app:not(.has-drawer) #v-collie:not(.is-today-view) #super-composer",
			"#v-collie.no-notes-anim .today-pane",
			"#v-collie.no-notes-anim .topic-crumb",
			"#v-collie.is-notes-shifting:not(.no-notes-anim) .topic-crumb",
			".td-copy-btn",
			".td-copy-wrap",
			".td-copy-tip",
			".td-nav-sep",
			".td-head-r",
			".td-ask-foot",
		} {
			if strings.Contains(src, forbiddenRule) {
				t.Fatalf("%s must NOT retain Plan A removed CSS rule %q", label, forbiddenRule)
			}
		}
		if strings.Contains(src, "\n.today-head-btn { display: none; }") {
			t.Fatalf("%s must NOT define low-specificity .today-head-btn { display: none; } before .head-text-btn", label)
		}
		baseHeadBtnIdx := strings.Index(src, "\n.head-text-btn {")
		hideTodayHeadIdx := strings.Index(src, ".head-text-btn.today-head-btn { display: none; }")
		showTodayMobIdx := strings.Index(src, ".head-text-btn.today-head-btn:not([hidden]) { display: inline-flex; }")
		if baseHeadBtnIdx < 0 || hideTodayHeadIdx <= baseHeadBtnIdx || showTodayMobIdx <= hideTodayHeadIdx {
			t.Fatalf("%s invalid #open-today-btn CSS cascade order: base=%d hide=%d mobileShow=%d", label, baseHeadBtnIdx, hideTodayHeadIdx, showTodayMobIdx)
		}
		if strings.Contains(src, ".tc-today-item.is-selected::after") {
			t.Fatalf("%s must NOT define double-decoration .tc-today-item.is-selected::after underline", label)
		}
		narrowNavIdx := strings.Index(src, ".td-nav-btn {\n    min-inline-size: 36px;\n    min-block-size: 36px;")
		coarseNavIdx := strings.Index(src, "@media (pointer: coarse) {\n  .td-nav { gap: 4px; margin-right: -14px; }")
		if narrowNavIdx < 0 || coarseNavIdx <= narrowNavIdx {
			t.Fatalf("%s @media (pointer: coarse) 40px .td-nav-btn must cascade after @media (max-width: 760px) 36px rule (narrow=%d coarse=%d)", label, narrowNavIdx, coarseNavIdx)
		}
		todayBlockIdx := strings.Index(src, "/* ─── Today view")
		if todayBlockIdx >= 0 {
			todayCSS := src[todayBlockIdx:]
			if endIdx := strings.Index(todayCSS, ".td-head, .td-card-foot, .td-sched-ribbon, .td-sched-item, .td-quiet-list { border-color: CanvasText; }\n}"); endIdx > 0 {
				todayCSS = todayCSS[:endIdx+len(".td-head, .td-card-foot, .td-sched-ribbon, .td-sched-item, .td-quiet-list { border-color: CanvasText; }\n}")]
			}
			for _, forbidden := range []string{"--font-serif", "Songti", "Georgia", "#fafaf7", "#171614", "#121214", "#e6e3dc"} {
				if strings.Contains(todayCSS, forbidden) {
					t.Fatalf("%s Today view CSS must reuse Collie global theme vars & sans-serif, forbidden token found: %q", label, forbidden)
				}
			}
		}
		kfIdx := strings.Index(src, "@keyframes today-fade-in")
		if kfIdx >= 0 {
			end := strings.IndexByte(src[kfIdx:], '\n')
			line := src[kfIdx:]
			if end > 0 {
				line = src[kfIdx : kfIdx+end]
			}
			if strings.Contains(line, "translate") || strings.Contains(line, "transform") {
				t.Fatalf("%s @keyframes today-fade-in must use pure opacity without translate/transform: %s", label, line)
			}
		}
	}
	if !strings.Contains(string(demoJSBytes), "enterTodayView") {
		t.Fatalf("docs/demo/app.js must include enterTodayView (run sh scripts/demo.sh)")
	}
	if !strings.Contains(string(demoMockBytes), `"/api/super/today"`) {
		t.Fatalf("docs/demo/demo.js must answer /api/super/today")
	}

	// 2. Runtime VM verification: switch zero-jump, empty section hide, click-to-topic, copy brief, yesterday nav, mobile bar
	// Today mode keeps the notebook open and hides duplicate global files/timers sections
	for _, pair := range [][2]string{{"web/app.js", appJS}, {"docs/demo/app.js", string(demoJSBytes)}} {
		label, src := pair[0], pair[1]
		if !strings.Contains(src, "const hideGlobalFilesTimers = topicMode || todayMode;") {
			t.Fatalf("%s missing Today-mode hide for #np-sec-files/#np-sec-timers", label)
		}
		if !strings.Contains(src, "function isTodaySuppressingNotebook(opts = null) {\n    return !!opts?.suppressForToday;\n  }") {
			t.Fatalf("%s must not suppress notebook visibility when entering Today view", label)
		}
		for _, deadFn := range []string{"copyTodayBrief", "formatTodayPlainBrief", "reportTodayCopy", "legacyCopyText", "formatTodayDateHeading", "td-copy-btn", "td-nav-sep"} {
			if strings.Contains(src, deadFn) {
				t.Fatalf("%s must NOT retain removed Copy Brief / nav-sep symbol %q", label, deadFn)
			}
		}
	}

	tmpDir := t.TempDir()
	appJSPath := filepath.Join(tmpDir, "app.js")
	if err := os.WriteFile(appJSPath, []byte(appJS), 0o600); err != nil {
		t.Fatalf("write app.js: %v", err)
	}

	script := `
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const vm = require("node:vm");

const appSrc = fs.readFileSync(process.argv[1], "utf8");
const i18nSrc = fs.readFileSync(path.join(process.cwd(), "i18n.js"), "utf8");
const cacheSrc = fs.readFileSync(path.join(process.cwd(), "cache.js"), "utf8");

function makeClassList(el) {
  const set = new Set();
  const sync = () => { el._className = [...set].join(" "); };
  return {
    _setFromString(s) { set.clear(); for (const c of String(s || "").trim().split(/\s+/)) if (c) set.add(c); sync(); },
    add: (...cs) => { for (const c of cs) if (c) set.add(c); sync(); },
    remove: (...cs) => { for (const c of cs) if (c) set.delete(c); sync(); },
    toggle: (c, f) => { const on = f === undefined ? !set.has(c) : !!f; if (on) set.add(c); else set.delete(c); sync(); return on; },
    contains: (c) => set.has(c),
    toString: () => [...set].join(" "),
  };
}

function makeEl(id = "", tag = "DIV") {
  const listeners = new Map();
  const styleProps = new Map();
  const el = {
    id, tagName: tag, hidden: false, _className: "", _html: "", textContent: "", value: "",
    title: "", placeholder: "", disabled: false, inert: false, tabIndex: 0, isContentEditable: false,
    scrollTop: 0, scrollLeft: 0, scrollHeight: 1200, scrollWidth: 320, clientHeight: 640, clientWidth: 760,
    offsetWidth: 80, offsetHeight: 28, offsetLeft: 0, isConnected: true, dataset: {}, attrs: {}, children: [],
    style: {
      setProperty(k, v) { styleProps.set(k, String(v)); },
      removeProperty(k) { styleProps.delete(k); },
      getPropertyValue(k) { return styleProps.get(k) || ""; },
    },
    setAttribute(k, v) {
      this.attrs[k] = String(v);
      if (k === "class") this.classList._setFromString(v);
      if (k.startsWith("data-")) {
        const dk = k.slice(5).replace(/-([a-z])/g, (_, c) => c.toUpperCase());
        this.dataset[dk] = String(v);
      }
    },
    getAttribute(k) { return Object.prototype.hasOwnProperty.call(this.attrs, k) ? this.attrs[k] : null; },
    hasAttribute(k) { return Object.prototype.hasOwnProperty.call(this.attrs, k); },
    removeAttribute(k) { delete this.attrs[k]; },
    addEventListener(t, fn) { if (!listeners.has(t)) listeners.set(t, []); listeners.get(t).push(fn); },
    removeEventListener(t, fn) { const l = listeners.get(t); if (!l) return; const i = l.indexOf(fn); if (i >= 0) l.splice(i, 1); },
    dispatchEvent(ev) {
      const e = { defaultPrevented: false, preventDefault() { this.defaultPrevented = true; }, stopPropagation() {}, target: this, currentTarget: this, ...ev };
      let cur = this;
      while (cur) {
        e.currentTarget = cur;
        for (const fn of [...(cur._listeners?.get(e.type) || [])]) fn(e);
        if (ev.bubbles === false) break;
        cur = cur.parentNode || null;
      }
      return e;
    },
    _listeners: listeners,
    matches(sel) {
      for (const part of String(sel || "").split(",").map((s) => s.trim())) {
        if (!part) continue;
        if (part.startsWith("#") && this.id === part.slice(1)) return true;
        if (part.startsWith(".") && this.classList.contains(part.slice(1))) return true;
        if (part === ".td-row[data-td-open]" && this.classList.contains("td-row") && this.dataset.tdOpen) return true;
        if (part === "[data-td-toggle-sec]" && this.dataset.tdToggleSec) return true;
        if (part === "[data-td-collapse-sec]" && this.dataset.tdCollapseSec) return true;
        if (part === "[data-td-toggle-quiet]" && this.dataset.tdToggleQuiet) return true;
        if (part === "[data-td-quiet-more]" && this.dataset.tdQuietMore) return true;
        if (part === "[data-td-quiet-collapse]" && this.dataset.tdQuietCollapse) return true;
        if (part === "[data-td-filter-attn]" && this.dataset.tdFilterAttn) return true;
        if (part === "[data-td-ask-summary]" && this.dataset.tdAskSummary) return true;
        if (part === "[data-td-quote]" && this.dataset.tdQuote) return true;
        if (part === "[data-td-file]" && this.dataset.tdFile) return true;
        if (part === "[data-td-go-date]" && this.dataset.tdGoDate) return true;
        if (part === ".tc-seg-item.is-selected" && this.classList.contains("tc-seg-item") && this.classList.contains("is-selected")) return true;
      }
      return false;
    },
    closest(sel) {
      let cur = this;
      while (cur) {
        if (cur.matches && cur.matches(sel)) return cur;
        cur = cur.parentNode || null;
      }
      return null;
    },
    contains(node) {
      if (!node) return false;
      if (node === this) return true;
      for (const c of this.children) if (c.contains && c.contains(node)) return true;
      return false;
    },
    append(...cs) { for (const c of cs) this.appendChild(c); },
    appendChild(c) {
      if (c && typeof c === "object") {
        if (c.parentNode) c.parentNode.removeChild(c);
        c.parentNode = this;
        this.children.push(c);
      }
      return c;
    },
    removeChild(c) { const i = this.children.indexOf(c); if (i >= 0) this.children.splice(i, 1); if (c) c.parentNode = null; return c; },
    insertBefore(c, ref) {
      if (!c || typeof c !== "object") return c;
      if (c.parentNode) c.parentNode.removeChild(c);
      c.parentNode = this;
      const idx = ref ? this.children.indexOf(ref) : -1;
      if (idx >= 0) this.children.splice(idx, 0, c);
      else this.children.push(c);
      return c;
    },
    remove() { this.parentNode?.removeChild?.(this); },
    cloneNode(deep) {
      const c = makeEl(this.id, this.tagName);
      c.hidden = this.hidden;
      c.classList._setFromString(this._className);
      for (const [k, v] of Object.entries(this.attrs)) c.setAttribute(k, v);
      c._html = this._html;
      c.textContent = this.textContent;
      if (deep) for (const ch of this.children) c.appendChild(ch.cloneNode(true));
      return c;
    },
    focus() { doc.activeElement = this; }, blur() {}, select() {}, scrollTo() {}, scrollIntoView() {},
    getAnimations() { return []; },
    querySelector(sel) {
      const m = String(sel || "").match(/^#([a-zA-Z0-9_-]+)$/);
      if (m) return getEl(m[1]);
      for (const c of this.children) {
        if (c.matches?.(sel)) return c;
        const hit = c.querySelector?.(sel);
        if (hit) return hit;
      }
      return null;
    },
    querySelectorAll(sel) {
      const out = [];
      const walk = (n) => {
        for (const c of n.children || []) {
          if (c.matches?.(sel)) out.push(c);
          walk(c);
        }
      };
      walk(this);
      return out;
    },
    getBoundingClientRect() { return { top: 0, left: 0, right: this.clientWidth, bottom: this.clientHeight, width: this.clientWidth, height: this.clientHeight }; },
    get parentElement() { return this.parentNode || null; },
  };
  Object.defineProperty(el, "parentNode", { value: null, writable: true, enumerable: false, configurable: true });
  el.classList = makeClassList(el);
  Object.defineProperty(el, "className", { get() { return this._className; }, set(v) { this.classList._setFromString(v); } });
  Object.defineProperty(el, "innerHTML", { configurable: true, get() { return this._html; }, set(v) { this._html = String(v || ""); } });
  return el;
}

const byId = new Map();
const getEl = (id, tag = "DIV") => {
  if (!byId.has(id)) byId.set(id, makeEl(id, tag));
  return byId.get(id);
};

// Build exact #v-collie header + #today-pane DOM matching web/index.html
const appEl = getEl("app");
const vCollie = getEl("v-collie", "SECTION");
const viewerEl = makeEl("", "DIV");
viewerEl.className = "viewer chatbg";
const superThread = getEl("super-thread", "DIV");
const superWorking = getEl("super-working", "DIV");
superWorking.hidden = true;

const todayPane = getEl("today-pane", "SECTION");
todayPane.className = "today-pane";
todayPane.hidden = true;
const tdEyebrow = getEl("td-eyebrow", "P");
const tdDateTitle = getEl("td-date-title", "H2");
const tdDateSub = getEl("td-date-sub", "P");
const tdTodayBtn = getEl("td-today-btn", "BUTTON");
tdTodayBtn.hidden = true;
const tdPrevBtn = getEl("td-prev-btn", "BUTTON");
const tdNextBtn = getEl("td-next-btn", "BUTTON");
tdNextBtn.setAttribute("aria-disabled", "true");
const tdSecRecent = getEl("td-sec-recent", "SECTION");
const tdCntRecent = getEl("td-cnt-recent", "SPAN");
const tdRecentAttnFilter = getEl("td-recent-attn-filter", "BUTTON");
tdRecentAttnFilter.setAttribute("data-td-filter-attn", "1");
tdRecentAttnFilter.setAttribute("aria-pressed", "false");
tdRecentAttnFilter.hidden = true;
const tdListRecent = getEl("td-list-recent", "OL");
const tdMoreRecent = getEl("td-more-recent", "BUTTON");
tdMoreRecent.setAttribute("data-td-toggle-sec", "recent");
tdMoreRecent.hidden = true;
const tdCollapseRecent = getEl("td-collapse-recent", "BUTTON");
tdCollapseRecent.setAttribute("data-td-collapse-sec", "recent");
tdCollapseRecent.hidden = true;
const tdSecDone = getEl("td-sec-done", "SECTION");
const tdCntDone = getEl("td-cnt-done", "SPAN");
const tdListDone = getEl("td-list-done", "DIV");
const tdMoreDone = getEl("td-more-done", "BUTTON");
tdMoreDone.setAttribute("data-td-toggle-sec", "done");
tdMoreDone.hidden = true;
const tdCollapseDone = getEl("td-collapse-done", "BUTTON");
tdCollapseDone.setAttribute("data-td-collapse-sec", "done");
tdCollapseDone.hidden = true;
const tdSecTimers = getEl("td-sec-timers", "SECTION");
const tdCntTimers = getEl("td-cnt-timers", "SPAN");
const tdListTimers = getEl("td-list-timers", "OL");
const tdMoreTimers = getEl("td-more-timers", "BUTTON");
tdMoreTimers.setAttribute("data-td-toggle-sec", "timers");
tdMoreTimers.hidden = true;
const tdCollapseTimers = getEl("td-collapse-timers", "BUTTON");
tdCollapseTimers.setAttribute("data-td-collapse-sec", "timers");
tdCollapseTimers.hidden = true;
const tdEmpty = getEl("td-empty", "DIV");
const tdQuiet = getEl("td-quiet", "DIV");
tdQuiet.hidden = true;
const tdQuietBtn = getEl("td-quiet-btn", "BUTTON");
tdQuietBtn.setAttribute("data-td-toggle-quiet", "1");
tdQuietBtn.setAttribute("aria-expanded", "false");
const tdQuietList = getEl("td-quiet-list", "UL");
tdQuietList.hidden = true;
const tdQuietMoreRow = getEl("td-quiet-more-row", "DIV");
tdQuietMoreRow.hidden = true;
const tdQuietMore = getEl("td-quiet-more", "BUTTON");
tdQuietMore.setAttribute("data-td-quiet-more", "1");
tdQuietMore.hidden = true;
const tdQuietCollapse = getEl("td-quiet-collapse", "BUTTON");
tdQuietCollapse.setAttribute("data-td-quiet-collapse", "1");
tdQuietCollapse.hidden = true;
tdQuietMoreRow.append(tdQuietMore, tdQuietCollapse);
tdQuiet.append(tdQuietBtn, tdQuietList, tdQuietMoreRow);
const tdPawFoot = getEl("td-paw-foot", "FOOTER");
const tdAskSummaryBtn = getEl("td-ask-summary-btn", "BUTTON");
tdAskSummaryBtn.hidden = true;
tdAskSummaryBtn.setAttribute("data-td-ask-summary", "1");
const tdAskSummaryLbl = getEl("td-ask-summary-lbl", "SPAN");
tdAskSummaryBtn.append(tdAskSummaryLbl);
todayPane.append(tdEyebrow, tdDateTitle, tdDateSub, tdAskSummaryBtn, tdTodayBtn, tdPrevBtn, tdNextBtn, tdSecRecent, tdCntRecent, tdRecentAttnFilter, tdListRecent, tdMoreRecent, tdCollapseRecent, tdSecDone, tdCntDone, tdListDone, tdMoreDone, tdCollapseDone, tdSecTimers, tdCntTimers, tdListTimers, tdMoreTimers, tdCollapseTimers, tdEmpty, tdQuiet, tdPawFoot);
viewerEl.append(superThread, superWorking, todayPane);

const collieTop = makeEl("", "DIV");
collieTop.className = "collie-top";
const tsbMobBack = getEl("tsb-mob-back", "BUTTON");
tsbMobBack.hidden = true;
const topicCrumb = getEl("topic-crumb", "DIV");
topicCrumb.hidden = true;
const tcTrack = getEl("tc-track", "DIV");
tcTrack.className = "tc-track";
const tcThumb = getEl("tc-thumb", "SPAN");
tcThumb.hidden = true;
const tcMainBtn = getEl("tc-main-btn", "BUTTON");
tcMainBtn.className = "tc-seg-item tc-main-item is-selected";
const tcMainLbl = makeEl("", "SPAN"); tcMainLbl.className = "tc-pin-lbl";
const tcMainTxt = makeEl("", "SPAN"); tcMainTxt.className = "tc-pin-txt"; tcMainTxt.textContent = "主对话";
tcMainLbl.appendChild(tcMainTxt); tcMainBtn.appendChild(tcMainLbl);
const tcTodayBtn = getEl("tc-today-btn", "BUTTON");
tcTodayBtn.className = "tc-seg-item tc-today-item";
const tcTodayLbl = makeEl("", "SPAN"); tcTodayLbl.className = "tc-pin-lbl";
const tcTodayTxt = makeEl("", "SPAN"); tcTodayTxt.className = "tc-pin-txt"; tcTodayTxt.textContent = "今日";
tcTodayLbl.appendChild(tcTodayTxt); tcTodayBtn.appendChild(tcTodayLbl);
const tcMainSep = getEl("tc-main-sep", "SPAN");
tcMainSep.className = "tc-sep";
tcTrack.append(tcThumb, tcMainBtn, tcTodayBtn, tcMainSep);
topicCrumb.append(tcTrack, getEl("tsb-rename-form", "FORM"));
const todayMobBar = getEl("today-mob-bar", "BUTTON");
todayMobBar.className = "today-mob-bar";
const todayMobDot = getEl("today-mob-dot", "SPAN");
const todayMobTxt = getEl("today-mob-txt", "SPAN");
todayMobBar.append(todayMobDot, todayMobTxt);
const openTodayBtnEl = getEl("open-today-btn", "BUTTON");
openTodayBtnEl.className = "head-text-btn today-head-btn";
const openTodayDotEl = getEl("open-today-dot", "SPAN");
openTodayDotEl.className = "th-head-dot today-head-dot";
openTodayBtnEl.append(openTodayDotEl);
const notesPaneEl = getEl("notes-pane", "ASIDE");
notesPaneEl.className = "notepane is-hidden";
const openNotesBtnEl = getEl("open-notes-btn", "BUTTON");
collieTop.append(tsbMobBack, topicCrumb, openTodayBtnEl, openNotesBtnEl, todayMobBar);
vCollie.append(collieTop, viewerEl, getEl("super-composer", "FORM"));
const sideItemThBtn = makeEl("side-th-e10", "BUTTON");
sideItemThBtn.className = "item-th-btn";
sideItemThBtn.dataset.agentThread = "e10";
sideItemThBtn.setAttribute("aria-expanded", "false");
appEl.append(vCollie, notesPaneEl, getEl("file-view", "ASIDE"), sideItemThBtn);
getEl("file-view").hidden = true;

const docListeners = new Map();
const docSubBySel = new Map();
const doc = {
  documentElement: makeEl("html", "HTML"),
  body: makeEl("body", "BODY"),
  hidden: false, visibilityState: "visible", activeElement: null,
  hasFocus() { return !this.hidden; },
  createElement(tag) { return makeEl("", String(tag || "DIV").toUpperCase()); },
  createTextNode(t) { return { nodeType: 3, textContent: String(t || "") }; },
  createDocumentFragment() { return makeEl("", "#FRAGMENT"); },
  getElementById(id) { return getEl(id); },
  querySelector(sel) {
    if (sel === "#v-collie > .viewer.chatbg" || sel === "#v-collie .viewer.chatbg") return viewerEl;
    if (sel === "#v-collie .collie-top") return collieTop;
    if (sel === "dialog[open]") return null;
    if (sel.includes(":focus") || sel.includes(".flash") || sel.includes("[data-id=")) return null;
    const m = String(sel || "").match(/^#([a-zA-Z0-9_-]+)$/);
    if (m) return getEl(m[1]);
    if (!docSubBySel.has(sel)) docSubBySel.set(sel, makeEl("", "DIV"));
    return docSubBySel.get(sel);
  },
  querySelectorAll(sel) {
    if (sel === ".item-th-btn.active") return sideItemThBtn.classList.contains("active") ? [sideItemThBtn] : [];
    const m = String(sel || "").match(/^\.item-th-btn\[data-agent-thread="([^"]+)"\]$/);
    if (m) return sideItemThBtn.dataset.agentThread === m[1] ? [sideItemThBtn] : [];
    return [];
  },
  addEventListener(t, fn) { if (!docListeners.has(t)) docListeners.set(t, []); docListeners.get(t).push(fn); },
  removeEventListener() {},
  dispatchEvent(ev) {
    const e = { defaultPrevented: false, preventDefault() { this.defaultPrevented = true; }, stopPropagation() {}, target: doc.body, ...ev };
    for (const fn of [...(docListeners.get(e.type) || [])]) fn(e);
    return e;
  },
};

const pad2 = (n) => String(n).padStart(2, "0");
const nowD = new Date();
const fmtYMD = (d) => d.getFullYear() + "-" + pad2(d.getMonth() + 1) + "-" + pad2(d.getDate());
const todayStr = fmtYMD(nowD);
const tomorrowStr = fmtYMD(new Date(nowD.getFullYear(), nowD.getMonth(), nowD.getDate() + 1));
const ydayStr = fmtYMD(new Date(nowD.getFullYear(), nowD.getMonth(), nowD.getDate() - 1));
const prev2Str = fmtYMD(new Date(nowD.getFullYear(), nowD.getMonth(), nowD.getDate() - 2));

const todayPayload = {
  date: todayStr,
  is_today: true,
  prev_date: ydayStr,
  recent: [
    { topic: "Query Planner", title: "Query Planner", root_id: "e10", latest_id: "e11", latest_at: nowD.toISOString(), time: "14:10", summary: "Composite index cut p99 latency to 24ms.", status: "unread", unread: true },
  ],
  done: [
    { topic: "Release Audit", title: "Release Audit", root_id: "e20", latest_id: "e21", latest_at: nowD.toISOString(), time: "11:15", summary: "Audit bundle compiled and verified.", status: "done", closed: true, done_reason: "closed", artifacts: [{ kind: "file", path: "/tmp/audit.md", name: "audit.md", title: "Audit", ext: "md" }] },
  ],
  remaining_timers: [
    { id: "tm2", time: "18:00", next_run: nowD.toISOString(), title: "Cut v0.5.1 release candidate", spec: "at 18:00", topic: "Release Audit", root_id: "e20" },
    { id: "tm3", time: "18:30", next_run: nowD.toISOString(), title: "Check smoke suite", spec: "in 30m", topic: "Query Planner", root_id: "e10" },
  ],
  stats: { recent_count: 1, done_count: 1, artifact_count: 1, remaining_timer_count: 2, open_pending_count: 0, active_worker_count: 0, wrapped_up: true },
};
const tzAheadTodayPayload = {
  date: tomorrowStr,
  is_today: true,
  prev_date: todayStr,
  recent: [
    { topic: "Server Tomorrow", title: "Server Tomorrow", root_id: "etz1", latest_id: "etz1", latest_at: nowD.toISOString(), time: "01:15", summary: "Server crossed midnight ahead of browser.", status: "active" },
  ],
  done: [],
  remaining_timers: [],
  stats: { recent_count: 1, done_count: 0, artifact_count: 0, remaining_timer_count: 0, open_pending_count: 0, active_worker_count: 0, wrapped_up: false },
};
const tzAheadYdayPayload = {
  date: todayStr,
  is_today: false,
  prev_date: ydayStr,
  next_date: tomorrowStr,
  recent: [],
  done: [],
  remaining_timers: [],
  stats: { recent_count: 0, done_count: 0, artifact_count: 0, remaining_timer_count: 0, open_pending_count: 0, active_worker_count: 0, wrapped_up: false },
};
const busyDateStr = fmtYMD(new Date(nowD.getFullYear(), nowD.getMonth(), nowD.getDate() - 4));
const busyPayload = {
  date: busyDateStr,
  is_today: false,
  prev_date: fmtYMD(new Date(nowD.getFullYear(), nowD.getMonth(), nowD.getDate() - 5)),
  next_date: fmtYMD(new Date(nowD.getFullYear(), nowD.getMonth(), nowD.getDate() - 3)),
  recent: Array.from({ length: 6 }, (_, i) => ({
    topic: "Topic R" + (i + 1), title: "Topic R" + (i + 1), root_id: "er" + i, latest_id: "er" + i,
    latest_at: nowD.toISOString(), time: "14:0" + i, summary: "Progress line " + (i + 1), status: i === 0 ? "unread" : "active",
  })),
  done: Array.from({ length: 6 }, (_, i) => ({
    topic: "Done D" + (i + 1), title: "Done D" + (i + 1), root_id: "ed" + i, latest_id: "ed" + i,
    latest_at: nowD.toISOString(), time: "11:0" + i, summary: "Delivered item " + (i + 1), status: "done", closed: true, done_reason: "closed",
    artifacts: [{ kind: "file", path: "/tmp/out-" + (i + 1) + ".md", name: "out-" + (i + 1) + ".md", title: "Out", ext: "md" }],
  })),
  remaining_timers: Array.from({ length: 5 }, (_, i) => ({
    id: "tmb" + i, time: "1" + (5 + i) + ":00", next_run: nowD.toISOString(),
    title: "Scheduled check " + (i + 1), spec: i % 2 === 0 ? "at 18:00" : "daily 20:00",
  })),
  stats: { recent_count: 6, done_count: 6, artifact_count: 6, remaining_timer_count: 5, open_pending_count: 0, active_worker_count: 0, wrapped_up: false },
};
const quietDateStr = fmtYMD(new Date(nowD.getFullYear(), nowD.getMonth(), nowD.getDate() - 6));
const quietPayload = {
  date: quietDateStr,
  is_today: false,
  prev_date: fmtYMD(new Date(nowD.getFullYear(), nowD.getMonth(), nowD.getDate() - 7)),
  next_date: fmtYMD(new Date(nowD.getFullYear(), nowD.getMonth(), nowD.getDate() - 5)),
  recent: [
    { topic: "Rate Sync", title: "Rate Sync", root_id: "eq1", latest_id: "eq1", latest_at: nowD.toISOString(), time: "14:20", summary: "请求过于频繁，稍后会自动重试", summary_source: "error", error_kind: "rate_limit", status: "attn" },
  ],
  done: [],
  remaining_timers: [],
  quiet: [
    { id: "tm-q1", kind: "custom", title: "Dependency drift check", time: "13:00", fired_at: nowD.toISOString(), status: "silent", reason_kind: "check_cmd", reason: "检查脚本无新增输出" },
    { id: "builtin:stale_follow", kind: "stale_follow", title: "滞留事项轻提醒", time: "09:30", fired_at: nowD.toISOString(), status: "skipped", reason_kind: "no_signals", reason: "未检测到需汇报事项" },
  ],
  stats: { recent_count: 1, done_count: 0, artifact_count: 0, remaining_timer_count: 0, quiet_count: 2, open_pending_count: 0, active_worker_count: 0, wrapped_up: false },
};
const ydayPayload = {
  date: ydayStr,
  is_today: false,
  prev_date: prev2Str,
  next_date: todayStr,
  recent: [],
  done: [],
  remaining_timers: [],
  quiet: [],
  stats: { recent_count: 0, done_count: 0, artifact_count: 0, remaining_timer_count: 0, quiet_count: 0, open_pending_count: 0, active_worker_count: 0, wrapped_up: false },
};

const failDateStr = fmtYMD(new Date(nowD.getFullYear(), nowD.getMonth(), nowD.getDate() - 3));
const apiCalls = [];
const apiCallHeaders = [];
let failNextTodayDate = "";
let serverTzAheadMode = false;
let todayEtagMode = false;
let todayEtagRev = 1;
const idleCallbacks = [];
const lsMap = new Map();
const loc = { hash: "#/collie", pathname: "/", search: "", origin: "http://127.0.0.1:17799", href: "http://127.0.0.1:17799/#/collie" };
const winListeners = new Map();
const sandbox = {
  console, setTimeout, clearTimeout, setInterval: () => 1, clearInterval() {},
  requestAnimationFrame: (fn) => { fn(0); return 1; }, cancelAnimationFrame() {},
  requestIdleCallback: (fn) => { const id = idleCallbacks.length + 1; idleCallbacks.push({ id, fn, canceled: false }); return id; },
  cancelIdleCallback: (id) => { const it = idleCallbacks.find((x) => x.id === id); if (it) it.canceled = true; },
  URL, URLSearchParams, Intl, Date, Math, JSON, Map, Set, Array, Object, Promise, Error, RegExp, Number, String, Boolean,
  document: doc, location: loc,
  history: { state: {}, replaceState(_s, _t, u) { const i = String(u).indexOf("#"); if (i >= 0) loc.hash = String(u).slice(i); }, pushState() {} },
  navigator: { userAgent: "Mozilla/5.0" },
  localStorage: {
    getItem: (k) => (lsMap.has(k) ? lsMap.get(k) : null),
    setItem: (k, v) => { lsMap.set(String(k), String(v)); },
    removeItem: (k) => { lsMap.delete(String(k)); },
  },
  sessionStorage: { getItem: () => null, setItem() {}, removeItem() {} },
  matchMedia: (q) => ({
    matches: String(q || "").includes("1280px") && String(q || "").includes("hover: hover"),
    addEventListener() {}, removeEventListener() {},
  }),
  ResizeObserver: class { observe() {} disconnect() {} },
  MutationObserver: class { observe() {} disconnect() {} },
  IntersectionObserver: class { observe() {} disconnect() {} },
  EventSource: class { close() {} },
  HTMLElement: class {},
  CSS: { supports: () => false, escape: (s) => String(s) },
  innerWidth: 1440, innerHeight: 900,
  onscrollend: null,
  performance: { now: () => Date.now() },
  Event: class { constructor(t) { this.type = t; } },
  CustomEvent: class { constructor(t, o) { this.type = t; this.detail = o?.detail; } },
  addEventListener(t, fn) { if (!winListeners.has(t)) winListeners.set(t, []); winListeners.get(t).push(fn); },
  removeEventListener() {},
  dispatchEvent(ev) { for (const fn of [...(winListeners.get(ev.type) || [])]) fn(ev); return true; },
  fetch: async (url, fetchOpts) => {
    const u = String(url);
    apiCalls.push(u);
    apiCallHeaders.push({ url: u, headers: { ...(fetchOpts?.headers || {}) } });
    if (u.startsWith("/api/super/today")) {
      if (failNextTodayDate && u.includes("date=" + failNextTodayDate)) {
        return { ok: false, status: 500, headers: { get: () => "application/json" }, text: async () => '{"error":"boom"}', json: async () => ({ error: "boom" }) };
      }
      const etag = '"td-rev-' + todayEtagRev + '-' + u + '"';
      if (todayEtagMode && fetchOpts?.headers?.["If-None-Match"] === etag) {
        return { ok: false, status: 304, headers: { get: (k) => (String(k).toLowerCase() === "etag" ? etag : null) }, text: async () => "", json: async () => ({}) };
      }
      let data;
      if (serverTzAheadMode) {
        data = u.includes("date=" + todayStr) ? tzAheadYdayPayload : tzAheadTodayPayload;
      } else {
        data = u.includes("date=" + ydayStr)
          ? ydayPayload
          : (u.includes("date=" + busyDateStr) ? busyPayload : (u.includes("date=" + quietDateStr) ? quietPayload : todayPayload));
      }
      return {
        ok: true, status: 200,
        headers: { get: (k) => (String(k).toLowerCase() === "etag" ? etag : (String(k).toLowerCase() === "content-type" ? "application/json" : null)) },
        text: async () => JSON.stringify(data), json: async () => data,
      };
    }
    if (u.startsWith("/api/super/topics/view")) {
      return { ok: true, status: 200, headers: { get: () => "application/json" }, text: async () => JSON.stringify({ revision: 1, topic: { root_id: "e10", latest_id: "e11", topic: "Query Planner", entry_ids: ["e10", "e11"] }, entries: [{ id: "e10", role: "user", text: "hi", topic: "Query Planner", at: nowD.toISOString() }, { id: "e11", role: "collie", text: "Composite index cut p99 latency to 24ms.", topic: "Query Planner", re: { entry: "e10" }, at: nowD.toISOString() }] }) };
    }
    return { ok: true, status: 200, headers: { get: () => "application/json" }, text: async () => "{}", json: async () => ({}) };
  },
};
sandbox.window = sandbox;
sandbox.globalThis = sandbox;
sandbox.self = sandbox;

const marker = "boot();";
const idx = appSrc.lastIndexOf(marker);
assert.ok(idx > 0, "boot() marker not found in app.js");
const hookSrc = [
  "window.__TODAY_TEST = {",
  "  initMain(entries) {",
  "    view = 'collie';",
  "    cachePreAuth = false;",
  "    sup.entries = entries;",
  "    sup.topics = [",
  "      { root_id: 'e10', topic: 'Query Planner', title: 'Query Planner', latest_id: 'e11', latest_at: entries[1].at, total_count: 2, entry_ids: ['e10', 'e11'] },",
  "      { root_id: 'e20', topic: 'Release Audit', title: 'Release Audit', latest_id: 'e21', latest_at: entries[3].at, total_count: 2, entry_ids: ['e20', 'e21'], closed: true },",
  "    ];",
  "    syncTopicStageUI();",
  "  },",
  "  getState: () => ({ todayViewActive, todayViewDate, pendingOpenToday, activeThreadRoot, hash: location.hash, replyTo, todayData: _todayData, view, obscured: isMainChatObscuredForRead(true), notesOpen, sidePanePref, drawerLeftSlot, serverTodayYMD: _todayServerTodayYMD, recentAttnOnly: _todayRecentAttnOnly }),",
  "  setNotesPref(pref) {",
  "    persistSidePanePref(pref);",
  "    syncNotebookVisibility({ immediate: true });",
  "  },",
  "  resetForBootSim() {",
  "    view = undefined;",
  "    todayViewActive = false;",
  "    todayViewDate = '';",
  "    pendingOpenToday = null;",
  "    notebookData = null;",
  "    notebookFetching = false;",
  "    collieBgHydrated = false;",
  "    _todayCache.clear();",
  "    _todayServerTodayYMD = '';",
  "    _todayData = null;",
  "    notesOpen = false;",
  "    $('#notes-pane').className = 'notepane is-hidden';",
  "    $('#v-collie').classList.remove('has-notes', 'is-today-view');",
  "  },",
  "  clearTodayCache() {",
  "    _todayCache.clear();",
  "    _todayServerTodayYMD = '';",
  "    _todayData = null;",
  "    _todayRenderedSig = '';",
  "    _todayMobFetchedAt = 0;",
  "    _todayLastSig = '';",
  "    _todayFgPending = 0;",
  "    clearTodayIdleWarm();",
  "  },",
  "  scheduleTodayRefresh,",
  "  exitTopicFilter,",
  "  getTodaySkel: () => todaySkelEl,",
  "  getBoundaryTimer: () => _todayBoundaryTimer,",
  "  getSubOrigin: () => (typeof _collieSubEntryOrigin !== 'undefined' ? _collieSubEntryOrigin : undefined),",
  "  setSubOrigin: (v) => { if (typeof _collieSubEntryOrigin !== 'undefined') _collieSubEntryOrigin = String(v || ''); },",
  "  getTodayRenderCalls: () => _todayRenderedSig,",
  "  hookSuperRender(fn) { const orig = renderSuper; renderSuper = (...a) => { fn(...a); return orig(...a); }; return () => { renderSuper = orig; }; },",
  "  hookThreadsMenu(fn) { const orig = renderCollieThreadsMenu; renderCollieThreadsMenu = (...a) => { fn(...a); return orig(...a); }; return () => { renderCollieThreadsMenu = orig; }; },",
  "  hookTopicStageUI(fn) { const orig = syncTopicStageUI; syncTopicStageUI = (...a) => { fn(...a); return orig(...a); }; return () => { syncTopicStageUI = orig; }; },",
  "  setDrawerSlot(slot) { setDrawerLeftSlot(slot); },",
  "  canRecallLeftNotes: () => (typeof _canRecallLeftNotes === 'function' ? _canRecallLeftNotes() : null),",
  "  recallLeftNotes: () => (typeof _onSideCollapseRecallNotebook === 'function' ? _onSideCollapseRecallNotebook({ immediate: true }) : null),",
  "  syncNotebookVisibility,",
  "  setGates: (onb, preAuth) => {",
  "    const inp = $('#super-input');",
  "    if (onb) inp.dataset.onbGated = '1';",
  "    else delete inp.dataset.onbGated;",
  "    cachePreAuth = !!preAuth;",
  "    _tsbUiSig = '';",
  "    syncTopicStageUI();",
  "  },",
  "  route,",
  "  jumpToEntry,",
  "  enterTodayView,",
  "  exitTodayView,",
  "  loadTodayView,",
  "  renderTodayView,",
  "  prefillTodaySummaryToMain,",
  "  setReply,",
  "  getInlineDraft,",
  "  setInlineDraft,",
  "  getTodayRenderedSig: () => _todayRenderedSig,",
  "  openRow(item) {",
  "    const row = document.createElement('div');",
  "    row.className = 'td-row';",
  "    row.dataset.tdOpen = '1';",
  "    row.dataset.tdRoot = item.root_id;",
  "    row.dataset.tdLatest = item.latest_id;",
  "    row.dataset.tdTopic = item.topic;",
  "    row.dataset.tdTitle = item.title;",
  "    row.dataset.tdSummary = item.summary;",
  "    activateTodayRow(row);",
  "  },",
  "  quoteRow(item) {",
  "    const entryObj = (typeof findChatEntryById === 'function' && findChatEntryById(item.latest_id)) || { id: item.latest_id, role: 'collie', text: item.summary, topic: item.topic };",
  "    setReply(entryObj, { mode: 'quote', topic: item.topic, excerptText: item.summary });",
  "  },",
  "};",
].join("\n");
const instrumented = appSrc.slice(0, idx) + hookSrc + appSrc.slice(idx + marker.length);

vm.runInNewContext(i18nSrc, sandbox, { filename: "i18n.js" });
vm.runInNewContext(cacheSrc, sandbox, { filename: "cache.js" });
vm.runInNewContext(instrumented, sandbox, { filename: "app.js" });

(async () => {
  sandbox.CollieI18n.setLang("zh");
  const T = sandbox.__TODAY_TEST;
  T.initMain([
    { id: "e10", role: "user", text: "Check slow scan", topic: "Query Planner", at: nowD.toISOString() },
    { id: "e11", role: "collie", text: "Composite index cut p99 latency to 24ms.", topic: "Query Planner", re: { entry: "e10" }, at: nowD.toISOString() },
    { id: "e20", role: "user", text: "Audit release", topic: "Release Audit", at: nowD.toISOString() },
    { id: "e21", role: "collie", text: "Audit bundle compiled and verified.", topic: "Release Audit", re: { entry: "e20" }, at: nowD.toISOString() },
  ]);

  // 1. Desktop topbar keeps #topic-crumb visible with 主对话 | 今日 even with 0 pins
  assert.equal(topicCrumb.hidden, false, "#topic-crumb stays visible when #tc-today-btn is mounted");
  assert.equal(tcMainBtn.classList.contains("is-selected"), true);
  assert.equal(tcTodayBtn.classList.contains("is-selected"), false);
  assert.equal(todayPane.hidden, true);
  assert.equal(todayMobBar.hidden, false, "mobile bar is unhidden in main view");
  assert.equal(todayMobTxt.textContent, "今日已收尾 · 1 项");
  assert.equal(openTodayBtnEl.hidden, false, "mobile header Today button is unhidden in main view");
  assert.equal(openTodayBtnEl.getAttribute("aria-label"), "今日已收尾 · 1 项");
  assert.equal(openTodayBtnEl.getAttribute("title"), "今日已收尾 · 1 项");
  assert.equal(openTodayDotEl.hidden, false, "mobile header Today green dot shows when items exist");
  assert.equal(openTodayDotEl.classList.contains("is-done"), true);

  // 2. Click 今日 -> enters Today view with pure opacity class, zero jump, hides mobile bar, no next button
  tcTodayBtn.dispatchEvent({ type: "click" });
  await new Promise((r) => setImmediate(r));
  await new Promise((r) => setImmediate(r));
  assert.equal(T.getState().todayViewActive, true);
  assert.equal(vCollie.classList.contains("is-today-view"), true);
  assert.equal(superThread.getAttribute("aria-hidden"), "true", "entering Today marks #super-thread aria-hidden for accessibility");
  assert.equal(superThread.inert, true, "entering Today marks #super-thread inert while hidden via content-visibility");
  assert.equal(todayPane.hidden, false);
  assert.equal(todayPane.classList.contains("is-today-in"), true);
  assert.equal(tcTodayBtn.classList.contains("is-selected"), true);
  assert.equal(tcMainBtn.classList.contains("is-selected"), false);
  assert.equal(todayMobBar.hidden, true);
  assert.equal(openTodayBtnEl.hidden, true, "mobile header Today button hides inside Today view");
  assert.equal(tdTodayBtn.hidden, true, "today view hides header Today return link");
  assert.equal(tdNextBtn.hidden, false, "today view keeps paired next button visible in disabled state");
  assert.equal(tdNextBtn.getAttribute("aria-disabled"), "true", "today view marks next button aria-disabled=true");
  assert.equal(tdNextBtn.dataset.tdDate, "", "today view clears next button target date");
  assert.equal(tdNextBtn.getAttribute("aria-label"), "后一天", "disabled next button retains concise accessible aria-label");
  assert.equal(tdNextBtn.title, "", "disabled next button clears tooltip title");
  assert.equal(tdPrevBtn.hidden, false);
  assert.equal(tdPrevBtn.getAttribute("aria-disabled"), null, "prev button stays enabled on today view");
  assert.ok(String(tdPrevBtn.getAttribute("aria-label") || "").includes("昨天"), "compact prev chevron button exposes accessible yesterday aria-label");
  assert.ok(String(tdPrevBtn.title || "").includes("昨天"), "compact prev chevron button exposes yesterday tooltip");
  // Clicking disabled next button on today view must be a complete no-op
  const apiCallsBeforeDisabledNext = apiCalls.length;
  tdNextBtn.dispatchEvent({ type: "click" });
  assert.equal(apiCalls.length, apiCallsBeforeDisabledNext, "clicking aria-disabled next button must not fetch");
  assert.equal(T.getState().todayViewDate, "", "clicking aria-disabled next button keeps todayViewDate empty");
  assert.equal(tdSecRecent.hidden, false);
  assert.equal(tdSecDone.hidden, false);
  assert.equal(tdSecTimers.hidden, false);
  assert.equal(tdCntRecent.textContent, "01");
  assert.equal(tdCntDone.textContent, "01");
  assert.equal(tdCntTimers.textContent, "02");
  assert.equal(tdRecentAttnFilter.hidden, true, "Needs-you filter pill must stay hidden when attn count is 0");
  assert.equal(tdRecentAttnFilter.innerHTML, "", "Needs-you filter pill must leave zero content when attn count is 0");
  assert.ok(tdEyebrow.textContent.includes("年") && tdEyebrow.textContent.includes("周"), "masthead eyebrow displays year-month and weekday");
  assert.ok(tdDateSub.innerHTML.includes("收尾了 <strong>1</strong> 项") && tdDateSub.innerHTML.includes("还有 <strong>2</strong> 条定时"), "masthead subtitle emphasizes real section counts with updated copy");
  assert.equal(tdEmpty.hidden, true);
  assert.equal(tdPawFoot.hidden, false, "wrapped_up=true must display borderless monochrome paw footer");
  assert.ok(tdPawFoot.innerHTML.includes("td-paw-ico") && tdPawFoot.innerHTML.includes("今天收尾 <strong>1</strong> 项，可以安心收工了。"), "paw footer uses monochrome SVG icon and updated warm copy");
  assert.equal(tdAskSummaryBtn.hidden, false, "non-empty day shows header summarize entry");
  assert.equal(tdAskSummaryLbl.textContent, "总结这一天");
  assert.ok(!tdListRecent.innerHTML.includes("条"), "recent row must never display message counts");
  assert.ok(tdListRecent.innerHTML.includes("td-stream-node"), "recent row uses borderless left-rail timeline node");
  assert.ok(tdListRecent.innerHTML.includes("td-inl-num") && tdListRecent.innerHTML.includes("24ms"), "summary emphasizes metric tokens cleanly");
  assert.ok(tdListDone.innerHTML.includes("td-done-card") && tdListDone.innerHTML.includes("td-card-check"), "done item renders 2-col editorial card with emerald check");
  assert.ok(tdListDone.innerHTML.includes("td-art-dot is-ok") && tdListDone.innerHTML.includes("audit") && tdListDone.innerHTML.includes(".md"), "done card renders ext-coded artifact chip");
  assert.ok(tdListTimers.innerHTML.includes("td-sched-bar") && tdListTimers.innerHTML.includes("单次"), "remaining timer renders ochre bar and cadence label");
  assert.equal((tdListTimers.innerHTML.match(/单次/g) || []).length, 2, "both 'at 18:00' and 'in 30m' timers must be labeled as single-shot (单次), not routine (P2-4)");
  assert.ok(!tdListTimers.innerHTML.includes("例行"), "in 30m timer must not be mislabeled as routine (例行)");
  assert.equal(tdMoreRecent.hidden, true, "single item must hide expand toggle");
  assert.equal(tdMoreDone.hidden, true, "single item must hide expand toggle");
  assert.equal(tdMoreTimers.hidden, true, "single item must hide expand toggle");

  // 3. Navigate ‹ yesterday -> empty day hides all 3 sections, hides bottom summarize entry, shows empty state + › next button
  tdPrevBtn.dispatchEvent({ type: "click" });
  await new Promise((r) => setImmediate(r));
  await new Promise((r) => setImmediate(r));
  assert.equal(T.getState().todayViewDate, ydayStr);
  assert.equal(tdSecRecent.hidden, true, "empty recent section must auto-hide");
  assert.equal(tdSecDone.hidden, true, "empty done section must auto-hide");
  assert.equal(tdSecTimers.hidden, true, "empty timers section must auto-hide");
  assert.equal(tdRecentAttnFilter.hidden, true, "empty day hides Needs-you filter pill");
  assert.equal(tdAskSummaryBtn.hidden, true, "empty day must hide bottom summarize entry");
  assert.equal(tdEmpty.hidden, false, "all-empty day shows quiet empty state");
  assert.equal(tdPawFoot.hidden, true, "empty day hides wrapped-up paw footer");
  assert.equal(tdTodayBtn.hidden, false, "historical date view shows subtle header Today return link");
  assert.equal(tdTodayBtn.textContent, "今天");
  assert.ok(String(tdTodayBtn.getAttribute("aria-label") || "").includes("今天"), "Today return link includes visible text in accessible name");
  assert.equal(tdNextBtn.hidden, false, "yesterday shows next/today nav button");
  assert.equal(tdNextBtn.getAttribute("aria-disabled"), null, "yesterday re-enables next chevron button");
  assert.ok(String(tdNextBtn.getAttribute("aria-label") || "").includes("今天"), "compact next chevron button exposes accessible today aria-label");

  // Return to today via › -> restores bottom summarize entry and returns › to disabled paired state
  tdNextBtn.dispatchEvent({ type: "click" });
  await new Promise((r) => setImmediate(r));
  await new Promise((r) => setImmediate(r));
  assert.equal(tdTodayBtn.hidden, true, "returning to today hides header Today return link");
  assert.equal(tdNextBtn.hidden, false, "returning to today keeps paired next chevron visible");
  assert.equal(tdNextBtn.getAttribute("aria-disabled"), "true", "returning to today re-disables next chevron");
  assert.equal(tdSecRecent.hidden, false);
  assert.equal(tdAskSummaryBtn.hidden, false, "non-empty today shows bottom summarize entry");

  // Navigate ‹ yesterday then jump directly back via header 「今天」 return link
  tdPrevBtn.dispatchEvent({ type: "click" });
  await new Promise((r) => setImmediate(r));
  await new Promise((r) => setImmediate(r));
  assert.equal(T.getState().todayViewDate, ydayStr);
  assert.equal(tdTodayBtn.hidden, false);
  tdTodayBtn.dispatchEvent({ type: "click" });
  await new Promise((r) => setImmediate(r));
  await new Promise((r) => setImmediate(r));
  assert.equal(T.getState().todayViewDate, "", "clicking header Today link returns to live today");
  assert.equal(tdTodayBtn.hidden, true, "header Today link hides after returning to today");
  assert.equal(tdNextBtn.getAttribute("aria-disabled"), "true", "next chevron disables again after returning to today via Today link");

  // 4b. Failed uncached date switch must clear stale _todayData, hide summarize entry & filter pill, and update heading
  failNextTodayDate = failDateStr;
  await T.loadTodayView(failDateStr);
  assert.equal(T.getState().todayData, null, "failed uncached date switch must clear stale _todayData");
  assert.equal(tdAskSummaryBtn.hidden, true, "error state must hide bottom summarize entry");
  assert.equal(tdRecentAttnFilter.hidden, true, "error state must hide Needs-you filter pill");
  assert.equal(tdEmpty.hidden, false, "error state shows retry notice");
  failNextTodayDate = "";
  await T.loadTodayView("");
  assert.equal(tdAskSummaryBtn.hidden, false);

  // 4c. Today view scroll must mark main obscured & NEVER trigger /api/chat/read (P0-1)
  apiCalls.length = 0;
  assert.equal(T.getState().obscured, true, "isMainChatObscuredForRead must be true while Today view is active");
  viewerEl.scrollTop = 560;
  viewerEl.dispatchEvent({ type: "scroll" });
  viewerEl.dispatchEvent({ type: "scrollend" });
  await new Promise((r) => setTimeout(r, 320));
  assert.ok(!apiCalls.some((u) => u.includes("/api/chat/read")), "scrolling in Today view must NEVER trigger /api/chat/read");

  // 5. Quoting a Today row populates composer reply context without leaving Today view; clicking row jumps into topic
  T.quoteRow(todayPayload.recent[0]);
  assert.equal(T.getState().todayViewActive, true, "quoting a row keeps Today view open");
  assert.equal(T.getState().replyTo?.entry, "e11", "quote sets reply anchor entry");
  assert.equal(T.getState().replyTo?.topic, "Query Planner", "quote preserves topic context");

  T.openRow(todayPayload.recent[0]);
  assert.equal(T.getState().todayViewActive, false, "clicking a row exits Today view");
  assert.equal(T.getState().activeThreadRoot, "e10", "clicking a row opens the topic");
  assert.equal(todayPane.hidden, true);
  assert.equal(tsbMobBack.getAttribute("aria-label"), "返回全部对话", "topic view mobile back button uses topic exit aria-label");

  // 6. Click 今日 again, then click 主对话 -> returns cleanly to Main
  tcTodayBtn.dispatchEvent({ type: "click" });
  await new Promise((r) => setImmediate(r));
  assert.equal(T.getState().todayViewActive, true);
  assert.equal(T.getState().activeThreadRoot, null);
  assert.equal(tsbMobBack.getAttribute("aria-label"), "返回主对话", "Today view mobile back button uses explicit Back to Main aria-label (V4)");
  tcMainBtn.dispatchEvent({ type: "click" });
  assert.equal(T.getState().todayViewActive, false);
  assert.equal(vCollie.classList.contains("is-today-view"), false);
  assert.equal(superThread.getAttribute("aria-hidden"), null, "exiting Today clears #super-thread aria-hidden");
  assert.equal(superThread.inert, false, "exiting Today clears #super-thread inert");
  assert.equal(tcMainBtn.classList.contains("is-selected"), true);
  assert.equal(todayMobBar.hidden, false);

  // 7. Mobile bar opens Today view too; onboarding & pre-auth gates hide BOTH #topic-crumb and #today-mob-bar (P0-3)
  T.setGates(true, false);
  assert.equal(topicCrumb.hidden, true, "onbGated=1 must hide #topic-crumb");
  assert.equal(todayMobBar.hidden, true, "onbGated=1 must hide #today-mob-bar");
  assert.equal(openTodayBtnEl.hidden, true, "onbGated=1 must hide #open-today-btn");
  T.setGates(false, true);
  assert.equal(topicCrumb.hidden, true, "cachePreAuth=true must hide #topic-crumb");
  assert.equal(todayMobBar.hidden, true, "cachePreAuth=true must hide #today-mob-bar");
  assert.equal(openTodayBtnEl.hidden, true, "cachePreAuth=true must hide #open-today-btn");
  T.setGates(false, false);
  assert.equal(topicCrumb.hidden, false);
  assert.equal(todayMobBar.hidden, false);
  assert.equal(openTodayBtnEl.hidden, false);

  openTodayBtnEl.dispatchEvent({ type: "click" });
  await new Promise((r) => setImmediate(r));
  assert.equal(T.getState().todayViewActive, true, "clicking mobile header #open-today-btn opens Today view");
  assert.equal(tsbMobBack.hidden, false, "mobile back button shown in Today view");
  tsbMobBack.dispatchEvent({ type: "click" });
  assert.equal(T.getState().todayViewActive, false);

  todayMobBar.dispatchEvent({ type: "click" });
  await new Promise((r) => setImmediate(r));
  assert.equal(T.getState().todayViewActive, true);
  assert.equal(tsbMobBack.hidden, false, "mobile back button shown in Today view");
  tsbMobBack.dispatchEvent({ type: "click" });
  assert.equal(T.getState().todayViewActive, false);

  // 8. Cross-route leave & return (#/collie?view=today -> #/auto -> #/collie) must NEVER deadlock #today-pane (P0-2)
  tcTodayBtn.dispatchEvent({ type: "click" });
  await new Promise((r) => setImmediate(r));
  assert.equal(T.getState().todayViewActive, true);
  loc.hash = "#/auto";
  T.route();
  assert.equal(T.getState().todayViewActive, false, "leaving #/collie to #/auto must exit Today view");
  assert.equal(todayPane.hidden, true, "#today-pane must be hidden after route leave");
  loc.hash = "#/collie";
  T.route();
  assert.equal(T.getState().todayViewActive, false, "returning to #/collie must stay in Main without deadlocking #today-pane");
  assert.equal(todayPane.hidden, true);

  // 9. jumpToEntry from Today view exits Today view cleanly (P0-2)
  tcTodayBtn.dispatchEvent({ type: "click" });
  await new Promise((r) => setImmediate(r));
  assert.equal(T.getState().todayViewActive, true);
  await T.jumpToEntry("e11");
  assert.equal(T.getState().todayViewActive, false, "jumpToEntry must exit Today view");
  assert.equal(todayPane.hidden, true);

  // 10. Cold reload #/collie?view=today while cachePreAuth=true queues pendingOpenToday and replays after auth (P1-10)
  T.setGates(false, true);
  loc.hash = "#/collie?view=today&date=" + ydayStr;
  T.route();
  assert.equal(T.getState().todayViewActive, false, "pre-auth must not enter Today view prematurely");
  assert.equal(T.getState().pendingOpenToday?.date, ydayStr, "pre-auth must queue pendingOpenToday with requested date");
  T.setGates(false, false);
  T.route();
  await new Promise((r) => setImmediate(r));
  assert.equal(T.getState().todayViewActive, true, "post-auth route replay must enter Today view");
  assert.equal(T.getState().todayViewDate, ydayStr, "post-auth replay must preserve requested historical date");

  // 11. Multi-item overflow protection: adaptive viewport caps + expand/collapse + full Copy Brief + zero stray quote arrow on done cards
  const countMatches = (html, token) => (String(html).match(new RegExp(token, "g")) || []).length;
  // 11a. Desktop 1440x900 tier -> 5/4/4
  sandbox.innerWidth = 1440; sandbox.innerHeight = 900;
  await T.loadTodayView(busyDateStr);
  assert.equal(tdCntRecent.textContent, "06", "recent header counter shows full total");
  assert.equal(tdCntDone.textContent, "06", "done header counter shows full total");
  assert.equal(tdCntTimers.textContent, "05", "timers header counter shows full total");
  assert.equal(countMatches(tdListRecent.innerHTML, "td-stream-item"), 5, "recent defaults to 5 items at 1440x900");
  assert.equal(countMatches(tdListDone.innerHTML, "td-done-card"), 4, "done defaults to 4 cards at 1440x900");
  assert.equal(countMatches(tdListTimers.innerHTML, "td-sched-item"), 4, "timers defaults to 4 items at 1440x900");
  assert.ok(!tdListDone.innerHTML.includes("td-quote-btn"), "done cards must NOT render redundant quote arrow in top-right");
  assert.equal(tdMoreRecent.hidden, false);
  assert.equal(tdMoreDone.hidden, false);
  assert.equal(tdMoreTimers.hidden, false);
  assert.ok(tdMoreRecent.innerHTML.includes("展开其余 1 项"));
  assert.ok(tdMoreDone.innerHTML.includes("展开其余 2 项"));
  assert.ok(tdMoreTimers.innerHTML.includes("展开其余 1 项"));

  // 11b. Desktop 1200x2000 tall tier -> 8/6/6 (all 6/6/5 fit -> expand buttons auto-hidden)
  sandbox.innerWidth = 1200; sandbox.innerHeight = 2000;
  sandbox.dispatchEvent?.({ type: "resize" });
  await T.loadTodayView(busyDateStr);
  assert.equal(countMatches(tdListRecent.innerHTML, "td-stream-item"), 6, "tall tier shows all 6 recent items");
  assert.equal(countMatches(tdListDone.innerHTML, "td-done-card"), 6, "tall tier shows all 6 done cards");
  assert.equal(countMatches(tdListTimers.innerHTML, "td-sched-item"), 5, "tall tier shows all 5 timers");
  assert.equal(tdMoreRecent.hidden, true, "overflow <= 0 hides recent expand button");
  assert.equal(tdMoreDone.hidden, true, "overflow <= 0 hides done expand button");
  assert.equal(tdMoreTimers.hidden, true, "overflow <= 0 hides timers expand button");

  // 11c. Mobile 390x844 (< 768px) -> fixed 3/2/4 even if height is tall
  sandbox.innerWidth = 390; sandbox.innerHeight = 1600;
  await T.loadTodayView(busyDateStr);
  assert.equal(countMatches(tdListRecent.innerHTML, "td-stream-item"), 3, "mobile stays compact 3 recent items");
  assert.equal(countMatches(tdListDone.innerHTML, "td-done-card"), 2, "mobile stays compact 2 done cards");
  assert.equal(countMatches(tdListTimers.innerHTML, "td-sched-item"), 4, "mobile stays compact 4 timers");

  // 11d. Desktop compact 1440x800 (< 900px) -> 3/2/4
  sandbox.innerWidth = 1440; sandbox.innerHeight = 800;
  await T.loadTodayView(busyDateStr);
  assert.equal(countMatches(tdListRecent.innerHTML, "td-stream-item"), 3, "recent defaults to compact 3 items at <900px");
  assert.equal(countMatches(tdListDone.innerHTML, "td-done-card"), 2, "done defaults to symmetrical 2 compact cards at <900px");
  assert.equal(countMatches(tdListTimers.innerHTML, "td-sched-item"), 4, "timers defaults to compact 4 items at <900px");
  assert.equal(tdMoreRecent.hidden, false);
  assert.equal(tdMoreDone.hidden, false);
  assert.equal(tdMoreTimers.hidden, false);
  assert.equal(tdMoreRecent.getAttribute("aria-expanded"), "false");
  assert.equal(tdMoreDone.getAttribute("aria-expanded"), "false");
  assert.equal(tdMoreTimers.getAttribute("aria-expanded"), "false");
  assert.ok(tdMoreRecent.innerHTML.includes("展开其余 3 项"));
  assert.ok(tdMoreDone.innerHTML.includes("展开其余 4 项"));
  assert.ok(tdMoreTimers.innerHTML.includes("展开其余 1 项"));

  // Expand done section -> 6 cards, aria-expanded="true", label "收起"; recent/timers stay at 3/4
  tdMoreDone.dispatchEvent({ type: "click" });
  assert.equal(countMatches(tdListDone.innerHTML, "td-done-card"), 6, "clicking expand reveals all 6 done cards");
  assert.equal(tdMoreDone.getAttribute("aria-expanded"), "true");
  assert.ok(tdMoreDone.innerHTML.includes("收起"));
  assert.equal(countMatches(tdListRecent.innerHTML, "td-stream-item"), 3, "expanding done leaves recent collapsed");
  assert.equal(countMatches(tdListTimers.innerHTML, "td-sched-item"), 4, "expanding done leaves timers collapsed");

  // Collapse done section back to 2 (locks manual collapsed state)
  tdMoreDone.dispatchEvent({ type: "click" });
  assert.equal(countMatches(tdListDone.innerHTML, "td-done-card"), 2, "clicking collapse returns done to 2 cards");
  assert.equal(tdMoreDone.getAttribute("aria-expanded"), "false");
  assert.ok(tdMoreDone.innerHTML.includes("展开其余 4 项"));

  // Resizing to taller viewport MUST NOT jump manually collapsed done section back open
  sandbox.innerWidth = 1440; sandbox.innerHeight = 1100;
  sandbox.dispatchEvent({ type: "resize" });
  await new Promise((r) => setTimeout(r, 170));
  assert.equal(countMatches(tdListDone.innerHTML, "td-done-card"), 2, "manual collapse lock survives debounced resize growth");
  assert.equal(countMatches(tdListRecent.innerHTML, "td-stream-item"), 5, "unlocked recent adapts to 5 via debounced resize at vh=1100");

  // P1-4: Re-expand -> change tier (tall 1200x2000 -> done cap=6) -> collapse records NEW tier cap (6), not stale 2
  tdMoreDone.dispatchEvent({ type: "click" });
  assert.equal(countMatches(tdListDone.innerHTML, "td-done-card"), 6, "re-expanding done reveals all 6 cards");
  sandbox.innerWidth = 1200; sandbox.innerHeight = 2000;
  sandbox.dispatchEvent({ type: "resize" });
  await new Promise((r) => setTimeout(r, 170));
  assert.equal(tdMoreDone.hidden, true, "at tall tier (cap=6) total=6 hides done button");

  // P1-4: Shrink from tall tier to mobile (<768px) strictly caps done at mobile compact limit (2)
  sandbox.innerWidth = 390; sandbox.innerHeight = 844;
  sandbox.dispatchEvent({ type: "resize" });
  await new Promise((r) => setTimeout(r, 170));
  // Even if manually collapsed earlier at vh=1100 (4), mobile (<768px) must cap at 2
  tdMoreDone.dispatchEvent({ type: "click" }); // collapse at 390x844
  assert.equal(countMatches(tdListDone.innerHTML, "td-done-card"), 2, "mobile collapse strictly caps done at 2");
  assert.equal(tdMoreDone.hidden, false, "mobile shows expand button for remaining 4 done cards");

  sandbox.innerWidth = 1440; sandbox.innerHeight = 800;
  await T.loadTodayView(busyDateStr);

  // Expand recent & timers, then switch date -> expansion state resets cleanly
  tdMoreRecent.dispatchEvent({ type: "click" });
  tdMoreTimers.dispatchEvent({ type: "click" });
  assert.equal(countMatches(tdListRecent.innerHTML, "td-stream-item"), 6);
  assert.equal(countMatches(tdListTimers.innerHTML, "td-sched-item"), 5);
  await T.loadTodayView(ydayStr);
  await T.loadTodayView(busyDateStr);
  assert.equal(countMatches(tdListRecent.innerHTML, "td-stream-item"), 3, "switching dates resets expanded recent state");
  assert.equal(countMatches(tdListTimers.innerHTML, "td-sched-item"), 4, "switching dates resets expanded timers state");

  // 12. Cut 1: Entering Today view auto-hides Notebook & header button WITHOUT mutating user preference; exiting restores exact prior state
  T.exitTodayView({ immediate: true });
  T.setNotesPref("threads");
  assert.equal(T.getState().notesOpen, true, "desktop Notebook starts open per user preference");
  assert.equal(notesPaneEl.classList.contains("is-hidden"), false);
  assert.equal(vCollie.classList.contains("has-notes"), true);
  assert.equal(openNotesBtnEl.hidden, false);

  tcTodayBtn.dispatchEvent({ type: "click" });
  await new Promise((r) => setImmediate(r));
  assert.equal(T.getState().todayViewActive, true);
  assert.equal(T.getState().notesOpen, true, "Today view keeps Notebook open per user preference");
  assert.equal(notesPaneEl.classList.contains("is-hidden"), false, "#notes-pane stays visible in Today view");
  assert.equal(vCollie.classList.contains("has-notes"), true, "#v-collie keeps has-notes shift so Main/Today/Topic share exact 0px center");
  assert.equal(T.getState().sidePanePref, "threads", "entering Today view must NOT mutate persisted sidePanePref");
  assert.notEqual(lsMap.get("collie.sidePane"), JSON.stringify("none"), "localStorage sidePane must NOT be overwritten to none");

  // Returning to Main keeps Notebook open
  tcMainBtn.dispatchEvent({ type: "click" });
  assert.equal(T.getState().todayViewActive, false);
  assert.equal(T.getState().notesOpen, true, "returning to Main keeps user's open Notebook");
  assert.equal(notesPaneEl.classList.contains("is-hidden"), false);
  assert.equal(vCollie.classList.contains("has-notes"), true);
  assert.equal(openNotesBtnEl.hidden, false);

  // Entering a Topic from Today also keeps Notebook open
  tcTodayBtn.dispatchEvent({ type: "click" });
  await new Promise((r) => setImmediate(r));
  assert.equal(T.getState().notesOpen, true);
  T.openRow(todayPayload.recent[0]);
  assert.equal(T.getState().todayViewActive, false);
  assert.equal(T.getState().activeThreadRoot, "e10");
  assert.equal(T.getState().notesOpen, true, "entering a Topic from Today keeps user's open Notebook");
  assert.equal(notesPaneEl.classList.contains("is-hidden"), false);

  // When user explicitly closed Notebook ("none"), Today and returning to Main keep Notebook closed
  tcMainBtn.dispatchEvent({ type: "click" });
  T.setNotesPref("none");
  assert.equal(T.getState().notesOpen, false);
  assert.equal(notesPaneEl.classList.contains("is-hidden"), true);
  assert.equal(openNotesBtnEl.hidden, false);
  tcTodayBtn.dispatchEvent({ type: "click" });
  await new Promise((r) => setImmediate(r));
  assert.equal(T.getState().notesOpen, false, "user-closed Notebook stays closed in Today view");
  tcMainBtn.dispatchEvent({ type: "click" });
  assert.equal(T.getState().notesOpen, false, "user-closed Notebook must stay closed after leaving Today");
  assert.equal(notesPaneEl.classList.contains("is-hidden"), true);
  assert.equal(openNotesBtnEl.hidden, false);

  // 13. P1-2: Cross-timezone server ahead of browser across midnight (server today = tomorrowStr, browser local = todayStr)
  // Clicking ‹ 昨天 must NOT loop back to server today or contaminate server yesterday's cache.
  T.clearTodayCache();
  serverTzAheadMode = true;
  apiCalls.length = 0;
  tcTodayBtn.dispatchEvent({ type: "click" });
  await new Promise((r) => setImmediate(r));
  await new Promise((r) => setImmediate(r));
  assert.equal(T.getState().todayData?.date, tomorrowStr, "server today date (UTC+8 ahead) must render verbatim");
  assert.equal(T.getState().serverTodayYMD, tomorrowStr, "server anchor date must record server today, not browser local date");
  assert.equal(tdPrevBtn.dataset.tdDate, todayStr, "yesterday button points to server prev_date (which equals browser local today)");

  apiCalls.length = 0;
  tdPrevBtn.dispatchEvent({ type: "click" });
  await new Promise((r) => setImmediate(r));
  await new Promise((r) => setImmediate(r));
  assert.equal(T.getState().todayViewDate, todayStr, "clicking yesterday when server is ahead must preserve server yesterday date instead of resetting to empty");
  assert.ok(apiCalls.some((u) => u === "/api/super/today?date=" + todayStr), "must request explicit ?date=<server-yesterday> without looping back to bare /api/super/today");
  assert.equal(T.getState().todayData?.date, todayStr, "must render server yesterday payload without cache contamination from server today");
  assert.equal(T.getState().todayData?.is_today, false);
  assert.equal(tdEmpty.hidden, false, "empty server yesterday renders empty state (not contaminated server today items)");
  assert.equal(tdTodayBtn.hidden, false, "server yesterday displays subtle Today return link");
  assert.equal(tdTodayBtn.dataset.tdDate, tomorrowStr, "header Today return link targets server today date");
  assert.equal(tdNextBtn.hidden, false, "server yesterday displays next button back to server today");
  assert.equal(tdNextBtn.getAttribute("aria-disabled"), null, "server yesterday clears aria-disabled on next button");
  assert.ok(String(tdNextBtn.getAttribute("aria-label") || "").includes("今天"), "next button matching server today exposes accessible label with 今天");
  assert.ok(tdEmpty.innerHTML.includes('data-td-go-date="' + tomorrowStr + '"'), "empty state back-to-today CTA targets server today date");

  // Clicking 今天 › returns to server live today (todayViewDate === "")
  apiCalls.length = 0;
  tdNextBtn.dispatchEvent({ type: "click" });
  await new Promise((r) => setImmediate(r));
  await new Promise((r) => setImmediate(r));
  assert.equal(T.getState().todayViewDate, "", "navigating to server today normalizes todayViewDate to empty");
  assert.ok(apiCalls.some((u) => u === "/api/super/today"), "returning to server today fetches bare /api/super/today");
  assert.equal(T.getState().todayData?.date, tomorrowStr);
  serverTzAheadMode = false;
  T.clearTodayCache();

  // 14. Today view shares unified Notebook behavior with Main/Topic views
  T.setNotesPref("threads");
  T.setDrawerSlot("sidebar");
  appEl.classList.add("has-file", "has-drawer");
  assert.equal(T.getState().todayViewActive, true);
  assert.equal(T.canRecallLeftNotes(), true, "_canRecallLeftNotes stays enabled in Today view when user keeps Notebook open");
  T.exitTodayView({ immediate: true });
  assert.equal(T.canRecallLeftNotes(), true, "_canRecallLeftNotes remains true after leaving Today view");
  appEl.classList.remove("has-file", "has-drawer");

  // 15. Boot/refresh on #/collie?view=today respects user's Notebook preference (zero forced hide)
  T.setNotesPref("threads");
  T.resetForBootSim();
  apiCalls.length = 0;
  T.setGates(false, true);
  loc.hash = "#/collie?view=today";
  T.route();
  assert.ok(T.getState().pendingOpenToday, "snapCache pre-auth route() queues pendingOpenToday");
  assert.equal(apiCalls.filter((u) => u === "/api/super/notebook").length, 0, "snapCache pre-auth boot must NOT fetch /api/super/notebook");

  T.resetForBootSim();
  apiCalls.length = 0;
  T.setGates(false, false);
  loc.hash = "#/collie?view=today";
  T.route();
  await new Promise((r) => setImmediate(r));
  assert.equal(T.getState().todayViewActive, true, "cold boot on #/collie?view=today enters Today view directly");
  assert.equal(T.getState().notesOpen, true, "cold boot on #/collie?view=today keeps Notebook open per user preference");

  tcMainBtn.dispatchEvent({ type: "click" });
  await new Promise((r) => setImmediate(r));
  assert.equal(T.getState().todayViewActive, false);
  assert.equal(T.getState().notesOpen, true, "leaving direct-boot Today view keeps user Notebook open");

  // 16. Quiet fold (N===0 hidden/zero-placeholder vs N>0 single-line collapsed -> expand) + bilingual error_kind localization
  tcTodayBtn.dispatchEvent({ type: "click" });
  await new Promise((r) => setImmediate(r));
  // todayPayload has no quiet items -> #td-quiet must stay hidden & empty with zero placeholder
  assert.equal(tdQuiet.hidden, true, "N===0 must hide #td-quiet completely");
  assert.equal(tdQuietBtn.innerHTML, "", "N===0 must leave #td-quiet-btn empty");
  assert.equal(tdQuietList.hidden, true, "N===0 must keep #td-quiet-list hidden");

  // Load quietPayload (2 quiet runs + 1 error_kind=rate_limit attn item) in zh mode
  await T.loadTodayView(quietDateStr);
  assert.equal(tdQuiet.hidden, false, "N>0 shows single-line #td-quiet toggle");
  assert.equal(tdQuietBtn.getAttribute("aria-expanded"), "false", "quiet fold defaults to collapsed");
  assert.ok(tdQuietBtn.innerHTML.includes("另有 2 项静默巡检无事发生"), "zh quiet toggle copy matches spec");
  assert.equal(tdQuietList.hidden, true, "collapsed quiet list is hidden");
  assert.equal(tdQuietList.innerHTML, "", "collapsed quiet list renders zero items");
  assert.ok(tdListRecent.innerHTML.includes("td-summary is-err") && tdListRecent.innerHTML.includes("请求过于频繁，稍后会自动重试"), "zh localized friendly error renders with is-err class");
  assert.equal(tdRecentAttnFilter.hidden, false, "attn item reveals Needs-you filter pill");
  assert.ok(tdRecentAttnFilter.innerHTML.includes("只看等我 · 1"), "zh filter pill renders 只看等我 · N");

  // Click to expand in-place -> 2 rows with time + name + localized reason
  tdQuietBtn.dispatchEvent({ type: "click" });
  assert.equal(tdQuietBtn.getAttribute("aria-expanded"), "true", "clicking quiet toggle sets aria-expanded=true");
  assert.equal(tdQuietList.hidden, false, "expanded quiet list is visible");
  assert.equal(countMatches(tdQuietList.innerHTML, "td-quiet-item"), 2, "expanded quiet list renders 2 items");
  assert.ok(tdQuietList.innerHTML.includes("13:00") && tdQuietList.innerHTML.includes("Dependency drift check") && tdQuietList.innerHTML.includes("检查脚本无新增输出"), "custom check_cmd quiet row renders time, name, reason");
  assert.ok(tdQuietList.innerHTML.includes("09:30") && tdQuietList.innerHTML.includes("滞留事项轻提醒") && tdQuietList.innerHTML.includes("未检测到需汇报事项"), "builtin quiet row renders localized name and reason");

  // Switch to English -> friendly error, quiet toggle, builtin title, filter pill, and bottom summary label all localize
  sandbox.CollieI18n.setLang("en");
  sandbox.dispatchEvent({ type: "collie:lang" });
  assert.ok(tdQuietBtn.innerHTML.includes("2 more with nothing to report"), "en quiet toggle copy matches spec");
  assert.ok(tdQuietList.innerHTML.includes("Stale item nudge") && tdQuietList.innerHTML.includes("Checked — no changes") && tdQuietList.innerHTML.includes("No signals to report"), "en quiet rows localize builtin title and reasons without raw check_cmd");
  assert.ok(tdListRecent.innerHTML.includes("Rate limited — retrying shortly"), "en friendly error localizes error_kind");
  assert.ok(tdRecentAttnFilter.innerHTML.includes("Needs you · 1"), "en filter pill renders Needs you · N");
  assert.equal(tdAskSummaryLbl.textContent, "Summarize day", "en header summarize button localizes cleanly");

  // Switching date resets quiet expansion to collapsed
  sandbox.CollieI18n.setLang("zh");
  await T.loadTodayView(ydayStr);
  assert.equal(tdQuiet.hidden, true);
  await T.loadTodayView(quietDateStr);
  assert.equal(tdQuietBtn.getAttribute("aria-expanded"), "false", "switching dates resets quiet fold to collapsed");
  assert.equal(tdQuietList.hidden, true);
  T.exitTodayView({ immediate: true });

  // 16b. On-demand Just-happened Needs-you filter pill (bypasses default 5-item cap, auto-resets on date/exit/0-attn)
  //      and understated bottom "Ask Collie to summarize this day" prefill (focuses input, NEVER auto-sends)
  sandbox.innerWidth = 1440; sandbox.innerHeight = 900; // desktop recent cap = 5
  tcTodayBtn.dispatchEvent({ type: "click" });
  await new Promise((r) => setImmediate(r));
  const mixedDate = "2026-12-23";
  const mixedPayload = {
    date: mixedDate,
    is_today: false,
    prev_date: "2026-12-22",
    next_date: todayStr,
    recent: Array.from({ length: 10 }, (_, i) => ({
      topic: (i < 6 ? "Decision " : "Update ") + (i + 1),
      title: (i < 6 ? "Decision " : "Update ") + (i + 1),
      root_id: "em" + i,
      latest_id: "em" + i,
      latest_at: nowD.toISOString(),
      time: "14:" + pad2(50 - i),
      summary: "Item summary " + (i + 1),
      status: i < 6 ? "attn" : (i === 6 ? "running" : "active"),
    })),
    done: [],
    remaining_timers: [],
    quiet: [],
    stats: { recent_count: 10, done_count: 0, artifact_count: 0, remaining_timer_count: 0, quiet_count: 0, open_pending_count: 6, active_worker_count: 1, wrapped_up: false },
  };
  T.renderTodayView(mixedPayload);
  assert.equal(tdRecentAttnFilter.hidden, false, "6 attn items reveal Needs-you filter pill");
  assert.equal(tdRecentAttnFilter.getAttribute("aria-pressed"), "false");
  assert.ok(tdRecentAttnFilter.innerHTML.includes("只看等我 · 6"));
  assert.equal(countMatches(tdListRecent.innerHTML, "td-stream-item"), 5, "default unfiltered view obeys 5-item cap");
  assert.equal(tdMoreRecent.hidden, false, "default unfiltered view shows expand button");

  // Toggle ON -> shows all 6 attn items bypassing 5-item cap, hides expand button
  tdRecentAttnFilter.dispatchEvent({ type: "click" });
  assert.equal(T.getState().recentAttnOnly, true);
  assert.equal(tdRecentAttnFilter.getAttribute("aria-pressed"), "true");
  assert.equal(countMatches(tdListRecent.innerHTML, "td-stream-item"), 6, "Needs-you filter shows all 6 attn items without 5-item cap");
  assert.ok(!tdListRecent.innerHTML.includes("Update 7"), "non-attn items are hidden while Needs-you filter is active");
  assert.equal(tdMoreRecent.hidden, true, "expand button hides while Needs-you filter is active");
  assert.equal(tdCollapseRecent.hidden, true, "collapse button hides while Needs-you filter is active");

  // Toggle OFF -> restores full list (capped at 5) and expand button
  tdRecentAttnFilter.dispatchEvent({ type: "click" });
  assert.equal(T.getState().recentAttnOnly, false);
  assert.equal(tdRecentAttnFilter.getAttribute("aria-pressed"), "false");
  assert.equal(countMatches(tdListRecent.innerHTML, "td-stream-item"), 5, "toggling filter off restores capped full list");
  assert.equal(tdMoreRecent.hidden, false, "toggling filter off restores expand button");

  // Toggle ON again, then attn drops to 0 on refresh -> auto-resets filter off, hides pill,
  // and caches normalized f:0 sig so immediate 304/same-payload re-render does ZERO DOM rebuilds (P1-2)
  tdRecentAttnFilter.dispatchEvent({ type: "click" });
  assert.equal(T.getState().recentAttnOnly, true);
  const resolvedMixed = {
    ...mixedPayload,
    recent: mixedPayload.recent.map((it) => ({ ...it, status: "active" })),
  };
  T.renderTodayView(resolvedMixed);
  assert.equal(T.getState().recentAttnOnly, false, "when attn count drops to 0, filter auto-resets off");
  assert.equal(tdRecentAttnFilter.hidden, true, "when attn count drops to 0, filter pill hides");
  assert.equal(countMatches(tdListRecent.innerHTML, "td-stream-item"), 5, "auto-reset restores regular recent items");
  assert.ok(T.getTodayRenderedSig().includes("|f:0|"), "P1-2: cached _todayRenderedSig must record normalized f:0, never stale f:1");
  const rebuiltOnSamePayload = T.renderTodayView(resolvedMixed);
  assert.equal(rebuiltOnSamePayload, false, "P1-2: subsequent 304/same-payload render after 0-attn reset must skip DOM rebuild");

  // P1-2: error render resets _todayRecentAttnOnly cleanly
  T.renderTodayView(mixedPayload);
  tdRecentAttnFilter.dispatchEvent({ type: "click" });
  assert.equal(T.getState().recentAttnOnly, true);
  T.renderTodayView(null, "Load error");
  assert.equal(T.getState().recentAttnOnly, false, "P1-2: error render resets _todayRecentAttnOnly to false");
  assert.equal(tdRecentAttnFilter.hidden, true);

  // P1-2: hash-driven date switch via route() resets _todayRecentAttnOnly synchronously
  T.renderTodayView(mixedPayload);
  tdRecentAttnFilter.dispatchEvent({ type: "click" });
  assert.equal(T.getState().recentAttnOnly, true);
  loc.hash = "#/collie?view=today&date=" + ydayStr;
  T.route();
  assert.equal(T.getState().recentAttnOnly, false, "P1-2: hash-driven date switch resets _todayRecentAttnOnly synchronously");
  await new Promise((r) => setImmediate(r));
  await new Promise((r) => setImmediate(r));
  assert.equal(T.getState().recentAttnOnly, false);
  assert.equal(tdRecentAttnFilter.hidden, true);

  // Toggle ON again, then switch date via loadTodayView -> filter resets cleanly
  T.renderTodayView(mixedPayload);
  tdRecentAttnFilter.dispatchEvent({ type: "click" });
  assert.equal(T.getState().recentAttnOnly, true);
  await T.loadTodayView(ydayStr);
  assert.equal(T.getState().recentAttnOnly, false, "date switch resets Needs-you filter");
  assert.equal(tdRecentAttnFilter.hidden, true);

  // Toggle ON again, then click bottom "让 Collie 总结这一天" -> exits Today, resets filter, prefills & focuses #super-input, NEVER sends
  T.renderTodayView(mixedPayload);
  tdRecentAttnFilter.dispatchEvent({ type: "click" });
  assert.equal(T.getState().recentAttnOnly, true);
  const superInp = getEl("super-input", "TEXTAREA");
  superInp.value = "";
  let superFocused = false;
  let selRange = null;
  superInp.focus = () => { superFocused = true; doc.activeElement = superInp; };
  superInp.setSelectionRange = (a, b) => { selRange = [a, b]; };
  apiCalls.length = 0;
  tdAskSummaryBtn.dispatchEvent({ type: "click" });
  assert.equal(T.getState().todayViewActive, false, "clicking bottom summarize entry exits Today view back to Main");
  assert.equal(T.getState().recentAttnOnly, false, "exiting Today via summarize entry resets Needs-you filter");
  assert.equal(todayPane.hidden, true);
  assert.ok(superInp.value.includes(mixedDate) && superInp.value.includes("核心进展"), "prefills selected historical date summary prompt in zh");
  assert.equal(superFocused, true, "focuses #super-input after prefilling");
  assert.deepEqual(selRange, [superInp.value.length, superInp.value.length], "places caret at end of prefilled prompt");
  assert.ok(!apiCalls.some((u) => u.includes("/api/super/send") || u.includes("/api/super/chat")), "must NEVER auto-send message on summarize click");

  // P1-1a: Active quote replyTo (e.g. from Today row [data-td-quote]) is cleared BEFORE exitTodayView so summary routes to Main
  tcTodayBtn.dispatchEvent({ type: "click" });
  await new Promise((r) => setImmediate(r));
  await new Promise((r) => setImmediate(r));
  superInp.value = "顺便检查下延迟";
  T.quoteRow(todayPayload.recent[0]);
  assert.equal(T.getState().replyTo?.entry, "e11");
  assert.equal(T.getState().replyTo?.mode, "quote");
  tdAskSummaryBtn.dispatchEvent({ type: "click" });
  assert.equal(T.getState().todayViewActive, false);
  assert.equal(T.getState().replyTo, null, "P1-1: active quote replyTo must be cleared so day summary does not misroute into quoted topic");
  assert.ok(superInp.value.includes(todayStr) && superInp.value.includes("顺便检查下延迟"), "P1-1: quote mode preserves existing main-chat draft below summary prompt");

  // P1-1b: Active supplement replyTo stashes inline decision draft cleanly & clears replyTo BEFORE exitTodayView (aligned with repSig)
  superInp.value = "保留旧分页实现";
  T.setReply({ id: "e20", role: "collie", text: "Audit release", topic: "Release Audit" }, { mode: "supplement", focus: false });
  assert.equal(T.getState().replyTo?.mode, "supplement");
  tcTodayBtn.dispatchEvent({ type: "click" });
  await new Promise((r) => setImmediate(r));
  await new Promise((r) => setImmediate(r));
  let renderSuperCallsOnSupExit = 0;
  const unhookSupExit = T.hookSuperRender(() => { renderSuperCallsOnSupExit++; });
  tdAskSummaryBtn.dispatchEvent({ type: "click" });
  unhookSupExit();
  assert.equal(T.getState().todayViewActive, false);
  assert.equal(T.getState().replyTo, null, "P1-1: active supplement replyTo must be cleared before exitTodayView");
  assert.equal(T.getInlineDraft("e20"), "保留旧分页实现", "P1-1: supplement draft must be preserved via setInlineDraft");
  assert.ok(superInp.value.includes(todayStr) && !superInp.value.includes("保留旧分页实现"), "P1-1: supplement draft must NOT contaminate day summary prompt");
  assert.ok(renderSuperCallsOnSupExit >= 1, "P1-1: clearing supplement replyTo before exitTodayView invalidates repSig and re-renders Main cleanly");

  // P1-1c: disabled / onbGated / cachePreAuth guards prevent exiting Today or mutating input/replyTo
  superInp.value = "kept-draft";
  tcTodayBtn.dispatchEvent({ type: "click" });
  await new Promise((r) => setImmediate(r));
  await new Promise((r) => setImmediate(r));
  T.quoteRow(todayPayload.recent[0]);
  superInp.disabled = true;
  superFocused = false;
  assert.equal(T.prefillTodaySummaryToMain(), false, "P1-1: disabled #super-input must block prefillTodaySummaryToMain");
  assert.equal(T.getState().todayViewActive, true, "P1-1: disabled #super-input stays in Today view");
  assert.equal(superInp.value, "kept-draft", "P1-1: disabled #super-input leaves draft untouched");
  assert.equal(T.getState().replyTo?.entry, "e11", "P1-1: disabled #super-input leaves replyTo untouched");
  assert.equal(superFocused, false);
  superInp.disabled = false;

  T.setGates(true, false);
  assert.equal(T.prefillTodaySummaryToMain(), false, "P1-1: onbGated=1 must block prefillTodaySummaryToMain");
  assert.equal(T.getState().todayViewActive, true);
  assert.equal(superInp.value, "kept-draft");
  T.setGates(false, true);
  assert.equal(T.prefillTodaySummaryToMain(), false, "P1-1: cachePreAuth=true must block prefillTodaySummaryToMain");
  assert.equal(T.getState().todayViewActive, true);
  T.setGates(false, false);
  T.setReply(null);
  T.exitTodayView({ immediate: true });

  // Test English today summary prefill as well
  sandbox.CollieI18n.setLang("en");
  superInp.value = "";
  superFocused = false;
  tcTodayBtn.dispatchEvent({ type: "click" });
  await new Promise((r) => setImmediate(r));
  await new Promise((r) => setImmediate(r));
  assert.equal(tdAskSummaryLbl.textContent, "Summarize day");
  tdAskSummaryBtn.dispatchEvent({ type: "click" });
  assert.equal(T.getState().todayViewActive, false);
  assert.ok(superInp.value.includes("Summarize today") && superInp.value.includes(todayStr), "prefills today summary prompt in en");
  assert.equal(superFocused, true);
  superInp.value = "";
  sandbox.CollieI18n.setLang("zh");

  // 17. Plan A perf & UX contracts: ETag 304, hot-switch 0/1 DOM rebuild, desktop idle pre-warm,
  //     cold 3-row skeleton, symmetric 180ms transition (no no-notes-anim), exitTodayView non-force deferMenu,
  //     and Topic -> Today forToday: true skipping redundant Notebook redraws.
  T.clearTodayCache();
  todayEtagMode = true;
  todayEtagRev = 10;
  idleCallbacks.length = 0;
  apiCalls.length = 0;
  apiCallHeaders.length = 0;

  // 17a. Desktop scheduleTodayRefresh arms requestIdleCallback silent pre-warm
  T.scheduleTodayRefresh("sig-boot-1");
  assert.equal(idleCallbacks.length, 1, "desktop scheduleTodayRefresh queues requestIdleCallback pre-warm");
  assert.equal(apiCalls.filter((u) => u.startsWith("/api/super/today")).length, 0, "pre-warm waits for idle callback instead of blocking first paint");
  idleCallbacks[0].fn({ didTimeout: false, timeRemaining: () => 12 });
  await new Promise((r) => setImmediate(r));
  await new Promise((r) => setImmediate(r));
  assert.equal(apiCalls.filter((u) => u === "/api/super/today").length, 1, "idle pre-warm fetches /api/super/today once");
  assert.equal(T.getState().todayViewActive, false, "idle pre-warm stays silent without entering Today view");

  // 17b. First click after pre-warm hits cache immediately (no skeleton, 1 DOM write) + 304 ETag (0 extra rebuilds)
  let recentHtmlWrites = 0;
  const origDesc = Object.getOwnPropertyDescriptor(tdListRecent, "innerHTML");
  Object.defineProperty(tdListRecent, "innerHTML", {
    configurable: true,
    get() { return origDesc.get.call(this); },
    set(v) { recentHtmlWrites++; return origDesc.set.call(this, v); },
  });
  let noNotesAnimAdds = 0;
  const origColAdd = vCollie.classList.add;
  vCollie.classList.add = (...cs) => {
    if (cs.includes("no-notes-anim")) noNotesAnimAdds++;
    return origColAdd(...cs);
  };
  T.setNotesPref("threads");
  noNotesAnimAdds = 0;
  recentHtmlWrites = 0;
  apiCallHeaders.length = 0;
  tcTodayBtn.dispatchEvent({ type: "click" });
  await new Promise((r) => setImmediate(r));
  await new Promise((r) => setImmediate(r));
  assert.equal(noNotesAnimAdds, 0, "interactive enterTodayView must NOT add no-notes-anim (prevents 2-frame double-flash)");
  assert.equal(vCollie.classList.contains("is-today-trans"), true, "interactive enterTodayView arms 180ms is-today-trans");
  assert.equal(recentHtmlWrites, 1, "first click after pre-warm renders DOM exactly once (304 skips rebuild)");
  const etagReq = apiCallHeaders.find((x) => x.url === "/api/super/today");
  assert.ok(etagReq && etagReq.headers["If-None-Match"], "loadTodayView sends If-None-Match via etagKey");
  assert.ok(!T.getTodaySkel() || T.getTodaySkel().hidden, "pre-warmed first click shows zero loading skeleton");

  // 17c. Interactive exitTodayView calls renderSuper WITHOUT force: true and WITH deferMenu: true
  const renderSuperCalls = [];
  const unhookSuper = T.hookSuperRender((o) => renderSuperCalls.push(o));
  noNotesAnimAdds = 0;
  tcMainBtn.dispatchEvent({ type: "click" });
  unhookSuper();
  assert.equal(noNotesAnimAdds, 0, "interactive exitTodayView must NOT add no-notes-anim");
  assert.equal(vCollie.classList.contains("is-today-trans"), true, "interactive exitTodayView arms 180ms is-today-trans");
  assert.equal(renderSuperCalls.length, 1, "exitTodayView calls renderSuper once");
  assert.ok(!renderSuperCalls[0]?.force, "exitTodayView must NOT pass force: true to renderSuper");
  assert.equal(renderSuperCalls[0]?.deferMenu, true, "interactive exitTodayView passes deferMenu: true to renderSuper");

  // 17d. Hot switch back to Today (unchanged 304) performs 0 DOM rebuilds; changed payload (200) performs 1 DOM rebuild
  recentHtmlWrites = 0;
  tcTodayBtn.dispatchEvent({ type: "click" });
  await new Promise((r) => setImmediate(r));
  await new Promise((r) => setImmediate(r));
  assert.equal(recentHtmlWrites, 0, "unchanged hot switch back to Today performs 0 DOM rebuilds");

  // Now simulate server payload change (new ETag + modified summary)
  todayEtagRev = 11;
  const origSummary = todayPayload.recent[0].summary;
  todayPayload.recent[0].summary = "Updated p99 latency to 18ms.";
  tcMainBtn.dispatchEvent({ type: "click" });
  recentHtmlWrites = 0;
  tcTodayBtn.dispatchEvent({ type: "click" });
  await new Promise((r) => setImmediate(r));
  await new Promise((r) => setImmediate(r));
  assert.equal(recentHtmlWrites, 1, "changed hot switch rebuilds DOM exactly once (never 3 times)");
  todayPayload.recent[0].summary = origSummary;

  // 17e. Cold uncached historical date: clears boundary timer immediately, shows 3-row skeleton with today.loading,
  //      and concurrent silent refreshes (succeeding or failing) NEVER preempt foreground load or leave aria-busy stuck
  assert.ok(T.getBoundaryTimer() !== 0, "live Today arms boundary refresh timer");
  const coldDate = fmtYMD(new Date(nowD.getFullYear(), nowD.getMonth(), nowD.getDate() - 9));
  const coldFailDate = fmtYMD(new Date(nowD.getFullYear(), nowD.getMonth(), nowD.getDate() - 10));
  let resolveCold = null;
  let rejectSilent = false;
  const origFetch = sandbox.fetch;
  sandbox.fetch = (u, o) => {
    const s = String(u);
    if (s.includes("date=" + coldDate)) {
      return new Promise((res) => { resolveCold = () => res(origFetch(u, o)); });
    }
    if (s.includes("date=" + coldFailDate)) {
      return new Promise((_res, rej) => { resolveCold = () => rej(new Error("net down")); });
    }
    if (rejectSilent && s === "/api/super/today") {
      return Promise.reject(new Error("silent bg failed"));
    }
    return origFetch(u, o);
  };
  const coldP = T.loadTodayView(coldDate);
  const skel = T.getTodaySkel();
  assert.equal(T.getBoundaryTimer(), 0, "switching to historical date immediately clears live Today boundary timer");
  assert.ok(skel && !skel.hidden, "cold uncached date switch displays loading skeleton");
  assert.equal(skel.getAttribute("aria-label"), "加载中…", "skeleton reuses today.loading aria-label");
  assert.equal(todayPane.getAttribute("aria-busy"), "true", "#today-pane marks aria-busy during cold load");
  assert.equal((skel.innerHTML.match(/td-skel-row/g) || []).length, 3, "cold skeleton renders 3 equal-height rows");

  // Fire overlapping silent refreshes (1 ok + 1 error) while foreground cold historical request is still in-flight
  await T.loadTodayView("", { silent: true });
  rejectSilent = true;
  await T.loadTodayView("", { silent: true });
  rejectSilent = false;
  assert.equal(skel.hidden, false, "overlapping silent refreshes must not prematurely clear or corrupt cold skeleton");
  resolveCold();
  await coldP;
  assert.equal(skel.hidden, true, "skeleton hides once cold date resolves even after overlapping silent refreshes");
  assert.equal(todayPane.getAttribute("aria-busy"), null, "#today-pane clears aria-busy after resolve");

  // Same check when cold foreground request fails after an overlapping silent refresh
  const coldFailP = T.loadTodayView(coldFailDate);
  assert.equal(skel.hidden, false, "cold failing date initially shows loading skeleton");
  await T.loadTodayView("", { silent: true });
  resolveCold();
  await coldFailP;
  assert.equal(skel.hidden, true, "skeleton hides on foreground load failure even after overlapping silent refresh");
  assert.equal(todayPane.getAttribute("aria-busy"), null, "#today-pane clears aria-busy on foreground load failure");
  assert.equal(tdEmpty.hidden, false, "foreground load failure renders retry state instead of stuck skeleton");
  sandbox.fetch = origFetch;
  await T.loadTodayView("");

  // 17f. Topic -> Today uses exitTopicFilter({ keepSubOrigin: true, forToday: true }):
  //      skips redundant syncTopicStageUI & renderCollieThreadsMenu, clears sidebar .item-th-btn.active, and preserves subOrigin
  T.openRow(todayPayload.recent[0]);
  assert.equal(T.getState().activeThreadRoot, "e10");
  assert.equal(sideItemThBtn.classList.contains("active"), true, "entering topic marks sidebar .item-th-btn.active");
  assert.equal(sideItemThBtn.getAttribute("aria-expanded"), "true");
  T.setSubOrigin("mobile-home");
  let menuCalls = 0, stageCalls = 0;
  const unhookMenu = T.hookThreadsMenu(() => { menuCalls++; });
  const unhookStage = T.hookTopicStageUI(() => { stageCalls++; });
  tcTodayBtn.dispatchEvent({ type: "click" });
  unhookMenu();
  unhookStage();
  await new Promise((r) => setImmediate(r));
  assert.equal(T.getState().todayViewActive, true);
  assert.equal(T.getState().activeThreadRoot, null);
  assert.equal(menuCalls, 1, "Topic -> Today refreshes visible Notebook threads once to clear focused topic highlight");
  assert.equal(stageCalls, 1, "Topic -> Today must run syncTopicStageUI only once (skipping exitTopicFilter redundant pass)");
  assert.equal(sideItemThBtn.classList.contains("active"), false, "Topic -> Today must clear sidebar .item-th-btn.active highlight");
  assert.equal(sideItemThBtn.getAttribute("aria-expanded"), "false", "Topic -> Today must reset sidebar .item-th-btn aria-expanded");
  assert.equal(T.getSubOrigin(), "mobile-home", "Topic -> Today preserves _collieSubEntryOrigin via keepSubOrigin: true");

  // 17g. Today -> Topic (interactive) keeps unified non-immediate transition rhythm (no no-notes-anim)
  noNotesAnimAdds = 0;
  T.openRow(todayPayload.recent[0]);
  assert.equal(T.getState().todayViewActive, false);
  assert.equal(T.getState().activeThreadRoot, "e10");
  assert.equal(noNotesAnimAdds, 0, "interactive Today -> Topic preserves unified transition without no-notes-anim");
  assert.equal(vCollie.classList.contains("is-today-trans"), true, "interactive Today -> Topic arms 180ms is-today-trans");
  assert.equal(T.getSubOrigin(), "mobile-home", "Today -> Topic preserves mobile-home subOrigin");

  // Exiting Today to Main clears _collieSubEntryOrigin
  tcTodayBtn.dispatchEvent({ type: "click" });
  await new Promise((r) => setImmediate(r));
  tcMainBtn.dispatchEvent({ type: "click" });
  assert.equal(T.getSubOrigin(), "", "exiting Today to Main clears _collieSubEntryOrigin");

  // 18. Today -> Topic -> Esc returns to Today -> second Esc returns to Main; Main -> Topic -> Esc returns to Main
  getEl("file-view").hidden = true;
  const sendEsc = () => doc.dispatchEvent({
    type: "keydown", key: "Escape", isComposing: false, keyCode: 27, defaultPrevented: false,
    preventDefault() { this.defaultPrevented = true; },
  });
  tcTodayBtn.dispatchEvent({ type: "click" });
  await new Promise((r) => setImmediate(r));
  assert.equal(T.getState().todayViewActive, true);
  T.openRow(todayPayload.recent[0]);
  assert.equal(T.getState().todayViewActive, false);
  assert.equal(T.getState().activeThreadRoot, "e10");
  sendEsc();
  assert.equal(T.getState().todayViewActive, true, "Esc inside a topic opened from Today must return to Today first");
  assert.equal(T.getState().activeThreadRoot, null);
  sendEsc();
  assert.equal(T.getState().todayViewActive, false, "second Esc inside Today returns to Main");
  // Main -> Topic -> Esc returns straight to Main
  T.openRow(todayPayload.recent[0]);
  assert.equal(T.getState().activeThreadRoot, "e10");
  sendEsc();
  assert.equal(T.getState().todayViewActive, false, "Esc inside a topic opened from Main returns to Main");
  assert.equal(T.getState().activeThreadRoot, null);

  // 19. Stepped +10 expand + side Collapse + refresh preservation + Quiet patrol stepped expand
  tcTodayBtn.dispatchEvent({ type: "click" });
  await new Promise((r) => setImmediate(r));
  sandbox.CollieI18n.setLang("zh");
  sandbox.innerWidth = 1440; sandbox.innerHeight = 900;
  const makeStepPayload = (date, recentN, quietN) => ({
    date,
    is_today: false,
    prev_date: ydayStr,
    next_date: "",
    recent: Array.from({ length: recentN }, (_, i) => ({
      topic: "StepTopic " + (i + 1),
      title: "StepTopic " + (i + 1),
      root_id: "es" + (i + 1),
      latest_id: "es" + (i + 1),
      time: "12:00",
      summary: "step item " + (i + 1),
      status: "active",
    })),
    done: Array.from({ length: 12 }, (_, i) => ({
      topic: "StepDone " + (i + 1),
      title: "StepDone " + (i + 1),
      root_id: "ed" + (i + 1),
      latest_id: "ed" + (i + 1),
      time: "11:00",
      summary: "done item " + (i + 1),
      status: "done",
      artifacts: [],
    })),
    remaining_timers: [],
    quiet: Array.from({ length: quietN }, (_, i) => ({
      id: "q" + (i + 1),
      title: "Quiet Check " + (i + 1),
      time: "08:00",
      reason_kind: "check_cmd",
      reason: "no change",
    })),
    stats: { recent_count: recentN, done_count: 12, remaining_timer_count: 0, quiet_count: quietN },
  });

  // 19a. <= 10 remaining (done: 12 total, 4 initial -> 8 remaining) expands all in one click
  const stepDate = "2026-12-21";
  const stepPayload = makeStepPayload(stepDate, 28, 25);
  T.renderTodayView(stepPayload);
  assert.equal(countMatches(tdListDone.innerHTML, "td-done-card"), 4, "done starts at 4");
  assert.ok(tdMoreDone.innerHTML.includes("展开其余 8 项"), "<=10 remaining uses showMore");
  assert.equal(tdCollapseDone.hidden, true, "side collapse hidden before first expand");
  tdMoreDone.dispatchEvent({ type: "click" });
  assert.equal(countMatches(tdListDone.innerHTML, "td-done-card"), 12, "<=10 remaining expands all in one click");
  assert.equal(tdMoreDone.getAttribute("aria-expanded"), "true");
  assert.ok(tdMoreDone.innerHTML.includes("收起"));
  assert.equal(tdCollapseDone.hidden, true, "no duplicate side collapse when all items shown");

  // 19b. > 10 remaining (recent: 28 total, 5 initial -> 23 remaining) steps +10, +10, +3
  assert.equal(countMatches(tdListRecent.innerHTML, "td-stream-item"), 5, "recent starts at 5");
  assert.ok(tdMoreRecent.innerHTML.includes("再看 10 项（还有 23 项）"), ">10 remaining shows +10 step label");
  assert.equal(tdCollapseRecent.hidden, true, "side collapse hidden at initial cap");

  // Check English stepped copy before expanding
  sandbox.CollieI18n.setLang("en");
  sandbox.dispatchEvent({ type: "collie:lang" });
  assert.ok(tdMoreRecent.innerHTML.includes("Show 10 more (23 left)"), "en stepped label matches");
  sandbox.CollieI18n.setLang("zh");
  sandbox.dispatchEvent({ type: "collie:lang" });

  // Step 1: 5 -> 15 (13 left)
  tdMoreRecent.dispatchEvent({ type: "click" });
  assert.equal(countMatches(tdListRecent.innerHTML, "td-stream-item"), 15, "first +10 click shows 15");
  assert.equal(tdMoreRecent.getAttribute("aria-expanded"), "false");
  assert.ok(tdMoreRecent.innerHTML.includes("再看 10 项（还有 13 项）"));
  assert.equal(tdCollapseRecent.hidden, false, "side collapse appears once expanded past default");
  assert.equal(tdCollapseRecent.textContent, "收起");

  // Same-day refresh preserves current expanded step (15 stays 15)
  const stepPayloadRefreshed = makeStepPayload(stepDate, 29, 26);
  T.renderTodayView(stepPayloadRefreshed);
  assert.equal(countMatches(tdListRecent.innerHTML, "td-stream-item"), 15, "same-day refresh preserves +10 step count");
  assert.ok(tdMoreRecent.innerHTML.includes("再看 10 项（还有 14 项）"), "remaining updates cleanly on refresh");

  // Step 2: 15 -> 25 (4 left -> <=10 switches to 展开其余 4 项)
  tdMoreRecent.dispatchEvent({ type: "click" });
  assert.equal(countMatches(tdListRecent.innerHTML, "td-stream-item"), 25, "second +10 click shows 25");
  assert.ok(tdMoreRecent.innerHTML.includes("展开其余 4 项"), "when remaining drops <=10 switches to showMore");
  assert.equal(tdCollapseRecent.hidden, false, "side collapse stays visible until all shown");

  // Click side Collapse -> jumps straight back to initial 5
  tdCollapseRecent.dispatchEvent({ type: "click" });
  assert.equal(countMatches(tdListRecent.innerHTML, "td-stream-item"), 5, "side collapse returns immediately to initial 5");
  assert.equal(tdCollapseRecent.hidden, true, "side collapse hides again after collapsing");
  assert.ok(tdMoreRecent.innerHTML.includes("再看 10 项（还有 24 项）"));

  // Expand all steps to completion: 5 -> 15 -> 25 -> 29
  tdMoreRecent.dispatchEvent({ type: "click" });
  tdMoreRecent.dispatchEvent({ type: "click" });
  tdMoreRecent.dispatchEvent({ type: "click" });
  assert.equal(countMatches(tdListRecent.innerHTML, "td-stream-item"), 29, "final step shows all 29 items");
  assert.equal(tdMoreRecent.getAttribute("aria-expanded"), "true");
  assert.ok(tdMoreRecent.innerHTML.includes("收起"));
  assert.equal(tdCollapseRecent.hidden, true, "side collapse hidden when all 29 items shown");

  // 19c. Quiet patrol section stepped +10 expand (26 items)
  assert.equal(tdQuiet.hidden, false);
  assert.equal(tdQuietList.hidden, true);
  assert.equal(tdQuietMoreRow.hidden, true);
  tdQuietBtn.dispatchEvent({ type: "click" });
  assert.equal(tdQuietList.hidden, false);
  assert.equal(countMatches(tdQuietList.innerHTML, "td-quiet-item"), 10, "quiet first expand shows 10");
  assert.equal(tdQuietMoreRow.hidden, false);
  assert.equal(tdQuietMore.hidden, false);
  assert.ok(tdQuietMore.innerHTML.includes("再看 10 项（还有 16 项）"));
  assert.equal(tdQuietCollapse.hidden, false);
  // Step 2: 10 -> 20 (6 left)
  tdQuietMore.dispatchEvent({ type: "click" });
  assert.equal(countMatches(tdQuietList.innerHTML, "td-quiet-item"), 20, "quiet second expand shows 20");
  assert.ok(tdQuietMore.innerHTML.includes("展开其余 6 项"));
  // Same-day refresh keeps 20 quiet rows visible
  T.renderTodayView(makeStepPayload(stepDate, 29, 26));
  assert.equal(countMatches(tdQuietList.innerHTML, "td-quiet-item"), 20, "same-day refresh preserves quiet step count");
  // Final step: 20 -> 26
  tdQuietMore.dispatchEvent({ type: "click" });
  assert.equal(countMatches(tdQuietList.innerHTML, "td-quiet-item"), 26, "quiet final step shows all 26");
  assert.equal(tdQuietMore.hidden, true, "quiet more hides once all shown");
  assert.equal(tdQuietCollapse.hidden, false, "quiet collapse stays visible");
  // Collapse quiet back to hidden
  tdQuietCollapse.dispatchEvent({ type: "click" });
  assert.equal(tdQuietList.hidden, true, "quiet collapse hides quiet list");
  assert.equal(tdQuietBtn.getAttribute("aria-expanded"), "false");
  assert.equal(tdQuietMoreRow.hidden, true);

  vCollie.classList.add = origColAdd;
  Object.defineProperty(tdListRecent, "innerHTML", origDesc);
  todayEtagMode = false;
  T.exitTopicFilter({ rerender: false, skipHash: true, immediate: true, forToday: true });
  T.exitTodayView({ immediate: true });
  T.clearTodayCache();
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	if out, err := runNodeScript(t, ".", script, appJSPath); err != nil {
		t.Fatalf("Today view runtime test failed: %v\n%s", err, string(out))
	}
}

// TestTodayExpandCollapseAnimationRuntime verifies 60fps stepped expand/collapse
// animation mechanics across all 4 Today sections: incremental batch append
// without rebuilding existing nodes, chevron SVG node preservation, reverse
// height collapse + fade-out before node removal, rapid click / mid-animation
// interruption safety, scroll anchor stabilization when collapsing from below,
// quiet patrol open/step/collapse, zero residual inline styles, and
// prefers-reduced-motion: reduce synchronous fallback.
func TestTodayExpandCollapseAnimationRuntime(t *testing.T) {
	t.Parallel()

	appJS := string(AppJS())
	tmpDir := t.TempDir()
	appJSPath := filepath.Join(tmpDir, "app.js")
	if err := os.WriteFile(appJSPath, []byte(appJS), 0o600); err != nil {
		t.Fatalf("write app.js: %v", err)
	}

	script := `
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const vm = require("node:vm");

const appSrc = fs.readFileSync(process.argv[1], "utf8");
const i18nSrc = fs.readFileSync(path.join(process.cwd(), "i18n.js"), "utf8");
const cacheSrc = fs.readFileSync(path.join(process.cwd(), "cache.js"), "utf8");

function makeClassList(el) {
  const set = new Set();
  const sync = () => { el._className = [...set].join(" "); };
  return {
    _setFromString(s) { set.clear(); for (const c of String(s || "").trim().split(/\s+/)) if (c) set.add(c); sync(); },
    add: (...cs) => { for (const c of cs) if (c) set.add(c); sync(); },
    remove: (...cs) => { for (const c of cs) if (c) set.delete(c); sync(); },
    toggle: (c, f) => { const on = f === undefined ? !set.has(c) : !!f; if (on) set.add(c); else set.delete(c); sync(); return on; },
    contains: (c) => set.has(c),
    toString: () => [...set].join(" "),
  };
}

function makeStyle() {
  const map = new Map();
  const norm = (k) => String(k || "").replace(/[A-Z]/g, (m) => "-" + m.toLowerCase());
  const api = {
    setProperty(k, v) {
      const nk = norm(k);
      if (v === "" || v === null || v === undefined) map.delete(nk);
      else map.set(nk, String(v));
    },
    removeProperty(k) { const nk = norm(k); const prev = map.get(nk) || ""; map.delete(nk); return prev; },
    getPropertyValue(k) { return map.get(norm(k)) || ""; },
    _keys() { return [...map.keys()]; },
  };
  return new Proxy(api, {
    get(target, prop) {
      if (prop in target) return target[prop];
      if (typeof prop === "string") return map.get(norm(prop)) || "";
      return undefined;
    },
    set(target, prop, val) {
      if (prop in target) { target[prop] = val; return true; }
      if (typeof prop === "string") {
        api.setProperty(prop, val);
        return true;
      }
      return true;
    },
  });
}

function parseTopNodes(html) {
  const src = String(html || "").trim();
  if (!src) return [];
  const out = [];
  // Match top-level <li>, <article>, <span>...</span>, <svg>...</svg>
  const re = /<(li|article|span|svg)\b([^>]*)>([\s\S]*?)<\/\1>/gi;
  let m;
  while ((m = re.exec(src))) {
    const tag = m[1].toUpperCase();
    const attrs = m[2] || "";
    const inner = m[3] || "";
    const node = makeEl("", tag);
    const clsM = attrs.match(/\bclass="([^"]*)"/);
    if (clsM) node.classList._setFromString(clsM[1]);
    node._html = inner;
    node.textContent = inner.replace(/<[^>]+>/g, "");
    out.push(node);
  }
  return out;
}

const ROW_H = 50;
let fakeNowMs = 1000;
let reducedMotionFlag = false;
const rafQueue = [];

function makeEl(id = "", tag = "DIV") {
  const listeners = new Map();
  const el = {
    id, tagName: tag, hidden: false, _className: "", _html: "", textContent: "", value: "",
    title: "", placeholder: "", disabled: false, inert: false, tabIndex: 0, isContentEditable: false,
    scrollTop: 0, scrollLeft: 0, scrollHeight: 2400, scrollWidth: 320, clientHeight: 700, clientWidth: 760,
    offsetWidth: 80, offsetHeight: 28, offsetLeft: 0, isConnected: true, dataset: {}, attrs: {}, children: [],
    _forcedRectH: null, _rectTopOffset: 100,
    style: makeStyle(),
    setAttribute(k, v) {
      this.attrs[k] = String(v);
      if (k === "class") this.classList._setFromString(v);
      if (k.startsWith("data-")) {
        const dk = k.slice(5).replace(/-([a-z])/g, (_, c) => c.toUpperCase());
        this.dataset[dk] = String(v);
      }
    },
    getAttribute(k) { return Object.prototype.hasOwnProperty.call(this.attrs, k) ? this.attrs[k] : null; },
    hasAttribute(k) { return Object.prototype.hasOwnProperty.call(this.attrs, k); },
    removeAttribute(k) { delete this.attrs[k]; },
    addEventListener(t, fn) { if (!listeners.has(t)) listeners.set(t, []); listeners.get(t).push(fn); },
    removeEventListener(t, fn) { const l = listeners.get(t); if (!l) return; const i = l.indexOf(fn); if (i >= 0) l.splice(i, 1); },
    dispatchEvent(ev) {
      const e = { defaultPrevented: false, preventDefault() { this.defaultPrevented = true; }, stopPropagation() {}, target: this, currentTarget: this, ...ev };
      let cur = this;
      while (cur) {
        e.currentTarget = cur;
        for (const fn of [...(cur._listeners?.get(e.type) || [])]) fn(e);
        if (ev.bubbles === false) break;
        cur = cur.parentNode || null;
      }
      return e;
    },
    _listeners: listeners,
    matches(sel) {
      for (const part of String(sel || "").split(",").map((s) => s.trim())) {
        if (!part) continue;
        if (part.startsWith("#") && this.id === part.slice(1)) return true;
        if (part.startsWith(".") && this.classList.contains(part.slice(1))) return true;
        if (part === "[data-td-toggle-sec]" && this.dataset.tdToggleSec) return true;
        if (part === "[data-td-collapse-sec]" && this.dataset.tdCollapseSec) return true;
        if (part === "[data-td-toggle-quiet]" && this.dataset.tdToggleQuiet) return true;
        if (part === "[data-td-quiet-more]" && this.dataset.tdQuietMore) return true;
        if (part === "[data-td-quiet-collapse]" && this.dataset.tdQuietCollapse) return true;
        if (part === "[data-td-filter-attn]" && this.dataset.tdFilterAttn) return true;
        if (part === "[data-td-ask-summary]" && this.dataset.tdAskSummary) return true;
      }
      return false;
    },
    closest(sel) {
      let cur = this;
      while (cur) {
        if (cur.matches && cur.matches(sel)) return cur;
        cur = cur.parentNode || null;
      }
      return null;
    },
    contains(node) {
      if (!node) return false;
      if (node === this) return true;
      for (const c of this.children) if (c.contains && c.contains(node)) return true;
      return false;
    },
    append(...cs) { for (const c of cs) this.appendChild(c); },
    appendChild(c) {
      if (!c || typeof c !== "object") return c;
      if (c.tagName === "#FRAGMENT") {
        for (const sub of [...c.children]) this.appendChild(sub);
        return c;
      }
      if (c.parentNode) c.parentNode.removeChild(c);
      c.parentNode = this;
      this.children.push(c);
      return c;
    },
    removeChild(c) { const i = this.children.indexOf(c); if (i >= 0) this.children.splice(i, 1); if (c) c.parentNode = null; return c; },
    insertBefore(c, ref) {
      if (!c || typeof c !== "object") return c;
      if (c.tagName === "#FRAGMENT") {
        for (const sub of [...c.children]) this.insertBefore(sub, ref);
        return c;
      }
      if (c.parentNode) c.parentNode.removeChild(c);
      c.parentNode = this;
      const idx = ref ? this.children.indexOf(ref) : -1;
      if (idx >= 0) this.children.splice(idx, 0, c);
      else this.children.push(c);
      return c;
    },
    remove() { this.parentNode?.removeChild?.(this); },
    cloneNode(deep) {
      const c = makeEl(this.id, this.tagName);
      c.hidden = this.hidden;
      c.classList._setFromString(this._className);
      for (const [k, v] of Object.entries(this.attrs)) c.setAttribute(k, v);
      c._html = this._html;
      c.textContent = this.textContent;
      if (deep) for (const ch of this.children) c.appendChild(ch.cloneNode(true));
      return c;
    },
    focus() { doc.activeElement = this; }, blur() {}, select() {}, scrollTo() {}, scrollIntoView() {},
    getAnimations() { return []; },
    querySelector(sel) {
      const m = String(sel || "").match(/^#([a-zA-Z0-9_-]+)$/);
      if (m) return getEl(m[1]);
      for (const c of this.children) {
        if (c.matches?.(sel)) return c;
        const hit = c.querySelector?.(sel);
        if (hit) return hit;
      }
      return null;
    },
    querySelectorAll() { return []; },
    getBoundingClientRect() {
      const inlineH = this.style.getPropertyValue("height");
      if (this._forcedRectH !== null && inlineH) {
        return { top: this._rectTopOffset - viewerEl.scrollTop, left: 0, right: this.clientWidth, bottom: this._rectTopOffset - viewerEl.scrollTop + this._forcedRectH, width: this.clientWidth, height: this._forcedRectH };
      }
      let h = this.clientHeight;
      if (inlineH && inlineH.endsWith("px")) {
        h = parseFloat(inlineH);
      } else if (this.tagName === "OL" || this.tagName === "UL" || this.id === "td-list-done") {
        const visKids = this.children.filter((c) => !c.classList.contains("td-anim-measure-hide"));
        h = this.hidden ? 0 : visKids.length * ROW_H;
        // Simulate real browser scrollTop clamping when temporary measure-hide shrinks layout height
        if (visKids.length < this.children.length && viewerEl.scrollTop > 224) {
          viewerEl.scrollTop = 224;
        }
      } else if (this.id === "td-quiet-more-row") {
        h = this.hidden ? 0 : 32;
      }
      const top = this === viewerEl ? 0 : (this._rectTopOffset - viewerEl.scrollTop);
      return { top, left: 0, right: this.clientWidth, bottom: top + h, width: this.clientWidth, height: h };
    },
    get parentElement() { return this.parentNode || null; },
    get firstElementChild() { return this.children[0] || null; },
    get lastElementChild() { return this.children[this.children.length - 1] || null; },
  };
  Object.defineProperty(el, "parentNode", { value: null, writable: true, enumerable: false, configurable: true });
  el.classList = makeClassList(el);
  Object.defineProperty(el, "className", { get() { return this._className; }, set(v) { this.classList._setFromString(v); } });
  Object.defineProperty(el, "innerHTML", {
    configurable: true,
    get() { return this._html; },
    set(v) {
      this._html = String(v || "");
      this.children.length = 0;
      for (const n of parseTopNodes(this._html)) this.appendChild(n);
    },
  });
  return el;
}

const byId = new Map();
const getEl = (id, tag = "DIV") => {
  if (!byId.has(id)) byId.set(id, makeEl(id, tag));
  return byId.get(id);
};

const appEl = getEl("app");
const vCollie = getEl("v-collie", "SECTION");
const viewerEl = makeEl("", "DIV");
viewerEl.className = "viewer chatbg";
const superThread = getEl("super-thread", "DIV");
const todayPane = getEl("today-pane", "SECTION");
todayPane.className = "today-pane";
const tdSecRecent = getEl("td-sec-recent", "SECTION");
tdSecRecent._rectTopOffset = 140;
const tdCntRecent = getEl("td-cnt-recent", "SPAN");
const tdListRecent = getEl("td-list-recent", "OL");
const tdMoreRecent = getEl("td-more-recent", "BUTTON");
tdMoreRecent.setAttribute("data-td-toggle-sec", "recent");
const tdCollapseRecent = getEl("td-collapse-recent", "BUTTON");
tdCollapseRecent.setAttribute("data-td-collapse-sec", "recent");
tdSecRecent.append(tdCntRecent, tdListRecent, tdMoreRecent, tdCollapseRecent);

const tdSecDone = getEl("td-sec-done", "SECTION");
tdSecDone._rectTopOffset = 520;
const tdCntDone = getEl("td-cnt-done", "SPAN");
const tdListDone = getEl("td-list-done", "DIV");
const tdMoreDone = getEl("td-more-done", "BUTTON");
tdMoreDone.setAttribute("data-td-toggle-sec", "done");
const tdCollapseDone = getEl("td-collapse-done", "BUTTON");
tdCollapseDone.setAttribute("data-td-collapse-sec", "done");
tdSecDone.append(tdCntDone, tdListDone, tdMoreDone, tdCollapseDone);

const tdSecTimers = getEl("td-sec-timers", "SECTION");
tdSecTimers._rectTopOffset = 820;
const tdCntTimers = getEl("td-cnt-timers", "SPAN");
const tdListTimers = getEl("td-list-timers", "OL");
const tdMoreTimers = getEl("td-more-timers", "BUTTON");
tdMoreTimers.setAttribute("data-td-toggle-sec", "timers");
const tdCollapseTimers = getEl("td-collapse-timers", "BUTTON");
tdCollapseTimers.setAttribute("data-td-collapse-sec", "timers");
tdSecTimers.append(tdCntTimers, tdListTimers, tdMoreTimers, tdCollapseTimers);

const tdQuiet = getEl("td-quiet", "DIV");
tdQuiet._rectTopOffset = 1100;
const tdQuietBtn = getEl("td-quiet-btn", "BUTTON");
tdQuietBtn.setAttribute("data-td-toggle-quiet", "1");
const tdQuietList = getEl("td-quiet-list", "UL");
tdQuietList.hidden = true;
const tdQuietMoreRow = getEl("td-quiet-more-row", "DIV");
tdQuietMoreRow.hidden = true;
const tdQuietMore = getEl("td-quiet-more", "BUTTON");
tdQuietMore.setAttribute("data-td-quiet-more", "1");
const tdQuietCollapse = getEl("td-quiet-collapse", "BUTTON");
tdQuietCollapse.setAttribute("data-td-quiet-collapse", "1");
tdQuietMoreRow.append(tdQuietMore, tdQuietCollapse);
tdQuiet.append(tdQuietBtn, tdQuietList, tdQuietMoreRow);

todayPane.append(
  getEl("td-eyebrow", "P"), getEl("td-date-title", "H2"), getEl("td-date-sub", "P"),
  getEl("td-ask-summary-btn", "BUTTON"),
  getEl("td-today-btn", "BUTTON"), getEl("td-prev-btn", "BUTTON"), getEl("td-next-btn", "BUTTON"),
  getEl("td-recent-attn-filter", "BUTTON"),
  tdSecRecent, tdSecDone, tdSecTimers, getEl("td-empty", "DIV"), tdQuiet, getEl("td-paw-foot", "FOOTER")
);
viewerEl.append(superThread, getEl("super-working", "DIV"), todayPane);
vCollie.append(viewerEl, getEl("super-composer", "FORM"));
appEl.append(vCollie, getEl("notes-pane", "ASIDE"), getEl("file-view", "ASIDE"));

const docSubBySel = new Map();
const doc = {
  documentElement: makeEl("html", "HTML"),
  body: makeEl("body", "BODY"),
  hidden: false, visibilityState: "visible", activeElement: null,
  hasFocus() { return !this.hidden; },
  createElement(tag) {
    const t = String(tag || "DIV").toUpperCase();
    if (t === "TEMPLATE") {
      const content = makeEl("", "#FRAGMENT");
      return {
        tagName: "TEMPLATE",
        content,
        set innerHTML(s) { content.innerHTML = s; },
        get innerHTML() { return content.innerHTML; },
      };
    }
    return makeEl("", t);
  },
  createTextNode(t) { return { nodeType: 3, textContent: String(t || "") }; },
  createDocumentFragment() { return makeEl("", "#FRAGMENT"); },
  getElementById(id) { return getEl(id); },
  querySelector(sel) {
    if (sel === "#v-collie > .viewer.chatbg" || sel === "#v-collie .viewer.chatbg") return viewerEl;
    if (sel === "dialog[open]" || sel.includes(":focus") || sel.includes(".flash") || sel.includes("[data-id=")) return null;
    const m = String(sel || "").match(/^#([a-zA-Z0-9_-]+)$/);
    if (m) return getEl(m[1]);
    if (!docSubBySel.has(sel)) docSubBySel.set(sel, makeEl("", "DIV"));
    return docSubBySel.get(sel);
  },
  querySelectorAll() { return []; },
  addEventListener() {}, removeEventListener() {},
};

const sandbox = {
  console, setTimeout, clearTimeout, setInterval: () => 1, clearInterval() {},
  requestAnimationFrame: (fn) => { const id = rafQueue.length + 1; rafQueue.push({ id, fn, canceled: false }); return id; },
  cancelAnimationFrame: (id) => { const it = rafQueue.find((x) => x.id === id); if (it) it.canceled = true; },
  URL, URLSearchParams, Intl, Date, Math, JSON, Map, Set, Array, Object, Promise, Error, RegExp, Number, String, Boolean,
  document: doc, location: { hash: "#/collie", pathname: "/", search: "", origin: "http://127.0.0.1:17799", href: "http://127.0.0.1:17799/#/collie" },
  history: { state: {}, replaceState() {}, pushState() {} },
  navigator: { userAgent: "Mozilla/5.0" },
  localStorage: { getItem: () => null, setItem() {}, removeItem() {} },
  sessionStorage: { getItem: () => null, setItem() {}, removeItem() {} },
  matchMedia: (q) => ({
    matches: String(q || "").includes("prefers-reduced-motion: reduce") ? reducedMotionFlag : false,
    addEventListener() {}, removeEventListener() {},
  }),
  getComputedStyle: () => ({ opacity: "1", transform: "none" }),
  ResizeObserver: class { observe() {} disconnect() {} },
  MutationObserver: class { observe() {} disconnect() {} },
  IntersectionObserver: class { observe() {} disconnect() {} },
  EventSource: class { close() {} },
  HTMLElement: class {},
  CSS: { supports: () => true, escape: (s) => String(s) },
  innerWidth: 1440, innerHeight: 900,
  performance: { now: () => fakeNowMs },
  Event: class { constructor(t) { this.type = t; } },
  CustomEvent: class { constructor(t, o) { this.type = t; this.detail = o?.detail; } },
  addEventListener() {}, removeEventListener() {}, dispatchEvent() { return true; },
  fetch: async () => ({ ok: true, status: 200, headers: { get: () => "application/json" }, text: async () => "{}", json: async () => ({}) }),
};
sandbox.window = sandbox;
sandbox.globalThis = sandbox;
sandbox.self = sandbox;

const marker = "boot();";
const idx = appSrc.lastIndexOf(marker);
assert.ok(idx > 0, "boot() marker not found");
const hookSrc = "window.__ANIM_TEST = { renderTodayView, exitTodayView, getAnimState: () => _todayAnimState, refreshViewportSnap };";
vm.runInNewContext(i18nSrc, sandbox, { filename: "i18n.js" });
vm.runInNewContext(cacheSrc, sandbox, { filename: "cache.js" });
vm.runInNewContext(appSrc.slice(0, idx) + hookSrc + appSrc.slice(idx + marker.length), sandbox, { filename: "app.js" });

(async () => {
  sandbox.CollieI18n.setLang("zh");
  const A = sandbox.__ANIM_TEST;
  const payload = {
    date: "2026-12-26",
    is_today: true,
    prev_date: "2026-12-25",
    recent: Array.from({ length: 28 }, (_, i) => ({
      topic: "R" + (i + 1), title: "R" + (i + 1), root_id: "r" + (i + 1), latest_id: "r" + (i + 1),
      time: "12:00", summary: "item " + (i + 1), status: "active",
    })),
    done: Array.from({ length: 12 }, (_, i) => ({
      topic: "D" + (i + 1), title: "D" + (i + 1), root_id: "d" + (i + 1), latest_id: "d" + (i + 1),
      time: "11:00", summary: "done " + (i + 1), status: "done", artifacts: [],
    })),
    remaining_timers: Array.from({ length: 10 }, (_, i) => ({
      id: "t" + (i + 1), time: "18:00", title: "Timer " + (i + 1), spec: "daily 18:00",
    })),
    quiet: Array.from({ length: 24 }, (_, i) => ({
      id: "q" + (i + 1), title: "Quiet " + (i + 1), time: "08:00", reason_kind: "check_cmd", reason: "ok",
    })),
    stats: { recent_count: 28, done_count: 12, remaining_timer_count: 10, quiet_count: 24 },
  };

  A.renderTodayView(payload);
  assert.equal(tdListRecent.children.length, 5, "starts at 5 recent items");
  const initialNodes = [...tdListRecent.children];
  const origMoreChev = tdMoreRecent.lastElementChild;
  assert.ok(origMoreChev && origMoreChev.classList.contains("td-more-chev"), "chevron SVG mounted");

  // 1. Incremental +10 expand preserves existing 5 nodes, animates height 250 -> 750, marks only new batch
  tdMoreRecent.dispatchEvent({ type: "click" });
  assert.equal(tdListRecent.children.length, 15, "appends +10 items -> 15 total");
  for (let i = 0; i < 5; i++) {
    assert.strictEqual(tdListRecent.children[i], initialNodes[i], "existing node #" + i + " must stay untouched (no innerHTML rebuild)");
    assert.equal(tdListRecent.children[i].classList.contains("td-anim-in"), false, "existing nodes must not replay enter anim");
  }
  for (let i = 5; i < 15; i++) {
    assert.equal(tdListRecent.children[i].classList.contains("td-anim-in"), true, "new batch node #" + i + " gets td-anim-in");
  }
  assert.equal(tdListRecent.classList.contains("td-anim-host"), true, "anim host active during expand");
  assert.equal(tdListRecent.style.getPropertyValue("height"), "750.00px", "height transitions to target 15*50=750px");
  assert.strictEqual(tdMoreRecent.lastElementChild, origMoreChev, "chevron SVG node preserved for smooth CSS transform transition");

  // 2. Rapid second +10 click mid-expand (simulate mid-flight visual height 460px) -> 25 items, zero race
  tdListRecent._forcedRectH = 460;
  tdMoreRecent.dispatchEvent({ type: "click" });
  tdListRecent._forcedRectH = null;
  assert.equal(tdListRecent.children.length, 25, "rapid second +10 appends 10 more -> 25 total");
  assert.strictEqual(tdListRecent.children[0], initialNodes[0], "original node still preserved");
  assert.equal(tdListRecent.style.getPropertyValue("height"), "1250.00px", "transitions seamlessly to 25*50=1250px");

  // Finish expand transitionend -> zero residual inline styles or anim classes
  tdListRecent.dispatchEvent({ type: "transitionend", propertyName: "height", bubbles: false });
  assert.equal(tdListRecent.classList.contains("td-anim-host"), false, "anim host removed on finish");
  assert.deepEqual(tdListRecent.style._keys(), [], "zero residual inline styles on expand finish");
  assert.ok(tdListRecent.children.every((c) => !c.classList.contains("td-anim-in") && !c.classList.contains("td-anim-in-start")), "zero residual child anim classes");

  // 3. One-click side Collapse while user scrolled down -> smooth height shrink + scroll stabilization + delayed removal
  viewerEl.scrollHeight = 2600;
  viewerEl.clientHeight = 700;
  viewerEl.scrollTop = 980; // tdSecRecent top is 140 - 980 = -840 (< 16) -> must stabilize!
  tdCollapseRecent.dispatchEvent({ type: "click" });
  assert.equal(viewerEl.scrollTop, 980, "temporary collapse measurement must NOT snap scrollTop before animation starts");
  assert.equal(tdListRecent.children.length, 25, "leaving nodes remain in DOM while collapsing (no instant vanish)");
  for (let i = 5; i < 25; i++) {
    assert.equal(tdListRecent.children[i].classList.contains("td-anim-out"), true, "leaving node #" + i + " fades out");
  }
  assert.equal(tdListRecent.style.getPropertyValue("height"), "250.00px", "collapses smoothly toward 5*50=250px");
  assert.strictEqual(tdMoreRecent.lastElementChild, origMoreChev, "chevron SVG node still preserved on collapse");

  // Drive scroll stabilization rAF to midpoint and completion
  const flushRaf = () => {
    const batch = rafQueue.splice(0, rafQueue.length);
    for (const job of batch) if (!job.canceled) job.fn(fakeNowMs);
  };
  fakeNowMs += 100;
  flushRaf();
  assert.ok(viewerEl.scrollTop < 980 && viewerEl.scrollTop > 124, "mid-collapse scroll glides smoothly toward anchor: " + viewerEl.scrollTop);
  fakeNowMs += 140;
  flushRaf();
  assert.equal(viewerEl.scrollTop, 124, "collapse lands calmly at section anchor (140 - 16 = 124)");

  // 4. Mid-collapse interrupt: click +10 BEFORE collapse transitionend fires -> revives 5..14, trims 15..24, zero ghost
  tdListRecent._forcedRectH = 520;
  tdMoreRecent.dispatchEvent({ type: "click" });
  tdListRecent._forcedRectH = null;
  assert.equal(tdListRecent.children.length, 15, "mid-collapse expand trims excess leaving nodes beyond 15");
  for (let i = 5; i < 15; i++) {
    assert.equal(tdListRecent.children[i].classList.contains("td-anim-out"), false, "revived node clears td-anim-out");
    assert.equal(tdListRecent.children[i].classList.contains("td-anim-in"), true, "revived node fades back in");
  }
  tdListRecent.dispatchEvent({ type: "transitionend", propertyName: "height", bubbles: false });
  assert.deepEqual(tdListRecent.style._keys(), [], "zero residual inline styles after interrupt recovery");

  // Complete a full collapse to 5 and confirm DOM removal on transitionend
  viewerEl.scrollTop = 0;
  tdCollapseRecent.dispatchEvent({ type: "click" });
  assert.equal(tdListRecent.children.length, 15, "still 15 during collapse");
  tdListRecent.dispatchEvent({ type: "transitionend", propertyName: "height", bubbles: false });
  assert.equal(tdListRecent.children.length, 5, "leaving 10 nodes removed only after collapse transitionend");
  assert.deepEqual(tdListRecent.style._keys(), [], "zero residual inline styles after collapse");

  // 5. Quiet patrol open (0 -> 10) -> step (10 -> 20) -> collapse (20 -> 0)
  const origQuietChev = tdQuietBtn.lastElementChild;
  tdQuietBtn.dispatchEvent({ type: "click" });
  assert.equal(tdQuietList.hidden, false);
  assert.equal(tdQuietList.children.length, 10);
  assert.equal(tdQuietList.style.getPropertyValue("height"), "500.00px");
  assert.strictEqual(tdQuietBtn.lastElementChild, origQuietChev, "quiet toggle chevron preserved for rotation");
  tdQuietList.dispatchEvent({ type: "transitionend", propertyName: "height", bubbles: false });
  assert.deepEqual(tdQuietList.style._keys(), [], "quiet open clears inline styles");

  tdQuietMore.dispatchEvent({ type: "click" });
  assert.equal(tdQuietList.children.length, 20);
  assert.equal(tdQuietList.style.getPropertyValue("height"), "1000.00px");
  tdQuietList.dispatchEvent({ type: "transitionend", propertyName: "height", bubbles: false });
  assert.deepEqual(tdQuietList.style._keys(), [], "quiet +10 clears inline styles");

  tdQuietCollapse.dispatchEvent({ type: "click" });
  assert.equal(tdQuietList.hidden, false, "quiet list stays mounted during reverse collapse");
  assert.equal(tdQuietList.style.getPropertyValue("height"), "0px");
  assert.equal(tdQuietMoreRow.style.getPropertyValue("height"), "0px");
  tdQuietList.dispatchEvent({ type: "transitionend", propertyName: "height", bubbles: false });
  assert.equal(tdQuietList.hidden, true, "quiet list hides cleanly after collapse finishes");
  assert.equal(tdQuietList.children.length, 0, "quiet items cleared after collapse finishes");
  assert.equal(tdQuietMoreRow.hidden, true);
  assert.deepEqual(tdQuietList.style._keys(), [], "zero residual inline styles on quiet list");
  assert.deepEqual(tdQuietMoreRow.style._keys(), [], "zero residual inline styles on quiet more row");

  // 5b. Done (2-col grid) & Timers (hairline ribbon) expand/collapse cleanly without rebuilding kept nodes
  const origDoneCard0 = tdListDone.children[0];
  tdMoreDone.dispatchEvent({ type: "click" });
  assert.equal(tdListDone.children.length, 12, "done expands 4 -> 12");
  assert.strictEqual(tdListDone.children[0], origDoneCard0, "done keeps existing cards untouched");
  assert.equal(tdListDone.style.getPropertyValue("height"), "600.00px");
  tdListDone.dispatchEvent({ type: "transitionend", propertyName: "height", bubbles: false });
  assert.deepEqual(tdListDone.style._keys(), [], "done clears inline styles on finish");
  tdMoreDone.dispatchEvent({ type: "click" }); // bottom collapse
  assert.equal(tdListDone.children.length, 12, "done cards stay in DOM during collapse");
  assert.equal(tdListDone.style.getPropertyValue("height"), "200.00px");
  tdListDone.dispatchEvent({ type: "transitionend", propertyName: "height", bubbles: false });
  assert.equal(tdListDone.children.length, 4, "done trims back to 4 after transitionend");
  assert.deepEqual(tdListDone.style._keys(), [], "done clears inline styles after collapse");

  const origTimer0 = tdListTimers.children[0];
  tdMoreTimers.dispatchEvent({ type: "click" });
  assert.equal(tdListTimers.children.length, 10, "timers expands 4 -> 10");
  assert.strictEqual(tdListTimers.children[0], origTimer0, "timers keeps existing rows untouched");
  tdListTimers.dispatchEvent({ type: "transitionend", propertyName: "height", bubbles: false });
  assert.deepEqual(tdListTimers.style._keys(), [], "timers clears inline styles on finish");

  // 6. prefers-reduced-motion: reduce -> strictly synchronous, zero anim host / inline styles
  reducedMotionFlag = true;
  A.refreshViewportSnap();
  tdMoreRecent.dispatchEvent({ type: "click" });
  assert.equal(tdListRecent.children.length, 15);
  assert.equal(tdListRecent.classList.contains("td-anim-host"), false, "reduced motion must not animate height");
  assert.deepEqual(tdListRecent.style._keys(), [], "reduced motion leaves zero inline styles");
  tdCollapseRecent.dispatchEvent({ type: "click" });
  assert.equal(tdListRecent.children.length, 5, "reduced motion collapses synchronously");
  assert.deepEqual(tdListRecent.style._keys(), [], "reduced motion collapse leaves zero inline styles");
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	if out, err := runNodeScript(t, ".", script, appJSPath); err != nil {
		t.Fatalf("Today animation runtime test failed: %v\n%s", err, string(out))
	}
}

// TestTodayLiveUpdateAnimationRuntime verifies the Today view real-time update
// animation state machine and guards: keyed DOM reuse & FLIP reorder, new-row
// entry with sibling-section FLIP (ancestor-deduplicated) & scroll-anchor lock,
// in-place theme-token glow without DOM churn, 2-col done-grid 2D FLIP, bulk
// churn skip, date-switch & view-return skip, rapid SSE burst interruption +
// failsafe cleanup, +10 expand/collapse coordination, hidden-tab cleanup,
// prefers-reduced-motion synchronous fallback, and mobile needs-zone live flow.
func TestTodayLiveUpdateAnimationRuntime(t *testing.T) {
	t.Parallel()

	appJS := string(AppJS())
	appCSS := string(AppCSS())

	// Verify dark-theme & pure-opacity constraints for live glow CSS.
	if strings.Count(appCSS, "--td-live-glow:") < 3 {
		t.Fatalf("app.css must define --td-live-glow across light, [data-theme=dark], and prefers-color-scheme:dark")
	}
	kfStart := strings.Index(appCSS, "@keyframes td-live-glow")
	if kfStart < 0 {
		t.Fatalf("app.css missing @keyframes td-live-glow")
	}
	kfEnd := strings.Index(appCSS[kfStart:], "}\n")
	if kfEnd > 0 {
		kfBlock := appCSS[kfStart : kfStart+kfEnd]
		if strings.Contains(kfBlock, "background") || strings.Contains(kfBlock, "transform") {
			t.Fatalf("@keyframes td-live-glow must stay pure compositor opacity only: %s", kfBlock)
		}
	}

	tmpDir := t.TempDir()
	appJSPath := filepath.Join(tmpDir, "app.js")
	if err := os.WriteFile(appJSPath, []byte(appJS), 0o600); err != nil {
		t.Fatalf("write app.js: %v", err)
	}

	script := `
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const vm = require("node:vm");

const appSrc = fs.readFileSync(process.argv[1], "utf8");
const i18nSrc = fs.readFileSync(path.join(process.cwd(), "i18n.js"), "utf8");
const cacheSrc = fs.readFileSync(path.join(process.cwd(), "cache.js"), "utf8");

function makeClassList(el) {
  const set = new Set();
  const sync = () => { el._className = [...set].join(" "); };
  return {
    _setFromString(s) { set.clear(); for (const c of String(s || "").trim().split(/\s+/)) if (c) set.add(c); sync(); },
    add: (...cs) => { for (const c of cs) if (c) set.add(c); sync(); },
    remove: (...cs) => { for (const c of cs) if (c) set.delete(c); sync(); },
    toggle: (c, f) => { const on = f === undefined ? !set.has(c) : !!f; if (on) set.add(c); else set.delete(c); sync(); return on; },
    contains: (c) => set.has(c),
    toString: () => [...set].join(" "),
  };
}

function makeStyle() {
  const map = new Map();
  const norm = (k) => String(k || "").replace(/[A-Z]/g, (m) => "-" + m.toLowerCase());
  const api = {
    setProperty(k, v) {
      const nk = norm(k);
      if (v === "" || v === null || v === undefined) map.delete(nk);
      else map.set(nk, String(v));
    },
    removeProperty(k) { const nk = norm(k); const prev = map.get(nk) || ""; map.delete(nk); return prev; },
    getPropertyValue(k) { return map.get(norm(k)) || ""; },
    _keys() { return [...map.keys()]; },
  };
  return new Proxy(api, {
    get(target, prop) {
      if (prop in target) return target[prop];
      if (typeof prop === "string") return map.get(norm(prop)) || "";
      return undefined;
    },
    set(target, prop, val) {
      if (prop in target) { target[prop] = val; return true; }
      if (typeof prop === "string") { api.setProperty(prop, val); return true; }
      return true;
    },
  });
}

function parseAttrs(attrStr, node) {
  const attrRe = /([a-zA-Z0-9_-]+)="([^"]*)"/g;
  let am;
  while ((am = attrRe.exec(attrStr || ""))) {
    node.setAttribute(am[1], am[2]);
  }
}

// Parse top-level elements (balanced for same tag) and preserve 1st-level inner children for recent/timer/need rows.
function parseHtmlNodes(html) {
  const src = String(html || "").trim();
  if (!src) return [];
  const out = [];
  let pos = 0;
  while (pos < src.length) {
    const lt = src.indexOf("<", pos);
    if (lt < 0) break;
    const m = src.slice(lt).match(/^<([a-zA-Z][a-zA-Z0-9-]*)\b([^>]*)>/);
    if (!m) break;
    const tag = m[1];
    const attrs = m[2] || "";
    const openEnd = lt + m[0].length;
    let depth = 1;
    let scan = openEnd;
    const tagRe = new RegExp("<(/?)" + tag + "\\b[^>]*>", "gi");
    tagRe.lastIndex = scan;
    let closeStart = -1;
    let closeEnd = -1;
    let tm;
    while ((tm = tagRe.exec(src))) {
      if (tm[1] === "/") depth--;
      else depth++;
      if (depth === 0) {
        closeStart = tm.index;
        closeEnd = tagRe.lastIndex;
        break;
      }
    }
    if (closeStart < 0) break;
    const inner = src.slice(openEnd, closeStart);
    const node = makeEl("", tag.toUpperCase());
    parseAttrs(attrs, node);
    node._html = inner;
    node.textContent = inner.replace(/<[^>]+>/g, "");
    if (tag.toLowerCase() === "li" || tag.toLowerCase() === "div" || tag.toLowerCase() === "article") {
      // Parse direct children for .td-stream-node + .td-row or .td-timer-row preservation checks.
      if (inner.includes("td-stream-node") || inner.includes("td-timer-row")) {
        for (const ch of parseHtmlNodes(inner)) node.appendChild(ch);
      }
    }
    out.push(node);
    pos = closeEnd;
  }
  return out;
}

const ROW_H = 50;
const CARD_H = 110;
const CARD_W = 360;
const NEED_H = 84;
let reducedMotionFlag = false;
let fakeNowMs = 5000;
let moveBeforeCalls = 0;
const pendingTimers = [];
let timerSeq = 1;

function fakeSetTimeout(fn, ms) {
  const id = timerSeq++;
  pendingTimers.push({ id, fn, at: fakeNowMs + (Number(ms) || 0), canceled: false });
  return id;
}
function fakeClearTimeout(id) {
  const t = pendingTimers.find((x) => x.id === id);
  if (t) t.canceled = true;
}
function advanceTimers(deltaMs) {
  fakeNowMs += deltaMs;
  for (let guard = 0; guard < 50; guard++) {
    const due = pendingTimers.filter((x) => !x.canceled && x.at <= fakeNowMs).sort((a, b) => a.at - b.at);
    if (!due.length) break;
    for (const job of due) {
      if (job.canceled) continue;
      job.canceled = true;
      job.fn();
    }
  }
}

function parseTranslate3d(val) {
  const m = String(val || "").match(/translate3d\(\s*([-\d.]+)px\s*,\s*([-\d.]+)px/);
  return m ? { dx: parseFloat(m[1]) || 0, dy: parseFloat(m[2]) || 0 } : { dx: 0, dy: 0 };
}

function makeEl(id = "", tag = "DIV") {
  const listeners = new Map();
  const el = {
    id, tagName: tag, hidden: false, _className: "", _html: "", textContent: "", value: "",
    title: "", placeholder: "", disabled: false, inert: false, tabIndex: 0, isContentEditable: false,
    scrollTop: 0, scrollLeft: 0, scrollHeight: 2400, scrollWidth: 320, clientHeight: 700, clientWidth: 760,
    offsetWidth: 80, offsetHeight: 28, offsetLeft: 0, isConnected: true, dataset: {}, attrs: {}, children: [],
    style: makeStyle(),
    setAttribute(k, v) {
      this.attrs[k] = String(v);
      if (k === "class") this.classList._setFromString(v);
      if (k.startsWith("data-")) {
        const dk = k.slice(5).replace(/-([a-z])/g, (_, c) => c.toUpperCase());
        this.dataset[dk] = String(v);
      }
    },
    getAttribute(k) { return Object.prototype.hasOwnProperty.call(this.attrs, k) ? this.attrs[k] : null; },
    hasAttribute(k) { return Object.prototype.hasOwnProperty.call(this.attrs, k); },
    removeAttribute(k) {
      delete this.attrs[k];
      if (k.startsWith("data-")) {
        const dk = k.slice(5).replace(/-([a-z])/g, (_, c) => c.toUpperCase());
        delete this.dataset[dk];
      }
    },
    addEventListener(t, fn) { if (!listeners.has(t)) listeners.set(t, []); listeners.get(t).push(fn); },
    removeEventListener(t, fn) { const l = listeners.get(t); if (!l) return; const i = l.indexOf(fn); if (i >= 0) l.splice(i, 1); },
    dispatchEvent(ev) {
      const e = { defaultPrevented: false, preventDefault() { this.defaultPrevented = true; }, stopPropagation() {}, target: this, currentTarget: this, ...ev };
      let cur = this;
      while (cur) {
        e.currentTarget = cur;
        for (const fn of [...(cur._listeners?.get(e.type) || [])]) fn(e);
        if (ev.bubbles === false) break;
        cur = cur.parentNode || null;
      }
      return e;
    },
    _listeners: listeners,
    matches(sel) {
      for (const part of String(sel || "").split(",").map((s) => s.trim())) {
        if (!part) continue;
        if (part.startsWith("#") && this.id === part.slice(1)) return true;
        if (part.startsWith(".") && this.classList.contains(part.slice(1))) return true;
        if (part === "[data-td-toggle-sec]" && this.dataset.tdToggleSec) return true;
        if (part === "[data-td-collapse-sec]" && this.dataset.tdCollapseSec) return true;
        if (part === "[data-td-filter-attn]" && this.dataset.tdFilterAttn) return true;
        if (part === "[data-td-ask-summary]" && this.dataset.tdAskSummary) return true;
      }
      return false;
    },
    closest(sel) {
      let cur = this;
      while (cur) {
        if (cur.matches && cur.matches(sel)) return cur;
        cur = cur.parentNode || null;
      }
      return null;
    },
    contains(node) {
      if (!node) return false;
      if (node === this) return true;
      for (const c of this.children) if (c.contains && c.contains(node)) return true;
      return false;
    },
    append(...cs) { for (const c of cs) this.appendChild(c); },
    appendChild(c) {
      if (!c || typeof c !== "object") return c;
      if (c.tagName === "#FRAGMENT") {
        for (const sub of [...c.children]) this.appendChild(sub);
        return c;
      }
      if (c.parentNode) c.parentNode.removeChild(c);
      c.parentNode = this;
      c.isConnected = true;
      this.children.push(c);
      return c;
    },
    removeChild(c) { const i = this.children.indexOf(c); if (i >= 0) this.children.splice(i, 1); if (c) { c.parentNode = null; c.isConnected = false; } return c; },
    insertBefore(c, ref) {
      if (!c || typeof c !== "object") return c;
      if (c.tagName === "#FRAGMENT") {
        for (const sub of [...c.children]) this.insertBefore(sub, ref);
        return c;
      }
      if (c.parentNode) c.parentNode.removeChild(c);
      c.parentNode = this;
      c.isConnected = true;
      const idx = ref ? this.children.indexOf(ref) : -1;
      if (idx >= 0) this.children.splice(idx, 0, c);
      else this.children.push(c);
      return c;
    },
    moveBefore(c, ref) {
      moveBeforeCalls++;
      return this.insertBefore(c, ref);
    },
    remove() { this.parentNode?.removeChild?.(this); },
    cloneNode(deep) {
      const c = makeEl(this.id, this.tagName);
      c.hidden = this.hidden;
      c.classList._setFromString(this._className);
      for (const [k, v] of Object.entries(this.attrs)) c.setAttribute(k, v);
      c._html = this._html;
      c.textContent = this.textContent;
      if (deep) for (const ch of this.children) c.appendChild(ch.cloneNode(true));
      return c;
    },
    focus() { doc.activeElement = this; }, blur() {}, select() {}, scrollTo() {}, scrollIntoView() {},
    getAnimations() { return []; },
    querySelector(sel) {
      const m = String(sel || "").match(/^#([a-zA-Z0-9_-]+)$/);
      if (m) return getEl(m[1]);
      for (const c of this.children) {
        if (c.matches?.(sel)) return c;
        const hit = c.querySelector?.(sel);
        if (hit) return hit;
      }
      return null;
    },
    querySelectorAll() { return []; },
    getBoundingClientRect() {
      return computeLayoutRect(this);
    },
    get parentElement() { return this.parentNode || null; },
    get firstElementChild() { return this.children[0] || null; },
    get lastElementChild() { return this.children[this.children.length - 1] || null; },
  };
  Object.defineProperty(el, "parentNode", { value: null, writable: true, enumerable: false, configurable: true });
  el.classList = makeClassList(el);
  Object.defineProperty(el, "className", { get() { return this._className; }, set(v) { this.classList._setFromString(v); } });
  Object.defineProperty(el, "innerHTML", {
    configurable: true,
    get() { return this._html; },
    set(v) {
      this._html = String(v || "");
      for (const old of this.children) { old.parentNode = null; old.isConnected = false; }
      this.children.length = 0;
      for (const n of parseHtmlNodes(this._html)) this.appendChild(n);
    },
  });
  return el;
}

const byId = new Map();
const getEl = (id, tag = "DIV") => {
  if (!byId.has(id)) byId.set(id, makeEl(id, tag));
  return byId.get(id);
};

// Dynamic vertical/grid geometry model for #today-pane so FLIP, ancestor deduplication,
// viewport culling, and scroll-anchor compensation compute exact coordinates!
const appEl = getEl("app");
const vCollie = getEl("v-collie", "SECTION");
const viewerEl = makeEl("", "DIV");
viewerEl.className = "viewer chatbg";
viewerEl.clientHeight = 700;
viewerEl.clientWidth = 760;

const todayPane = getEl("today-pane", "SECTION");
todayPane.className = "today-pane";
const tdSecNeeds = getEl("td-sec-needs", "SECTION");
tdSecNeeds.hidden = true;
const tdCntNeeds = getEl("td-cnt-needs", "SPAN");
const tdListNeeds = getEl("td-list-needs", "DIV");
tdSecNeeds.append(tdCntNeeds, tdListNeeds);

const tdSecRecent = getEl("td-sec-recent", "SECTION");
const tdCntRecent = getEl("td-cnt-recent", "SPAN");
const tdListRecent = getEl("td-list-recent", "OL");
const tdMoreRecent = getEl("td-more-recent", "BUTTON");
tdMoreRecent.setAttribute("data-td-toggle-sec", "recent");
const tdCollapseRecent = getEl("td-collapse-recent", "BUTTON");
tdCollapseRecent.setAttribute("data-td-collapse-sec", "recent");
tdSecRecent.append(tdCntRecent, tdListRecent, tdMoreRecent, tdCollapseRecent);

const tdSecDone = getEl("td-sec-done", "SECTION");
const tdCntDone = getEl("td-cnt-done", "SPAN");
const tdListDone = getEl("td-list-done", "DIV");
const tdMoreDone = getEl("td-more-done", "BUTTON");
tdMoreDone.setAttribute("data-td-toggle-sec", "done");
const tdCollapseDone = getEl("td-collapse-done", "BUTTON");
tdCollapseDone.setAttribute("data-td-collapse-sec", "done");
tdSecDone.append(tdCntDone, tdListDone, tdMoreDone, tdCollapseDone);

const tdSecTimers = getEl("td-sec-timers", "SECTION");
const tdCntTimers = getEl("td-cnt-timers", "SPAN");
const tdListTimers = getEl("td-list-timers", "OL");
const tdMoreTimers = getEl("td-more-timers", "BUTTON");
tdMoreTimers.setAttribute("data-td-toggle-sec", "timers");
const tdCollapseTimers = getEl("td-collapse-timers", "BUTTON");
tdCollapseTimers.setAttribute("data-td-collapse-sec", "timers");
tdSecTimers.append(tdCntTimers, tdListTimers, tdMoreTimers, tdCollapseTimers);

const tdQuiet = getEl("td-quiet", "DIV");
tdQuiet.hidden = true;
const tdQuietBtn = getEl("td-quiet-btn", "BUTTON");
tdQuietBtn.setAttribute("data-td-toggle-quiet", "1");
const tdQuietList = getEl("td-quiet-list", "UL");
tdQuietList.hidden = true;
const tdQuietMoreRow = getEl("td-quiet-more-row", "DIV");
tdQuietMoreRow.hidden = true;
const tdQuietMore = getEl("td-quiet-more", "BUTTON");
tdQuietMore.setAttribute("data-td-quiet-more", "1");
const tdQuietCollapse = getEl("td-quiet-collapse", "BUTTON");
tdQuietCollapse.setAttribute("data-td-quiet-collapse", "1");
tdQuietMoreRow.append(tdQuietMore, tdQuietCollapse);
tdQuiet.append(tdQuietBtn, tdQuietList, tdQuietMoreRow);

const tdPawFoot = getEl("td-paw-foot", "FOOTER");
tdPawFoot.hidden = true;
const tdRecentAttnFilter = getEl("td-recent-attn-filter", "BUTTON");
tdRecentAttnFilter.setAttribute("data-td-filter-attn", "1");
tdRecentAttnFilter.setAttribute("aria-pressed", "false");
tdRecentAttnFilter.hidden = true;

todayPane.append(
  getEl("td-eyebrow", "P"), getEl("td-date-title", "H2"), getEl("td-date-sub", "P"),
  getEl("td-ask-summary-btn", "BUTTON"),
  getEl("td-today-btn", "BUTTON"), getEl("td-prev-btn", "BUTTON"), getEl("td-next-btn", "BUTTON"),
  tdRecentAttnFilter,
  tdSecNeeds, tdSecRecent, tdSecDone, tdSecTimers, getEl("td-empty", "DIV"), tdQuiet, tdPawFoot
);
viewerEl.append(getEl("super-thread", "DIV"), getEl("super-working", "DIV"), todayPane);
vCollie.append(viewerEl, getEl("super-composer", "FORM"));
appEl.append(vCollie, getEl("notes-pane", "ASIDE"), getEl("file-view", "ASIDE"));

function sectionMetrics() {
  const GAP = 22;
  const HEAD = 28;
  let y = 100; // masthead height
  const out = new Map();
  const addSec = (secEl, listH) => {
    if (secEl.hidden) { out.set(secEl, { docTop: y, height: 0, listTop: y }); return; }
    const h = HEAD + listH;
    out.set(secEl, { docTop: y, height: h, listTop: y + HEAD });
    y += h + GAP;
  };
  const visKids = (listEl) => listEl.children.filter((c) => !c.classList.contains("td-anim-measure-hide")).length;
  addSec(tdSecNeeds, visKids(tdListNeeds) * NEED_H);
  addSec(tdSecRecent, visKids(tdListRecent) * ROW_H);
  const doneRows = Math.ceil(visKids(tdListDone) / 2);
  addSec(tdSecDone, doneRows * CARD_H);
  const timerRows = Math.ceil(visKids(tdListTimers) / 2);
  addSec(tdSecTimers, timerRows * ROW_H);
  addSec(tdQuiet, tdQuietList.hidden ? 0 : visKids(tdQuietList) * 28);
  addSec(tdPawFoot, tdPawFoot.hidden ? 0 : 32);
  return out;
}

function computeLayoutRect(el) {
  if (el === viewerEl) {
    return { top: 0, left: 0, right: viewerEl.clientWidth, bottom: viewerEl.clientHeight, width: viewerEl.clientWidth, height: viewerEl.clientHeight };
  }
  const sm = sectionMetrics();
  const tSelf = parseTranslate3d(el.style.getPropertyValue("transform"));
  if (sm.has(el)) {
    const m = sm.get(el);
    const top = m.docTop - viewerEl.scrollTop + tSelf.dy;
    return { top, left: tSelf.dx, right: 760 + tSelf.dx, bottom: top + m.height, width: 760, height: m.height };
  }
  if (el === tdListRecent || el === tdListDone || el === tdListTimers || el === tdListNeeds || el === tdQuietList) {
    const secEl = el.parentNode;
    const m = sm.get(secEl) || { listTop: 100, height: 0 };
    const inlineH = el.style.getPropertyValue("height");
    const h = (inlineH && inlineH.endsWith("px")) ? parseFloat(inlineH) : Math.max(0, m.height - 28);
    const top = m.listTop - viewerEl.scrollTop;
    return { top, left: 0, right: 760, bottom: top + h, width: 760, height: h };
  }
  // Row / card inside a list (or inner .td-row / .td-timer-row)
  let rowEl = el;
  if (el.classList.contains("td-row") && el.parentNode?.classList?.contains("td-stream-item")) rowEl = el.parentNode;
  if (el.classList.contains("td-timer-row") && el.parentNode?.classList?.contains("td-sched-item")) rowEl = el.parentNode;
  const listEl = rowEl.parentNode;
  if (listEl === tdListRecent || listEl === tdListNeeds || listEl === tdQuietList) {
    const secEl = listEl.parentNode;
    const m = sm.get(secEl) || { listTop: 100 };
    const secT = parseTranslate3d(secEl.style.getPropertyValue("transform"));
    const rowT = parseTranslate3d(rowEl.style.getPropertyValue("transform"));
    const idx = listEl.children.indexOf(rowEl);
    const rowH = listEl === tdListNeeds ? NEED_H : (listEl === tdQuietList ? 28 : ROW_H);
    const top = m.listTop + idx * rowH - viewerEl.scrollTop + secT.dy + rowT.dy;
    const left = secT.dx + rowT.dx;
    return { top, left, right: left + 760, bottom: top + rowH, width: 760, height: rowH };
  }
  if (listEl === tdListDone || listEl === tdListTimers) {
    const secEl = listEl.parentNode;
    const m = sm.get(secEl) || { listTop: 100 };
    const secT = parseTranslate3d(secEl.style.getPropertyValue("transform"));
    const rowT = parseTranslate3d(rowEl.style.getPropertyValue("transform"));
    const idx = listEl.children.indexOf(rowEl);
    const col = idx % 2;
    const row = Math.floor(idx / 2);
    const cellH = listEl === tdListDone ? CARD_H : ROW_H;
    const w = listEl.children.length === 1 ? 760 : CARD_W;
    const left = (listEl.children.length === 1 ? 0 : col * (CARD_W + 12)) + secT.dx + rowT.dx;
    const top = m.listTop + row * cellH - viewerEl.scrollTop + secT.dy + rowT.dy;
    return { top, left, right: left + w, bottom: top + cellH, width: w, height: cellH };
  }
  return { top: 0, left: 0, right: 760, bottom: 40, width: 760, height: 40 };
}

const docListeners = new Map();
const docSubBySel = new Map();
const doc = {
  documentElement: makeEl("html", "HTML"),
  body: makeEl("body", "BODY"),
  hidden: false, visibilityState: "visible", activeElement: null,
  hasFocus() { return !this.hidden; },
  createElement(tag) {
    const t = String(tag || "DIV").toUpperCase();
    if (t === "TEMPLATE") {
      const content = makeEl("", "#FRAGMENT");
      return {
        tagName: "TEMPLATE", content,
        set innerHTML(s) { content.innerHTML = s; },
        get innerHTML() { return content.innerHTML; },
      };
    }
    return makeEl("", t);
  },
  createTextNode(t) { return { nodeType: 3, textContent: String(t || "") }; },
  createDocumentFragment() { return makeEl("", "#FRAGMENT"); },
  getElementById(id) { return getEl(id); },
  querySelector(sel) {
    if (sel === "#v-collie > .viewer.chatbg" || sel === "#v-collie .viewer.chatbg") return viewerEl;
    if (sel === "dialog[open]" || sel.includes(":focus") || sel.includes(".flash") || sel.includes("[data-id=")) return null;
    const m = String(sel || "").match(/^#([a-zA-Z0-9_-]+)$/);
    if (m) return getEl(m[1]);
    if (!docSubBySel.has(sel)) docSubBySel.set(sel, makeEl("", "DIV"));
    return docSubBySel.get(sel);
  },
  querySelectorAll() { return []; },
  addEventListener(t, fn) { if (!docListeners.has(t)) docListeners.set(t, []); docListeners.get(t).push(fn); },
  removeEventListener() {},
  dispatchEvent(ev) {
    const e = { defaultPrevented: false, preventDefault() { this.defaultPrevented = true; }, stopPropagation() {}, target: doc, ...ev };
    for (const fn of [...(docListeners.get(e.type) || [])]) fn(e);
    return e;
  },
};

let nextServerPayload = null;
const sandbox = {
  console, setTimeout: fakeSetTimeout, clearTimeout: fakeClearTimeout, setInterval: () => 1, clearInterval() {},
  requestAnimationFrame: (fn) => { fn(fakeNowMs); return 1; }, cancelAnimationFrame() {},
  URL, URLSearchParams, Intl, Date, Math, JSON, Map, Set, Array, Object, Promise, Error, RegExp, Number, String, Boolean, WeakMap,
  document: doc, location: { hash: "#/collie", pathname: "/", search: "", origin: "http://127.0.0.1:17799", href: "http://127.0.0.1:17799/#/collie" },
  history: { state: {}, replaceState() {}, pushState() {} },
  navigator: { userAgent: "Mozilla/5.0" },
  localStorage: { getItem: () => null, setItem() {}, removeItem() {} },
  sessionStorage: { getItem: () => null, setItem() {}, removeItem() {} },
  matchMedia: (q) => ({
    matches: String(q || "").includes("prefers-reduced-motion: reduce")
      ? reducedMotionFlag
      : (String(q || "").includes("max-width: 760px") && sandbox.innerWidth <= 760),
    addEventListener() {}, removeEventListener() {},
  }),
  getComputedStyle: () => ({ opacity: "1", transform: "none" }),
  ResizeObserver: class { observe() {} disconnect() {} },
  MutationObserver: class { observe() {} disconnect() {} },
  IntersectionObserver: class { observe() {} disconnect() {} },
  EventSource: class { close() {} },
  HTMLElement: class {},
  CSS: { supports: () => true, escape: (s) => String(s) },
  innerWidth: 1440, innerHeight: 900,
  performance: { now: () => fakeNowMs },
  Event: class { constructor(t) { this.type = t; } },
  CustomEvent: class { constructor(t, o) { this.type = t; this.detail = o?.detail; } },
  addEventListener() {}, removeEventListener() {}, dispatchEvent() { return true; },
  fetch: async (url) => {
    if (String(url).startsWith("/api/super/today") && nextServerPayload) {
      const p = nextServerPayload;
      return {
        ok: true, status: 200,
        headers: { get: (k) => (String(k).toLowerCase() === "content-type" ? "application/json" : null) },
        text: async () => JSON.stringify(p), json: async () => p,
      };
    }
    return { ok: true, status: 200, headers: { get: () => "application/json" }, text: async () => "{}", json: async () => ({}) };
  },
};
sandbox.window = sandbox;
sandbox.globalThis = sandbox;
sandbox.self = sandbox;

const marker = "boot();";
const idx = appSrc.lastIndexOf(marker);
assert.ok(idx > 0, "boot() marker not found");
const hookSrc = [
  "window.__LIVE_TEST = {",
  "  setEnv({ active, v = 'collie' }) { view = v; cachePreAuth = false; todayViewActive = !!active; },",
  "  setStateAgents(agents) { state.agents = agents || []; },",
  "  enterTodayView, exitTodayView, loadTodayView, renderTodayView, renderTodayNeeds, refreshViewportSnap,",
  "  getTodayRenderedSig: () => _todayRenderedSig,",
  "  getLiveMaps: () => ({ motion: _todayLiveMotion.size, pulse: _todayLivePulse.size, armed: _todayLiveArmedDate, stepAnim: _todayAnimState }),",
  "  isBulkChurn: isTodaySectionBulkChurn,",
  "  itemFp: todayItemFp,",
  "};",
].join("\n");
vm.runInNewContext(i18nSrc, sandbox, { filename: "i18n.js" });
vm.runInNewContext(cacheSrc, sandbox, { filename: "cache.js" });
vm.runInNewContext(appSrc.slice(0, idx) + hookSrc + appSrc.slice(idx + marker.length), sandbox, { filename: "app.js" });

const mkItem = (id, title, summary, status = "active", time = "14:00") => ({
  root_id: id, latest_id: id + "-m", topic: title, title, time, summary, status,
});
const mkPayload = (date, recent, done = [], timers = []) => ({
  date,
  is_today: date === "2026-12-26",
  prev_date: "2026-12-25",
  recent,
  done,
  remaining_timers: timers,
  quiet: [],
  stats: { recent_count: recent.length, done_count: done.length, remaining_timer_count: timers.length, wrapped_up: done.length > 0 && recent.length === 0 },
});

(async () => {
  sandbox.CollieI18n.setLang("zh");
  const L = sandbox.__LIVE_TEST;
  L.setEnv({ active: false });

  // 1. First screen / enterTodayView -> strictly skips live animation, leaves zero inline styles
  const p1 = mkPayload("2026-12-26", [
    mkItem("r1", "Alpha", "Initial alpha", "active", "14:01"),
    mkItem("r2", "Beta", "Initial beta", "active", "14:02"),
    mkItem("r3", "Gamma", "Initial gamma", "active", "14:03"),
    mkItem("r4", "Delta", "Initial delta", "active", "14:04"),
  ], [
    mkItem("d1", "Shipped One", "Done 1", "done", "11:00"),
    mkItem("d2", "Shipped Two", "Done 2", "done", "11:10"),
  ]);
  nextServerPayload = p1;
  L.enterTodayView();
  await new Promise((r) => setImmediate(r));
  await new Promise((r) => setImmediate(r));
  assert.equal(tdListRecent.children.length, 4);
  assert.equal(L.getLiveMaps().motion, 0, "first paint must not trigger live FLIP/enter motion");
  assert.equal(L.getLiveMaps().pulse, 0, "first paint must not trigger live pulse");
  assert.equal(L.getLiveMaps().armed, "2026-12-26", "first paint arms live updates for current date");
  for (const ch of tdListRecent.children) {
    assert.deepEqual(ch.style._keys(), [], "first paint leaves zero inline styles");
  }

  // 2. P0-2: Timeline cross-order jump handoff + continuous vertical rail + shifted sibling FLIP
  const origR1 = tdListRecent.children[0];
  const origR2 = tdListRecent.children[1];
  const origR4 = tdListRecent.children[3];

  const p2 = mkPayload("2026-12-26", [
    mkItem("r3", "Gamma", "New SSE reply arrived!", "unread", "14:15"),
    mkItem("r1", "Alpha", "Initial alpha", "active", "14:01"),
    mkItem("r2", "Beta", "Initial beta", "active", "14:02"),
    mkItem("r4", "Delta", "Initial delta", "active", "14:04"),
  ], p1.done);
  nextServerPayload = p2;
  await L.loadTodayView("", { silent: true });

  const newR3 = tdListRecent.children[0];
  const newR3Row = newR3.children[1];
  assert.equal(newR3.dataset.tdKey, "r3");
  assert.equal(newR3.classList.contains("is-unread"), true, "r3 updated status class to is-unread");
  assert.equal(newR3.classList.contains("td-live-in"), true, "cross-order jumper r3 uses clean arrival handoff (no transparent fly-through)");
  assert.equal(newR3.classList.contains("td-live-flip"), false, "cross-order jumper r3 must NOT fly over transparent siblings");
  assert.ok(newR3.style.getPropertyValue("transition").includes("85ms"), "delayed stream reveal waits for siblings to clear top slot");
  assert.equal(tdListRecent.classList.contains("td-live-stream"), true, "timeline mounts continuous container rail during flight");
  assert.ok(parseFloat(tdListRecent.style.getPropertyValue("--td-rail-h")) > 0, "continuous rail height computed from first to last dot");
  assert.strictEqual(tdListRecent.children[1], origR1, "shifted r1 reuses exact <li> DOM node");
  assert.strictEqual(tdListRecent.children[2], origR2, "shifted r2 reuses exact <li> DOM node");
  assert.strictEqual(tdListRecent.children[3], origR4, "stationary r4 reuses exact <li> DOM node");
  assert.equal(origR1.classList.contains("td-live-flip"), true, "displaced r1 FLIPs smoothly down");
  assert.equal(origR2.classList.contains("td-live-flip"), true, "displaced r2 FLIPs smoothly down");
  assert.equal(origR4.classList.contains("td-live-flip"), false, "stationary r4 has zero unnecessary FLIP");
  assert.equal(newR3Row.classList.contains("td-live-upd"), true, "changed r3 triggers subtle theme-token glow");
  assert.equal(origR1.children[1].classList.contains("td-live-upd"), false, "unchanged r1 does not glow");

  // Completing transitionend & animationend + stream rail cleanup clears 100% of inline styles & classes
  newR3.dispatchEvent({ type: "transitionend", propertyName: "opacity", bubbles: false });
  assert.deepEqual(newR3.style._keys(), [], "transitionend cleans all inline styles on handoff row");
  for (const el of [origR1, origR2]) {
    el.dispatchEvent({ type: "transitionend", propertyName: "transform", bubbles: false });
    assert.deepEqual(el.style._keys(), [], "transitionend cleans all inline styles on FLIPped row");
    assert.equal(el.classList.contains("td-live-flip"), false);
  }
  newR3Row.dispatchEvent({ type: "animationend", animationName: "td-live-glow", bubbles: false });
  assert.equal(newR3Row.classList.contains("td-live-upd"), false, "animationend clears td-live-upd");
  advanceTimers(320);
  assert.equal(tdListRecent.classList.contains("td-live-stream"), false, "continuous stream rail class cleaned after flight");
  assert.deepEqual(tdListRecent.style._keys(), [], "zero residual --td-rail-h inline style");
  assert.equal(L.getLiveMaps().motion, 0);
  assert.equal(L.getLiveMaps().pulse, 0);

  // 3. New event insertion at top (viewport at scrollTop=0): enter anim + sibling rows FLIP + #td-sec-done FLIP (ancestor-deduplicated!)
  const origDoneCard0 = tdListDone.children[0];
  const origDoneCard1 = tdListDone.children[1];
  const p3 = mkPayload("2026-12-26", [
    mkItem("r5", "Epsilon", "Brand new event", "running", "14:18"),
    ...p2.recent,
  ], p1.done);
  nextServerPayload = p3;
  await L.loadTodayView("", { silent: true });

  const newR5 = tdListRecent.children[0];
  assert.equal(newR5.dataset.tdKey, "r5");
  assert.equal(newR5.classList.contains("td-live-in"), true, "newly inserted row animates entry");
  assert.equal(newR5.style.getPropertyValue("opacity"), "1", "enter commits target opacity 1");
  assert.equal(newR5.style.getPropertyValue("transform"), "translate3d(0, 0, 0)");
  assert.equal(newR3.classList.contains("td-live-flip"), true, "existing rows below FLIP down");
  assert.equal(tdSecDone.classList.contains("td-live-flip"), true, "sibling section #td-sec-done FLIPs smoothly down");
  assert.equal(origDoneCard0.classList.contains("td-live-flip"), false, "cards inside FLIPped #td-sec-done are ancestor-deduplicated");
  assert.equal(origDoneCard1.classList.contains("td-live-flip"), false);

  // Failsafe timer cleanup (without transitionend firing!) must 100% clean all inline styles
  advanceTimers(450);
  assert.equal(L.getLiveMaps().motion, 0, "failsafe timer clears all live motion entries");
  for (const el of [newR5, newR3, origR1, origR2, origR4, tdSecDone, tdListRecent]) {
    assert.deepEqual(el.style._keys(), [], "failsafe timer leaves zero inline styles");
    assert.equal(el.classList.contains("td-live-in"), false);
    assert.equal(el.classList.contains("td-live-flip"), false);
    assert.equal(el.classList.contains("td-live-stream"), false);
  }

  // 4. In-place content/status update preserves .td-stream-node + .td-row AND 2-col done-grid 2D FLIP + moveBefore()
  const origR5Dot = newR5.children[0];
  const origR5Row = newR5.children[1];
  moveBeforeCalls = 0;
  const p4 = mkPayload("2026-12-26", [
    mkItem("r5", "Epsilon", "Worker finished 80%", "attn", "14:19"),
    ...p2.recent,
  ], [
    mkItem("d3", "Shipped Three", "Done 3", "done", "14:19"),
    ...p1.done,
  ]);
  nextServerPayload = p4;
  await L.loadTodayView("", { silent: true });

  assert.strictEqual(tdListRecent.children[0], newR5, "in-place update keeps exact <li> DOM node");
  assert.strictEqual(newR5.children[0], origR5Dot, "in-place update preserves .td-stream-node dot for smooth status transition");
  assert.strictEqual(newR5.children[1], origR5Row, "in-place update preserves .td-row node");
  assert.equal(newR5.classList.contains("is-attn"), true);
  assert.equal(newR5.classList.contains("td-live-flip"), false, "in-place update does not FLIP");
  assert.equal(origR5Row.classList.contains("td-live-upd"), true, "in-place summary change triggers subtle glow");
  assert.equal(tdListDone.children[0].classList.contains("td-live-in"), true, "new done card enters smoothly");
  assert.equal(origDoneCard0.classList.contains("td-live-flip"), true, "existing done card 0 FLIPs right into col 2");
  assert.equal(origDoneCard1.classList.contains("td-live-flip"), true, "existing done card 1 FLIPs diagonally into row 2 col 1");
  advanceTimers(1000);
  // Equal-width reorder inside done uses moveBefore() and FLIPs cleanly
  const p4Reord = mkPayload("2026-12-26", p4.recent, [p4.done[2], p4.done[0], p4.done[1]]);
  nextServerPayload = p4Reord;
  await L.loadTodayView("", { silent: true });
  assert.ok(moveBeforeCalls >= 1, "reordering equal-width done cards uses moveBefore()");
  assert.strictEqual(tdListDone.children[0], origDoneCard1, "equal-width done reorder reuses exact card DOM node");
  assert.equal(origDoneCard1.classList.contains("td-live-flip"), true);
  advanceTimers(1000);
  assert.equal(L.getLiveMaps().motion, 0);
  assert.equal(L.getLiveMaps().pulse, 0);

  // 4b. P0-1: :only-child 2->1 and 1->2 width-change guard skips horizontal FLIP -> clean opacity fade (CLS === 0)
  L.renderTodayView(mkPayload("2026-12-26", p4.recent, [
    mkItem("oc1", "Card One", "Left card", "done", "11:00"),
    mkItem("oc2", "Card Two", "Right card", "done", "11:10"),
  ], [
    { id: "ot1", time: "18:00", title: "Timer 1", spec: "daily 18:00" },
    { id: "ot2", time: "21:30", title: "Timer 2", spec: "daily 21:30" },
  ]));
  const preOc2 = tdListDone.children[1];
  const preOt2 = tdListTimers.children[1];
  // 2 -> 1 (width 360 -> 760): must NOT horizontally FLIP (no +175px right-edge overshoot)
  nextServerPayload = mkPayload("2026-12-26", p4.recent, [
    mkItem("oc2", "Card Two", "Right card", "done", "11:10"),
  ], [
    { id: "ot2", time: "21:30", title: "Timer 2", spec: "daily 21:30" },
  ]);
  await L.loadTodayView("", { silent: true });
  const postOc2Single = tdListDone.children[0];
  const postOt2Single = tdListTimers.children[0];
  assert.notStrictEqual(postOc2Single, preOc2, "width-jumping 2->1 card swaps to fresh clone for CLS === 0");
  assert.equal(postOc2Single.classList.contains("td-live-flip"), false, "2->1 width-jumping card must NOT apply horizontal FLIP");
  assert.equal(postOc2Single.classList.contains("td-live-fade"), true, "2->1 width-jumping card uses soft opacity fade");
  assert.equal(postOc2Single.style.getPropertyValue("transform"), "", "2->1 card has zero inline transform");
  assert.notStrictEqual(postOt2Single, preOt2, "width-jumping 2->1 timer swaps to fresh clone");
  assert.equal(postOt2Single.classList.contains("td-live-fade"), true);
  assert.equal(postOt2Single.style.getPropertyValue("transform"), "");
  advanceTimers(400);
  assert.deepEqual(postOc2Single.style._keys(), [], "2->1 fade clears all inline styles");

  // 1 -> 2 (width 760 -> 360): must NOT horizontally FLIP over the new left card
  nextServerPayload = mkPayload("2026-12-26", p4.recent, [
    mkItem("oc3", "Card Three", "New left card", "done", "14:22"),
    mkItem("oc2", "Card Two", "Right card", "done", "11:10"),
  ], [
    { id: "ot3", time: "17:00", title: "New Timer", spec: "daily 17:00" },
    { id: "ot2", time: "21:30", title: "Timer 2", spec: "daily 21:30" },
  ]);
  await L.loadTodayView("", { silent: true });
  const postOc2Col2 = tdListDone.children[1];
  const postOt2Col2 = tdListTimers.children[1];
  assert.equal(tdListDone.children[0].classList.contains("td-live-in"), true, "new left card enters cleanly");
  assert.notStrictEqual(postOc2Col2, postOc2Single, "width-jumping 1->2 card swaps to fresh clone for CLS === 0");
  assert.equal(postOc2Col2.classList.contains("td-live-flip"), false, "1->2 width-jumping card must NOT slide over left card");
  assert.equal(postOc2Col2.classList.contains("td-live-fade"), true, "1->2 width-jumping card uses soft opacity fade");
  assert.equal(postOc2Col2.style.getPropertyValue("transform"), "");
  assert.equal(postOt2Col2.classList.contains("td-live-flip"), false, "1->2 width-jumping timer must NOT overlap left timer");
  assert.equal(postOt2Col2.classList.contains("td-live-fade"), true);
  advanceTimers(400);
  assert.equal(L.getLiveMaps().motion, 0);

  // 5. P0-3: Scrolled-down viewport anchor compensation unified with FLIP -> zero false section/row counter-FLIP!
  const pScrollBase = mkPayload("2026-12-26", [
    mkItem("s1", "S1", "msg", "active", "14:01"),
    mkItem("s2", "S2", "msg", "active", "14:02"),
    mkItem("s3", "S3", "msg", "active", "14:03"),
    mkItem("s4", "S4", "msg", "active", "14:04"),
    mkItem("s5", "S5", "msg", "active", "14:05"),
  ], p4.done);
  L.renderTodayView(pScrollBase); // #td-sec-recent docTop=100, height=278; #td-sec-done docTop=400
  viewerEl.scrollTop = 260; // #td-sec-recent top=-160 (< 0!), #td-sec-done top=+140
  const doneTopBefore = tdSecDone.getBoundingClientRect().top;
  assert.equal(doneTopBefore, 140);

  const pScrollInsert = mkPayload("2026-12-26", [
    mkItem("s0", "S0 New", "above viewport", "unread", "14:25"),
    ...pScrollBase.recent,
  ], p4.done);
  // Expand recent to show 6 items so adding s0 grows #td-sec-recent by +50px
  sandbox.innerHeight = 1400; // cap recent=8
  L.renderTodayView(pScrollBase);
  viewerEl.scrollTop = 260;
  const doneTopBefore2 = tdSecDone.getBoundingClientRect().top;
  nextServerPayload = pScrollInsert;
  await L.loadTodayView("", { silent: true });
  assert.equal(viewerEl.scrollTop, 310, "insertion above scrolled viewport compensates scrollTop by +50px");
  assert.equal(tdSecDone.getBoundingClientRect().top, doneTopBefore2, "#td-sec-done stays locked at exact same viewport pixel");
  assert.equal(tdSecRecent.classList.contains("td-live-flip"), false, "P0-3: off-top #td-sec-recent must NOT get bogus downward FLIP");
  assert.equal(tdSecDone.classList.contains("td-live-flip"), false, "anchor-compensated #td-sec-done must NOT falsely FLIP");
  for (let i = 1; i < tdListRecent.children.length; i++) {
    assert.equal(tdListRecent.children[i].classList.contains("td-live-flip"), false, "P0-3: stationary viewport rows inside #td-sec-recent must NOT counter-FLIP");
  }
  advanceTimers(1000);

  // 5b. Scrolled down while an existing row jumps to index 0 (no height change) -> scrollTop stays locked, zero hijack!
  const pScrollJump = mkPayload("2026-12-26", [
    mkItem("s3", "S3", "jumped to top while reading done", "unread", "14:26"),
    mkItem("s0", "S0 New", "above viewport", "unread", "14:25"),
    mkItem("s1", "S1", "msg", "active", "14:01"),
    mkItem("s2", "S2", "msg", "active", "14:02"),
    mkItem("s4", "S4", "msg", "active", "14:04"),
    mkItem("s5", "S5", "msg", "active", "14:05"),
  ], p4.done);
  nextServerPayload = pScrollJump;
  await L.loadTodayView("", { silent: true });
  assert.equal(viewerEl.scrollTop, 310, "row reorder above/inside scrolled view must NOT hijack scrollTop");
  assert.equal(tdSecDone.getBoundingClientRect().top, doneTopBefore2, "#td-sec-done remains rock-solid");
  advanceTimers(1000);

  // 5c. P0-4: Touch & momentum scroll guard MUST block programmatic scrollTop writes while touching or coasting!
  viewerEl.dispatchEvent({ type: "touchstart", bubbles: false });
  const pTouchInsert = mkPayload("2026-12-26", [
    mkItem("s-touch", "S Touch", "arrived during touch", "unread", "14:27"),
    ...pScrollJump.recent,
  ], p4.done);
  nextServerPayload = pTouchInsert;
  await L.loadTodayView("", { silent: true });
  assert.equal(viewerEl.scrollTop, 310, "P0-4: active touch MUST prevent writing sc.scrollTop");
  viewerEl.dispatchEvent({ type: "touchend", bubbles: false });
  // Still inside 320ms post-touch momentum window -> MUST still block scrollTop write!
  advanceTimers(120);
  const pMomentumInsert = mkPayload("2026-12-26", [
    mkItem("s-mom", "S Momentum", "arrived during momentum", "unread", "14:28"),
    ...pTouchInsert.recent,
  ], p4.done);
  nextServerPayload = pMomentumInsert;
  await L.loadTodayView("", { silent: true });
  assert.equal(viewerEl.scrollTop, 310, "P0-4: post-touch momentum window MUST prevent writing sc.scrollTop");
  viewerEl.dispatchEvent({ type: "scrollend", bubbles: false });
  advanceTimers(400);
  sandbox.innerHeight = 900;
  viewerEl.scrollTop = 0;

  // 5d. P1 checks: mobile cap=3 bulkSkip ratio & todayItemFp completeness (o.text, topic, ext)
  assert.equal(L.isBulkChurn(3, 3, 2, 1, 1), false, "P1: mobile cap=3 with 1 added + 1 updated (2/3) must NOT falsely skip");
  assert.equal(L.isBulkChurn(3, 3, 1, 2, 1), true, "P1: mobile cap=3 with 3/3 mutated still skips");
  assert.notEqual(
    L.itemFp("needs", { id: "n1", kind: "pending-inline", title: "T", options: [{ label: "Yes", text: "yes-A" }] }),
    L.itemFp("needs", { id: "n1", kind: "pending-inline", title: "T", options: [{ label: "Yes", text: "yes-B" }] }),
    "P1: needs fingerprint includes option text"
  );
  assert.notEqual(
    L.itemFp("recent", { root_id: "x", title: "T", topic: "TopicA", summary: "s", status: "active" }),
    L.itemFp("recent", { root_id: "x", title: "T", topic: "TopicB", summary: "s", status: "active" }),
    "P1: recent fingerprint includes topic"
  );
  assert.notEqual(
    L.itemFp("done", { root_id: "x", title: "T", topic: "A", artifacts: [{ kind: "file", path: "/a", name: "a", ext: "md" }] }),
    L.itemFp("done", { root_id: "x", title: "T", topic: "A", artifacts: [{ kind: "file", path: "/a", name: "a", ext: "json" }] }),
    "P1: done fingerprint includes artifact ext"
  );

  // 6. Bulk-change refresh skip guard (majority of rows replaced/changed at once -> skip animation cleanly)
  const pBulk = mkPayload("2026-12-26", [
    mkItem("b1", "Bulk 1", "x", "active", "15:01"),
    mkItem("b2", "Bulk 2", "x", "active", "15:02"),
    mkItem("b3", "Bulk 3", "x", "active", "15:03"),
    mkItem("b4", "Bulk 4", "x", "active", "15:04"),
  ], p4.done);
  nextServerPayload = pBulk;
  await L.loadTodayView("", { silent: true });
  assert.equal(L.getLiveMaps().motion, 0, "bulk refresh must skip FLIP/enter animation");
  assert.equal(L.getLiveMaps().pulse, 0, "bulk refresh must skip pulse glow");
  assert.equal(tdListRecent.children[0].dataset.tdKey, "b1", "bulk refresh still renders latest DOM");
  for (const ch of tdListRecent.children) assert.deepEqual(ch.style._keys(), []);

  // 7. High-frequency SSE burst interruption: second live update interrupts first mid-flight cleanly
  const pBurst1 = mkPayload("2026-12-26", [
    mkItem("b0", "Burst 0", "arrived", "unread", "15:05"),
    ...pBulk.recent,
  ], p4.done);
  nextServerPayload = pBurst1;
  await L.loadTodayView("", { silent: true });
  assert.ok(L.getLiveMaps().motion > 0, "burst 1 starts motion");

  advanceTimers(40); // mid-flight!
  const pBurst2 = mkPayload("2026-12-26", [
    mkItem("b3", "Bulk 3", "jumped mid-flight!", "running", "15:06"),
    mkItem("b0", "Burst 0", "arrived", "unread", "15:05"),
    mkItem("b1", "Bulk 1", "x", "active", "15:01"),
    mkItem("b2", "Bulk 2", "x", "active", "15:02"),
    mkItem("b4", "Bulk 4", "x", "active", "15:04"),
  ], p4.done);
  nextServerPayload = pBurst2;
  await L.loadTodayView("", { silent: true });
  assert.equal(tdListRecent.children[0].dataset.tdKey, "b3");
  assert.equal(tdListRecent.children[1].dataset.tdKey, "b0");
  advanceTimers(1000);
  assert.equal(L.getLiveMaps().motion, 0, "interrupted burst cleans 100% of motion state");
  assert.equal(L.getLiveMaps().pulse, 0, "interrupted burst cleans 100% of pulse state");
  for (const ch of tdListRecent.children) {
    assert.deepEqual(ch.style._keys(), [], "zero residual inline styles after rapid SSE burst");
  }

  // 8. Coordination with +10 expand/collapse:
  // 8a. Clicking +10 while live animation is in-flight clears live inline styles immediately before expand
  const manyRecent = Array.from({ length: 18 }, (_, i) => mkItem("m" + i, "Many " + i, "line " + i, "active", "15:10"));
  L.renderTodayView(mkPayload("2026-12-26", manyRecent, p4.done));
  const manyUpdated = [
    mkItem("m2", "Many 2", "bumped!", "unread", "15:11"),
    manyRecent[0], manyRecent[1], ...manyRecent.slice(3),
  ];
  nextServerPayload = mkPayload("2026-12-26", manyUpdated, p4.done);
  await L.loadTodayView("", { silent: true });
  assert.ok(L.getLiveMaps().motion > 0, "live FLIP active before +10 click");
  tdMoreRecent.dispatchEvent({ type: "click" });
  assert.equal(L.getLiveMaps().motion, 0, "clicking +10 immediately clears in-flight live FLIP/enter styles");
  assert.equal(L.getLiveMaps().pulse, 0, "clicking +10 clears in-flight live pulse");
  assert.equal(tdListRecent.children.length, 15, "+10 expand proceeds cleanly to 15 rows");

  // 8b. Live SSE update arriving mid-collapse finalizes collapse cleanly and skips fighting that section
  tdListRecent.dispatchEvent({ type: "transitionend", propertyName: "height", bubbles: false });
  tdCollapseRecent.dispatchEvent({ type: "click" });
  assert.ok(L.getLiveMaps().stepAnim.recent, "collapse anim is mid-flight");
  const manyDuringCollapse = [
    mkItem("m0", "Many 0", "updated mid-collapse", "running", "15:12"),
    ...manyUpdated.filter((x) => x.root_id !== "m0"),
  ];
  nextServerPayload = mkPayload("2026-12-26", manyDuringCollapse, p4.done);
  await L.loadTodayView("", { silent: true });
  assert.equal(L.getLiveMaps().stepAnim.recent, null, "mid-collapse live update finalizes collapse cleanly");
  assert.equal(tdListRecent.children.length, 5, "collapsed target count (5) respected");
  assert.deepEqual(tdListRecent.style._keys(), [], "no residual height/overflow inline styles");
  advanceTimers(1000);

  // 9. Hidden tab (visibilitychange -> hidden) immediately clears in-flight styles; returning skips stale anim
  const pVis1 = mkPayload("2026-12-26", [
    mkItem("m1", "Many 1", "hot update", "unread", "15:15"),
    ...manyDuringCollapse.filter((x) => x.root_id !== "m1"),
  ], p4.done);
  nextServerPayload = pVis1;
  await L.loadTodayView("", { silent: true });
  assert.ok(L.getLiveMaps().motion > 0, "live motion running before tab hides");
  doc.hidden = true;
  doc.dispatchEvent({ type: "visibilitychange" });
  assert.equal(L.getLiveMaps().motion, 0, "hiding tab immediately cleans all live motion inline styles");
  assert.equal(L.getLiveMaps().pulse, 0, "hiding tab immediately cleans all live pulse classes");
  for (const ch of tdListRecent.children) assert.deepEqual(ch.style._keys(), []);

  const pVis2 = mkPayload("2026-12-26", [
    mkItem("m3", "Many 3", "arrived while away", "unread", "15:20"),
    ...pVis1.recent.filter((x) => x.root_id !== "m3"),
  ], p4.done);
  nextServerPayload = pVis2;
  doc.hidden = false;
  doc.dispatchEvent({ type: "visibilitychange" });
  await new Promise((r) => setImmediate(r));
  await new Promise((r) => setImmediate(r));
  assert.equal(L.getLiveMaps().motion, 0, "returning to tab refreshes cleanly without replaying stale animations");
  assert.equal(tdListRecent.children[0].dataset.tdKey, "m3");

  // 10. Date switch skip guard (midnight rollover or historical date -> strictly skips live anim)
  const pPrevDay = mkPayload("2026-12-25", [
    mkItem("y1", "Yesterday 1", "past", "active", "10:00"),
  ], []);
  nextServerPayload = pPrevDay;
  await L.loadTodayView("2026-12-25");
  assert.equal(L.getLiveMaps().motion, 0, "date switch must skip live anim");
  assert.equal(L.getLiveMaps().pulse, 0);
  // Even an explicit live=true call across date boundary skips animation
  L.renderTodayView(pVis2, "", { live: true });
  assert.equal(L.getLiveMaps().motion, 0, "cross-date live render must skip anim");
  assert.equal(L.getLiveMaps().pulse, 0);

  // 11. View switch back from Main/Topic -> enterTodayView skips live anim even if payload changed
  L.exitTodayView({ immediate: true });
  const pBack = mkPayload("2026-12-26", [
    mkItem("m4", "Many 4", "changed while in Main", "unread", "15:25"),
    ...pVis2.recent.filter((x) => x.root_id !== "m4"),
  ], p4.done);
  nextServerPayload = pBack;
  L.enterTodayView();
  await new Promise((r) => setImmediate(r));
  await new Promise((r) => setImmediate(r));
  assert.equal(L.getLiveMaps().motion, 0, "returning to Today from Main skips live anim");
  assert.equal(L.getLiveMaps().pulse, 0);

  // 12. prefers-reduced-motion: reduce -> synchronous live updates with zero anim classes / inline styles
  reducedMotionFlag = true;
  L.refreshViewportSnap();
  const pReduced = mkPayload("2026-12-26", [
    mkItem("m5", "Many 5", "reduced motion update", "unread", "15:28"),
    ...pBack.recent.filter((x) => x.root_id !== "m5"),
  ], p4.done);
  nextServerPayload = pReduced;
  await L.loadTodayView("", { silent: true });
  assert.equal(tdListRecent.children[0].dataset.tdKey, "m5");
  assert.equal(L.getLiveMaps().motion, 0, "prefers-reduced-motion: reduce skips all FLIP/enter motion");
  assert.equal(L.getLiveMaps().pulse, 0, "prefers-reduced-motion: reduce skips all pulse glow");
  for (const ch of tdListRecent.children) assert.deepEqual(ch.style._keys(), []);

  // 13. Mobile #td-sec-needs live insertion (P0-4 top-band visibility), single-reflow merge, update & clear
  reducedMotionFlag = false;
  L.refreshViewportSnap();
  sandbox.innerWidth = 390;
  sandbox.innerHeight = 844;
  L.refreshViewportSnap();
  L.renderTodayView(pReduced);
  const keptRecentNode0 = tdListRecent.children[0];
  // P0-4: when near top (scrollTop = 48 <= 140), newly appearing #td-sec-needs stays visible (no downward scrollTop hide!)
  viewerEl.scrollTop = 48;
  L.setStateAgents([{ name: "stray-1", pane_id: "p-stray-1", status: "blocked", cwd: "/tmp/work", updated: new Date().toISOString() }]);
  L.renderTodayNeeds();
  assert.equal(tdSecNeeds.hidden, false, "mobile live needs card reveals #td-sec-needs");
  assert.equal(viewerEl.scrollTop, 48, "P0-4: near-top scrollTop=48 must NOT push newly appearing #td-sec-needs out of view");
  assert.equal(tdSecNeeds.classList.contains("td-live-in"), true, "newly revealed needs section enters smoothly");
  assert.equal(tdSecRecent.classList.contains("td-live-flip"), true, "#td-sec-recent FLIPs down below #td-sec-needs");
  assert.strictEqual(tdListRecent.children[0], keptRecentNode0, "needs live update preserves #td-list-recent DOM nodes untouched");
  advanceTimers(400);
  assert.equal(L.getLiveMaps().motion, 0);

  // P1: Merged needs + sections update in renderTodayView runs in ONE single forced reflow
  let reflowCount = 0;
  Object.defineProperty(todayPane, "offsetHeight", { configurable: true, get() { reflowCount++; return 800; } });
  L.setStateAgents([
    { name: "stray-2", pane_id: "p-stray-2", status: "blocked", cwd: "/tmp/work-2", updated: new Date().toISOString() },
    { name: "stray-1", pane_id: "p-stray-1", status: "blocked", cwd: "/tmp/work", updated: new Date().toISOString() },
  ]);
  const pMerged = mkPayload("2026-12-26", [
    mkItem("m-merged", "Merged Live", "arrived with needs", "running", "15:29"),
    ...pReduced.recent,
  ], p4.done);
  nextServerPayload = pMerged;
  await L.loadTodayView("", { silent: true });
  assert.equal(reflowCount, 1, "P1: simultaneous needs + sections live refresh must execute only 1 forced reflow");
  Object.defineProperty(todayPane, "offsetHeight", { configurable: true, value: 28, writable: true });
  advanceTimers(1000);
  viewerEl.scrollTop = 0;

  // 13b. In-place content change on existing need card -> reuses card DOM node & triggers subtle glow
  const origNeedCard = tdListNeeds.children[0];
  L.setStateAgents([
    { name: "stray-2", pane_id: "p-stray-2", status: "blocked", cwd: "/tmp/work-2-updated", updated: new Date().toISOString() },
    { name: "stray-1", pane_id: "p-stray-1", status: "blocked", cwd: "/tmp/work", updated: new Date().toISOString() },
  ]);
  L.renderTodayNeeds();
  assert.strictEqual(tdListNeeds.children[0], origNeedCard, "in-place need update reuses DOM node");
  assert.equal(origNeedCard.classList.contains("td-live-upd"), true, "in-place need update triggers subtle glow");
  advanceTimers(1000);
  assert.equal(L.getLiveMaps().pulse, 0);

  // Dismiss all need cards -> #td-sec-needs hides and #td-sec-recent FLIPs smoothly back up
  L.setStateAgents([]);
  L.renderTodayNeeds();
  assert.equal(tdSecNeeds.hidden, true);
  assert.equal(tdSecRecent.classList.contains("td-live-flip"), true, "#td-sec-recent FLIPs back up when needs clears");
  advanceTimers(400);
  assert.equal(L.getLiveMaps().motion, 0);
  assert.deepEqual(tdSecRecent.style._keys(), []);

  // 14. Live silent refresh while Needs-you filter is active keeps filter ON and hides #td-more-recent,
  //     and auto-clears filter when the last attn item resolves.
  sandbox.innerWidth = 1440;
  sandbox.innerHeight = 900;
  L.refreshViewportSnap();
  const pAttnLive1 = mkPayload("2026-12-26", [
    mkItem("la1", "Attn 1", "needs review 1", "attn", "15:30"),
    mkItem("la2", "Active 2", "running fine", "active", "15:25"),
    mkItem("la3", "Attn 3", "needs review 3", "attn", "15:20"),
    mkItem("la4", "Active 4", "ok", "active", "15:15"),
    mkItem("la5", "Active 5", "ok", "active", "15:10"),
    mkItem("la6", "Attn 6", "needs review 6", "attn", "15:05"),
  ], p4.done);
  L.renderTodayView(pAttnLive1);
  assert.equal(tdRecentAttnFilter.hidden, false);
  tdRecentAttnFilter.dispatchEvent({ type: "click" });
  assert.equal(tdRecentAttnFilter.getAttribute("aria-pressed"), "true");
  assert.equal(tdListRecent.children.length, 3, "filter ON shows all 3 attn items including item #6");
  assert.equal(tdMoreRecent.hidden, true);

  // Silent live update adds one more attn item -> stays filtered (4 attn items, #td-more-recent stays hidden)
  const pAttnLive2 = mkPayload("2026-12-26", [
    mkItem("la0", "Attn 0", "new blocker", "attn", "15:32"),
    ...pAttnLive1.recent,
  ], p4.done);
  nextServerPayload = pAttnLive2;
  await L.loadTodayView("", { silent: true });
  assert.equal(tdRecentAttnFilter.getAttribute("aria-pressed"), "true", "live refresh preserves active Needs-you filter");
  assert.equal(tdListRecent.children.length, 4, "live refresh renders 4 attn items while filtered");
  assert.equal(tdMoreRecent.hidden, true, "live refresh keeps #td-more-recent hidden while filtered");
  advanceTimers(1000);

  // Silent live update clears all attn items -> auto-resets filter OFF, hides pill, and caches normalized f:0 sig (P1-2)
  const pAttnLive3 = mkPayload("2026-12-26", pAttnLive1.recent.map((x) => ({ ...x, status: "active" })), p4.done);
  nextServerPayload = pAttnLive3;
  await L.loadTodayView("", { silent: true });
  assert.equal(tdRecentAttnFilter.hidden, true, "live refresh hides pill once attn drops to 0");
  assert.equal(tdRecentAttnFilter.getAttribute("aria-pressed"), "false");
  assert.equal(tdListRecent.children.length, 5, "live refresh auto-resets to regular 5-item cap when attn hits 0");
  assert.equal(tdMoreRecent.hidden, false, "live refresh restores #td-more-recent once filter auto-resets");
  assert.ok(L.getTodayRenderedSig().includes("|f:0|"), "P1-2: live 0-attn reset caches normalized f:0 sig");
  assert.equal(L.renderTodayView(pAttnLive3), false, "P1-2: subsequent 304/same-payload render after live 0-attn reset skips DOM rebuild");
  advanceTimers(1000);

  L.exitTodayView({ immediate: true });
})().catch((err) => {
  console.error(err);
  process.exit(1);
});
`
	if out, err := runNodeScript(t, ".", script, appJSPath); err != nil {
		t.Fatalf("Today live update animation runtime test failed: %v\n%s", err, string(out))
	}
}
