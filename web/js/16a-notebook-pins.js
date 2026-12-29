  // ───────────────────────────── Notebook Bookmarks Tab (紧凑单行 / 展开分组 / 跳回微闪)
  var NOTES_COMPACT_PINS = 3;
  var notesCurPinId = "";
  var _npPinsSig = "";
  var _npPinsFastRef = null;
  var _npPinJumpTimer = 0;

  function pinTimeInfo(iso, grouped) {
    const key = localCalendarDayKey(iso);
    if (!key) return { grp: "earlier", when: "" };
    const today = localCalendarDayKey(Date.now()), wd = displayClock.civil(today).getUTCDay();
    const hm = formatHHMM24(iso);
    if (key >= today) return { grp: "today", when: hm };
    if (key === displayClock.shift(today, -1)) return { grp: "yday", when: grouped ? hm : tx("notes.pinYesterday") };
    if (key >= displayClock.shift(today, -((wd + 6) % 7))) {
      const days = curLang() === "zh" ? ["周日", "周一", "周二", "周三", "周四", "周五", "周六"] : ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"];
      return { grp: "week", when: days[displayClock.civil(key).getUTCDay()] };
    }
    const md = `${+key.slice(5,7)}/${+key.slice(8)}`;
    return { grp: "earlier", when: today.slice(0,4) === key.slice(0,4) ? md : key.slice(0,4) + "/" + md };
  }
  function notebookPinRowHTML(p, grouped) {
    const rawSum = typeof stripNotebookInternalPrefix === "function" ? stripNotebookInternalPrefix(p.summary) : String(p.summary || "").trim();
    const sum = rawSum || p.summary || tx("collie.pinnedMsg");
    const ti = pinTimeInfo(p.at, grouped);
    const topic = typeof cleanNotebookTitle === "function" ? cleanNotebookTitle(p.topic) : cleanTopicText(p.topic);
    const tip = topic ? `${sum} · ${topic}` : sum;
    const unpinLbl = tx("collie.unpin");
    return `<div class="np-pin-row${notesCurPinId === p.id ? " is-cur" : ""}" role="listitem" tabindex="0" data-goto-pin="${esc(p.id)}" title="${esc(tip)}" aria-label="${esc(sum.slice(0, 48))}">${ICON_BOOKMARK_SM}<span class="np-pin-txt">${esc(sum)}</span>${ti.when ? `<span class="np-pin-time">${esc(ti.when)}</span>` : ""}<button type="button" class="np-pin-unpin" data-unpin="${esc(p.id)}" title="${esc(unpinLbl)}" aria-label="${esc(unpinLbl)}">${ICON_X}</button></div>`;
  }
  function syncNotebookPinCurrentMark() {
    for (const row of $("#np-pins-list")?.querySelectorAll?.(".np-pin-row") || []) {
      row.classList.toggle("is-cur", !!notesCurPinId && row.dataset.gotoPin === notesCurPinId);
    }
  }
  function renderNotebookPins(opts = {}) {
    const isPins = typeof sidePaneActiveMode !== "undefined" && sidePaneActiveMode === "pins";
    const expanded = typeof isNotebookExpanded === "function" ? isNotebookExpanded() : (typeof notesExpanded !== "undefined" && !!notesExpanded);
    const delSig = typeof pendingChatDeleteSig === "function" ? pendingChatDeleteSig() : "";
    const localPinSig = typeof pinnedLocal !== "undefined" && pinnedLocal?.size
      ? [...pinnedLocal].map(([k, v]) => `${k}:${v ? 1 : 0}`).join(",")
      : "";
    const lang = curLang(), day = dayBounds();
    const pinnedRef = sup?.pinned;
    if (!opts.force && _npPinsFastRef
      && _npPinsFastRef.pinnedRef === pinnedRef && _npPinsFastRef.len === (Array.isArray(pinnedRef) ? pinnedRef.length : -1)
      && _npPinsFastRef.localPinSig === localPinSig
      && _npPinsFastRef.isPins === isPins && _npPinsFastRef.expanded === expanded
      && _npPinsFastRef.lang === lang && _npPinsFastRef.day === day
      && _npPinsFastRef.curId === notesCurPinId && _npPinsFastRef.delSig === delSig) {
      return;
    }
    const all = activePinned(), total = all.length;
    const cntEl = $("#np-pins-cnt");
    const nextCntText = total > 0 ? String(total) : "";
    if (cntEl && cntEl.textContent !== nextCntText) cntEl.textContent = nextCntText;
    if (notesCurPinId && !all.some((p) => p.id === notesCurPinId)) notesCurPinId = "";
    const extra = Math.max(0, total - NOTES_COMPACT_PINS);
    if (typeof _npHasExtraPins !== "undefined") _npHasExtraPins = extra > 0;
    const moreEl = $("#np-pins-more");
    if (moreEl) {
      if (extra > 0) {
        const nextMoreTxt = `+${extra}`;
        if (moreEl.textContent !== nextMoreTxt) moreEl.textContent = nextMoreTxt;
        const nextMoreTitle = tx("notes.morePinsTitle", "", { n: total });
        if (moreEl.title !== nextMoreTitle) moreEl.title = nextMoreTitle;
      }
      const hideMore = !isPins || expanded || extra <= 0;
      if (moreEl.hidden !== hideMore) moreEl.hidden = hideMore;
      const nextTab = hideMore ? -1 : 0;
      if (moreEl.tabIndex !== nextTab) moreEl.tabIndex = nextTab;
      const nextAh = hideMore ? "true" : "false";
      if (moreEl.getAttribute("aria-hidden") !== nextAh) moreEl.setAttribute("aria-hidden", nextAh);
    }
    const listEl = $("#np-pins-list");
    if (!listEl) return;
    _npPinsFastRef = { pinnedRef, len: Array.isArray(pinnedRef) ? pinnedRef.length : -1, localPinSig, isPins, expanded, lang, day, curId: notesCurPinId, delSig };
    const modeKey = total ? (expanded ? 1 : 0) : 0;
    const sig = `${lang}|${modeKey}|${day}|${all.map((p) => `${p.id}|${p.at || ""}|${p.summary || ""}|${p.topic || ""}`).join("\x1e")}`;
    if (!opts.force && sig === _npPinsSig) {
      syncNotebookPinCurrentMark();
      return;
    }
    _npPinsSig = sig;
    if (!total) {
      listEl.innerHTML = `<div class="np-empty" role="status">${esc(tx("notes.pinEmpty"))}</div>`;
      return;
    }
    if (!expanded) {
      listEl.innerHTML = all.slice(0, NOTES_COMPACT_PINS).map((p) => notebookPinRowHTML(p, false)).join("");
      return;
    }
    const buckets = { today: [], yday: [], week: [], earlier: [] };
    for (const p of all) (buckets[pinTimeInfo(p.at, true).grp] || buckets.earlier).push(p);
    let html = "";
    for (const [key, label] of [["today", tx("notes.pinToday")], ["yday", tx("notes.pinYesterday")], ["week", tx("notes.pinWeek")], ["earlier", tx("notes.pinEarlier")]]) {
      const rows = buckets[key];
      if (!rows.length) continue;
      html += `<div class="np-pin-grp"><span>${esc(label)}</span></div>` +
        rows.map((p) => notebookPinRowHTML(p, key === "today" || key === "yday")).join("");
    }
    listEl.innerHTML = html;
  }
  function jumpToPinnedMessage(id) {
    if (!id) return;
    notesCurPinId = id;
    syncNotebookPinCurrentMark();
    clearTimeout(_npPinJumpTimer);
    _npPinJumpTimer = 0;
    if (!isWideNotesViewport()) {
      if (typeof consumeMobileHomeNotesOrigin === "function") consumeMobileHomeNotesOrigin({ ensureMain: true });
      DrawerShell.clearNotesOverlay({ force: true, sync: true });
      const delay = typeof prefersReducedMotion === "function" && prefersReducedMotion() ? 0 : 180;
      if (delay > 0) { _npPinJumpTimer = setTimeout(() => { _npPinJumpTimer = 0; jumpToEntry(id); }, delay); return; }
    }
    jumpToEntry(id);
  }
  (() => {
    const listEl = $("#np-pins-list");
    listEl?.addEventListener("click", (ev) => {
      const unpin = ev.target.closest("[data-unpin]");
      if (unpin) { ev.preventDefault(); ev.stopPropagation(); if (notesCurPinId === unpin.dataset.unpin) notesCurPinId = ""; togglePin(unpin.dataset.unpin, false); return; }
      const row = ev.target.closest("[data-goto-pin]");
      if (!row) return;
      ev.preventDefault(); ev.stopPropagation();
      jumpToPinnedMessage(row.dataset.gotoPin);
    });
    listEl?.addEventListener("keydown", (ev) => {
      if ((ev.key !== "Enter" && ev.key !== " ") || ev.target.closest("[data-unpin]")) return;
      const row = ev.target.closest("[data-goto-pin]");
      if (row) { ev.preventDefault(); jumpToPinnedMessage(row.dataset.gotoPin); }
    });
  })();
