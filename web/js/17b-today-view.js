  // ───────────────────────────── Today View (#today-pane · KISS 3-section daily paper)
  var todayViewActive = false;
  var todayViewDate = "";
  var pendingOpenToday = null;
  var TODAY_LIVE_KEY = "__today__";
  var _todayServerTodayYMD = "";
  var _todayData = null;
  var _todayCache = new Map();
  var _todayReqSeq = 0;
  var _todayFgPending = 0;
  var _todaySilentSeq = 0;
  var _todaySavedMainPos = null;
  var _todaySavedScrollPos = null;
  var _todayPendingRestoreTop = null;
  var _todayNeedScrollTop = false;
  var _todayRefreshTimer = 0;
  var _todayBoundaryTimer = 0;
  var _todayIdleWarmTimer = 0;
  var _todayIdleWarmIdle = 0;
  var _todayTransTimer = 0;
  var _todayLastSig = "";
  var _todayRenderedSig = "";
  var _todayMobFetchedAt = 0;
  var _todayRecentAttnOnly = false;
  var TODAY_SECTION_CAP = { recent: 3, done: 2, timers: 4 };
  var TODAY_STEP_SIZE = 10;
  var TD_EXPAND_MS = 220;
  var TD_COLLAPSE_MS = 200;
  var TD_ANIM_EASE = "cubic-bezier(0.22, 1, 0.36, 1)";
  var _todayExpanded = { recent: false, done: false, timers: false, quiet: false };
  var _todayExtraShown = { recent: 0, done: 0, timers: 0 };
  var _todayQuietShown = 0;
  var _todayManualLock = { recent: false, done: false, timers: false };
  var _todayManualCap = { recent: 0, done: 0, timers: 0 };
  var _todayExpandedDate = "";
  var _todayResizeTimer = 0;
  var _todayAnimState = { recent: null, done: null, timers: null, quiet: null };
  var _todayScrollAnim = null;

  function getTodaySectionCaps() {
    const w = typeof window !== "undefined" ? (Number(window.innerWidth) || 0) : 0;
    const h = typeof window !== "undefined" ? (Number(window.innerHeight) || 0) : 0;
    if (w < 768) return { recent: 3, done: 2, timers: 4 };
    if (h >= 1300) return { recent: 8, done: 6, timers: 6 };
    if (h >= 900) return { recent: 5, done: 4, timers: 4 };
    return { recent: 3, done: 2, timers: 4 };
  }
  function syncTodaySectionCaps() {
    TODAY_SECTION_CAP = getTodaySectionCaps();
    return TODAY_SECTION_CAP;
  }

  var todayPaneEl = $("#today-pane");
  var todayBodyEl = $("#td-body");
  var todaySkelEl = null;
  var todayEyebrowEl = $("#td-eyebrow");
  var todayDateTitleEl = $("#td-date-title");
  var todayDateSubEl = $("#td-date-sub");
  var todayTodayBtn = $("#td-today-btn");
  var todayPrevBtn = $("#td-prev-btn");
  var todayNextBtn = $("#td-next-btn");
  var todaySecNeeds = $("#td-sec-needs");
  var todayCntNeeds = $("#td-cnt-needs");
  var todayListNeeds = $("#td-list-needs");
  var _todayNeedsSig = "";
  var _todayLastNeedsCount = -1;
  var todaySecRecent = $("#td-sec-recent");
  var todayCntRecent = $("#td-cnt-recent");
  var todayRecentAttnFilterBtn = $("#td-recent-attn-filter");
  var todayListRecent = $("#td-list-recent");
  var todayMoreRecent = $("#td-more-recent");
  var todayCollapseRecent = $("#td-collapse-recent");
  var todaySecDone = $("#td-sec-done");
  var todayCntDone = $("#td-cnt-done");
  var todayListDone = $("#td-list-done");
  var todayMoreDone = $("#td-more-done");
  var todayCollapseDone = $("#td-collapse-done");
  var todaySecTimers = $("#td-sec-timers");
  var todayCntTimers = $("#td-cnt-timers");
  var todayListTimers = $("#td-list-timers");
  var todayMoreTimers = $("#td-more-timers");
  var todayCollapseTimers = $("#td-collapse-timers");
  var todayEmptyEl = $("#td-empty");
  var todayQuietEl = $("#td-quiet");
  var todayQuietBtn = $("#td-quiet-btn");
  var todayQuietList = $("#td-quiet-list");
  var todayQuietMoreRow = $("#td-quiet-more-row");
  var todayQuietMoreBtn = $("#td-quiet-more");
  var todayQuietCollapseBtn = $("#td-quiet-collapse");
  var todayPawFootEl = $("#td-paw-foot");
  var todayAskSummaryBtn = $("#td-ask-summary-btn");
  var todayAskSummaryLbl = $("#td-ask-summary-lbl");
  var todayMobBarEl = $("#today-mob-bar");
  var todayMobTxtEl = $("#today-mob-txt");
  var todayMobDotEl = $("#today-mob-dot");
  var todayHeadBtnEl = $("#open-today-btn");
  var todayHeadDotEl = $("#open-today-dot");

  var ICON_TD_CHECK = `<svg class="td-ico-done" viewBox="0 0 16 16" aria-hidden="true"><path d="M3.2 8.4l3.1 3.1 6.5-6.8"/></svg>`;
  var ICON_TD_FILTER_CHECK = `<svg class="td-filter-check" viewBox="0 0 16 16" aria-hidden="true"><path d="M3.2 8.4l3.1 3.1 6.5-6.8"/></svg>`;
  var ICON_TD_LINK = `<svg class="td-art-ico" viewBox="0 0 16 16" aria-hidden="true"><path d="M6.8 9.2l2.4-2.4M5.4 6.4L4 7.8a2.3 2.3 0 0 0 3.2 3.2l1.4-1.4M10.6 9.6L12 8.2A2.3 2.3 0 0 0 8.8 5L7.4 6.4"/></svg>`;
  var ICON_TD_QUOTE = `<svg viewBox="0 0 16 16" aria-hidden="true"><path d="M3.5 3.5v4.8A2.2 2.2 0 0 0 5.7 10.5h6.8"/><path d="M9.6 7.8L12.5 10.5 9.6 13.2"/></svg>`;
  var ICON_TD_CHEV = `<svg class="td-more-chev" viewBox="0 0 16 16" aria-hidden="true"><path d="M4.2 6.2L8 10l3.8-3.8"/></svg>`;
  var ICON_TD_PAW = `<svg class="td-paw-ico" viewBox="0 0 24 24" aria-hidden="true"><circle cx="7.4" cy="9.2" r="2.1"/><circle cx="12" cy="7.2" r="2.1"/><circle cx="16.6" cy="9.2" r="2.1"/><circle cx="19.1" cy="13.2" r="1.9"/><path d="M12 11.4c-3.1 0-5.7 2.4-5.7 5.2 0 1.8 1.3 2.9 3 2.9 1.1 0 1.8-.4 2.7-.4s1.6.4 2.7.4c1.7 0 3-1.1 3-2.9 0-2.8-2.6-5.2-5.7-5.2z"/></svg>`;

  function effectiveTodayCap(secKey) {
    const curCap = TODAY_SECTION_CAP[secKey] || 4;
    if (_todayManualLock[secKey] && !_todayExpanded[secKey] && _todayManualCap[secKey] > 0) {
      return Math.min(_todayManualCap[secKey], curCap);
    }
    return curCap;
  }
  function todayVisibleCount(secKey, total) {
    if (_todayExpanded[secKey]) return total;
    const baseCap = effectiveTodayCap(secKey);
    const extra = Math.max(0, Number(_todayExtraShown[secKey]) || 0);
    return Math.min(total, baseCap + extra);
  }
  function resetTodayExpanded(dateKey = "") {
    _todayExpanded = { recent: false, done: false, timers: false, quiet: false };
    _todayExtraShown = { recent: 0, done: 0, timers: 0 };
    _todayQuietShown = 0;
    _todayManualLock = { recent: false, done: false, timers: false };
    _todayManualCap = { recent: 0, done: 0, timers: 0 };
    _todayRecentAttnOnly = false;
    _todayExpandedDate = String(dateKey || "");
  }

  function isTodayRecentNeedsYou(item) {
    return String(item?.status || "") === "attn";
  }

  function normalizeTodayRecentAttnFilter(recent) {
    if (_todayRecentAttnOnly && !(Array.isArray(recent) && recent.some(isTodayRecentNeedsYou))) {
      _todayRecentAttnOnly = false;
    }
    return _todayRecentAttnOnly;
  }

  function resolveTodayRecentView(recent) {
    const all = Array.isArray(recent) ? recent : [];
    const attn = all.filter(isTodayRecentNeedsYou);
    normalizeTodayRecentAttnFilter(all);
    const filtered = _todayRecentAttnOnly && attn.length > 0;
    const vis = filtered ? attn : all.slice(0, todayVisibleCount("recent", all.length));
    return { all, attn, filtered, vis };
  }

  function syncTodayRecentAttnFilter(attnCount, filtered) {
    if (!todayRecentAttnFilterBtn) return;
    const show = attnCount > 0;
    todayRecentAttnFilterBtn.hidden = !show;
    todayRecentAttnFilterBtn.setAttribute("aria-pressed", show && filtered ? "true" : "false");
    if (!show) {
      if (todayRecentAttnFilterBtn.innerHTML !== "") todayRecentAttnFilterBtn.innerHTML = "";
      return;
    }
    const nextHtml = `<span class="td-filter-dot" aria-hidden="true"></span>${ICON_TD_FILTER_CHECK}<span class="td-filter-lbl">${esc(tx("today.filterNeedsYou", "", { n: attnCount }))}</span>`;
    if (todayRecentAttnFilterBtn.innerHTML !== nextHtml) todayRecentAttnFilterBtn.innerHTML = nextHtml;
  }

  var TODAY_BUILTIN_TITLE_KEYS = {
    morning_brief: "set.morningTitle",
    weekly_review: "set.weeklyTitle",
    stale_follow: "set.staleTitle",
    proactive_checkin: "set.proactiveTitle",
    dream: "set.dreamLabel",
  };

  function resolveTodaySummary(item) {
    const errKind = String(item?.error_kind || "").trim();
    if (errKind) {
      const key = `today.err.${errKind}`;
      const loc = tx(key, "");
      if (loc && loc !== key) return loc;
    }
    return String(item?.summary || "").trim();
  }

  function resolveTodayQuietTitle(item) {
    const kind = String(item?.kind || "").trim();
    const key = TODAY_BUILTIN_TITLE_KEYS[kind];
    if (key) {
      const loc = tx(key, "");
      if (loc && loc !== key) return loc;
    }
    return String(item?.title || item?.topic || item?.id || "").trim();
  }

  function resolveTodayQuietReason(item) {
    const rk = String(item?.reason_kind || "").trim();
    if (rk) {
      const key = `today.quietReason.${rk}`;
      const loc = tx(key, "");
      if (loc && loc !== key) return loc;
    }
    return String(item?.reason || "").trim();
  }

  function renderTodayQuietRow(item) {
    const timeStr = String(item?.time || "").trim();
    const name = resolveTodayQuietTitle(item);
    const reason = resolveTodayQuietReason(item);
    const key = typeof todayItemKey === "function" ? todayItemKey("quiet", item) : String(item?.id || "").trim();
    return `<li class="td-quiet-item" data-td-key="${esc(key)}">` +
      (timeStr ? `<time class="td-quiet-time">${esc(timeStr)}</time>` : "") +
      `<span class="td-quiet-name">${esc(name)}</span>` +
      (reason ? `<span class="td-quiet-reason">${esc(reason)}</span>` : "") +
    `</li>`;
  }

  function setTodayChevBtn(btn, lbl) {
    if (!btn) return;
    const text = String(lbl || "");
    const span = btn.firstElementChild;
    const chev = btn.lastElementChild;
    if (span && span.tagName === "SPAN" && chev && String(chev.tagName || "").toLowerCase() === "svg" && chev.classList?.contains("td-more-chev")) {
      if (span.textContent !== text) span.textContent = text;
      return;
    }
    btn.innerHTML = `<span>${esc(text)}</span>${ICON_TD_CHEV}`;
  }

  function clearTodayAnimStyles(el) {
    if (!el) return;
    el.classList?.remove?.("td-anim-host", "td-anim-zero", "td-anim-row-close");
    if (el.style) {
      el.style.removeProperty?.("height");
      el.style.removeProperty?.("transition");
      el.style.removeProperty?.("overflow");
      el.style.removeProperty?.("overflow-x");
      el.style.removeProperty?.("overflow-y");
      el.style.removeProperty?.("box-sizing");
      el.style.removeProperty?.("will-change");
    }
  }

  function clearTodayChildAnimClasses(listEl) {
    if (!listEl?.children) return;
    for (let i = 0; i < listEl.children.length; i++) {
      listEl.children[i]?.classList?.remove?.("td-anim-in", "td-anim-in-start", "td-anim-out", "td-anim-measure-hide");
    }
  }

  function cancelTodayScrollAnim() {
    const sa = _todayScrollAnim;
    if (!sa) return;
    _todayScrollAnim = null;
    if (sa.raf && typeof cancelAnimationFrame === "function") cancelAnimationFrame(sa.raf);
    if (sa.sc && sa.abort && typeof sa.sc.removeEventListener === "function") {
      sa.sc.removeEventListener("wheel", sa.abort);
      sa.sc.removeEventListener("touchstart", sa.abort);
      sa.sc.removeEventListener("pointerdown", sa.abort);
    }
  }

  function detachTodayListAnim(sec, runCleanup) {
    const st = _todayAnimState[sec];
    if (!st) return;
    _todayAnimState[sec] = null;
    st.done = true;
    if (st.timer) { clearTimeout(st.timer); st.timer = 0; }
    if (st.el && st.onEnd && typeof st.el.removeEventListener === "function") {
      st.el.removeEventListener("transitionend", st.onEnd);
      st.onEnd = null;
    }
    if (runCleanup && typeof st.finalize === "function") st.finalize();
  }

  function cancelAllTodayListAnims(runCleanup = false) {
    cancelTodayScrollAnim();
    if (typeof cancelAllTodayLiveAnims === "function") cancelAllTodayLiveAnims();
    for (const sec of ["recent", "done", "timers", "quiet"]) {
      const st = _todayAnimState[sec];
      if (!st) continue;
      const el = st.el;
      const extraEl = st.extraEl;
      detachTodayListAnim(sec, runCleanup);
      if (!runCleanup) {
        clearTodayAnimStyles(el);
        clearTodayChildAnimClasses(el);
        if (extraEl) clearTodayAnimStyles(extraEl);
      }
    }
  }

  function canAnimateTodayList(el) {
    if (!el || !el.style || !el.classList) return false;
    if (typeof document === "undefined" || document.hidden) return false;
    if (typeof prefersReducedMotion === "function" && prefersReducedMotion()) return false;
    if (typeof getComputedStyle !== "function") return false;
    if (typeof el.getBoundingClientRect !== "function") return false;
    if (typeof el.insertBefore !== "function") return false;
    const tpl = document.createElement("template");
    return !!(tpl && tpl.content);
  }

  function parseTodayHtmlNodes(html) {
    const tpl = document.createElement("template");
    tpl.innerHTML = String(html || "");
    return Array.from(tpl.content.children || []);
  }

  function todayAnimNowMs() {
    return typeof performance !== "undefined" && typeof performance.now === "function"
      ? performance.now()
      : Date.now();
  }

  function captureTodayScrollAnchor(anchorEl) {
    if (!anchorEl || typeof anchorEl.getBoundingClientRect !== "function") return null;
    const sc = typeof viewScroller === "function" ? viewScroller("collie") : null;
    if (!sc || typeof sc.getBoundingClientRect !== "function") return null;
    const scRect = sc.getBoundingClientRect();
    const anchorRect = anchorEl.getBoundingClientRect();
    const relTop = anchorRect.top - scRect.top;
    if (relTop >= 16) return null;
    const startScroll = Number(sc.scrollTop) || 0;
    return { sc, startScroll, desiredTop: Math.max(0, Math.round(startScroll + relTop - 16)) };
  }

  function stabilizeTodayCollapseScroll(anchorEl, deltaH, durMs, immediate, preAnchor = null) {
    cancelTodayScrollAnim();
    const snap = preAnchor || captureTodayScrollAnchor(anchorEl);
    if (!snap) return;
    const { sc, startScroll, desiredTop } = snap;
    const maxAfter = immediate
      ? Math.max(0, (Number(sc.scrollHeight) || 0) - (Number(sc.clientHeight) || 0))
      : Math.max(0, (Number(sc.scrollHeight) || 0) - Math.max(0, deltaH) - (Number(sc.clientHeight) || 0));
    const targetScroll = Math.max(0, Math.min(desiredTop, maxAfter));
    if (Math.abs(targetScroll - startScroll) < 2) return;
    if (immediate || typeof requestAnimationFrame !== "function" || !(durMs > 0)) {
      sc.scrollTop = targetScroll;
      return;
    }
    const startAt = todayAnimNowMs();
    const sa = { raf: 0, sc, abort: null };
    sa.abort = () => { if (_todayScrollAnim === sa) cancelTodayScrollAnim(); };
    if (typeof sc.addEventListener === "function") {
      sc.addEventListener("wheel", sa.abort, { passive: true, once: true });
      sc.addEventListener("touchstart", sa.abort, { passive: true, once: true });
      sc.addEventListener("pointerdown", sa.abort, { passive: true, once: true });
    }
    _todayScrollAnim = sa;
    const step = () => {
      if (_todayScrollAnim !== sa) return;
      const p = Math.max(0, Math.min(1, (todayAnimNowMs() - startAt) / durMs));
      const ease = 1 - Math.pow(1 - p, 4);
      sc.scrollTop = startScroll + (targetScroll - startScroll) * ease;
      if (p < 1) {
        sa.raf = requestAnimationFrame(step);
      } else {
        sc.scrollTop = targetScroll;
        cancelTodayScrollAnim();
      }
    };
    sa.raf = requestAnimationFrame(step);
  }

  function getTodaySectionCfg(sec) {
    if (!_todayData) return null;
    if (sec === "recent") {
      return {
        secEl: todaySecRecent,
        listEl: todayListRecent,
        moreBtn: todayMoreRecent,
        collapseBtn: todayCollapseRecent,
        renderRow: renderTodayRecentRow,
        items: Array.isArray(_todayData.recent) ? _todayData.recent : [],
      };
    }
    if (sec === "done") {
      return {
        secEl: todaySecDone,
        listEl: todayListDone,
        moreBtn: todayMoreDone,
        collapseBtn: todayCollapseDone,
        renderRow: renderTodayDoneCard,
        items: Array.isArray(_todayData.done) ? _todayData.done : [],
      };
    }
    if (sec === "timers") {
      return {
        secEl: todaySecTimers,
        listEl: todayListTimers,
        moreBtn: todayMoreTimers,
        collapseBtn: todayCollapseTimers,
        renderRow: renderTodayTimerRow,
        items: Array.isArray(_todayData.remaining_timers) ? _todayData.remaining_timers : [],
      };
    }
    if (sec === "quiet") {
      return {
        secEl: todayQuietEl,
        listEl: todayQuietList,
        moreRow: todayQuietMoreRow,
        moreBtn: todayQuietMoreBtn,
        collapseBtn: todayQuietCollapseBtn,
        renderRow: renderTodayQuietRow,
        items: Array.isArray(_todayData.quiet) ? _todayData.quiet : [],
      };
    }
    return null;
  }

  function animateTodayListExpand(sec, cfg, targetCount) {
    cancelTodayScrollAnim();
    const listEl = cfg.listEl;
    const items = cfg.items;
    const isQuiet = sec === "quiet";
    const wasQuietHidden = isQuiet && listEl.hidden;
    const fromH = wasQuietHidden ? 0 : listEl.getBoundingClientRect().height;
    const prevAnim = _todayAnimState[sec];
    if (prevAnim) {
      detachTodayListAnim(sec, false);
      if (prevAnim.extraEl) clearTodayAnimStyles(prevAnim.extraEl);
    }
    while (listEl.children.length > targetCount) {
      listEl.lastElementChild?.remove?.();
    }
    const revived = [];
    for (let i = 0; i < listEl.children.length; i++) {
      const ch = listEl.children[i];
      ch.classList.remove("td-anim-measure-hide", "td-anim-in-start");
      if (ch.classList.contains("td-anim-out")) revived.push(ch);
    }
    const startIdx = listEl.children.length;
    const newNodes = startIdx < targetCount
      ? parseTodayHtmlNodes(items.slice(startIdx, targetCount).map(cfg.renderRow).join(""))
      : [];
    if (newNodes.length) {
      const frag = document.createDocumentFragment();
      for (let i = 0; i < newNodes.length; i++) {
        newNodes[i].classList.add("td-anim-in-start");
        frag.appendChild(newNodes[i]);
      }
      listEl.appendChild(frag);
    }
    if (typeof stampTodayListFps === "function") stampTodayListFps(sec, listEl, items.slice(0, targetCount));
    if (wasQuietHidden) listEl.hidden = false;

    listEl.classList.remove("td-anim-zero");
    listEl.style.transition = "none";
    listEl.style.removeProperty("height");
    const toH = listEl.getBoundingClientRect().height;

    listEl.classList.add("td-anim-host");
    if (wasQuietHidden) listEl.classList.add("td-anim-zero");
    listEl.style.height = fromH.toFixed(2) + "px";
    void listEl.offsetHeight;

    const finalize = () => {
      clearTodayAnimStyles(listEl);
      clearTodayChildAnimClasses(listEl);
    };

    const heightDelta = Math.abs(toH - fromH);
    if (heightDelta < 1 && !wasQuietHidden && newNodes.length === 0 && revived.length === 0) {
      finalize();
      return;
    }

    if (isQuiet && wasQuietHidden) {
      listEl.style.transition = `height ${TD_EXPAND_MS}ms ${TD_ANIM_EASE}, margin-top ${TD_EXPAND_MS}ms ${TD_ANIM_EASE}, padding-top ${TD_EXPAND_MS}ms ${TD_ANIM_EASE}, padding-bottom ${TD_EXPAND_MS}ms ${TD_ANIM_EASE}`;
      listEl.classList.remove("td-anim-zero");
    } else {
      listEl.style.transition = `height ${TD_EXPAND_MS}ms ${TD_ANIM_EASE}`;
    }
    listEl.style.height = toH.toFixed(2) + "px";
    for (let i = 0; i < revived.length; i++) {
      revived[i].classList.remove("td-anim-out");
      revived[i].classList.add("td-anim-in");
    }
    for (let i = 0; i < newNodes.length; i++) {
      newNodes[i].classList.remove("td-anim-in-start");
      newNodes[i].classList.add("td-anim-in");
    }

    const st = { el: listEl, extraEl: null, done: false, timer: 0, onEnd: null, finalize };
    _todayAnimState[sec] = st;
    const onEnd = (ev) => {
      if (_todayAnimState[sec] !== st) return;
      if (ev && (ev.target !== listEl || ev.propertyName !== "height")) return;
      detachTodayListAnim(sec, true);
    };
    st.onEnd = onEnd;
    if (heightDelta >= 1) listEl.addEventListener("transitionend", onEnd);
    st.timer = setTimeout(() => {
      if (_todayAnimState[sec] === st) detachTodayListAnim(sec, true);
    }, TD_EXPAND_MS + 80);
  }

  function animateTodayListCollapse(sec, cfg, targetCount) {
    const listEl = cfg.listEl;
    const isQuiet = sec === "quiet";
    const moreRow = isQuiet ? cfg.moreRow : null;
    const fromH = listEl.getBoundingClientRect().height;
    const prevAnim = _todayAnimState[sec];
    if (prevAnim) {
      detachTodayListAnim(sec, false);
      if (prevAnim.extraEl && prevAnim.extraEl !== moreRow) clearTodayAnimStyles(prevAnim.extraEl);
    }
    const children = Array.from(listEl.children || []);
    const leaving = children.slice(targetCount);
    if (!isQuiet && leaving.length === 0) {
      clearTodayAnimStyles(listEl);
      clearTodayChildAnimClasses(listEl);
      return;
    }

    const preAnchor = captureTodayScrollAnchor(cfg.secEl || listEl);
    const sc = typeof viewScroller === "function" ? viewScroller("collie") : null;
    const savedScrollTop = sc ? sc.scrollTop : null;

    let toH = 0;
    if (!isQuiet) {
      listEl.style.transition = "none";
      listEl.style.removeProperty("height");
      for (let i = 0; i < leaving.length; i++) leaving[i].classList.add("td-anim-measure-hide");
      toH = listEl.getBoundingClientRect().height;
      for (let i = 0; i < leaving.length; i++) leaving[i].classList.remove("td-anim-measure-hide");
    }

    const animateMoreRow = !!(isQuiet && moreRow && !moreRow.hidden);
    const moreRowH = animateMoreRow ? moreRow.getBoundingClientRect().height : 0;

    const finalize = () => {
      if (isQuiet) {
        clearTodayAnimStyles(listEl);
        listEl.hidden = true;
        listEl.innerHTML = "";
        if (moreRow) {
          clearTodayAnimStyles(moreRow);
          moreRow.hidden = true;
        }
        if (todayQuietMoreBtn) { todayQuietMoreBtn.hidden = true; todayQuietMoreBtn.innerHTML = ""; }
        if (todayQuietCollapseBtn) { todayQuietCollapseBtn.hidden = true; todayQuietCollapseBtn.textContent = ""; }
      } else {
        while (listEl.children.length > targetCount) {
          listEl.lastElementChild?.remove?.();
        }
        clearTodayAnimStyles(listEl);
        clearTodayChildAnimClasses(listEl);
      }
    };

    const deltaH = Math.max(0, fromH - toH) + moreRowH;
    if (deltaH < 1) {
      finalize();
      return;
    }

    listEl.classList.add("td-anim-host");
    listEl.style.transition = "none";
    listEl.style.height = fromH.toFixed(2) + "px";
    if (animateMoreRow) {
      moreRow.classList.add("td-anim-host");
      moreRow.style.transition = "none";
      moreRow.style.height = moreRowH.toFixed(2) + "px";
    }
    void listEl.offsetHeight;
    if (sc && savedScrollTop !== null && sc.scrollTop !== savedScrollTop) {
      sc.scrollTop = savedScrollTop;
    }
    stabilizeTodayCollapseScroll(cfg.secEl || listEl, deltaH, TD_COLLAPSE_MS, false, preAnchor);

    for (let i = 0; i < leaving.length; i++) {
      leaving[i].classList.remove("td-anim-in", "td-anim-in-start");
      leaving[i].classList.add("td-anim-out");
    }
    if (isQuiet) {
      listEl.style.transition = `height ${TD_COLLAPSE_MS}ms ${TD_ANIM_EASE}, margin-top ${TD_COLLAPSE_MS}ms ${TD_ANIM_EASE}, padding-top ${TD_COLLAPSE_MS}ms ${TD_ANIM_EASE}, padding-bottom ${TD_COLLAPSE_MS}ms ${TD_ANIM_EASE}`;
      listEl.classList.add("td-anim-zero");
      listEl.style.height = "0px";
      if (animateMoreRow) {
        moreRow.style.transition = `height 180ms ${TD_ANIM_EASE}, opacity 140ms ease-out`;
        moreRow.classList.add("td-anim-row-close");
        moreRow.style.height = "0px";
      }
    } else {
      listEl.style.transition = `height ${TD_COLLAPSE_MS}ms ${TD_ANIM_EASE}`;
      listEl.style.height = toH.toFixed(2) + "px";
    }

    const st = { el: listEl, extraEl: animateMoreRow ? moreRow : null, done: false, timer: 0, onEnd: null, finalize };
    _todayAnimState[sec] = st;
    const onEnd = (ev) => {
      if (_todayAnimState[sec] !== st) return;
      if (ev && (ev.target !== listEl || ev.propertyName !== "height")) return;
      detachTodayListAnim(sec, true);
    };
    st.onEnd = onEnd;
    if (Math.abs(fromH - toH) >= 1) listEl.addEventListener("transitionend", onEnd);
    st.timer = setTimeout(() => {
      if (_todayAnimState[sec] === st) detachTodayListAnim(sec, true);
    }, TD_COLLAPSE_MS + 80);
  }

  function syncTodayQuietMoreControls(items, shown) {
    const needMoreRow = items.length > TODAY_STEP_SIZE;
    if (todayQuietMoreRow) {
      clearTodayAnimStyles(todayQuietMoreRow);
      todayQuietMoreRow.hidden = !needMoreRow;
    }
    if (!needMoreRow) {
      if (todayQuietMoreBtn) { todayQuietMoreBtn.hidden = true; todayQuietMoreBtn.innerHTML = ""; }
      if (todayQuietCollapseBtn) { todayQuietCollapseBtn.hidden = true; todayQuietCollapseBtn.textContent = ""; }
      return;
    }
    const remaining = Math.max(0, items.length - shown);
    if (todayQuietMoreBtn) {
      if (remaining > 0) {
        todayQuietMoreBtn.hidden = false;
        const mLbl = remaining <= TODAY_STEP_SIZE
          ? tx("today.showMore", "", { n: remaining })
          : tx("today.showMoreStep", "", { n: remaining });
        setTodayChevBtn(todayQuietMoreBtn, mLbl);
      } else {
        todayQuietMoreBtn.hidden = true;
        todayQuietMoreBtn.innerHTML = "";
      }
    }
    if (todayQuietCollapseBtn) {
      todayQuietCollapseBtn.hidden = false;
      todayQuietCollapseBtn.textContent = tx("today.showLess");
    }
  }

  function stepTodaySection(sec, dir) {
    if (!_todayData) return;
    if (typeof cancelAllTodayLiveAnims === "function") cancelAllTodayLiveAnims();
    const cfg = getTodaySectionCfg(sec);
    if (!cfg || !cfg.listEl) {
      renderTodayView(_todayData);
      return;
    }
    const items = cfg.items;
    const targetCount = todayVisibleCount(sec, items.length);
    syncTodayMoreBtn(cfg.moreBtn, sec, items.length, cfg.collapseBtn);
    _todayRenderedSig = todayRenderSig(_todayData);
    const listEl = cfg.listEl;
    if (!canAnimateTodayList(listEl) || listEl.children.length === 0) {
      detachTodayListAnim(sec, false);
      clearTodayAnimStyles(listEl);
      const preAnchor = dir === "collapse" ? captureTodayScrollAnchor(cfg.secEl || listEl) : null;
      const vis = items.slice(0, targetCount);
      listEl.innerHTML = vis.length ? vis.map(cfg.renderRow).join("") : "";
      if (typeof stampTodayListFps === "function") stampTodayListFps(sec, listEl, vis);
      if (preAnchor) stabilizeTodayCollapseScroll(cfg.secEl || listEl, 0, 0, true, preAnchor);
      return;
    }
    if (dir === "collapse") {
      animateTodayListCollapse(sec, cfg, targetCount);
    } else {
      animateTodayListExpand(sec, cfg, targetCount);
    }
  }

  function stepTodayQuiet(quiet, dir, targetCount) {
    if (!todayQuietEl || !todayQuietBtn || !todayQuietList) return;
    if (typeof cancelAllTodayLiveAnims === "function") cancelAllTodayLiveAnims();
    const items = Array.isArray(quiet) ? quiet : [];
    if (items.length === 0) {
      syncTodayQuiet([]);
      _todayRenderedSig = todayRenderSig(_todayData);
      return;
    }
    const expanded = !!_todayExpanded.quiet;
    todayQuietEl.hidden = false;
    todayQuietBtn.setAttribute("aria-expanded", expanded ? "true" : "false");
    setTodayChevBtn(todayQuietBtn, tx("today.quietToggle", "", { n: items.length }));
    _todayRenderedSig = todayRenderSig(_todayData);
    const cfg = getTodaySectionCfg("quiet");
    if (!cfg || !canAnimateTodayList(todayQuietList) || (dir === "collapse" && todayQuietList.hidden)) {
      const preAnchor = dir === "collapse" ? captureTodayScrollAnchor(todayQuietEl) : null;
      syncTodayQuiet(items);
      if (preAnchor) stabilizeTodayCollapseScroll(todayQuietEl, 0, 0, true, preAnchor);
      return;
    }
    if (dir === "collapse") {
      animateTodayListCollapse("quiet", cfg, 0);
    } else {
      syncTodayQuietMoreControls(items, targetCount);
      animateTodayListExpand("quiet", cfg, targetCount);
    }
  }

  function syncTodayQuiet(quiet) {
    if (!todayQuietEl || !todayQuietBtn || !todayQuietList) return;
    detachTodayListAnim("quiet", false);
    clearTodayAnimStyles(todayQuietList);
    clearTodayChildAnimClasses(todayQuietList);
    if (todayQuietMoreRow) clearTodayAnimStyles(todayQuietMoreRow);
    const items = Array.isArray(quiet) ? quiet : [];
    if (items.length === 0) {
      todayQuietEl.hidden = true;
      todayQuietBtn.setAttribute("aria-expanded", "false");
      todayQuietBtn.innerHTML = "";
      todayQuietList.hidden = true;
      todayQuietList.innerHTML = "";
      if (todayQuietMoreRow) todayQuietMoreRow.hidden = true;
      if (todayQuietMoreBtn) { todayQuietMoreBtn.hidden = true; todayQuietMoreBtn.innerHTML = ""; }
      if (todayQuietCollapseBtn) { todayQuietCollapseBtn.hidden = true; todayQuietCollapseBtn.textContent = ""; }
      return;
    }
    const expanded = !!_todayExpanded.quiet;
    todayQuietEl.hidden = false;
    todayQuietBtn.setAttribute("aria-expanded", expanded ? "true" : "false");
    const lbl = tx("today.quietToggle", "", { n: items.length });
    setTodayChevBtn(todayQuietBtn, lbl);
    todayQuietList.hidden = !expanded;
    if (!expanded) {
      todayQuietList.innerHTML = "";
      if (todayQuietMoreRow) todayQuietMoreRow.hidden = true;
      if (todayQuietMoreBtn) { todayQuietMoreBtn.hidden = true; todayQuietMoreBtn.innerHTML = ""; }
      if (todayQuietCollapseBtn) { todayQuietCollapseBtn.hidden = true; todayQuietCollapseBtn.textContent = ""; }
      return;
    }
    const shown = _todayQuietShown > 0
      ? Math.min(items.length, _todayQuietShown)
      : Math.min(items.length, TODAY_STEP_SIZE);
    const visItems = items.slice(0, shown);
    todayQuietList.innerHTML = visItems.map(renderTodayQuietRow).join("");
    if (typeof stampTodayListFps === "function") stampTodayListFps("quiet", todayQuietList, visItems);
    syncTodayQuietMoreControls(items, shown);
  }

  function formatTodayCount2(n) {
    return n > 0 ? String(n).padStart(2, "0") : "";
  }

  function todayLocalYMD(d = new Date()) {
    return localCalendarDayKey(d);
  }

  function isServerTodayYMD(d) {
    const s = String(d || "").trim();
    return !s || s === TODAY_LIVE_KEY || (!!_todayServerTodayYMD && s === _todayServerTodayYMD);
  }

  function todayDisplayAnchorYMD() {
    return _todayServerTodayYMD || todayLocalYMD();
  }

  function parseYMDLocal(ymd) {
    const m = String(ymd || "").match(/^(\d{4})-(\d{2})-(\d{2})$/);
    if (!m) return null;
    return displayClock.civil(ymd);
  }

  function shiftYMDLocal(ymd, deltaDays) {
    const dt = parseYMDLocal(ymd);
    if (!dt) return "";
    return displayClock.shift(ymd, deltaDays);
  }

  function splitTodayDateParts(ymd) {
    const dt = parseYMDLocal(ymd);
    if (!dt) return { eyebrow: "", main: String(ymd || "") };
    if (curLang() === "zh") {
      const wd = ["日", "一", "二", "三", "四", "五", "六"][dt.getUTCDay()];
      return {
        eyebrow: `${dt.getUTCFullYear()}年${dt.getUTCMonth() + 1}月 · 周${wd}`,
        main: `${String(dt.getUTCMonth() + 1).padStart(2, "0")}月${String(dt.getUTCDate()).padStart(2, "0")}日`,
      };
    }
    try {
      const mo = new Intl.DateTimeFormat("en-US", { timeZone: "UTC", month: "short" }).format(dt);
      const wd = new Intl.DateTimeFormat("en-US", { timeZone: "UTC", weekday: "short" }).format(dt);
      return {
        eyebrow: `${mo} ${dt.getUTCFullYear()} · ${wd}`,
        main: new Intl.DateTimeFormat("en-US", { timeZone: "UTC", month: "short", day: "numeric" }).format(dt),
      };
    } catch {
      return { eyebrow: "", main: String(ymd || "") };
    }
  }

  function stripTodayRichSyntax(raw) {
    return String(raw || "")
      .replace(/\[!(?:ok|info|warn|danger):([^\]]+)\]/g, "$1")
      .replace(/\*\*([^*\n]+)\*\*/g, "$1")
      .replace(/`([^`\n]+)`/g, "$1")
      .trim();
  }

  function renderTodayRichInline(raw) {
    const src = String(raw || "").trim();
    if (!src) return "";
    // Escape first (100% XSS-safe), then upgrade inline code, bold, Collie [!tone:label]
    // badges, and restrained tabular-nums metric/version tokens.
    const slots = [];
    const stash = (html) => {
      const idx = slots.length;
      slots.push(html);
      return `\x00${idx}\x00`;
    };
    let s = esc(src);
    s = s.replace(/`([^`\n]{1,60})`/g, (_, code) => stash(`<code class="td-inl-code">${code}</code>`));
    s = s.replace(/\[!(ok|info|warn|danger):([^\]\n]{1,32})\]/g, (_, tone, label) => stash(`<span class="td-inl-badge is-${tone}">${label}</span>`));
    s = s.replace(/\*\*([^*\n]{1,80})\*\*/g, (_, b) => stash(`<strong class="td-inl-strong">${b}</strong>`));
    // Subtle ink-weight emphasis on version tags (v0.5.1) and clear numeric metrics (24ms, 960 KiB, 99.9%).
    s = s.replace(/\b(v\d+\.\d+(?:\.\d+)?|\d+(?:\.\d+)?(?:\s?(?:ms|KiB|MiB|GiB|KB|MB|QPS|RPS)|%))\b/g, (m) => `<span class="td-inl-num">${m}</span>`);
    return s.replace(/\x00(\d+)\x00/g, (_, idx) => slots[Number(idx)] || "");
  }

  function formatTodayShortDate(ymd) {
    const dt = parseYMDLocal(ymd);
    if (!dt) return String(ymd || "");
    if (curLang() === "zh") {
      return `${dt.getUTCMonth() + 1}月${dt.getUTCDate()}日`;
    }
    try {
      return new Intl.DateTimeFormat("en-US", { timeZone: "UTC", month: "short", day: "numeric" }).format(dt);
    } catch {
      return ymd;
    }
  }

  function splitFilenameParts(name) {
    const raw = String(name || "").trim();
    const dot = raw.lastIndexOf(".");
    if (dot > 0 && dot < raw.length - 1 && raw.length - dot <= 8) {
      return { stem: raw.slice(0, dot), ext: raw.slice(dot) };
    }
    return { stem: raw, ext: "" };
  }

  function artifactExtDotClass(ext) {
    const e = String(ext || "").replace(/^\./, "").toLowerCase();
    if (/^(?:md|markdown|txt|pdf|doc|docx|rtf)$/.test(e)) return "is-ok";
    if (/^(?:json|jsonl|yaml|yml|toml|csv|tsv|sql|xml)$/.test(e)) return "is-warn";
    if (/^(?:go|js|mjs|ts|tsx|py|rs|sh|css|html|vue|jsx)$/.test(e)) return "is-info";
    return "";
  }

  function renderArtifactCapsule(art) {
    const label = String(art?.name || art?.title || "").trim();
    if (!label) return "";
    const isLink = art?.kind === "link" && /^https?:\/\//i.test(String(art?.url || ""));
    if (isLink) {
      const disp = String(art.title || art.name || "").trim();
      return `<a class="td-art-chip is-link" href="${esc(art.url)}" target="_blank" rel="noopener noreferrer" data-td-url="1" title="${esc(art.url)}">${ICON_TD_LINK}<span class="td-art-name"><span>${esc(disp)}</span></span><span class="td-art-ext" aria-hidden="true">↗</span></a>`;
    }
    const fp = String(art?.path || "").trim();
    if (!fp) return "";
    const { stem, ext } = splitFilenameParts(label);
    const dotCls = artifactExtDotClass(art?.ext || ext);
    const nameHtml = ext ? `<span>${esc(stem)}</span>${esc(ext)}` : `<span>${esc(stem)}</span>`;
    return `<button type="button" class="td-art-chip is-file" data-td-file="${esc(fp)}" data-td-file-name="${esc(label)}" title="${esc(fp)}"><span class="td-art-dot${dotCls ? " " + dotCls : ""}" aria-hidden="true"></span><span class="td-art-name">${nameHtml}</span></button>`;
  }

  function renderTodayRecentRow(item) {
    const title = String(item?.title || item?.topic || item?.root_id || "").trim();
    const rawSummary = resolveTodaySummary(item);
    const plainSummary = stripTodayRichSyntax(rawSummary);
    const isErr = !!String(item?.error_kind || "").trim();
    const timeStr = String(item?.time || "").trim();
    const rootId = String(item?.root_id || "").trim();
    const latestId = String(item?.latest_id || rootId).trim();
    const topic = String(item?.topic || "").trim();
    const status = String(item?.status || "active");
    const quoteAria = tx("today.quoteRowAria");
    const key = typeof todayItemKey === "function" ? todayItemKey("recent", item) : (rootId || topic || latestId || title);
    let stTagHtml = "";
    if (status === "unread") stTagHtml = `<span class="td-st-tag is-unread">${esc(tx("today.stUnread"))}</span>`;
    else if (status === "attn") stTagHtml = `<span class="td-st-tag is-attn">${esc(tx("today.stAttn"))}</span>`;
    else if (status === "running") stTagHtml = `<span class="td-st-tag is-running">${esc(tx("today.stRunning"))}</span>`;
    return `<li class="td-stream-item is-${esc(status)}" data-td-key="${esc(key)}">` +
      `<span class="td-stream-node" aria-hidden="true"></span>` +
      `<div class="td-row is-recent" role="button" tabindex="0" data-td-open="1" data-td-root="${esc(rootId)}" data-td-latest="${esc(latestId)}" data-td-topic="${esc(topic)}" data-td-title="${esc(title)}" data-td-summary="${esc(plainSummary)}">` +
        `<div class="td-row-top">` +
          `<span class="td-title-wrap"><span class="td-title">${esc(title)}</span>${stTagHtml}</span>` +
          `<span class="td-row-meta">` +
            `<button type="button" class="td-quote-btn" data-td-quote="1" title="${esc(quoteAria)}" aria-label="${esc(quoteAria)}">${ICON_TD_QUOTE}</button>` +
            (timeStr ? `<time class="td-time">${esc(timeStr)}</time>` : "") +
          `</span>` +
        `</div>` +
        (rawSummary ? `<p class="td-summary${isErr ? " is-err" : ""}">${renderTodayRichInline(rawSummary)}</p>` : "") +
      `</div>` +
    `</li>`;
  }

  function renderTodayDoneCard(item) {
    const title = String(item?.title || item?.topic || item?.root_id || "").trim();
    const rawSummary = resolveTodaySummary(item);
    const plainSummary = stripTodayRichSyntax(rawSummary);
    const timeStr = String(item?.time || "").trim();
    const rootId = String(item?.root_id || "").trim();
    const latestId = String(item?.latest_id || rootId).trim();
    const topic = String(item?.topic || "").trim();
    const key = typeof todayItemKey === "function" ? todayItemKey("done", item) : (rootId || topic || latestId || title);
    const artHtml = Array.isArray(item?.artifacts) && item.artifacts.length
      ? item.artifacts.map(renderArtifactCapsule).filter(Boolean).join("")
      : "";
    return `<article class="td-done-card td-row is-done" data-td-key="${esc(key)}" role="button" tabindex="0" data-td-open="1" data-td-root="${esc(rootId)}" data-td-latest="${esc(latestId)}" data-td-topic="${esc(topic)}" data-td-title="${esc(title)}" data-td-summary="${esc(plainSummary)}">` +
      `<header class="td-card-head">` +
        `<h4 class="td-card-title">${esc(title)}</h4>` +
        `<span class="td-card-meta">` +
          (timeStr ? `<time class="td-time">${esc(timeStr)}</time>` : "") +
          `<span class="td-card-check" aria-hidden="true">${ICON_TD_CHECK}</span>` +
        `</span>` +
      `</header>` +
      `<p class="td-summary td-card-summary">${rawSummary ? renderTodayRichInline(rawSummary) : ""}</p>` +
      (artHtml ? `<footer class="td-card-foot td-artifacts">${artHtml}</footer>` : "") +
    `</article>`;
  }

  function formatTimerCadence(spec) {
    const s = String(spec || "").trim();
    if (!s) return "";
    if (/^(?:at|in)\b/i.test(s) || /^\d{4}-\d{2}-\d{2}/.test(s)) return tx("today.cadenceOnce");
    return tx("today.cadenceRepeat");
  }

  function renderTodayTimerRow(tm) {
    const id = String(tm?.id || "").trim();
    const timeStr = String(tm?.time || "").trim();
    const title = String(tm?.title || tm?.topic || "").trim();
    const topic = String(tm?.topic || "").trim();
    const rootId = String(tm?.root_id || "").trim();
    const cadence = formatTimerCadence(tm?.spec);
    const key = typeof todayItemKey === "function" ? todayItemKey("timers", tm) : id;
    return `<li class="td-sched-item" data-td-key="${esc(key)}">` +
      `<button type="button" class="td-timer-row" data-td-timer="${esc(id)}" data-td-root="${esc(rootId)}" data-td-topic="${esc(topic)}">` +
        `<span class="td-sched-bar" aria-hidden="true"></span>` +
        `<time class="td-sched-time">${esc(timeStr)}</time>` +
        `<span class="td-timer-title">${esc(title)}</span>` +
        (cadence ? `<span class="td-sched-cadence">${esc(cadence)}</span>` : "") +
      `</button>` +
    `</li>`;
  }

  function formatTodayStatusSubHtml(data, recent, done, timers, needsCount = 0) {
    if (!data) return "";
    const zh = curLang() === "zh";
    const strongNum = (key, n) => esc(tx(key, "", { n })).replace(String(n), `<strong>${n}</strong>`);
    const parts = [];
    if (needsCount > 0) parts.push(strongNum("today.subNeeds", needsCount));
    if (done.length) parts.push(strongNum("today.subDone", done.length));
    if (recent.length) parts.push(strongNum("today.subRecent", recent.length));
    if (timers.length) parts.push(strongNum("today.subTimers", timers.length));
    if (parts.length) return parts.join(zh ? "，" : " · ") + (zh ? "。" : ".");
    return esc(tx(data.is_today ? "today.subQuietToday" : "today.subQuietPast"));
  }

  function normalizeTodayNeedOptions(e, p) {
    const raw = e && typeof entryConfirmOptions === "function"
      ? entryConfirmOptions(e)
      : (Array.isArray(p?.options) ? p.options : []);
    const out = [];
    for (let i = 0; i < raw.length; i++) {
      const o = raw[i];
      if (typeof o === "string") {
        const s = o.trim();
        if (s) out.push({ label: s, text: s });
      } else if (o && typeof o === "object") {
        const label = String(o.label || o.text || o.value || "").trim();
        const text = String(o.text || o.value || o.label || "").trim();
        if (label && text) out.push({ label, text });
      }
    }
    return out;
  }

  function canInlineTodayNeedOptions(e, opts) {
    if (!e) return false;
    if (!Array.isArray(opts) || opts.length < 1 || opts.length > 2) return false;
    if ((Array.isArray(e.switch_options) && e.switch_options.length > 0) || e.tone === "quota-switch") return false;
    for (let i = 0; i < opts.length; i++) {
      if (Array.from(String(opts[i].label || "")).length > 14) return false;
    }
    const rawText = String(e?.text || "").trim();
    if (rawText) {
      if (/```/.test(rawText) || /\n\s*\|.+\|/.test(rawText)) return false;
      const nonEmptyLines = rawText.split(/\r?\n/).map((l) => l.trim()).filter(Boolean);
      if (nonEmptyLines.length > 3) return false;
      const clean = typeof mobHomeCleanSnippet === "function"
        ? mobHomeCleanSnippet(rawText)
        : rawText.replace(/\s+/g, " ").trim();
      if (Array.from(rawText.replace(/```[\s\S]*?```/g, "").replace(/\s+/g, " ").trim()).length > 180) return false;
      if (!clean) return false;
    }
    return true;
  }

  function collectTodayNeedsItems(now = Date.now()) {
    const out = [];
    const seenPane = new Set();
    const seenId = new Set();

    // 1) BLOCKED standalone stray agents in state.agents (non-Collie).
    const agents = Array.isArray(state?.agents) ? state.agents : [];
    for (let i = 0; i < agents.length; i++) {
      const a = agents[i];
      if (!a || a.ended) continue;
      if (typeof isCollieOwned === "function" ? isCollieOwned(a) : (a.name === ROUTER || (typeof isWorker === "function" && isWorker(a.name)))) continue;
      const st = typeof effectiveAgentStatus === "function" ? effectiveAgentStatus(a) : String(a.status || "");
      if (st !== "blocked") continue;
      if (typeof isAgentPendingAskVisible === "function" && !isAgentPendingAskVisible(a)) continue;
      const paneId = String(a.pane_id || a.id || "").trim();
      if (!paneId || seenPane.has(paneId)) continue;
      seenPane.add(paneId);
      const askObj = typeof pqAsksMap === "function" ? pqAsksMap().get(paneId)?.a : null;
      const dlg = askObj && typeof readDialog === "function" ? readDialog(askObj.question) : null;
      const loc = a.cwd && typeof tilde === "function" ? tilde(a.cwd) : String(a.cwd || "");
      const sum = String(dlg?.q || "").replace(/\s+/g, " ").trim() || loc;
      const atMs = typeof toValidTs === "function" ? toValidTs(a.updated || a.created_at) : (+new Date(a.updated || a.created_at || 0) || 0);
      out.push({
        id: "stray-p:" + paneId,
        kind: "stray-pane",
        paneId,
        title: typeof title === "function" ? title(a) : String(a.name || paneId),
        tag: tx("today.strayBlockedTag", "散养 · 等你确认"),
        summary: sum,
        cue: atMs && typeof formatCompactElapsed === "function" ? formatCompactElapsed(atMs, now) : "",
      });
    }

    // 2) BLOCKED live external stray sessions in ext (outside herdr).
    const filter = typeof buildCollieSessionFilter === "function" ? buildCollieSessionFilter() : null;
    const extList = Array.isArray(ext) ? ext : [];
    for (let i = 0; i < extList.length; i++) {
      const e = extList[i];
      if (!e || !e.live || e.status !== "blocked") continue;
      if (filter && filter.isCollieExternal(e)) continue;
      const extId = String(e.id || "").trim();
      if (!extId || seenId.has("x:" + extId)) continue;
      seenId.add("x:" + extId);
      const name = typeof extName === "function" ? extName(e) : String(e.label || e.title || extId);
      const where = [e.app || (typeof engineDisplayName === "function" ? engineDisplayName(e.kind) : e.kind), e.cwd && typeof tilde === "function" ? tilde(e.cwd) : ""].filter(Boolean).join(" · ");
      const atMs = typeof toValidTs === "function" ? toValidTs(e.updated || e.started) : (+new Date(e.updated || e.started || 0) || 0);
      out.push({
        id: "stray-x:" + extId,
        kind: "stray-ext",
        extId,
        title: name,
        tag: tx("today.strayBlockedTag", "散养 · 等你确认"),
        summary: where,
        cue: atMs && typeof formatCompactElapsed === "function" ? formatCompactElapsed(atMs, now) : "",
      });
    }

    // 3) Blocked Collie worker / router asks needing human action (exclude router-handled bypass).
    const asks = typeof blockedAskPendingItems === "function" ? blockedAskPendingItems() : [];
    for (let i = 0; i < asks.length; i++) {
      const p = asks[i];
      if (!p || !p.paneId || seenPane.has(p.paneId)) continue;
      if (p.blockedKind === "router") continue;
      seenPane.add(p.paneId);
      const atMs = typeof toValidTs === "function" ? toValidTs(p.at) : (+new Date(p.at || 0) || 0);
      out.push({
        id: p.id || ("ask:" + p.paneId),
        kind: "ask",
        paneId: p.paneId,
        title: String(p.topic || p.who || "").trim() || p.paneId,
        tag: p.blockedKind === "quota"
          ? tx("collie.pendingQuotaTag", "配额受限")
          : tx("collie.pendingAskTag", "终端审批"),
        summary: String(p.summary || "").trim(),
        cue: atMs && typeof formatCompactElapsed === "function" ? formatCompactElapsed(atMs, now) : "",
      });
    }

    // 4) Collie pending decisions & checks.
    const pend = typeof activePending === "function" ? activePending() : [];
    if (pend.length) {
      const entries = typeof chatEntries === "function" ? chatEntries() : [];
      const byId = new Map(entries.filter((x) => x?.id).map((x) => [x.id, x]));
      for (let i = 0; i < pend.length; i++) {
        const p = pend[i];
        if (!p?.id || seenId.has(p.id)) continue;
        seenId.add(p.id);
        const e = byId.get(p.id) || (typeof findChatEntryById === "function" ? findChatEntryById(p.id) : null);
        const meta = typeof pendingItemMeta === "function" ? pendingItemMeta(p, entries, null, byId) : { topic: p.topic || "", kind: "check", actionLabel: "" };
        const opts = normalizeTodayNeedOptions(e, p);
        const inline = canInlineTodayNeedOptions(e, opts);
        const topic = String(meta.topic || p.topic || "").trim();
        const rawSum = String(p.summary || "").trim() || (e?.text && typeof mobHomeCleanSnippet === "function" ? mobHomeCleanSnippet(e.text) : "");
        const cardTitle = topic || rawSum || meta.actionLabel || tx("collie.needsDecision", "待拍板");
        const cardSub = (topic && rawSum && rawSum.toLowerCase() !== topic.toLowerCase()) ? rawSum : "";
        const atMs = typeof toValidTs === "function" ? toValidTs(p.at || e?.at) : (+new Date(p.at || e?.at || 0) || 0);
        out.push({
          id: p.id,
          kind: inline ? "pending-inline" : "pending-jump",
          entryId: p.id,
          title: cardTitle,
          tag: meta.actionLabel || tx("collie.needsDecision", "待拍板"),
          summary: cardSub,
          options: inline ? opts : [],
          busy: typeof busyReplyOpts !== "undefined" && busyReplyOpts.has(p.id),
          cue: atMs && typeof formatCompactElapsed === "function" ? formatCompactElapsed(atMs, now) : "",
        });
      }
    }
    return out;
  }

  function renderTodayNeedCard(item) {
    if (item.kind === "stray-pane" || item.kind === "stray-ext") {
      const navAttr = item.kind === "stray-pane"
        ? `data-td-need-stray-pane="${esc(item.paneId)}"`
        : `data-td-need-stray-ext="${esc(item.extId)}"`;
      return `<div class="td-need-card is-stray" data-td-need-id="${esc(item.id)}">` +
        `<button type="button" class="td-need-stray-btn" ${navAttr}>` +
          `<div class="td-need-top">` +
            `<span class="td-need-title-wrap"><span class="td-need-title">${esc(item.title)}</span><span class="td-need-tag">${esc(item.tag)}</span></span>` +
            `<span class="td-need-go-pill">${esc(tx("today.goSession", "直进会话"))} ›</span>` +
          `</div>` +
          (item.summary ? `<p class="td-need-sub">${esc(item.summary)}</p>` : "") +
        `</button>` +
      `</div>`;
    }
    if (item.kind === "ask") {
      return `<div class="td-need-card is-jump" data-td-need-id="${esc(item.id)}">` +
        `<div class="td-need-top">` +
          `<span class="td-need-title-wrap"><span class="td-need-title">${esc(item.title)}</span><span class="td-need-tag">${esc(item.tag)}</span></span>` +
          (item.cue ? `<span class="td-need-time">${esc(item.cue)}</span>` : "") +
        `</div>` +
        (item.summary ? `<p class="td-need-sub">${esc(item.summary)}</p>` : "") +
        `<div class="td-need-acts">` +
          `<button type="button" class="td-need-go" data-td-need-ask="${esc(item.paneId)}">${esc(tx("today.goDecide", "去拍板"))} ›</button>` +
        `</div>` +
      `</div>`;
    }
    if (item.kind === "pending-inline") {
      const dis = item.busy ? " disabled" : "";
      const btns = item.options.map((opt, idx) =>
        `<button type="button" class="td-need-opt${idx === 0 ? " is-primary" : ""}" data-td-need-pick-id="${esc(item.entryId)}" data-td-need-pick-text="${esc(opt.text)}"${dis}>${esc(opt.label)}</button>`
      ).join("");
      return `<div class="td-need-card is-inline" data-td-need-id="${esc(item.id)}">` +
        `<div class="td-need-top">` +
          `<span class="td-need-title-wrap"><span class="td-need-title">${esc(item.title)}</span></span>` +
          `<button type="button" class="td-need-orig" data-td-need-jump="${esc(item.entryId)}">${esc(tx("today.goOriginal", "原卡"))} ›</button>` +
        `</div>` +
        (item.summary ? `<p class="td-need-sub">${esc(item.summary)}</p>` : "") +
        `<div class="td-need-acts">${btns}</div>` +
      `</div>`;
    }
    return `<div class="td-need-card is-jump" data-td-need-id="${esc(item.id)}">` +
      `<div class="td-need-top">` +
        `<span class="td-need-title-wrap"><span class="td-need-title">${esc(item.title)}</span></span>` +
        (item.cue ? `<span class="td-need-time">${esc(item.cue)}</span>` : "") +
      `</div>` +
      (item.summary ? `<p class="td-need-sub">${esc(item.summary)}</p>` : "") +
      `<div class="td-need-acts">` +
        `<button type="button" class="td-need-go" data-td-need-jump="${esc(item.entryId)}">${esc(tx("today.goDecide", "去拍板"))} ›</button>` +
      `</div>` +
    `</div>`;
  }

  function computeTodayNeedsState() {
    if (!todaySecNeeds || !todayListNeeds) return { showZone: false, items: [], count: 0, sig: "", changed: false };
    const isNarrow = typeof narrow === "function" ? narrow() : (typeof window !== "undefined" && window.innerWidth <= 760);
    const showZone = isNarrow && todayViewActive && isServerTodayYMD(todayViewDate);
    if (!showZone) return { showZone: false, items: [], count: 0, sig: "", changed: !todaySecNeeds.hidden || _todayNeedsSig !== "" };
    const items = collectTodayNeedsItems();
    const count = items.length;
    const sig = count === 0
      ? "0"
      : JSON.stringify([curLang(), items.map((x) => [x.id, x.kind, x.title, x.tag, x.summary, x.cue, x.busy ? 1 : 0, (x.options || []).map((o) => [o.label, o.text])])]);
    const changed = count === 0 ? (!todaySecNeeds.hidden || _todayNeedsSig !== "0") : (sig !== _todayNeedsSig || todaySecNeeds.hidden);
    return { showZone: true, items, count, sig, changed };
  }

  function renderTodayNeeds(opts = null) {
    if (!todaySecNeeds || !todayListNeeds) return 0;
    const st = computeTodayNeedsState();
    if (!st.showZone) {
      if (!todaySecNeeds.hidden) todaySecNeeds.hidden = true;
      if (_todayNeedsSig !== "") {
        _todayNeedsSig = "";
        todayListNeeds.innerHTML = "";
        if (todayCntNeeds) todayCntNeeds.textContent = "";
      }
      _todayLastNeedsCount = 0;
      _todayNeedsLiveArmed = false;
      return 0;
    }
    const prevCount = _todayLastNeedsCount;
    _todayLastNeedsCount = st.count;
    const allowLive = !!_todayNeedsLiveArmed && !opts?.noLiveAnim && (!opts?.fromRenderToday || !!opts?.live);
    let didLiveAnim = false;
    if (st.changed) {
      _todayNeedsSig = st.sig;
      if (allowLive && typeof applyTodayLiveNeedsUpdate === "function" && applyTodayLiveNeedsUpdate(st.items)) {
        didLiveAnim = true;
      } else if (st.count === 0) {
        if (!todaySecNeeds.hidden) todaySecNeeds.hidden = true;
        todayListNeeds.innerHTML = "";
        if (todayCntNeeds) todayCntNeeds.textContent = "";
      } else {
        todaySecNeeds.hidden = false;
        if (todayCntNeeds) todayCntNeeds.textContent = formatTodayCount2(st.count);
        todayListNeeds.innerHTML = st.items.map(renderTodayNeedCard).join("");
        if (typeof stampTodayListFps === "function") stampTodayListFps("needs", todayListNeeds, st.items);
      }
    }
    _todayNeedsLiveArmed = true;
    if (!opts?.fromRenderToday && prevCount !== st.count && _todayData && todayViewActive) {
      if (didLiveAnim) {
        syncTodaySummaryChrome(_todayData, st.count);
        _todayRenderedSig = todayRenderSig(_todayData, st.count);
      } else {
        _todayRenderedSig = "";
        renderTodayView(_todayData);
      }
    }
    return st.count;
  }

  function syncTodaySummaryChrome(data, needsCount) {
    if (!data) return;
    const isToday = !!data.is_today;
    const recent = Array.isArray(data.recent) ? data.recent : [];
    const done = Array.isArray(data.done) ? data.done : [];
    const timers = Array.isArray(data.remaining_timers) ? data.remaining_timers : [];

    if (todayDateSubEl) {
      const nextSub = formatTodayStatusSubHtml(data, recent, done, timers, needsCount);
      if (todayDateSubEl.innerHTML !== nextSub) todayDateSubEl.innerHTML = nextSub;
    }

    const allEmpty = needsCount === 0 && recent.length === 0 && done.length === 0 && timers.length === 0;
    const hasDayActivity = recent.length > 0 || done.length > 0 || timers.length > 0;
    if (todayEmptyEl) {
      todayEmptyEl.hidden = !allEmpty;
      if (allEmpty) {
        const subLine = `<p class="td-empty-sub">${esc(tx(isToday ? "today.emptySubToday" : "today.emptySubPast"))}</p>`;
        const actBtn = isToday && data.prev_date
          ? `<button type="button" class="td-empty-act" data-td-go-date="${esc(data.prev_date)}">${esc(tx("today.viewYesterday"))} ›</button>`
          : (!isToday
            ? `<button type="button" class="td-empty-act" data-td-go-date="${esc(_todayServerTodayYMD || TODAY_LIVE_KEY)}">${esc(tx("today.backToday"))} ›</button>`
            : "");
        const nextEmptyHtml = `<span class="td-empty-paw" aria-hidden="true">${ICON_TD_PAW}</span><p class="td-empty-txt">${esc(tx(isToday ? "today.emptyToday" : "today.emptyPast"))}</p>${subLine}${actBtn}`;
        if (todayEmptyEl.innerHTML !== nextEmptyHtml) todayEmptyEl.innerHTML = nextEmptyHtml;
      } else if (todayEmptyEl.innerHTML !== "") {
        todayEmptyEl.innerHTML = "";
      }
    }

    const showPaw = needsCount === 0 && !!data.stats?.wrapped_up && done.length > 0;
    if (todayPawFootEl) {
      todayPawFootEl.hidden = !showPaw;
      if (showPaw) {
        const msg = esc(tx(isToday ? "today.pawWrapped" : "today.pawWrappedPast", "", { n: done.length }))
          .replace(String(done.length), `<strong>${done.length}</strong>`);
        const nextPawHtml = `${ICON_TD_PAW}<span>${msg}</span>`;
        if (todayPawFootEl.innerHTML !== nextPawHtml) todayPawFootEl.innerHTML = nextPawHtml;
      } else if (todayPawFootEl.innerHTML !== "") {
        todayPawFootEl.innerHTML = "";
      }
    }
    if (todayAskSummaryBtn) todayAskSummaryBtn.hidden = !hasDayActivity;
    if (todayAskSummaryLbl && hasDayActivity) {
      const askLbl = tx("today.askSummary");
      if (todayAskSummaryLbl.textContent !== askLbl) todayAskSummaryLbl.textContent = askLbl;
    }
  }

  async function handleTodayNeedInlinePick(btn) {
    const id = String(btn?.dataset?.tdNeedPickId || "").trim();
    const text = String(btn?.dataset?.tdNeedPickText || "").trim();
    if (!id || !text) return;
    if (typeof busyReplyOpts !== "undefined" && busyReplyOpts.has(id)) return;
    if (typeof busyReplyOpts !== "undefined") busyReplyOpts.add(id);
    const e = typeof findChatEntryById === "function" ? findChatEntryById(id) : null;
    if (typeof pickedReplyOpts !== "undefined") {
      pickedReplyOpts.set(id, { state: "picked", text, at: new Date().toISOString(), sending: true });
    }
    if (typeof markDecisionJustSettled === "function") markDecisionJustSettled(id);
    if (typeof markTopicReadByEntryId === "function") {
      markTopicReadByEntryId(id, allKnownEntries(), { skipRender: true, skipWatermarkAdvance: true });
    }
    renderTodayNeeds();
    if (typeof syncMobileHomeTopbar === "function") syncMobileHomeTopbar();
    if (typeof syncNavPendingBadge === "function") syncNavPendingBadge();
    try {
      await sendSuper(
        text,
        e ? { entry: e.id, who: identityDisplayName(), text: e.text } : { entry: id, who: identityDisplayName(), text: "" },
        false,
        undefined,
        {
          pick: true,
          scrollBottom: false,
          commitRead: false,
          onRollback: () => {
            if (typeof pickedReplyOpts !== "undefined") pickedReplyOpts.delete(id);
            if (typeof justSettledDecisions !== "undefined") justSettledDecisions.delete(id);
            if (typeof receiptAnimSeen !== "undefined") receiptAnimSeen.delete(id);
          },
        },
      );
      if (typeof busyReplyOpts !== "undefined") busyReplyOpts.delete(id);
      const picked = typeof pickedReplyOpts !== "undefined" ? pickedReplyOpts.get(id) : null;
      if (picked) picked.sending = false;
      renderTodayNeeds();
      if (typeof syncMobileHomeTopbar === "function") syncMobileHomeTopbar();
      scheduleTodayRefresh();
    } catch (err) {
      if (typeof busyReplyOpts !== "undefined") busyReplyOpts.delete(id);
      if (typeof pickedReplyOpts !== "undefined") pickedReplyOpts.delete(id);
      if (typeof justSettledDecisions !== "undefined") justSettledDecisions.delete(id);
      if (typeof receiptAnimSeen !== "undefined") receiptAnimSeen.delete(id);
      renderTodayNeeds();
      if (typeof syncMobileHomeTopbar === "function") syncMobileHomeTopbar();
      if (typeof toast === "function") toast(err?.message || String(err), "attn", err?.toastOpts || null);
    } finally {
      if (typeof busyReplyOpts !== "undefined") busyReplyOpts.delete(id);
    }
  }

  function syncTodayMoreBtn(btn, secKey, total, collapseBtn = null) {
    if (!btn) return;
    const baseCap = effectiveTodayCap(secKey);
    if (total <= baseCap) {
      btn.hidden = true;
      btn.setAttribute("aria-expanded", "false");
      btn.innerHTML = "";
      if (collapseBtn) {
        collapseBtn.hidden = true;
        collapseBtn.textContent = "";
      }
      return;
    }
    const visCount = todayVisibleCount(secKey, total);
    const remaining = Math.max(0, total - visCount);
    const allShown = remaining === 0;
    btn.hidden = false;
    btn.setAttribute("aria-expanded", allShown ? "true" : "false");
    let lbl;
    if (allShown) {
      lbl = tx("today.showLess");
    } else if (remaining <= TODAY_STEP_SIZE) {
      lbl = tx("today.showMore", "", { n: remaining });
    } else {
      lbl = tx("today.showMoreStep", "", { n: remaining });
    }
    setTodayChevBtn(btn, lbl);
    if (collapseBtn) {
      const showSideCollapse = !allShown && visCount > baseCap;
      collapseBtn.hidden = !showSideCollapse;
      collapseBtn.textContent = showSideCollapse ? tx("today.showLess") : "";
    }
  }

  function prefillTodaySummaryToMain() {
    const inp = $("#super-input");
    if (cachePreAuth || inp?.disabled || inp?.dataset?.onbGated === "1") return false;
    const data = _todayData;
    const dateYMD = String(data?.date || todayViewDate || todayDisplayAnchorYMD()).trim();
    if (!dateYMD) return false;
    const isToday = data ? !!data.is_today : isServerTodayYMD(dateYMD);
    const prompt = tx(isToday ? "today.askSummaryPromptToday" : "today.askSummaryPromptDay", "", { date: dateYMD });
    if (!prompt) return false;
    if (typeof replyTo !== "undefined" && replyTo) {
      if (replyTo.mode === "supplement") {
        if (inp && replyTo.entry && typeof setInlineDraft === "function") {
          setInlineDraft(replyTo.entry, inp.value);
        }
        if (inp) inp.value = "";
      }
      if (typeof setReply === "function") setReply(null);
    }
    exitTodayView();
    if (!inp) return true;
    const cur = String(inp.value || "");
    if (!cur.trim()) {
      inp.value = prompt;
    } else if (!cur.includes(prompt)) {
      inp.value = `${prompt}\n${cur}`;
    }
    const form = $("#super-composer");
    if (typeof form?._syncComposerUI === "function") {
      try { form._syncComposerUI(); } catch {}
    } else if (typeof grow === "function") {
      try { grow(inp); } catch {}
    }
    try {
      if (typeof focusNS === "function") focusNS(inp);
      else inp.focus?.({ preventScroll: true });
      const end = inp.value.length;
      if (typeof inp.setSelectionRange === "function") inp.setSelectionRange(end, end);
    } catch {}
    return true;
  }

  function syncTodayMobBar(todayPayload = null) {
    if (!todayMobBarEl && !todayHeadBtnEl) return;
    const superInp = $("#super-input");
    const topbarGated = !!cachePreAuth || superInp?.dataset?.onbGated === "1";
    const hide = topbarGated || todayViewActive || !!activeThreadRoot;
    if (todayMobBarEl) todayMobBarEl.hidden = hide;
    if (todayHeadBtnEl) todayHeadBtnEl.hidden = hide;
    if (hide) return;
    const cachedToday = todayPayload
      || _todayCache.get(TODAY_LIVE_KEY)
      || (_todayServerTodayYMD ? _todayCache.get(_todayServerTodayYMD) : null)
      || (_todayData?.is_today ? _todayData : null);
    let doneN = cachedToday?.stats?.done_count || 0;
    let recentN = cachedToday?.stats?.recent_count || 0;
    let timerN = cachedToday?.stats?.remaining_timer_count || 0;
    if (!cachedToday && Array.isArray(sup?.topics)) {
      const todayKey = todayDisplayAnchorYMD();
      for (const tp of sup.topics) {
        if (!tp?.latest_at) continue;
        const dt = new Date(tp.latest_at);
        if (isNaN(dt.getTime()) || todayLocalYMD(dt) !== todayKey) continue;
        if (tp.closed) doneN++;
        else recentN++;
      }
    }
    let label = tx("today.mobEntryEmpty");
    if (doneN > 0) label = tx("today.mobEntryDone", "", { n: doneN });
    else if (recentN + timerN > 0) label = tx("today.mobEntryActive", "", { n: recentN + timerN });
    if (todayMobTxtEl && todayMobTxtEl.textContent !== label) todayMobTxtEl.textContent = label;
    if (todayMobDotEl) todayMobDotEl.className = `today-mob-dot${doneN > 0 ? " is-done" : (recentN > 0 ? " is-active" : "")}`;
    if (todayHeadBtnEl) {
      todayHeadBtnEl.setAttribute("aria-label", label);
      todayHeadBtnEl.setAttribute("title", label);
    }
    if (todayHeadDotEl) {
      const hasDot = doneN > 0 || recentN > 0;
      todayHeadDotEl.hidden = !hasDot;
      todayHeadDotEl.className = `th-head-dot today-head-dot${doneN > 0 ? " is-done" : (recentN > 0 ? " is-active" : "")}`;
    }
  }

  function syncTodayHeaderNav(dateStr, isToday, prevDate, nextDate) {
    const todayYMD = todayDisplayAnchorYMD();
    const { eyebrow, main } = splitTodayDateParts(dateStr);
    if (todayEyebrowEl) todayEyebrowEl.textContent = eyebrow;
    if (todayDateTitleEl) todayDateTitleEl.textContent = main;
    const prev = String(prevDate || "");
    const next = isToday ? "" : String(nextDate || "");
    if (todayTodayBtn) {
      const showToday = !isToday;
      todayTodayBtn.hidden = !showToday;
      todayTodayBtn.dataset.tdDate = showToday ? (_todayServerTodayYMD || TODAY_LIVE_KEY) : "";
      todayTodayBtn.textContent = tx("today.today");
      const backLabel = showToday ? tx("today.backToday") : "";
      if (backLabel) {
        todayTodayBtn.setAttribute("aria-label", backLabel);
        todayTodayBtn.title = backLabel;
      } else {
        todayTodayBtn.removeAttribute?.("aria-label");
        todayTodayBtn.title = "";
      }
    }
    if (todayPrevBtn) {
      todayPrevBtn.hidden = false;
      todayPrevBtn.dataset.tdDate = prev;
      if (!prev) {
        todayPrevBtn.setAttribute("aria-disabled", "true");
        todayPrevBtn.setAttribute("aria-label", tx("today.prevDayFallbackAria"));
        todayPrevBtn.title = "";
      } else {
        todayPrevBtn.removeAttribute?.("aria-disabled");
        const prevLabel = tx("today.prevDayAria", "", { date: isToday ? tx("today.yesterday") : formatTodayShortDate(prev) });
        todayPrevBtn.setAttribute("aria-label", prevLabel);
        todayPrevBtn.title = prevLabel;
      }
    }
    if (todayNextBtn) {
      todayNextBtn.hidden = false;
      todayNextBtn.dataset.tdDate = next;
      if (!next) {
        todayNextBtn.setAttribute("aria-disabled", "true");
        todayNextBtn.setAttribute("aria-label", tx("today.nextDayFallbackAria"));
        todayNextBtn.title = "";
      } else {
        todayNextBtn.removeAttribute?.("aria-disabled");
        const nextLabel = tx("today.nextDayAria", "", { date: next === todayYMD ? tx("today.today") : formatTodayShortDate(next) });
        todayNextBtn.setAttribute("aria-label", nextLabel);
        todayNextBtn.title = nextLabel;
      }
    }
  }

  function clearTodayBoundaryTimer() {
    if (_todayBoundaryTimer) {
      clearTimeout(_todayBoundaryTimer);
      _todayBoundaryTimer = 0;
    }
  }

  function scheduleTodayBoundaryRefresh(data = null) {
    clearTodayBoundaryTimer();
    if (!todayViewActive || view !== "collie" || cachePreAuth) return;
    const isLiveToday = isServerTodayYMD(todayViewDate) || !!data?.is_today;
    if (!isLiveToday) return;
    const now = new Date();
    const nextMidnight = new Date(displayClock.nextDay(+now) + 2000);
    let waitMs = nextMidnight.getTime() - now.getTime();
    const timers = Array.isArray(data?.remaining_timers) ? data.remaining_timers : [];
    for (const tm of timers) {
      if (!tm?.next_run) continue;
      const fireMs = new Date(tm.next_run).getTime() + 1500 - now.getTime();
      if (Number.isFinite(fireMs) && fireMs > 0 && fireMs < waitMs) waitMs = fireMs;
    }
    if (!Number.isFinite(waitMs) || waitMs <= 0) waitMs = 1500;
    waitMs = Math.max(1000, Math.min(waitMs, 26 * 60 * 60 * 1000 + 5000));
    _todayBoundaryTimer = setTimeout(() => {
      _todayBoundaryTimer = 0;
      if (!todayViewActive || view !== "collie" || cachePreAuth || document.hidden) return;
      if (isServerTodayYMD(todayViewDate)) todayViewDate = "";
      loadTodayView(todayViewDate, { silent: true });
    }, waitMs);
  }

  function clearTodayIdleWarm() {
    if (_todayIdleWarmTimer) { clearTimeout(_todayIdleWarmTimer); _todayIdleWarmTimer = 0; }
    if (_todayIdleWarmIdle && typeof cancelIdleCallback === "function") {
      try { cancelIdleCallback(_todayIdleWarmIdle); } catch {}
      _todayIdleWarmIdle = 0;
    }
  }

  function armTodayNotesTrans(colEl, immediate) {
    if (_todayTransTimer) { clearTimeout(_todayTransTimer); _todayTransTimer = 0; }
    if (!colEl?.classList) return;
    if (immediate) {
      colEl.classList.remove("is-today-trans");
      return;
    }
    colEl.classList.add("is-today-trans");
    _todayTransTimer = setTimeout(() => {
      _todayTransTimer = 0;
      colEl.classList?.remove?.("is-today-trans");
    }, 220);
  }

  function setTodayLoadingSkeleton(show) {
    if (!todayPaneEl) return;
    if (!show) {
      if (todaySkelEl) todaySkelEl.hidden = true;
      todayPaneEl.removeAttribute?.("aria-busy");
      return;
    }
    if (!todaySkelEl) {
      todaySkelEl = document.createElement("div");
      todaySkelEl.className = "td-skel";
      todaySkelEl.id = "td-skel";
      todaySkelEl.setAttribute("role", "status");
      todaySkelEl.innerHTML =
        `<div class="td-skel-row"><span class="td-skel-dot"></span><span class="td-skel-bar" style="--td-sk-w:36%"></span><span class="td-skel-bar is-sub" style="--td-sk-w:78%"></span></div>` +
        `<div class="td-skel-row"><span class="td-skel-dot"></span><span class="td-skel-bar" style="--td-sk-w:44%"></span><span class="td-skel-bar is-sub" style="--td-sk-w:66%"></span></div>` +
        `<div class="td-skel-row"><span class="td-skel-dot"></span><span class="td-skel-bar" style="--td-sk-w:30%"></span><span class="td-skel-bar is-sub" style="--td-sk-w:54%"></span></div>`;
      const host = todayBodyEl || todayPaneEl;
      if (host.firstChild && typeof host.insertBefore === "function") host.insertBefore(todaySkelEl, host.firstChild);
      else host.appendChild?.(todaySkelEl);
    }
    todaySkelEl.setAttribute("aria-label", tx("today.loading"));
    todaySkelEl.hidden = false;
    todayPaneEl.setAttribute?.("aria-busy", "true");
  }

  function currentTodayNeedsCountForData(data) {
    if (!data || !data.is_today) return 0;
    const isNarrow = typeof narrow === "function" ? narrow() : (typeof window !== "undefined" && window.innerWidth <= 760);
    if (!isNarrow || !todayViewActive || !isServerTodayYMD(todayViewDate)) return 0;
    return collectTodayNeedsItems().length;
  }

  function todayRenderSig(data, needsCountOverride = null) {
    if (!data) return "";
    const caps = syncTodaySectionCaps();
    const needsN = typeof needsCountOverride === "number" ? needsCountOverride : currentTodayNeedsCountForData(data);
    const eff = `${effectiveTodayCap("recent")}:${effectiveTodayCap("done")}:${effectiveTodayCap("timers")}`;
    const exp = `${_todayExpanded.recent ? 1 : 0}${_todayExpanded.done ? 1 : 0}${_todayExpanded.timers ? 1 : 0}${_todayExpanded.quiet ? 1 : 0}`;
    const extra = `${_todayExtraShown.recent}:${_todayExtraShown.done}:${_todayExtraShown.timers}:${_todayQuietShown}`;
    const lock = `${_todayManualLock.recent ? 1 : 0}${_todayManualLock.done ? 1 : 0}${_todayManualLock.timers ? 1 : 0}`;
    let payloadKey = "";
    try { payloadKey = JSON.stringify(data); } catch { payloadKey = String(data.date || ""); }
    const effFilter = _todayRecentAttnOnly && Array.isArray(data.recent) && data.recent.some(isTodayRecentNeedsYou) ? 1 : 0;
    return `${curLang()}|${_todayServerTodayYMD}|n:${needsN}|f:${effFilter}|${caps.recent}:${caps.done}:${caps.timers}|${eff}|${exp}|${extra}|${lock}|${payloadKey}`;
  }

  function renderTodayView(data, errText = "", opts = null) {
    if (!todayPaneEl) return false;
    if (errText && !data) {
      cancelAllTodayListAnims(false);
      if (typeof disarmTodayLive === "function") disarmTodayLive();
      clearTodayBoundaryTimer();
      _todayPendingRestoreTop = null;
      setTodayLoadingSkeleton(false);
      _todayData = null;
      _todayRenderedSig = "";
      _todayRecentAttnOnly = false;
      if (todayDateSubEl) todayDateSubEl.innerHTML = "";
      syncTodayRecentAttnFilter(0, false);
      if (todaySecNeeds) todaySecNeeds.hidden = true;
      if (todaySecRecent) todaySecRecent.hidden = true;
      if (todayMoreRecent) todayMoreRecent.hidden = true;
      if (todayCollapseRecent) todayCollapseRecent.hidden = true;
      if (todaySecDone) todaySecDone.hidden = true;
      if (todayMoreDone) todayMoreDone.hidden = true;
      if (todayCollapseDone) todayCollapseDone.hidden = true;
      if (todaySecTimers) todaySecTimers.hidden = true;
      if (todayMoreTimers) todayMoreTimers.hidden = true;
      if (todayCollapseTimers) todayCollapseTimers.hidden = true;
      syncTodayQuiet([]);
      if (todayPawFootEl) todayPawFootEl.hidden = true;
      if (todayAskSummaryBtn) todayAskSummaryBtn.hidden = true;
      if (todayEmptyEl) {
        todayEmptyEl.hidden = false;
        todayEmptyEl.innerHTML = `<p class="td-empty-txt">${esc(errText)}</p><button type="button" class="td-empty-act" data-td-retry="1">${esc(tx("today.retry"))}</button>`;
      }
      return true;
    }
    if (!data) return false;
    const dateKey = String(data.date || "");
    if (dateKey && dateKey !== _todayExpandedDate) resetTodayExpanded(dateKey);
    normalizeTodayRecentAttnFilter(data.recent);
    const isToday = !!data.is_today;
    if (isToday && dateKey) _todayServerTodayYMD = dateKey;
    const liveNeedsCount = currentTodayNeedsCountForData(data);
    const nextSig = todayRenderSig(data, liveNeedsCount);
    setTodayLoadingSkeleton(false);
    if (_todayRenderedSig && nextSig === _todayRenderedSig && _todayData) {
      _todayData = data;
      renderTodayNeeds({ fromRenderToday: true, live: !!opts?.live });
      if (todayViewActive && dateKey) _todayLiveArmedDate = dateKey;
      if (isToday) syncTodayMobBar(data);
      if (typeof syncMobileHomeTopbar === "function") syncMobileHomeTopbar();
      if (todayViewActive) {
        if (_todayPendingRestoreTop !== null) {
          const targetTop = _todayPendingRestoreTop;
          _todayPendingRestoreTop = null;
          const sc = viewScroller("collie");
          if (sc) sc.scrollTop = targetTop;
        } else if (_todayNeedScrollTop) {
          _todayNeedScrollTop = false;
          const sc = viewScroller("collie");
          if (sc) sc.scrollTop = 0;
        }
        scheduleTodayBoundaryRefresh(data);
      }
      return false;
    }
    const wantLive = !!opts?.live
      && todayViewActive
      && !!dateKey
      && _todayLiveArmedDate === dateKey
      && canAnimateTodayList(todayPaneEl);
    _todayRenderedSig = nextSig;
    _todayData = data;

    // Merge needs + sections into ONE single live pipeline pass (zero double reflow).
    let didLive = false;
    let needsCount = 0;
    if (wantLive && typeof applyTodayLiveSectionsUpdate === "function") {
      const nst = computeTodayNeedsState();
      if (nst.showZone) {
        _todayLastNeedsCount = nst.count;
        needsCount = nst.count;
        didLive = applyTodayLiveSectionsUpdate(data, nst);
      } else {
        needsCount = renderTodayNeeds({ fromRenderToday: true, noLiveAnim: true });
        didLive = applyTodayLiveSectionsUpdate(data, null);
      }
    }

    if (!didLive) {
      cancelAllTodayListAnims(false);
      syncTodayHeaderNav(data.date, isToday, data.prev_date, data.next_date);
      needsCount = renderTodayNeeds({ fromRenderToday: true, noLiveAnim: true });

      const recent = Array.isArray(data.recent) ? data.recent : [];
      const done = Array.isArray(data.done) ? data.done : [];
      const timers = Array.isArray(data.remaining_timers) ? data.remaining_timers : [];
      const quiet = Array.isArray(data.quiet) ? data.quiet : [];

      if (todaySecRecent && todayListRecent) {
        const rv = resolveTodayRecentView(recent);
        todaySecRecent.hidden = rv.all.length === 0;
        if (todayCntRecent) todayCntRecent.textContent = formatTodayCount2(rv.all.length);
        syncTodayRecentAttnFilter(rv.attn.length, rv.filtered);
        todayListRecent.innerHTML = rv.vis.length ? rv.vis.map(renderTodayRecentRow).join("") : "";
        if (typeof stampTodayListFps === "function") stampTodayListFps("recent", todayListRecent, rv.vis);
        if (rv.filtered) {
          if (todayMoreRecent) {
            todayMoreRecent.hidden = true;
            todayMoreRecent.setAttribute("aria-expanded", "false");
            todayMoreRecent.innerHTML = "";
          }
          if (todayCollapseRecent) {
            todayCollapseRecent.hidden = true;
            todayCollapseRecent.textContent = "";
          }
        } else {
          syncTodayMoreBtn(todayMoreRecent, "recent", rv.all.length, todayCollapseRecent);
        }
      }
      if (todaySecDone && todayListDone) {
        const visDone = done.slice(0, todayVisibleCount("done", done.length));
        todaySecDone.hidden = done.length === 0;
        if (todayCntDone) todayCntDone.textContent = formatTodayCount2(done.length);
        todayListDone.innerHTML = visDone.length ? visDone.map(renderTodayDoneCard).join("") : "";
        if (typeof stampTodayListFps === "function") stampTodayListFps("done", todayListDone, visDone);
        syncTodayMoreBtn(todayMoreDone, "done", done.length, todayCollapseDone);
      }
      if (todaySecTimers && todayListTimers) {
        const visTimers = timers.slice(0, todayVisibleCount("timers", timers.length));
        todaySecTimers.hidden = timers.length === 0;
        if (todayCntTimers) todayCntTimers.textContent = formatTodayCount2(timers.length);
        todayListTimers.innerHTML = visTimers.length ? visTimers.map(renderTodayTimerRow).join("") : "";
        if (typeof stampTodayListFps === "function") stampTodayListFps("timers", todayListTimers, visTimers);
        syncTodayMoreBtn(todayMoreTimers, "timers", timers.length, todayCollapseTimers);
      }

      syncTodaySummaryChrome(data, needsCount);
      syncTodayQuiet(quiet);
    }

    if (todayViewActive && dateKey) _todayLiveArmedDate = dateKey;

    if (isToday) syncTodayMobBar(data);
    if (typeof syncMobileHomeTopbar === "function") syncMobileHomeTopbar();
    if (todayViewActive) {
      if (_todayPendingRestoreTop !== null) {
        const targetTop = _todayPendingRestoreTop;
        _todayPendingRestoreTop = null;
        const sc = viewScroller("collie");
        if (sc) sc.scrollTop = targetTop;
      } else if (_todayNeedScrollTop) {
        _todayNeedScrollTop = false;
        const sc = viewScroller("collie");
        if (sc) sc.scrollTop = 0;
      }
      scheduleTodayBoundaryRefresh(data);
    }
    return true;
  }

  function syncTodayHash(dateStr = "") {
    if (view !== "collie" || typeof replaceHash !== "function") return;
    const d = String(dateStr || "").trim();
    const target = todayViewActive
      ? (d && !isServerTodayYMD(d) ? `#/collie?view=today&date=${encodeURIComponent(d)}` : "#/collie?view=today")
      : "#/collie";
    if (location.hash !== target) replaceHash(target);
    if (typeof narrow === "function" && narrow() && booted && typeof saveMobileLastRoute === "function") {
      saveMobileLastRoute(target);
    }
  }

  async function loadTodayView(dateStr = "", opts = {}) {
    const cleanDate = String(dateStr || "").trim();
    const reqLiveToday = isServerTodayYMD(cleanDate);
    const reqDate = reqLiveToday ? "" : cleanDate;
    const cacheKey = reqDate || TODAY_LIVE_KEY;
    const requestedZone = displayClock.zone;
    const etagKey = "today:" + cacheKey;
    const isSilent = !!opts.silent;
    const seq = isSilent ? _todayReqSeq : ++_todayReqSeq;
    const silentSeq = isSilent ? ++_todaySilentSeq : 0;
    if (!isSilent) {
      _todayFgPending = seq;
      if (!reqLiveToday) clearTodayBoundaryTimer();
    }
    const cached = _todayCache.get(cacheKey) || (reqDate ? null : (_todayServerTodayYMD ? _todayCache.get(_todayServerTodayYMD) : null));
    if (!cached && typeof apiEtags !== "undefined") apiEtags.delete(etagKey);
    if (todayViewActive && !isSilent) {
      if (typeof disarmTodayLive === "function") disarmTodayLive();
      if (cached) {
        renderTodayView(cached);
      } else {
        cancelAllTodayListAnims(false);
        _todayData = null;
        _todayRenderedSig = "";
        _todayRecentAttnOnly = false;
        const anchorYMD = todayDisplayAnchorYMD();
        const dispDate = reqDate || anchorYMD;
        const prevFallback = shiftYMDLocal(dispDate, -1);
        const nextFallback = !reqLiveToday && dispDate < anchorYMD ? shiftYMDLocal(dispDate, 1) : "";
        syncTodayHeaderNav(dispDate, reqLiveToday, prevFallback, nextFallback);
        if (todayDateSubEl) todayDateSubEl.innerHTML = "";
        syncTodayRecentAttnFilter(0, false);
        if (todaySecNeeds && !reqLiveToday) todaySecNeeds.hidden = true;
        if (todaySecRecent) todaySecRecent.hidden = true;
        if (todayMoreRecent) todayMoreRecent.hidden = true;
        if (todayCollapseRecent) todayCollapseRecent.hidden = true;
        if (todaySecDone) todaySecDone.hidden = true;
        if (todayMoreDone) todayMoreDone.hidden = true;
        if (todayCollapseDone) todayCollapseDone.hidden = true;
        if (todaySecTimers) todaySecTimers.hidden = true;
        if (todayMoreTimers) todayMoreTimers.hidden = true;
        if (todayCollapseTimers) todayCollapseTimers.hidden = true;
        syncTodayQuiet([]);
        if (todayPawFootEl) todayPawFootEl.hidden = true;
        if (todayAskSummaryBtn) todayAskSummaryBtn.hidden = true;
        if (todayEmptyEl) todayEmptyEl.hidden = true;
        setTodayLoadingSkeleton(true);
      }
    }
    const canRenderToPane = () => {
      if (!todayViewActive) return false;
      if (!isSilent) return seq === _todayReqSeq;
      if (_todayFgPending) return false;
      if (seq !== _todayReqSeq || silentSeq !== _todaySilentSeq) return false;
      const activeKey = isServerTodayYMD(todayViewDate) ? TODAY_LIVE_KEY : String(todayViewDate || "").trim();
      return cacheKey === activeKey;
    };
    const url = reqDate ? `/api/super/today?date=${encodeURIComponent(reqDate)}` : "/api/super/today";
    try {
      const data = await api(url, { etagKey });
      if (displayClock.zone !== requestedZone) return null;
      if (!data || typeof data !== "object") {
        if (!isSilent && canRenderToPane()) {
          if (!cached) renderTodayView(null, tx("today.loadFailed"));
          else setTodayLoadingSkeleton(false);
        }
        return null;
      }
      if (data._notModified) {
        const latestCached = _todayCache.get(cacheKey) || (reqDate ? null : (_todayServerTodayYMD ? _todayCache.get(_todayServerTodayYMD) : null));
        if (reqLiveToday && latestCached?.is_today) {
          _todayMobFetchedAt = Date.now();
          syncTodayMobBar(latestCached);
        }
        if (canRenderToPane()) {
          if (latestCached) renderTodayView(latestCached);
          else if (!isSilent) setTodayLoadingSkeleton(false);
        }
        return latestCached || null;
      }
      const respDate = String(data.date || "").trim();
      if (respDate) _todayCache.set(respDate, data);
      if (data.is_today) {
        if (respDate) _todayServerTodayYMD = respDate;
        _todayCache.set(TODAY_LIVE_KEY, data);
        _todayMobFetchedAt = Date.now();
        syncTodayMobBar(data);
      } else if (respDate && _todayServerTodayYMD === respDate) {
        _todayServerTodayYMD = "";
        _todayCache.delete(TODAY_LIVE_KEY);
      }
      if (canRenderToPane()) {
        if (data.is_today && respDate && todayViewDate === respDate) {
          todayViewDate = "";
          syncTodayHash("");
        }
        renderTodayView(data, "", { live: isSilent && !opts.noLiveAnim });
      }
      return data;
    } catch {
      if (!isSilent && canRenderToPane()) {
        if (!cached) renderTodayView(null, tx("today.loadFailed"));
        else setTodayLoadingSkeleton(false);
      }
      return null;
    } finally {
      if (!isSilent && _todayFgPending === seq) {
        _todayFgPending = 0;
        if (todayViewActive && seq === _todayReqSeq && todaySkelEl && !todaySkelEl.hidden) {
          setTodayLoadingSkeleton(false);
        }
      }
    }
  }

  let _todayMainCleanSig = "";
  let _todayMainEnterH = 0;
  function hasPendingLiveSuperUpdate() {
    if (typeof LIVE_SUPER === "undefined") return false;
    const mask = (typeof liveUpdateMask === "number" ? liveUpdateMask : 0)
      | (typeof deferredScrollMask === "number" ? deferredScrollMask : 0)
      | (typeof deferredViewportMask === "number" ? deferredViewportMask : 0)
      | (typeof deferredSheetMask === "number" ? deferredSheetMask : 0);
    return (mask & LIVE_SUPER) !== 0;
  }
  function computeTodayMainRestoreSig(scWidth = -1, scHeight = -1) {
    if (typeof superBodyKey !== "string" || !superBodyKey) return "";
    if (typeof activeThreadRoot !== "undefined" && activeThreadRoot) return "";
    if (typeof anchorWin !== "undefined" && anchorWin) return "";
    if (typeof pendingTopicSwitch !== "undefined" && pendingTopicSwitch?.skelEl) return "";
    if (typeof unreadAnchorApplied !== "undefined" && !unreadAnchorApplied) return "";
    if (typeof unreadSepDirty !== "undefined" && unreadSepDirty) return "";
    if (hasPendingLiveSuperUpdate()) return "";
    const box = $("#super-thread");
    if (!box || !box.firstElementChild) return "";
    const sc = (scWidth < 0 || scHeight < 0) ? viewScroller("collie") : null;
    const cw = Math.round(scWidth >= 0 ? scWidth : (sc?.clientWidth || 0));
    const ch = Math.round(scHeight >= 0 ? scHeight : (sc?.clientHeight || 0));
    if (cw <= 0 || ch <= 0) return "";
    const entries = Array.isArray(sup?.entries) ? sup.entries : [];
    const lastE = entries.length ? entries[entries.length - 1] : null;
    const r = sup?.router || {};
    const pendN = typeof activePending === "function" ? activePending().length : (Array.isArray(sup?.pending) ? sup.pending.length : 0);
    const pinN = typeof activePinned === "function" ? activePinned().length : (Array.isArray(sup?.pinned) ? sup.pinned.length : 0);
    const openFile = !$("#file-view")?.hidden ? (typeof fvCur !== "undefined" ? (fvCur?.reqPath || "") : "") : "";
    const theme = document.documentElement?.dataset?.theme || "";
    const fastSig = typeof lastSuperFastSig === "string" ? lastSuperFastSig : "";
    const dayStamp = typeof dayBounds === "function" ? dayBounds() : "";
    const liveGen = typeof liveSuperGen === "number" ? liveSuperGen : 0;
    const repSig = (typeof replyTo !== "undefined" && replyTo) ? `${replyTo.entry || ""}:${replyTo.mode || ""}` : "";
    return [
      superBodyKey,
      fastSig,
      liveGen,
      dayStamp,
      cw,
      ch,
      entries.length,
      lastE?.id || "",
      lastE?.at || "",
      String(lastE?.text || "").length,
      Array.isArray(older) ? older.length : 0,
      Array.isArray(pendingSays) ? pendingSays.length : 0,
      typeof pendingChatDeletes !== "undefined" && pendingChatDeletes ? pendingChatDeletes.size : 0,
      r.status || "",
      r.turn_kind || "",
      r.alive ? 1 : 0,
      r.handover ? 1 : 0,
      sup?.paused ? 1 : 0,
      Number(sup?.queued) || 0,
      pendN,
      pinN,
      typeof readCursorId !== "undefined" ? (readCursorId || "") : "",
      typeof sessionUnreadMarkerId !== "undefined" ? (sessionUnreadMarkerId || "") : "",
      typeof openInlineDecisionId !== "undefined" ? (openInlineDecisionId || "") : "",
      repSig,
      typeof flashEntry !== "undefined" && flashEntry?.until > Date.now() ? (flashEntry.id || "") : "",
      openFile,
      curLang(),
      theme,
    ].join("|");
  }

  function setTodayMainHidden(hidden) {
    if (hidden && typeof clearFeedSelectionCache === "function") clearFeedSelectionCache();
    for (const el of [$("#super-thread"), $("#super-working")]) {
      if (!el) continue;
      if (hidden) {
        el.setAttribute?.("aria-hidden", "true");
        if ("inert" in el) el.inert = true;
      } else {
        el.removeAttribute?.("aria-hidden");
        if ("inert" in el) el.inert = false;
      }
    }
  }

  function enterTodayView(dateStr = "", opts = {}) {
    if (!todayPaneEl) return;
    if (typeof cancelMobileDrawerFocusRestore === "function") cancelMobileDrawerFocusRestore();
    if (typeof closeInlineRefSuggest === "function") closeInlineRefSuggest();
    clearTodayIdleWarm();
    if (_todayRefreshTimer) { clearTimeout(_todayRefreshTimer); _todayRefreshTimer = 0; }
    const cleanDate = String(dateStr || "").trim();
    const wasActive = todayViewActive;
    if (!wasActive && typeof disarmTodayLive === "function") disarmTodayLive();
    const fromTopic = !!(opts.fromTopicReturn || activeThreadRoot);
    const effDate = (!cleanDate && opts.fromTopicReturn && _todaySavedScrollPos?.date) ? _todaySavedScrollPos.date : cleanDate;
    const nextTodayDate = isServerTodayYMD(effDate) ? "" : effDate;
    const restoreTodayTop = (fromTopic && _todaySavedScrollPos && _todaySavedScrollPos.date === nextTodayDate)
      ? _todaySavedScrollPos.scrollTop
      : null;
    _todaySavedScrollPos = null;
    if (activeThreadRoot) {
      _todayMainCleanSig = "";
      _todayMainEnterH = 0;
      if (typeof _topicFilterSavedMainPos !== "undefined" && _topicFilterSavedMainPos) {
        _todaySavedMainPos = _topicFilterSavedMainPos;
      }
      exitTopicFilter({ rerender: false, skipHash: true, immediate: true, keepSubOrigin: true, forToday: true });
    } else if (!wasActive && view === "collie") {
      const sc = viewScroller("collie");
      const scW = sc ? sc.clientWidth : 0;
      const scH = sc ? sc.clientHeight : 0;
      if (sc && scH > 0 && typeof captureColliePos === "function") {
        _todaySavedMainPos = captureColliePos(sc);
      }
      _todayMainEnterH = scH > 0 ? scH : 0;
      _todayMainCleanSig = fromTopic ? "" : computeTodayMainRestoreSig(scW, scH);
      if (sc && !fromTopic && typeof parkOffscreenSuperRows === "function") {
        parkOffscreenSuperRows(sc, { minRows: 12, tightBuf: true, keepDuringScroll: true });
      }
    } else if (!wasActive) {
      _todayMainCleanSig = "";
      _todayMainEnterH = 0;
    }
    if (!wasActive || nextTodayDate !== todayViewDate) _todayRecentAttnOnly = false;
    todayViewActive = true;
    todayViewDate = nextTodayDate;
    if (!opts.skipHash) syncTodayHash(todayViewDate);
    const topbarOpts = opts.immediate ? { immediate: true } : null;
    if (typeof syncMobileHomeTopbar === "function") syncMobileHomeTopbar(topbarOpts);
    if (typeof syncTopicStageUI === "function") {
      _tsbUiSig = "";
      syncTopicStageUI(null, null, topbarOpts);
    }
    syncTodayMobBar();
    renderTodayNeeds({ fromRenderToday: true });
    const vCollieEl = $("#v-collie");
    if (!wasActive) armTodayNotesTrans(vCollieEl, !!opts.immediate);
    if (typeof syncNotebookVisibility === "function") syncNotebookVisibility({ immediate: !!opts.immediate });
    if (typeof syncNotebookRefSections === "function") syncNotebookRefSections();
    setTodayMainHidden(true);
    vCollieEl?.classList?.add?.("is-today-view");
    todayPaneEl.hidden = false;
    if (!wasActive && !opts.immediate) {
      if (narrow() && typeof playMobNavAnim === "function") {
        todayPaneEl.classList?.remove?.("is-today-in");
        playMobNavAnim(todayPaneEl, opts.navKind || (fromTopic ? "pop" : "tab-back"));
      } else {
        if (todayPaneEl.classList?.contains?.("is-today-in")) {
          todayPaneEl.classList.remove("is-today-in");
          void todayPaneEl.offsetWidth;
        }
        todayPaneEl.classList?.add?.("is-today-in");
      }
    } else if (opts.immediate && typeof cancelMobNavAnim === "function") {
      cancelMobNavAnim(todayPaneEl);
    }
    const jumpBtn = $("#super-jump");
    if (jumpBtn) jumpBtn.hidden = true;
    if (typeof ScrollController !== "undefined") {
      ScrollController.cancelAnchors?.();
      ScrollController.releaseBottomStick?.({ clearRestore: true, cancelRAF: true });
    }
    const sc = viewScroller("collie");
    if (!wasActive) {
      if (restoreTodayTop !== null) {
        _todayNeedScrollTop = false;
        _todayPendingRestoreTop = restoreTodayTop;
        if (sc) sc.scrollTop = restoreTodayTop;
      } else {
        _todayPendingRestoreTop = null;
        _todayNeedScrollTop = true;
        if (sc) sc.scrollTop = 0;
      }
    }
    loadTodayView(todayViewDate);
  }

  function exitTodayView(opts = {}) {
    if (!todayViewActive) return;
    if (typeof cancelMobileDrawerFocusRestore === "function") cancelMobileDrawerFocusRestore();
    cancelAllTodayListAnims(true);
    if (typeof disarmTodayLive === "function") disarmTodayLive();
    if (opts.enteringTopic && view === "collie") {
      const sc = viewScroller("collie");
      _todaySavedScrollPos = { date: todayViewDate || "", scrollTop: Math.max(0, Number(sc?.scrollTop) || 0) };
    } else {
      _todaySavedScrollPos = null;
    }
    todayViewActive = false;
    todayViewDate = "";
    _todayRecentAttnOnly = false;
    _todayNeedScrollTop = false;
    _todayPendingRestoreTop = null;
    _todayFgPending = 0;
    clearTodayBoundaryTimer();
    if (_todayResizeTimer) { clearTimeout(_todayResizeTimer); _todayResizeTimer = 0; }
    setTodayLoadingSkeleton(false);
    if (typeof cancelMobNavAnim === "function") {
      cancelMobNavAnim(todayPaneEl);
      cancelMobNavAnim(todayBodyEl);
    }
    if (!opts.enteringTopic && !opts.skipHash) syncTodayHash("");
    if (!opts.enteringTopic && typeof _collieSubEntryOrigin !== "undefined") _collieSubEntryOrigin = "";
    const topbarOpts = opts.immediate ? { immediate: true } : null;
    if (!opts.enteringTopic && typeof syncMobileHomeTopbar === "function") syncMobileHomeTopbar(topbarOpts);
    if (!opts.enteringTopic && typeof syncTopicStageUI === "function") {
      _tsbUiSig = "";
      syncTopicStageUI(null, null, topbarOpts);
    }
    if (!opts.enteringTopic) syncTodayMobBar();
    renderTodayNeeds({ fromRenderToday: true });
    const vCollieEl = $("#v-collie");
    armTodayNotesTrans(vCollieEl, !!opts.immediate);
    if (typeof syncNotebookVisibility === "function") syncNotebookVisibility({ immediate: !!opts.immediate });
    if (typeof syncNotebookRefSections === "function") syncNotebookRefSections();
    const preSc = view === "collie" ? viewScroller("collie") : null;
    const preScW = preSc ? preSc.clientWidth : 0;
    const preScH = preSc ? preSc.clientHeight : 0;
    const cleanMainSig = _todayMainCleanSig;
    const enterH = _todayMainEnterH;
    _todayMainCleanSig = "";
    _todayMainEnterH = 0;
    const mobPendingHiddenByToday = narrow()
      && !!vCollieEl?.classList?.contains?.("is-mob-home-bar")
      && !!$("#pending-wrap")
      && !$("#pending-wrap").hidden;
    const canFastRestore = !opts.enteringTopic && opts.rerender !== false && view === "collie"
      && !opts.skipRestoreMain && !mobPendingHiddenByToday
      && !!cleanMainSig && cleanMainSig === computeTodayMainRestoreSig(preScW, preScH);
    setTodayMainHidden(false);
    vCollieEl?.classList?.remove?.("is-today-view");
    if (todayPaneEl) {
      todayPaneEl.hidden = true;
      todayPaneEl.classList?.remove?.("is-today-in");
    }
    if (!cachePreAuth && view === "collie" && typeof loadNotebook === "function"
      && typeof notesOpen !== "undefined" && notesOpen
      && (typeof notebookData === "undefined" || !notebookData)) {
      loadNotebook(false);
    }
    if (!opts.enteringTopic && opts.rerender !== false && view === "collie") {
      const saved = _todaySavedMainPos;
      _todaySavedMainPos = null;
      const deferMenu = !opts.immediate;
      const box = $("#super-thread");
      if (!opts.immediate) {
        if (narrow() && typeof playMobNavAnim === "function") {
          if (typeof cancelTfAnim === "function") cancelTfAnim(box);
          playMobNavAnim(box, opts.navKind || "tab-fwd");
        } else if (typeof playTfAnim === "function") {
          playTfAnim(box, "is-tf-exit", 140);
        }
      } else if (typeof cancelMobNavAnim === "function") {
        cancelMobNavAnim(box);
      }
      if (canFastRestore) {
        const sc = preSc || viewScroller("collie");
        if (sc && typeof ScrollController !== "undefined") {
          const hasSavedTop = !!saved && typeof saved.scrollTop === "number" && Number.isFinite(saved.scrollTop);
          const refH = enterH > 0 ? enterH : preScH;
          if (saved && !saved.atBottom) {
            ScrollController.clearRestore?.();
            if (hasSavedTop && typeof ScrollController.writeTop === "function") {
              ScrollController.readingPosition = { ...saved, atBottom: false, pinScreen: false, useFromBottom: false, scrollTop: saved.scrollTop };
              ScrollController.writeTop(sc, saved.scrollTop, { markMs: 120, knownTop: saved.scrollTop, skipUnpark: true });
              const savedDist = (typeof saved.fromBottom === "number" && refH > 0)
                ? Math.max(0, saved.fromBottom - refH)
                : undefined;
              if (typeof updateSuperJump === "function") updateSuperJump(savedDist !== undefined ? { dist: savedDist } : undefined);
              ScrollController.scheduleSuperRAF?.(() => {
                if (typeof todayViewActive !== "undefined" && todayViewActive) return;
                if (view !== "collie" || collieScrolling || collieTouchActive) return;
                if (typeof updateSuperJump === "function") updateSuperJump();
              });
            } else {
              ScrollController.restoreGeometry?.(sc, saved);
              if (typeof updateSuperJump === "function") updateSuperJump();
            }
          } else {
            ScrollController.cancelRevealScroll?.();
            ScrollController.setBottomStick?.(true);
            ScrollController.clearRestore?.();
            if (hasSavedTop && typeof ScrollController.writeTop === "function") {
              const bottomTop = (typeof saved.fromBottom === "number" && refH > 0)
                ? Math.max(0, saved.scrollTop + saved.fromBottom - refH)
                : saved.scrollTop;
              ScrollController.readingPosition = { atBottom: true, scrollTop: bottomTop };
              ScrollController.writeTop(sc, bottomTop, { markMs: 120, atBottom: true, knownTop: bottomTop, skipUnpark: true });
              if (typeof updateSuperJump === "function") updateSuperJump({ dist: 0 });
              if (!ScrollController.scheduleSuperRAF?.(() => {
                if (typeof todayViewActive !== "undefined" && todayViewActive) return;
                if (view !== "collie" || !ScrollController.stickBottom) return;
                const sh = sc.scrollHeight;
                const ch = sc.clientHeight;
                const dist = Math.max(0, sh - sc.scrollTop - ch);
                let finalDist = dist;
                if (dist > 1 && !isCollieAutoScrollLocked($("#super-thread")) && !isSuperRowFlipActive()) {
                  ScrollController.readingPosition = { atBottom: true, scrollTop: Math.max(0, sh - ch) };
                  ScrollController.snapToBottom?.(sc, 120, sh, ch);
                  finalDist = 0;
                }
                if (typeof captureViewScroll === "function") captureViewScroll("collie", null, navCur);
                if (typeof updateSuperJump === "function") updateSuperJump({ dist: finalDist });
                if (typeof maybeScheduleReadAtBottom === "function") maybeScheduleReadAtBottom();
              })) {
                if (typeof captureViewScroll === "function") captureViewScroll("collie", null, navCur);
                if (typeof maybeScheduleReadAtBottom === "function") maybeScheduleReadAtBottom();
              }
            } else {
              ScrollController.restoreGeometry?.(sc, { atBottom: true });
              if (typeof updateSuperJump === "function") updateSuperJump({ dist: 0 });
              if (typeof captureViewScroll === "function") captureViewScroll("collie", null, navCur);
              if (typeof maybeScheduleReadAtBottom === "function") maybeScheduleReadAtBottom();
            }
          }
          if (typeof scheduleUnparkSuperRows === "function") scheduleUnparkSuperRows(sc, { delayMs: 260 });
        }
        if (typeof syncCollieInlineFocus === "function") syncCollieInlineFocus();
        if (typeof scheduleTopicReadSync === "function" && typeof _hasAnyTopicUnread !== "undefined" && _hasAnyTopicUnread) {
          scheduleTopicReadSync({ allowDwellArm: true });
        }
        if (typeof reconcileFloatingRefSuggest === "function") reconcileFloatingRefSuggest();
      } else {
        if (opts.skipRestoreMain) {
          renderSuper({ noEnterAnim: true, deferMenu });
        } else {
          renderSuper({
            noEnterAnim: true,
            deferMenu,
            ...(saved && !saved.atBottom ? { restore: saved } : { scrollBottom: true }),
          });
        }
        const sc = preSc || viewScroller("collie");
        if (sc && typeof scheduleUnparkSuperRows === "function") scheduleUnparkSuperRows(sc, { delayMs: 260 });
      }
    } else {
      _todaySavedMainPos = null;
    }
  }

  function scheduleTodayIdleWarm() {
    if (!todayPaneEl || _todayIdleWarmIdle || _todayIdleWarmTimer) return;
    if (todayViewActive || view !== "collie" || cachePreAuth || document.hidden) return;
    const run = () => {
      clearTodayIdleWarm();
      if (todayViewActive || view !== "collie" || cachePreAuth || document.hidden) return;
      _todayMobFetchedAt = Date.now();
      loadTodayView("", { silent: true });
    };
    if (typeof requestIdleCallback === "function") {
      _todayIdleWarmIdle = requestIdleCallback(run, { timeout: 1500 });
    } else {
      _todayIdleWarmTimer = setTimeout(run, 300);
    }
  }

  function scheduleTodayRefresh(sig = "") {
    syncTodayMobBar();
    const sigChanged = !!sig && sig !== _todayLastSig;
    if (sig) _todayLastSig = sig;
    const isNarrow = typeof narrow === "function" ? narrow() : (typeof window !== "undefined" && window.innerWidth <= 760);
    const wantLiveToday = todayViewActive && isServerTodayYMD(todayViewDate);
    const staleWarm = !_todayMobFetchedAt || (Date.now() - _todayMobFetchedAt > 30000);
    const wantWarm = !todayViewActive && (sigChanged || staleWarm);
    if (!wantLiveToday && !wantWarm) return;
    if (wantWarm && !_todayMobFetchedAt) {
      if (isNarrow) {
        _todayMobFetchedAt = Date.now();
        loadTodayView("", { silent: true });
      } else {
        scheduleTodayIdleWarm();
      }
      return;
    }
    if (_todayRefreshTimer) return;
    _todayRefreshTimer = setTimeout(() => {
      _todayRefreshTimer = 0;
      if (view !== "collie" || cachePreAuth || document.hidden) return;
      if (todayViewActive && isServerTodayYMD(todayViewDate)) {
        loadTodayView("", { silent: true });
      } else if (!todayViewActive) {
        const curNarrow = typeof narrow === "function" ? narrow() : (typeof window !== "undefined" && window.innerWidth <= 760);
        if (curNarrow) {
          loadTodayView("", { silent: true });
        } else {
          scheduleTodayIdleWarm();
        }
      }
    }, 900);
  }

  function activateTodayRow(row) {
    if (!row) return;
    const rootId = String(row.dataset?.tdRoot || "").trim();
    const latestId = String(row.dataset?.tdLatest || rootId).trim();
    const topic = String(row.dataset?.tdTopic || "").trim();
    if (rootId) {
      enterTopicFilter(rootId, latestId, latestId, { fallbackTopic: topic });
    } else if (topic) {
      openTopicByTitle(topic, { fromSearch: false });
    } else if (latestId && typeof jumpToEntry === "function") {
      exitTodayView({ skipRestoreMain: true, immediate: true });
      jumpToEntry(latestId);
    }
  }

  todayMobBarEl?.addEventListener("click", (e) => {
    stopEv(e);
    enterTodayView();
  });
  todayHeadBtnEl?.addEventListener("click", (e) => {
    stopEv(e);
    enterTodayView();
  });
  function navigateTodayToDate(rawDate, animDir) {
    const d = String(rawDate || "").trim();
    if (!d) return;
    _todayRecentAttnOnly = false;
    todayViewDate = isServerTodayYMD(d) ? "" : d;
    if (todayViewDate) clearTodayBoundaryTimer();
    _todayPendingRestoreTop = null;
    _todayNeedScrollTop = true;
    const sc = viewScroller("collie");
    if (sc) sc.scrollTop = 0;
    syncTodayHash(todayViewDate);
    if (animDir && typeof playMobNavAnim === "function") playMobNavAnim(todayBodyEl, animDir);
    loadTodayView(todayViewDate);
  }
  todayTodayBtn?.addEventListener("click", (e) => {
    stopEv(e);
    if (todayTodayBtn.hidden) return;
    navigateTodayToDate(todayTodayBtn.dataset?.tdDate, "day-next");
  });
  todayPrevBtn?.addEventListener("click", (e) => {
    stopEv(e);
    if (todayPrevBtn.getAttribute("aria-disabled") === "true") return;
    navigateTodayToDate(todayPrevBtn.dataset?.tdDate, "day-prev");
  });
  todayNextBtn?.addEventListener("click", (e) => {
    stopEv(e);
    if (todayNextBtn.getAttribute("aria-disabled") === "true") return;
    navigateTodayToDate(todayNextBtn.dataset?.tdDate, "day-next");
  });
  todayPaneEl?.addEventListener("click", (e) => {
    const filterAttnBtn = e.target?.closest?.("[data-td-filter-attn]");
    if (filterAttnBtn) {
      stopEv(e);
      if (_todayData) {
        const attnCount = (Array.isArray(_todayData.recent) ? _todayData.recent : []).filter(isTodayRecentNeedsYou).length;
        _todayRecentAttnOnly = attnCount > 0 ? !_todayRecentAttnOnly : false;
        cancelAllTodayListAnims(false);
        renderTodayView(_todayData);
      }
      return;
    }
    const askSumBtn = e.target?.closest?.("[data-td-ask-summary]");
    if (askSumBtn) {
      stopEv(e);
      prefillTodaySummaryToMain();
      return;
    }
    const strayPaneBtn = e.target?.closest?.("[data-td-need-stray-pane]");
    if (strayPaneBtn) {
      stopEv(e);
      const pid = String(strayPaneBtn.dataset?.tdNeedStrayPane || "").trim();
      if (!pid) return;
      if (typeof openDetailChat === "function") openDetailChat(pid);
      else location.hash = "#/p/" + encodeURIComponent(pid);
      return;
    }
    const strayExtBtn = e.target?.closest?.("[data-td-need-stray-ext]");
    if (strayExtBtn) {
      stopEv(e);
      const xid = String(strayExtBtn.dataset?.tdNeedStrayExt || "").trim();
      if (!xid) return;
      location.hash = "#/x/" + encodeURIComponent(xid);
      return;
    }
    const needAskBtn = e.target?.closest?.("[data-td-need-ask]");
    if (needAskBtn) {
      stopEv(e);
      const pid = String(needAskBtn.dataset?.tdNeedAsk || "").trim();
      if (pid && typeof openPendingAskContext === "function") openPendingAskContext(pid);
      return;
    }
    const needJumpBtn = e.target?.closest?.("[data-td-need-jump]");
    if (needJumpBtn) {
      stopEv(e);
      const eid = String(needJumpBtn.dataset?.tdNeedJump || "").trim();
      if (eid && typeof jumpToEntry === "function") jumpToEntry(eid);
      return;
    }
    const needPickBtn = e.target?.closest?.("[data-td-need-pick-id]");
    if (needPickBtn) {
      stopEv(e);
      handleTodayNeedInlinePick(needPickBtn);
      return;
    }
    const toggleQuietBtn = e.target?.closest?.("[data-td-toggle-quiet]");
    if (toggleQuietBtn) {
      stopEv(e);
      if (_todayData) {
        const quietArr = Array.isArray(_todayData.quiet) ? _todayData.quiet : [];
        if (_todayExpanded.quiet) {
          _todayExpanded.quiet = false;
          _todayQuietShown = 0;
          stepTodayQuiet(quietArr, "collapse", 0);
        } else {
          _todayExpanded.quiet = true;
          _todayQuietShown = Math.min(quietArr.length, TODAY_STEP_SIZE);
          stepTodayQuiet(quietArr, "expand", _todayQuietShown);
        }
      }
      return;
    }
    const quietMoreBtn = e.target?.closest?.("[data-td-quiet-more]");
    if (quietMoreBtn) {
      stopEv(e);
      if (_todayData) {
        const quietArr = Array.isArray(_todayData.quiet) ? _todayData.quiet : [];
        const curShown = _todayQuietShown > 0
          ? Math.min(quietArr.length, _todayQuietShown)
          : Math.min(quietArr.length, TODAY_STEP_SIZE);
        const remaining = Math.max(0, quietArr.length - curShown);
        _todayExpanded.quiet = true;
        _todayQuietShown = remaining <= TODAY_STEP_SIZE ? quietArr.length : curShown + TODAY_STEP_SIZE;
        stepTodayQuiet(quietArr, "expand", _todayQuietShown);
      }
      return;
    }
    const quietCollapseBtn = e.target?.closest?.("[data-td-quiet-collapse]");
    if (quietCollapseBtn) {
      stopEv(e);
      if (_todayData) {
        const quietArr = Array.isArray(_todayData.quiet) ? _todayData.quiet : [];
        _todayExpanded.quiet = false;
        _todayQuietShown = 0;
        stepTodayQuiet(quietArr, "collapse", 0);
      }
      return;
    }
    const collapseBtn = e.target?.closest?.("[data-td-collapse-sec]");
    if (collapseBtn) {
      stopEv(e);
      const sec = String(collapseBtn.dataset?.tdCollapseSec || "").trim();
      if (sec && Object.prototype.hasOwnProperty.call(_todayExpanded, sec) && _todayData) {
        _todayExpanded[sec] = false;
        if (Object.prototype.hasOwnProperty.call(_todayExtraShown, sec)) _todayExtraShown[sec] = 0;
        if (Object.prototype.hasOwnProperty.call(_todayManualLock, sec)) {
          syncTodaySectionCaps();
          _todayManualLock[sec] = true;
          _todayManualCap[sec] = TODAY_SECTION_CAP[sec] || 4;
        }
        stepTodaySection(sec, "collapse");
      }
      return;
    }
    const toggleBtn = e.target?.closest?.("[data-td-toggle-sec]");
    if (toggleBtn) {
      stopEv(e);
      const sec = String(toggleBtn.dataset?.tdToggleSec || "").trim();
      if (sec && Object.prototype.hasOwnProperty.call(_todayExpanded, sec) && _todayData) {
        const list = sec === "recent"
          ? (Array.isArray(_todayData.recent) ? _todayData.recent : [])
          : (sec === "done"
            ? (Array.isArray(_todayData.done) ? _todayData.done : [])
            : (Array.isArray(_todayData.remaining_timers) ? _todayData.remaining_timers : []));
        const total = list.length;
        const baseCap = effectiveTodayCap(sec);
        const visCount = todayVisibleCount(sec, total);
        const remaining = Math.max(0, total - visCount);
        let dir = "expand";
        if (remaining <= 0) {
          dir = "collapse";
          _todayExpanded[sec] = false;
          if (Object.prototype.hasOwnProperty.call(_todayExtraShown, sec)) _todayExtraShown[sec] = 0;
          if (Object.prototype.hasOwnProperty.call(_todayManualLock, sec)) {
            syncTodaySectionCaps();
            _todayManualLock[sec] = true;
            _todayManualCap[sec] = TODAY_SECTION_CAP[sec] || 4;
          }
        } else if (remaining <= TODAY_STEP_SIZE) {
          _todayExpanded[sec] = true;
          if (Object.prototype.hasOwnProperty.call(_todayExtraShown, sec)) _todayExtraShown[sec] = 0;
          if (Object.prototype.hasOwnProperty.call(_todayManualLock, sec)) {
            _todayManualLock[sec] = true;
            _todayManualCap[sec] = 0;
          }
        } else {
          _todayExpanded[sec] = false;
          const nextExtra = Math.max(0, visCount - baseCap) + TODAY_STEP_SIZE;
          if (baseCap + nextExtra >= total) {
            _todayExpanded[sec] = true;
            if (Object.prototype.hasOwnProperty.call(_todayExtraShown, sec)) _todayExtraShown[sec] = 0;
          } else if (Object.prototype.hasOwnProperty.call(_todayExtraShown, sec)) {
            _todayExtraShown[sec] = nextExtra;
          }
          if (Object.prototype.hasOwnProperty.call(_todayManualLock, sec)) {
            _todayManualLock[sec] = true;
            _todayManualCap[sec] = 0;
          }
        }
        stepTodaySection(sec, dir);
      }
      return;
    }
    const retryBtn = e.target?.closest?.("[data-td-retry]");
    if (retryBtn) {
      stopEv(e);
      loadTodayView(todayViewDate);
      return;
    }
    const goDateBtn = e.target?.closest?.("[data-td-go-date]");
    if (goDateBtn) {
      stopEv(e);
      const d = String(goDateBtn.dataset?.tdGoDate || "").trim();
      if (d) {
        _todayRecentAttnOnly = false;
        const curYMD = todayViewDate || todayDisplayAnchorYMD();
        const isNext = isServerTodayYMD(d) || (!!curYMD && d > curYMD);
        todayViewDate = isServerTodayYMD(d) ? "" : d;
        if (todayViewDate) clearTodayBoundaryTimer();
        _todayPendingRestoreTop = null;
        _todayNeedScrollTop = true;
        const sc = viewScroller("collie");
        if (sc) sc.scrollTop = 0;
        syncTodayHash(todayViewDate);
        if (typeof playMobNavAnim === "function") playMobNavAnim(todayBodyEl, isNext ? "day-next" : "day-prev");
        loadTodayView(todayViewDate);
      }
      return;
    }
    const urlEl = e.target?.closest?.("[data-td-url]");
    if (urlEl) {
      e.stopPropagation();
      return;
    }
    const fileBtn = e.target?.closest?.("[data-td-file]");
    if (fileBtn) {
      stopEv(e);
      const fp = String(fileBtn.dataset?.tdFile || "").trim();
      const fn = String(fileBtn.dataset?.tdFileName || "").trim();
      if (fp) {
        if (typeof IMG_EXT !== "undefined" && IMG_EXT.test(fp) && typeof openLightbox === "function") {
          openLightbox([{ path: fp, alt: fn || fp }], 0);
        } else if (typeof openFile === "function") {
          openFile(fp);
        }
      }
      return;
    }
    const quoteBtn = e.target?.closest?.("[data-td-quote]");
    if (quoteBtn) {
      stopEv(e);
      const row = quoteBtn.closest?.(".td-row");
      if (!row) return;
      const latestId = String(row.dataset?.tdLatest || row.dataset?.tdRoot || "").trim();
      const title = String(row.dataset?.tdTitle || "").trim();
      const topic = String(row.dataset?.tdTopic || "").trim();
      const summary = String(row.dataset?.tdSummary || title).trim();
      if (typeof setReply === "function" && latestId) {
        const entryObj = (typeof findChatEntryById === "function" && findChatEntryById(latestId))
          || { id: latestId, role: "collie", text: summary, ...(topic ? { topic } : {}) };
        setReply(entryObj, { mode: "quote", ...(topic ? { topic } : {}), ...(summary ? { excerptText: summary } : {}) });
        focusNS($("#super-input"));
      }
      return;
    }
    const timerBtn = e.target?.closest?.("[data-td-timer]");
    if (timerBtn) {
      stopEv(e);
      const tmId = String(timerBtn.dataset?.tdTimer || "").trim();
      const rootId = String(timerBtn.dataset?.tdRoot || "").trim();
      const topic = String(timerBtn.dataset?.tdTopic || "").trim();
      if (rootId) {
        enterTopicFilter(rootId, "", rootId, { defaultBottom: true, fallbackTopic: topic });
        return;
      }
      if (topic) {
        openTopicByTitle(topic, { fromSearch: false });
        return;
      }
      pendingFocusTimerId = tmId;
      autoTab = "timers";
      store.set("autoTab", autoTab);
      if (location.hash === "#/auto") openAuto();
      else {
        location.hash = "#/auto";
        if (view !== "auto") route();
      }
      return;
    }
    const row = e.target?.closest?.(".td-row[data-td-open]");
    if (row) {
      const sel = typeof window !== "undefined" ? window.getSelection?.() : null;
      if (sel && !sel.isCollapsed && row.contains?.(sel.anchorNode)) return;
      stopEv(e);
      activateTodayRow(row);
    }
  });
  todayPaneEl?.addEventListener("keydown", (e) => {
    if (e.key !== "Enter" && e.key !== " ") return;
    const row = e.target?.closest?.(".td-row[data-td-open]");
    if (!row || e.target !== row) return;
    stopEv(e);
    activateTodayRow(row);
  });
  window.addEventListener?.("collie:lang", () => {
    if (todayViewActive && _todayData) renderTodayView(_todayData);
    syncTodayMobBar();
  });
  window.addEventListener?.("resize", () => {
    if (_todayResizeTimer) clearTimeout(_todayResizeTimer);
    _todayResizeTimer = setTimeout(() => {
      _todayResizeTimer = 0;
      const prev = TODAY_SECTION_CAP;
      const next = getTodaySectionCaps();
      if (prev.recent === next.recent && prev.done === next.done && prev.timers === next.timers) return;
      TODAY_SECTION_CAP = next;
      if (todayViewActive && _todayData) renderTodayView(_todayData);
    }, 120);
  });
  document.addEventListener("visibilitychange", () => {
    if (document.hidden) {
      cancelAllTodayListAnims(true);
      return;
    }
    if (view !== "collie" || cachePreAuth || !todayViewActive) return;
    if (isServerTodayYMD(todayViewDate)) {
      loadTodayView("", { silent: true, noLiveAnim: true });
    } else {
      scheduleTodayBoundaryRefresh(_todayData);
    }
  });
  document.addEventListener("keydown", (ev) => {
    if (ev.isComposing || ev.keyCode === 229 || ev.key !== "Escape" || ev.defaultPrevented) return;
    if (view !== "collie" || !todayViewActive) return;
    const ae = document.activeElement;
    if (ae && (ae.tagName === "INPUT" || ae.tagName === "TEXTAREA" || ae.tagName === "SELECT" || ae.isContentEditable)) return;
    if (document.querySelector?.("dialog[open]") || superSearchOpen || pickOpen || dirCtx || chpOpen || sideOverlayOpen
      || (typeof mobDrawerOpen !== "undefined" && mobDrawerOpen)
      || activeWorkerKey || $("#app")?.classList?.contains("has-worker") || $("#app")?.classList?.contains("has-file")
      || ($("#file-view") && !$("#file-view").hidden)) return;
    ev.preventDefault();
    exitTodayView();
  });
