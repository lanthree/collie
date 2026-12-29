package web

import (
	"os"
	"strings"
	"testing"
)

func TestQuotaResetInstantLocalization(t *testing.T) {
	t.Parallel()

	raw, err := os.ReadFile("js/00-core-api-pickers.js")
	if err != nil {
		t.Fatalf("read web/js/00-core-api-pickers.js: %v", err)
	}
	src := string(raw)
	const startTag = "// <quota-reset-localize>"
	const endTag = "// </quota-reset-localize>"
	i := strings.Index(src, startTag)
	j := strings.Index(src, endTag)
	if i < 0 || j < 0 || j <= i {
		t.Fatalf("missing %s..%s markers in web/js/00-core-api-pickers.js", startTag, endTag)
	}
	snippet := src[i : j+len(endTag)]

	script := snippet + `
const assert = require("assert");
const now = Date.parse("2026-12-29T06:41:47Z");

// 1. Screenshot case: 07:23Z rendered in Asia/Shanghai -> 15:23 GMT+8 · in 42m / 42 分钟后
{
  const input = "Antigravity CLI  quota limit reached (resets 2026-12-29T07:23:00Z)";
  const zh = localizeResetInstants(input, { zone: "Asia/Shanghai", lang: "zh", now });
  assert.strictEqual(zh, "Antigravity CLI  quota limit reached (resets 15:23 GMT+8 · 42 分钟后)");
  const en = localizeResetInstants(input, { zone: "Asia/Shanghai", lang: "en", now });
  assert.strictEqual(en, "Antigravity CLI  quota limit reached (resets 15:23 GMT+8 · in 42m)");
}

// 2. Different timezone (same local day in PST: 06:41Z is 12/28 22:41 PST, 07:23Z is 12/28 23:23 PST;
//    cross-day in PST: 09:23Z is 12/29 01:23 PST)
{
  const sameDayLA = localizeResetInstants(
    "Antigravity CLI quota limit reached (resets 2026-12-29T07:23:00Z)",
    { zone: "America/Los_Angeles", lang: "en", now }
  );
  assert.strictEqual(sameDayLA, "Antigravity CLI quota limit reached (resets 23:23 PST · in 42m)");
  const nextDayLA = localizeResetInstants(
    "Antigravity CLI quota limit reached (resets 2026-12-29T09:23:00Z)",
    { zone: "America/Los_Angeles", lang: "en", now }
  );
  assert.strictEqual(nextDayLA, "Antigravity CLI quota limit reached (resets 12/29 01:23 PST · in 2h 42m)");
}

// 3. UTC zone still shows explicit UTC label + relative countdown
{
  const input = "You've hit your limit · resets 2026-12-29T07:23:00Z";
  const out = localizeResetInstants(input, { zone: "UTC", lang: "en", now });
  assert.strictEqual(out, "You've hit your limit · resets 07:23 UTC · in 42m");
}

// 4. Multi-hour countdown + Chinese router fallback notice ("预计 ... 重置")
{
  const input = "原模型（Antigravity）额度已满（预计 2026-12-29T10:23:00Z 重置），已自动切至备用";
  const zh = localizeResetInstants(input, { zone: "Asia/Shanghai", lang: "zh", now });
  assert.strictEqual(zh, "原模型（Antigravity）额度已满（预计 18:23 GMT+8 · 3 小时 42 分钟后 重置），已自动切至备用");
  const en = localizeResetInstants(
    "Primary model (Antigravity) hit quota (resets 2026-12-29T10:23:00Z); auto-switched",
    { zone: "Asia/Shanghai", lang: "en", now }
  );
  assert.strictEqual(en, "Primary model (Antigravity) hit quota (resets 18:23 GMT+8 · in 3h 42m); auto-switched");
}

// 5. Already-passed reset instant
{
  const input = "Quota limit reached (resets 2026-12-29T06:30:00Z)";
  const zh = localizeResetInstants(input, { zone: "Asia/Shanghai", lang: "zh", now });
  assert.strictEqual(zh, "Quota limit reached (resets 14:30 GMT+8 · 已过)");
  const en = localizeResetInstants(input, { zone: "Asia/Shanghai", lang: "en", now });
  assert.strictEqual(en, "Quota limit reached (resets 14:30 GMT+8 · passed)");
}

// 6. Relative durations & unrelated strings are untouched
{
  for (const s of [
    "Quota limit reached (resets in 3h 42m)",
    "Quota limit reached (resets 7:23 PST)",
    "Connection reset by peer",
    "",
  ]) {
    assert.strictEqual(localizeResetInstants(s, { zone: "Asia/Shanghai", lang: "zh", now }), s);
  }
}

console.log("OK");
`

	out, err := runNodeScript(t, ".", script)
	if err != nil {
		t.Fatalf("node script failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "OK") {
		t.Fatalf("unexpected output: %s", out)
	}
}
