package collie

import (
	"context"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// Read-only Today view aggregation (`GET /api/super/today?date=YYYY-MM-DD`).
// Zero LLM calls, zero schema migrations: merges the target local day's
// entries (RAM + read-only SQLite WAL pool), explicit TopicMeta summaries,
// high-SNR fallback extraction, deliverable artifacts, and remaining timers.

type todayArtifactItem struct {
	Kind    string    `json:"kind,omitempty"`
	Path    string    `json:"path,omitempty"`
	URL     string    `json:"url,omitempty"`
	Name    string    `json:"name"`
	Title   string    `json:"title"`
	Ext     string    `json:"ext,omitempty"`
	EntryID string    `json:"entry_id,omitempty"`
	At      time.Time `json:"at,omitempty"`
}

type todayTopicItem struct {
	Topic         string              `json:"topic,omitempty"`
	Title         string              `json:"title"`
	RootID        string              `json:"root_id"`
	LatestID      string              `json:"latest_id"`
	LatestAt      time.Time           `json:"latest_at"`
	Time          string              `json:"time"`
	Summary       string              `json:"summary"`
	SummarySource string              `json:"summary_source,omitempty"` // "explicit" | "fallback" | "error"
	ErrorKind     string              `json:"error_kind,omitempty"`     // structured error kind localized by web UI
	Status        string              `json:"status,omitempty"`         // "attn" | "running" | "unread" | "active" | "done"
	Unread        bool                `json:"unread,omitempty"`
	Closed        bool                `json:"closed,omitempty"`
	DoneReason    string              `json:"done_reason,omitempty"` // "closed" | "artifact"
	Artifacts     []todayArtifactItem `json:"artifacts,omitempty"`
}

type todayTimerItem struct {
	ID      string    `json:"id"`
	Time    string    `json:"time"`
	NextRun time.Time `json:"next_run"`
	Title   string    `json:"title"`
	Spec    string    `json:"spec,omitempty"`
	Topic   string    `json:"topic,omitempty"`
	RootID  string    `json:"root_id,omitempty"`
}

type todayQuietItem struct {
	ID         string    `json:"id"`
	Kind       string    `json:"kind,omitempty"` // "custom" | builtin routine kind
	Title      string    `json:"title"`
	Time       string    `json:"time"`
	FiredAt    time.Time `json:"fired_at"`
	Status     string    `json:"status"`                // "silent" | "skipped"
	ReasonKind string    `json:"reason_kind,omitempty"` // "check_cmd" | "no_signals" | "silent_run" | "dream_skipped" | "recovered"
	Reason     string    `json:"reason,omitempty"`
	Topic      string    `json:"topic,omitempty"`
}

type todayStats struct {
	RecentCount         int  `json:"recent_count"`
	DoneCount           int  `json:"done_count"`
	ArtifactCount       int  `json:"artifact_count"`
	RemainingTimerCount int  `json:"remaining_timer_count"`
	QuietCount          int  `json:"quiet_count"`
	OpenPendingCount    int  `json:"open_pending_count"`
	ActiveWorkerCount   int  `json:"active_worker_count"`
	WrappedUp           bool `json:"wrapped_up"`
}

type todayView struct {
	Date            string           `json:"date"`
	IsToday         bool             `json:"is_today"`
	PrevDate        string           `json:"prev_date"`
	NextDate        string           `json:"next_date,omitempty"`
	Recent          []todayTopicItem `json:"recent"`
	Done            []todayTopicItem `json:"done"`
	RemainingTimers []todayTimerItem `json:"remaining_timers"`
	Quiet           []todayQuietItem `json:"quiet"`
	Stats           todayStats       `json:"stats"`
}

const (
	maxTodayArtifactsPerTopic = 6
	todayFallbackMaxRunes     = 110
)

var (
	todayDetailsBlockRe   = regexp.MustCompile(`(?is)<details\b[^>]*>.*?</details>`)
	todaySVGBlockRe       = regexp.MustCompile(`(?is)<svg\b[^>]*>.*?</svg>`)
	todayHTMLBreakRe      = regexp.MustCompile(`(?i)</?(?:br|p|div|li|tr|td|th|h[1-6])(?:\s[^<>]*)?/?>`)
	todayHTMLTagRe        = regexp.MustCompile(`</?[a-zA-Z][a-zA-Z0-9-]*(?:\s[^<>]*)?/?>`)
	todayAutoLinkRe       = regexp.MustCompile(`<(https?://[^\s<>]+)>`)
	todayRefLinkRe        = regexp.MustCompile(`!?\[([^\[\]\n]+)\]\[[^\[\]\n]*\]`)
	todayRichBadgeRe      = regexp.MustCompile(`\[!(?:ok|warn|danger|info):([^\]]+)\]`)
	todayHighlightRe      = regexp.MustCompile(`==([^=\n]+)==`)
	todayHeadingRe        = regexp.MustCompile(`^\s*#{1,6}\s+`)
	todayQuoteRe          = regexp.MustCompile(`^\s*>\s*`)
	todayListPrefixRe     = regexp.MustCompile(`^\s*(?:[-*+•]\s*(?:\[[ xX~/!]\]\s*)?|\d+[.)]\s+)`)
	todayCalloutRe        = regexp.MustCompile(`(?i)^\[!(?:NOTE|TIP|IMPORTANT|WARNING|CAUTION)\]\s*$`)
	todayHRuleRe          = regexp.MustCompile(`^\s*(?:[-*_]\s*){3,}$`)
	todayTableSepRe       = regexp.MustCompile(`^\s*\|?(?:\s*:?-{2,}:?\s*\|)+\s*:?-{2,}:?\s*\|?\s*$`)
	todayEmphStripper     = strings.NewReplacer("**", "", "__", "", "~~", "", "`", "")
	todayMarkdownEscapeRe = regexp.MustCompile(`\\([\\*_~\[\]()#>+\-!])`)
	todayStrayFenceRe     = regexp.MustCompile("(?m)^\\s*(?:`{3,}|~{3,})[^\\n]*$")
	todayLeadZhDelimRe    = regexp.MustCompile(`^(?:好[的嘞哒啊呀]|已?收到|明白[了]?|知道[了]?|了解[了]?|没问题|可以[的]?|行[的]?|嗯+|哈哈+|哈喽|你好|您好|嗨|早安|早上好|下午好|晚上好|辛苦了|抱歉|不好意思|太好了|感谢|谢谢|有[一]?条新的|有个新消息|有条新消息|有[个条]?新进展|有[个条]?更新|最新进展|进展汇报|简报如下|汇报一下|同步一下|跟进一下|更新一下|提醒一下|通知一下|说明一下|补充一下|顺便[说提]一下|小提醒|温馨提示|注意一下|先说结论|先同步一下|刚[刚]?[查看核对确认排查检查整理]了一下|刚[刚]?[查核]过|查了一下|看了一下|排查了一下|核对了一下|确认了一下|检查了一下|帮你[查看确认排查检查整理]了一下|我刚[刚]?[查看核对确认排查检查]了一下|我[查看排查核对确认]了一下|我来帮你[查看确认排查检查]一下|让我[查看]一下)(?:\s*[，,：、!！。；;~～—–]+\s*|\s*[:.]+\s+|\s+[-]+\s+)`)
	todayLeadZhActionRe   = regexp.MustCompile(`^(?:我来帮你|我来给你|我这就帮你|我这就来帮你|我这就|我马上帮你|我马上|让我来帮你|让我帮你|已经帮你|已帮你|这边已经帮你|这边帮你|这边刚|我刚刚|我刚)\s*`)
	todayLeadZhPureRe     = regexp.MustCompile(`^(?:好[的嘞哒啊呀]|已?收到|明白[了]?|知道[了]?|了解[了]?|没问题|你好|您好|嗨|早安|早上好|下午好|晚上好|辛苦了|太好了|有[一]?条新的|有个新消息|有条新消息|有[个条]?新进展|有[个条]?更新|最新进展|进展汇报|简报如下|汇报一下|同步一下|跟进一下|更新一下|提醒一下|通知一下|说明一下|补充一下|小提醒|温馨提示|先说结论|先同步一下|刚[刚]?[查看核对确认排查检查整理]了一下|查了一下|看了一下|排查了一下|核对了一下|确认了一下|检查了一下|帮你[查看确认排查检查整理]了一下|我刚[刚]?[查看核对确认排查检查]了一下|我[查看排查核对确认]了一下|我来帮你[查看确认排查检查]一下)\s*[，,：:、!！。\.；;~～—–\-]*$`)
	todayLeadEnDelimRe    = regexp.MustCompile(`(?i)^(?:sure(?: thing)?|got it|ok(?:ay)?|roger|noted|understood|sounds good|of course|certainly|absolutely|alright|all right|right|great|awesome|nice|thanks|thank you|sorry|apologies|hi(?: there)?|hello(?: there)?|hey(?: there)?|good (?:morning|afternoon|evening)|no problem|happy to help|glad to help|heads[\s-]*up|quick heads[\s-]*up|fyi|for your information|quick update|status update|update|quick note|note|just a heads[\s-]*up|just a quick update|just an update|just a note|just wanted to let you know|just letting you know|(?:i )?just checked|i checked|checked on this|here(?:'s| is) (?:a quick |the )?update|here(?:'s| is) what i found|good news|bad news|new (?:item|message|update))(?:\s*[，：！；～—–]+\s*|\s*[,:!;]+\s+|\s*\.+\s+|\s+[-]+\s+)`)
	todayLeadEnClauseRe   = regexp.MustCompile(`(?i)^(?:just wanted to let you know(?: that)?|just letting you know(?: that)?|i(?:'ve| have)? gone ahead and|i went ahead and|let me help you|i(?:'ll| will| can) help you)\s+`)
	todayLeadEnPureRe     = regexp.MustCompile(`(?i)^(?:sure(?: thing)?|got it|ok(?:ay)?|roger|noted|understood|sounds good|hi(?: there)?|hello(?: there)?|hey(?: there)?|good (?:morning|afternoon|evening)|heads[\s-]*up|quick heads[\s-]*up|fyi|quick update|status update|quick note|just a heads[\s-]*up|just a quick update|just checked|i just checked|here(?:'s| is) (?:a quick |the )?update|here(?:'s| is) what i found|good news|new (?:item|message|update))\s*[:,!.;—–\-]*$`)

	todayErrRawJSONRe     = regexp.MustCompile(`(?is)(?:"error"\s*:\s*[\{"\[]|\{\s*"(?:error|code|status|message|type)"\s*:|"type"\s*:\s*"[a-z_]*error")`)
	todayErrStackRe       = regexp.MustCompile(`(?m)(?:^panic:\s+|goroutine\s+\d+\s+\[|Traceback \(most recent call last\):|^\s*at\s+[A-Za-z0-9_$.<>]+\s+\([^)]+:\d+:\d+\)|^\s*File "[^"]+", line \d+)`)
	todayErrStructLeadRe  = regexp.MustCompile(`(?i)^\s*(?:[⚠■✖✗]\s*)?(?:api\s+error\b|error(?:\s+from\b|\s*[:：])|fatal\s*[:：]|rpc\s+error\b|grpc\s+error\b|request\s+failed\b|api\s+request\s+failed\b|stream\s+error\b|upstream\s+stream\s+error\b|unexpected\s+status\s+\d{3}\b|http(?:\s+error)?\s+(?:401|403|408|429|500|502|503|504|529)\b|status(?:\s+code)?[\s:=]+(?:401|403|408|429|500|502|503|504|529)\b|(?:401|403|408|429|500|502|503|504|529)\s+(?:unauthorized|forbidden|request\s+timeout|too\s+many|internal\s+server|bad\s+gateway|service\s+unavailable|gateway\s+timeout|overloaded)\b|post\s+"https?://|get\s+"https?://|exceeded\s+retry\s+limit\b|请求失败|调用失败|执行失败|触发限流|额度已?(?:用完|耗尽)|配额(?:不足|已?用完|已?耗尽)|登录已?(?:过期|失效)|认证失败|鉴权失败|连接超时|连接被拒绝|网络(?:异常|不可用))`)
	todayErrBareLeadRe    = regexp.MustCompile(`(?i)^\s*(?:[⚠■✖✗]\s*|\[error\]\s*)?(?:context\s+deadline\s+exceeded|deadline[_\s]+exceeded|connection\s+refused|econnrefused|econnreset|etimedout|enotfound|overloaded_error|rate_limit_error|insufficient[_\s-]+quota|quota[_\s-]+(?:exceeded|exhausted|reached)|resource_exhausted|context[_\s-]+(?:length|window)[_\s-]+exceeded|maximum\s+context\s+length|exceeds?\s+(?:the\s+)?context\s+window|(?:input|prompt)\s+is\s+too\s+long|budget[_\s-]+(?:exhausted|exceeded|reached)|上下文(?:长度)?(?:超限|超出|过长)|(?:额度|配额|预算)(?:已?用完|已?用尽|已?耗尽|不足|超限))`)
	todayErrProseEnRe     = regexp.MustCompile(`(?i)^(?:fixed|resolved|reproduced|investigated|diagnosed|handled|mitigated|added|updated|patched|tested|verified|checked|implemented|prevented|avoided|document(?:ed)?|explained|discussed|supported|supports|supporting|enabled|configured|reviewed|summarized|analyzed|audited|rebuilt|recovered|switched|routed|caught|guarded)\b`)
	todayErrProseZhRe     = regexp.MustCompile(`^(?:已?修复|修复了|已?解决|解决了|已?复现|复现了|已?排查|排查了|已?定位|定位到|已?处理|处理了|已?新增|新增了|已?补充|补充了|已?支持|支持了?|已?实现|实现了|已?完善|完善了|已?优化|优化了|已?验证|验证了|已?测试|测试了|已?总结|总结了|已?复盘|复盘了|已?记录|记录了|已?分析|分析了|已?规避|规避了|已?拦截|拦截了|已?恢复|恢复了|已?完成|完成了|关于|针对)`)
	todayErrBudgetRe      = regexp.MustCompile(`(?i)(?:\bbudget[_\s-]+(?:exhausted|exceeded|reached|limit)\b|\bquota[_\s-]+(?:exceeded|exhausted|reached|limit)\b|\binsufficient[_\s-]+quota\b|\bresource_exhausted\b|预算(?:已?用尽|已?耗尽|不足|超限)|配额(?:已?用尽|已?耗尽|不足)|额度(?:已?用完|已?用尽|已?耗尽|不足))`)
	todayErrContextLenRe  = regexp.MustCompile(`(?i)(?:context[_\s-]+(?:length|window)[_\s-]+exceeded|maximum\s+context\s+length|exceeds?\s+(?:the\s+)?context\s+window|(?:input|prompt)\s+is\s+too\s+long|too\s+many\s+tokens|token\s+limit\s+exceeded|上下文(?:长度)?(?:超限|超出|过长))`)
	todayErrOverloadedRe  = regexp.MustCompile(`(?i)(?:\boverloaded(?:_error)?\b|\b529\b|at\s+capacity|server\s+is\s+busy|too\s+busy|(?:模型|服务)(?:暂时)?(?:过载|繁忙))`)
	todayErrRateLimitRe   = regexp.MustCompile(`(?i)(?:\b429\b|rate[_\s-]*limit(?:ed|_error|exceeded|\s+exceeded|\s+reached)?\b|\b(?:rpm|tpm)[_\s-]*exceeded\b|too\s+many\s+(?:active\s+)?requests|retry[- ]after|throttl(?:ed|ing)|请求(?:过于频繁|频率过高)|触发限流|限流)`)
	todayErrAuthRe        = regexp.MustCompile(`(?i)(?:\b401\b|\b403\b|\bunauthori[sz]ed\b|\bunauthenticated\b|\bforbidden\b|\bpermission[_\s-]+denied\b|invalid[_\s-]+api[_\s-]*key|missing[_\s-]+api[_\s-]*key|no\s+api\s+key|authentication\s+(?:failed|required|error|timed?\s*out)|auth[_\s-]+unavailable|token\s+(?:has\s+)?expired|credentials?\s+(?:have\s+|has\s+)?expired|not\s+(?:logged|signed)\s+in|please\s+(?:sign|log)\s+in|login\s+(?:expired|failed|required|timed?\s*out)|未登录|登录(?:已?过期|已?失效|超时)|请重新登录|认证失败|鉴权失败|权限不足|无权限|凭据(?:失效|过期)|api\s*key\s*(?:无效|失效|错误))`)
	todayErrTimeoutRe     = regexp.MustCompile(`(?i)(?:context\s+deadline\s+exceeded|\bdeadline[_\s]+exceeded\b|i/o\s+timeout|tls\s+handshake\s+timeout|gateway[_\s-]+timeout|\b504\b|\b408\b|\betimedout\b|(?:request|connect(?:ion)?|upstream|read|write|command|rpc)\s+timed?\s*out|\brequest\s+timeout\b|\btimed?\s*out\b|(?:请求|响应|连接|执行|等待)超时)`)
	todayErrServerRe      = regexp.MustCompile(`(?i)(?:\b(?:500|502|503)\b|internal\s+server\s+error|bad\s+gateway|service[_\s-]+unavailable|upstream\s+stream\s+error|server[_\s-]+error|temporarily\s+unavailable|服务不可用|网关错误|上游服务异常)`)
	todayErrModelRe       = regexp.MustCompile(`(?i)(?:invalid\s+model|unsupported\s+model|unknown\s+model|model\s+not\s+found|no\s+models?\s+(?:available|configured)|no\s+provider\s+is\s+configured|has\s+no\s+llm\s+config|模型不可用|不支持该模型)`)
	todayErrGenericTechRe = regexp.MustCompile(`(?i)(?:exit\s+status\s+\d+|\berrno\b|\bexception\b|\btraceback\b|\bpanic:|\bgoroutine\b|\brpc\s+error\b|\bapi\s+error\b|\bfatal\s*:|\berror\s*:\s|\bhttp\s+\d{3}\b|status(?:\s+code)?[\s:=]+\d{3})`)
)

func (s *Server) superToday(w http.ResponseWriter, r *http.Request) {
	if s == nil || s.sup == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "super unavailable"})
		return
	}
	now := s.sup.now()
	loc := now.Location()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	todayStr := todayStart.Format("2006-01-02")

	rawDate := strings.TrimSpace(r.URL.Query().Get("date"))
	targetStart := todayStart
	targetStr := todayStr
	if rawDate != "" {
		parsed, err := time.ParseInLocation("2006-01-02", rawDate, loc)
		if err != nil || parsed.Format("2006-01-02") != rawDate {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "date must be YYYY-MM-DD"})
			return
		}
		targetStart = time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 0, 0, 0, 0, loc)
		targetStr = rawDate
	}

	view := s.buildTodayView(r.Context(), now, todayStart, targetStart, targetStr)
	writeJSONETag(w, r, view)
}

func (s *Server) buildTodayView(ctx context.Context, now, todayStart, dayStart time.Time, dateStr string) todayView {
	sp := s.sup
	loc := dayStart.Location()
	dayEnd := dayStart.AddDate(0, 0, 1)
	isToday := dayStart.Equal(todayStart)
	prevDate := dayStart.AddDate(0, 0, -1).Format("2006-01-02")
	nextDate := ""
	if dayStart.Before(todayStart) {
		nextDate = dayEnd.Format("2006-01-02")
	}

	sp.mu.Lock()
	if sp.st == nil {
		sp.mu.Unlock()
		return todayView{
			Date:            dateStr,
			IsToday:         isToday,
			PrevDate:        prevDate,
			NextDate:        nextDate,
			Recent:          []todayTopicItem{},
			Done:            []todayTopicItem{},
			RemainingTimers: []todayTimerItem{},
			Quiet:           []todayQuietItem{},
		}
	}
	st, cached := sp.snapshotMessagesLocked()
	closedTopics := normalizeClosedTopics(sp.st.ClosedTopics)
	topicMeta := normalizeTopicMeta(sp.st.TopicMeta)
	readFloor := effectiveTopicReadFloor(sp.st)
	hasReadState := readFloor > 0 || idNum(sp.st.LastReadEntryID) > 0
	readCursors := cloneStringMap(sp.st.TopicReadCursors)
	workers := make([]*Worker, 0, len(sp.st.Workers))
	for _, wk := range sp.st.Workers {
		if wk != nil {
			workers = append(workers, cloneWorker(wk))
		}
	}
	timers := make([]*Timer, 0, len(sp.st.Timers))
	allTimers := make([]*Timer, 0, len(sp.st.Timers))
	for _, tm := range sp.st.Timers {
		if tm == nil || strings.TrimSpace(tm.For) != "" {
			continue
		}
		if tmThread := strings.TrimSpace(tm.Thread); tmThread != "" && normalizeThreadID(tmThread) != mainThread {
			continue
		}
		cp := &Timer{
			ID:      tm.ID,
			Spec:    tm.Spec,
			Text:    tm.Text,
			For:     tm.For,
			Thread:  tm.Thread,
			NextRun: tm.NextRun,
			Target:  tm.Target,
			Topic:   tm.Topic,
			Owner:   tm.Owner,
			Enabled: tm.Enabled,
			Runs:    cloneTimerRuns(tm.Runs),
		}
		allTimers = append(allTimers, cp)
		if tm.Enabled && !tm.NextRun.IsZero() {
			timers = append(timers, cp)
		}
	}
	builtinTimers := make(map[string]*Timer, len(sp.st.BuiltinTimers))
	for kind, tm := range sp.st.BuiltinTimers {
		if tm == nil {
			continue
		}
		cp := &Timer{
			ID:          tm.ID,
			Builtin:     true,
			Kind:        firstNonEmpty(tm.Kind, kind),
			Text:        tm.Text,
			Spec:        tm.Spec,
			Enabled:     tm.Enabled,
			LastDate:    tm.LastDate,
			LastOutcome: tm.LastOutcome,
			Runs:        cloneTimerRuns(tm.Runs),
		}
		if tm.LastRun != nil {
			lr := *tm.LastRun
			cp.LastRun = &lr
		}
		builtinTimers[kind] = cp
	}
	var activeRouterErr *RouterErrorView
	if sp.routerErr != nil {
		cp := *sp.routerErr
		activeRouterErr = &cp
	}
	rdb := sp.readDB()
	sp.mu.Unlock()

	h := indexHistory(st, cached)

	// Collect all entries on [dayStart, dayEnd): read-only SQLite WAL + in-memory entries.
	dayByID := make(map[string]*Entry, 64)
	addDayEntry := func(e *Entry) {
		if e == nil || e.ID == "" || e.At.IsZero() || !entryInThread(e, mainThread) {
			return
		}
		atLocal := e.At.In(loc)
		if atLocal.Before(dayStart) || !atLocal.Before(dayEnd) {
			return
		}
		if _, dup := dayByID[e.ID]; dup {
			return
		}
		dayByID[e.ID] = e
		if _, known := h.entries[e.ID]; !known {
			h.entries[e.ID] = e
		}
	}
	if rdb != nil {
		_ = loadEntryRows(rdb, `SELECT data, source_label, source_url, source_handoff FROM entries WHERE at >= ? AND at < ? ORDER BY n`, addDayEntry, dayStart.Unix(), dayEnd.Unix())
	}
	for _, e := range st.Entries {
		addDayEntry(e)
	}

	dayEntries := make([]*Entry, 0, len(dayByID))
	for _, e := range dayByID {
		dayEntries = append(dayEntries, e)
	}
	sort.Slice(dayEntries, func(i, j int) bool {
		if !dayEntries[i].At.Equal(dayEntries[j].At) {
			return dayEntries[i].At.Before(dayEntries[j].At)
		}
		return idNum(dayEntries[i].ID) < idNum(dayEntries[j].ID)
	})

	// Collect ancestor / closed / worker origin links so topic attribution and root IDs
	// work accurately even for conversations that started days earlier.
	var linkRoots []string
	linkRoots = append(linkRoots, pendingHistoryRoots(st)...)
	for _, e := range dayEntries {
		if e.Re != nil && e.Re.Entry != "" {
			linkRoots = append(linkRoots, e.Re.Entry)
		}
		if e.Re != nil && e.Re.Worker != "" {
			if w := st.Workers[e.Re.Worker]; w != nil && w.OriginEntry != "" {
				linkRoots = append(linkRoots, w.OriginEntry)
			}
		}
		if e.Role == "event" && isWorkerEntryRef(e.Ref) {
			if w := st.Workers[e.Ref]; w != nil && w.OriginEntry != "" {
				linkRoots = append(linkRoots, w.OriginEntry)
			}
		}
	}
	for tk, closedID := range closedTopics {
		if closedID != "" {
			if m, ok := topicMeta[tk]; ok && !m.ClosedAt.IsZero() {
				ca := m.ClosedAt.In(loc)
				if !ca.Before(dayStart) && ca.Before(dayEnd) {
					linkRoots = append(linkRoots, closedID)
				}
			}
		}
	}
	for _, wk := range workers {
		if wk != nil && strings.TrimSpace(wk.OriginEntry) != "" {
			linkRoots = append(linkRoots, strings.TrimSpace(wk.OriginEntry))
		}
	}
	_ = h.loadEntryLinks(ctx, rdb, st, linkRoots)
	hr := h.reader(st.Workers)

	// Open pending items & active workers (live signals for today).
	pendingItems, _ := pendingForThread(st, mainThread, now, pendingMaxAge, hr.entry)
	pendingByTopic := map[string]bool{}
	pendingByRoot := map[string]bool{}
	for _, p := range pendingItems {
		if tk := normalizeTopicKey(p.Topic); tk != "" {
			pendingByTopic[tk] = true
		}
		if pe := hr.entry(p.ID); pe != nil {
			if tk := normalizeTopicKey(hr.topic(pe)); tk != "" {
				pendingByTopic[tk] = true
			}
			if root := resolveTodayEntryRoot(pe, hr.entry); root != "" {
				pendingByRoot[root] = true
			}
		}
	}

	activeWorkersByTopic := map[string]bool{}
	blockedWorkersByTopic := map[string]bool{}
	blockedWorkerErrByTopic := map[string]string{}
	blockedWorkerErrAtByTopic := map[string]time.Time{}
	activeWorkerCount := 0
	for _, wk := range workers {
		if wk == nil || isNotebookInactiveWorker(wk) {
			continue
		}
		activeWorkerCount++
		tp := cleanTopic(wk.Topic)
		if tp == "" && strings.TrimSpace(wk.OriginEntry) != "" {
			if orig := hr.entry(strings.TrimSpace(wk.OriginEntry)); orig != nil {
				tp = hr.topic(orig)
			}
		}
		if tk := normalizeTopicKey(tp); tk != "" {
			activeWorkersByTopic[tk] = true
			if wk.Status == "blocked" || wk.Status == "error" || wk.Status == "failed" {
				blockedWorkersByTopic[tk] = true
				if errText := strings.TrimSpace(wk.LastError); errText != "" {
					wkAt := wk.ReportAt
					if wkAt.IsZero() {
						wkAt = wk.CreatedAt
					}
					if prevAt, ok := blockedWorkerErrAtByTopic[tk]; !ok || !wkAt.Before(prevAt) {
						blockedWorkerErrByTopic[tk] = errText
						blockedWorkerErrAtByTopic[tk] = wkAt
					}
				}
			}
		}
	}

	// Build max known entry num per topic key (across loaded state) so we can verify
	// whether a closed_topics watermark is still closed (not auto-reopened by newer chat).
	maxChatEntryByTopic := map[string]int64{}
	knownRootByTopic := map[string]string{}
	knownTitleByTopic := map[string]string{}
	recordTopicEntry := func(e *Entry) {
		if e == nil || e.ID == "" || !entryInThread(e, mainThread) {
			return
		}
		tp := hr.topic(e)
		if tp == "" {
			if e.Role == "user" || e.Role == "collie" {
				if root := resolveTodayEntryRoot(e, hr.entry); root != "" {
					if rk := cleanClosedTopicKey(root); rk != "" {
						if n := idNum(e.ID); n > maxChatEntryByTopic[rk] {
							maxChatEntryByTopic[rk] = n
						}
					}
				}
			}
			return
		}
		tk := normalizeTopicKey(tp)
		if tk == "" {
			return
		}
		if knownTitleByTopic[tk] == "" {
			knownTitleByTopic[tk] = tp
		}
		if r := knownRootByTopic[tk]; r == "" || idNum(e.ID) < idNum(r) {
			knownRootByTopic[tk] = e.ID
		}
		if e.Role == "user" || e.Role == "collie" {
			if n := idNum(e.ID); n > maxChatEntryByTopic[tk] {
				maxChatEntryByTopic[tk] = n
			}
		}
	}
	for _, e := range st.Entries {
		recordTopicEntry(e)
	}
	for _, e := range dayEntries {
		recordTopicEntry(e)
	}

	isTopicStillClosed := func(tk string) bool {
		if tk == "" {
			return false
		}
		archivedID, ok := closedTopics[tk]
		if !ok {
			return false
		}
		if isToday && activeWorkersByTopic[tk] {
			return false
		}
		if archivedID != "" && maxChatEntryByTopic[tk] > idNum(archivedID) {
			return false
		}
		return true
	}

	type todayBucket struct {
		key                 string
		topic               string
		topicKey            string
		rootID              string
		latestID            string
		latestAt            time.Time
		latestChatID        string
		latestChatRole      string
		latestChatAt        time.Time
		latestChatSilentAck bool
		entries             []*Entry
		hasCollieReply      bool
		hasUserMsg          bool
		closedExplicit      bool
		closedAt            time.Time
	}

	buckets := map[string]*todayBucket{}
	bucketOrder := make([]string, 0, 16)
	getBucket := func(key, topic, topicKey, rootID string) *todayBucket {
		b, ok := buckets[key]
		if !ok {
			b = &todayBucket{key: key, topic: topic, topicKey: topicKey, rootID: rootID}
			buckets[key] = b
			bucketOrder = append(bucketOrder, key)
			return b
		}
		if b.topic == "" && topic != "" {
			b.topic = topic
		}
		if rootID != "" && (b.rootID == "" || idNum(rootID) < idNum(b.rootID)) {
			b.rootID = rootID
		}
		return b
	}

	for _, e := range dayEntries {
		if e.Role != "user" && e.Role != "collie" && !(e.Role == "event" && (e.Tone == "done" || e.Tone == "error" || e.Tone == "blocked" || len(e.Files) > 0)) {
			continue
		}
		tp := hr.topic(e)
		tk := normalizeTopicKey(tp)
		chainRoot := resolveTodayEntryRoot(e, hr.entry)
		if chainRoot == "" {
			chainRoot = e.ID
		}
		var bKey, rootID string
		if tk != "" {
			bKey = "t:" + tk
			rootID = knownRootByTopic[tk]
			if rootID == "" {
				rootID = chainRoot
			}
		} else {
			bKey = "r:" + chainRoot
			rootID = chainRoot
		}
		b := getBucket(bKey, tp, tk, rootID)
		b.entries = append(b.entries, e)
		if e.Role == "collie" {
			b.hasCollieReply = true
		} else if e.Role == "user" {
			b.hasUserMsg = true
		}
		if b.latestAt.IsZero() || e.At.After(b.latestAt) || (e.At.Equal(b.latestAt) && idNum(e.ID) > idNum(b.latestID)) {
			b.latestAt = e.At
			b.latestID = e.ID
		}
		if (e.Role == "user" || e.Role == "collie") && idNum(e.ID) > idNum(b.latestChatID) {
			b.latestChatID = e.ID
			b.latestChatRole = e.Role
			b.latestChatAt = e.At
			b.latestChatSilentAck = e.SilentAck
		}
	}

	// Include topics explicitly closed on target day even if their last message was earlier.
	for tk, closedID := range closedTopics {
		if !isTopicStillClosed(tk) {
			continue
		}
		meta, hasMeta := topicMeta[tk]
		if !hasMeta || meta.ClosedAt.IsZero() {
			continue
		}
		caLocal := meta.ClosedAt.In(loc)
		if caLocal.Before(dayStart) || !caLocal.Before(dayEnd) {
			continue
		}
		bKey := "t:" + tk
		if existing, ok := buckets[bKey]; ok {
			existing.closedExplicit = true
			existing.closedAt = meta.ClosedAt
			continue
		}
		if isDigitsRef(tk, 'e') {
			bKey = "r:" + tk
			if existing, ok := buckets[bKey]; ok {
				existing.closedExplicit = true
				existing.closedAt = meta.ClosedAt
				continue
			}
		}
		refEntry := hr.entry(closedID)
		displayTopic := knownTitleByTopic[tk]
		if displayTopic == "" && refEntry != nil {
			displayTopic = hr.topic(refEntry)
		}
		if displayTopic == "" && !isDigitsRef(tk, 'e') {
			displayTopic = tk
		}
		rootID := knownRootByTopic[tk]
		if rootID == "" && refEntry != nil {
			rootID = resolveTodayEntryRoot(refEntry, hr.entry)
		}
		if rootID == "" {
			rootID = closedID
		}
		if rootID == "" && isDigitsRef(tk, 'e') {
			rootID = tk
		}
		b := getBucket(bKey, displayTopic, tk, rootID)
		b.closedExplicit = true
		b.closedAt = meta.ClosedAt
		b.latestID = firstNonEmpty(closedID, rootID)
		b.latestAt = meta.ClosedAt
		if refEntry != nil {
			b.entries = append(b.entries, refEntry)
		}
	}

	// Load cold SQLite entries for any legacy closed topics (no ClosedAt) present
	// in today's buckets so we can check whether their closedID belongs to this day.
	var legacyClosedIDs []string
	for _, bKey := range bucketOrder {
		b := buckets[bKey]
		if b == nil || b.closedExplicit {
			continue
		}
		checkKey := b.topicKey
		if checkKey == "" {
			checkKey = cleanClosedTopicKey(b.rootID)
		}
		closedID, ok := closedTopics[checkKey]
		if !ok || closedID == "" {
			continue
		}
		if m, hasM := topicMeta[checkKey]; hasM && !m.ClosedAt.IsZero() {
			continue
		}
		if hr.entry(closedID) == nil {
			legacyClosedIDs = append(legacyClosedIDs, closedID)
		}
	}
	if len(legacyClosedIDs) > 0 {
		_ = h.loadEntryLinks(ctx, rdb, st, legacyClosedIDs)
	}

	recent := make([]todayTopicItem, 0, len(bucketOrder))
	done := make([]todayTopicItem, 0, len(bucketOrder))
	quietFromEvents := make([]todayQuietItem, 0)
	totalArtifacts := 0

	for _, bKey := range bucketOrder {
		b := buckets[bKey]
		if b == nil {
			continue
		}
		// Skip pure standalone untagged noise (e.g. a lone tiny user message without reply,
		// artifacts, or explicit close/summary).
		if b.topicKey == "" && !b.hasCollieReply && !b.closedExplicit {
			hasFiles := false
			for _, e := range b.entries {
				if len(e.Files) > 0 {
					hasFiles = true
					break
				}
			}
			if !hasFiles && len(b.entries) <= 1 {
				if len(b.entries) == 0 || isTodayShortReceipt(b.entries[0].Text) {
					continue
				}
			}
		}

		// Collect that day's deliverable artifacts for this topic.
		artCol := newArtifactCollector()
		for i := len(b.entries) - 1; i >= 0; i-- {
			e := b.entries[i]
			if e == nil || e.At.IsZero() {
				continue
			}
			atLocal := e.At.In(loc)
			if atLocal.Before(dayStart) || !atLocal.Before(dayEnd) {
				continue
			}
			if e.Role != "collie" && !(e.Role == "event" && e.Tone == "done") && len(e.Files) == 0 {
				continue
			}
			artCol.collectEntry(s, e, b.topic, b.rootID, true)
		}
		rawArtifacts := artCol.finish(maxTodayArtifactsPerTopic, true)
		artifacts := make([]todayArtifactItem, 0, len(rawArtifacts))
		for _, a := range rawArtifacts {
			artifacts = append(artifacts, todayArtifactItem{
				Kind:    a.Kind,
				Path:    a.Path,
				URL:     a.URL,
				Name:    a.Name,
				Title:   a.Title,
				Ext:     a.Ext,
				EntryID: a.EntryID,
				At:      a.At,
			})
		}

		// Resolve explicit summary vs high-SNR fallback summary (with pleasantry
		// purification via todayGist and human-friendly error mapping).
		metaKey := b.topicKey
		if metaKey == "" {
			metaKey = cleanTopicMetaKey(b.rootID)
		}
		meta, hasMeta := topicMeta[metaKey]
		hasPending := (b.topicKey != "" && pendingByTopic[b.topicKey]) || (b.rootID != "" && pendingByRoot[b.rootID])
		hasActiveWorker := b.topicKey != "" && activeWorkersByTopic[b.topicKey]
		hasBlockedWorker := b.topicKey != "" && blockedWorkersByTopic[b.topicKey]
		blockedWorkerErr := ""
		if isToday && hasBlockedWorker && b.topicKey != "" {
			blockedWorkerErr = blockedWorkerErrByTopic[b.topicKey]
		}

		summary := ""
		summarySource := ""
		errorKind := ""
		if hasMeta && meta.Summary != "" {
			// Use explicit summary if it belongs to this day or an earlier/unset timestamp
			// (avoid leaking a future day's summary onto yesterday's historical view).
			if meta.UpdatedAt.IsZero() || meta.UpdatedAt.In(loc).Before(dayEnd) {
				if ek, friendly := todayFriendlyErrorStrict(meta.Summary); ek != "" {
					summary = friendly
					errorKind = ek
					summarySource = "error"
				} else {
					summary = cleanTodayExplicitSummary(meta.Summary)
					summarySource = "explicit"
				}
			}
		}
		if summary == "" && blockedWorkerErr != "" {
			if ek, friendly := todayFriendlyError(blockedWorkerErr); ek != "" {
				summary = friendly
				errorKind = ek
				summarySource = "error"
			}
		}
		if summary == "" {
			ek, fb := extractTodayFallbackSummaryWithError(b.entries)
			if fb != "" {
				summary = fb
				errorKind = ek
				if ek != "" {
					summarySource = "error"
				} else {
					summarySource = "fallback"
				}
			}
		}

		// Determine title.
		title := b.topic
		if title == "" {
			title = deriveTodayUntitledTopicTitle(b.entries, hr.entry, b.rootID)
		}
		if title == "" {
			title = b.rootID
		}
		if summary == "" {
			summary = title
			summarySource = "fallback"
		}

		// Closed check.
		closed := b.closedExplicit
		if !closed {
			checkKey := b.topicKey
			if checkKey == "" {
				checkKey = cleanClosedTopicKey(b.rootID)
			}
			if isTopicStillClosed(checkKey) {
				if hasMeta && !meta.ClosedAt.IsZero() {
					ca := meta.ClosedAt.In(loc)
					closed = !ca.Before(dayStart) && ca.Before(dayEnd)
				} else if closedID := closedTopics[checkKey]; closedID != "" {
					// Legacy closed topic without ClosedAt: verify closedID's timestamp belongs to this day.
					if ce := hr.entry(closedID); ce != nil && !ce.At.IsZero() {
						ca := ce.At.In(loc)
						closed = !ca.Before(dayStart) && ca.Before(dayEnd)
					}
				}
			}
		}

		// Unread check aligned with projectTopicsWithBusy (super_topics.go:2825,2896):
		// requires latest chat entry from collie (non-silent-ack), established read state,
		// within read cursor max age, and newer than effective read cursor/floor.
		unread := false
		if isToday && !closed && hasReadState && b.latestChatRole == "collie" && !b.latestChatSilentAck && b.latestChatID != "" {
			inReadAge := b.latestChatAt.IsZero() || now.IsZero() || now.Sub(b.latestChatAt) <= topicReadCursorMaxAge
			cursorN := max(readFloor, lookupTopicReadCursorNum(readCursors, b.topic, b.rootID))
			unread = inReadAge && idNum(b.latestChatID) > cursorN
		}

		displayAt := b.latestAt
		if closed && !b.closedAt.IsZero() && b.closedAt.After(displayAt) {
			displayAt = b.closedAt
		}
		timeStr := ""
		if !displayAt.IsZero() {
			timeStr = displayAt.In(loc).Format("15:04")
		}

		// Resolve recovered standalone router CLI auth error events (emitted as
		// untagged `event` entries with Ref==routerName, Tone=="error", errorKind=="auth"):
		// once Collie subsequently replies normally, completes a session handoff,
		// or switches to a different engine (and no live auth error remains for
		// the same engine today), the earlier notice is no longer pending.
		routerErrRecovered := false
		quietReasonKind := ""
		if errorKind == "auth" && b.topic == "" && !b.hasUserMsg && !b.hasCollieReply && len(b.entries) > 0 {
			allRouterErr := true
			for _, e := range b.entries {
				if e == nil || e.Role != "event" || e.Ref != routerName || e.Tone != "error" {
					allRouterErr = false
					break
				}
			}
			if allRouterErr && isStandaloneRouterErrorRecovered(b.entries[len(b.entries)-1], dayEntries, isToday, activeRouterErr) {
				routerErrRecovered = true
				errorKind = ""
				summary = ""
				summarySource = ""
				quietReasonKind = "recovered"
			}
		}

		itemRootID := b.rootID
		if !b.hasUserMsg && !b.hasCollieReply && b.topic == "" {
			itemRootID = ""
		}
		item := todayTopicItem{
			Topic:         b.topic,
			Title:         title,
			RootID:        itemRootID,
			LatestID:      firstNonEmpty(b.latestID, b.rootID),
			LatestAt:      displayAt,
			Time:          timeStr,
			Summary:       summary,
			SummarySource: summarySource,
			ErrorKind:     errorKind,
			Unread:        unread,
			Closed:        closed,
			Artifacts:     artifacts,
		}

		// Classify into done vs recent vs quiet (mutually exclusive — zero duplicate rows).
		hasArtifacts := len(artifacts) > 0
		liveBlocking := isToday && (hasPending || hasActiveWorker || hasBlockedWorker || errorKind != "")
		hasEventAlert := false
		if !routerErrRecovered {
			for _, e := range b.entries {
				if e != nil && (e.Tone == "error" || e.Tone == "blocked") {
					hasEventAlert = true
					break
				}
			}
		}
		isPureUntaggedEvent := b.topic == "" && itemRootID == ""
		if isPureUntaggedEvent && !closed && !hasArtifacts && !hasPending && !hasActiveWorker && !hasBlockedWorker && !hasEventAlert && errorKind == "" {
			reason := ""
			if quietReasonKind == "" && summary != "" && summary != title {
				reason = summary
			}
			quietFromEvents = append(quietFromEvents, todayQuietItem{
				ID:         firstNonEmpty(b.latestID, b.rootID),
				Kind:       "event",
				Title:      title,
				Time:       timeStr,
				FiredAt:    displayAt,
				Status:     "silent",
				ReasonKind: quietReasonKind,
				Reason:     reason,
			})
			continue
		}
		if closed {
			item.Status = "done"
			item.DoneReason = "closed"
			totalArtifacts += len(artifacts)
			done = append(done, item)
		} else if hasArtifacts && !liveBlocking {
			item.Status = "done"
			item.DoneReason = "artifact"
			totalArtifacts += len(artifacts)
			done = append(done, item)
		} else {
			switch {
			case isToday && (hasPending || hasBlockedWorker || errorKind != ""):
				item.Status = "attn"
			case isToday && hasActiveWorker:
				item.Status = "running"
			case unread:
				item.Status = "unread"
			default:
				item.Status = "active"
			}
			// Keep recent rows crisp (artifacts surface on done deliverables).
			item.Artifacts = nil
			recent = append(recent, item)
		}
	}

	sortTodayItems := func(list []todayTopicItem) {
		sort.SliceStable(list, func(i, j int) bool {
			if !list[i].LatestAt.Equal(list[j].LatestAt) {
				return list[i].LatestAt.After(list[j].LatestAt)
			}
			return idNum(list[i].LatestID) > idNum(list[j].LatestID)
		})
	}
	sortTodayItems(recent)
	sortTodayItems(done)

	// Remaining un-fired timers for today only (sorted by NextRun ASC).
	remainingTimers := make([]todayTimerItem, 0, 8)
	if isToday {
		for _, tm := range sortedTimers(timers) {
			if tm == nil || !tm.Enabled || tm.NextRun.IsZero() {
				continue
			}
			nextLocal := tm.NextRun.In(loc)
			if nextLocal.Before(now) || !nextLocal.Before(dayEnd) {
				continue
			}
			tmTopic := cleanTopic(tm.Topic)
			tmRoot := ""
			if tk := normalizeTopicKey(tmTopic); tk != "" {
				tmRoot = knownRootByTopic[tk]
			}
			title := clipRunes(stripMarkdownInline(oneLine(tm.Text)), 80)
			if title == "" {
				title = tmTopic
			}
			remainingTimers = append(remainingTimers, todayTimerItem{
				ID:      tm.ID,
				Time:    nextLocal.Format("15:04"),
				NextRun: tm.NextRun,
				Title:   title,
				Spec:    tm.Spec,
				Topic:   tmTopic,
				RootID:  tmRoot,
			})
		}
	}

	quiet := collectTodayQuietRuns(allTimers, builtinTimers, dayStart, dayEnd, dateStr, loc)
	if len(quietFromEvents) > 0 {
		quiet = append(quiet, quietFromEvents...)
		sort.SliceStable(quiet, func(i, j int) bool {
			if !quiet[i].FiredAt.Equal(quiet[j].FiredAt) {
				return quiet[i].FiredAt.After(quiet[j].FiredAt)
			}
			return quiet[i].ID < quiet[j].ID
		})
	}

	openPendingCount := 0
	if isToday {
		openPendingCount = len(pendingItems)
	} else {
		activeWorkerCount = 0
	}
	hasActionableRecent := false
	for _, it := range recent {
		if it.Unread || it.Status == "unread" || it.Status == "attn" || it.Status == "running" {
			hasActionableRecent = true
			break
		}
	}
	wrappedUp := isToday && len(done) > 0 && openPendingCount == 0 && activeWorkerCount == 0 && len(remainingTimers) == 0 && !hasActionableRecent

	return todayView{
		Date:            dateStr,
		IsToday:         isToday,
		PrevDate:        prevDate,
		NextDate:        nextDate,
		Recent:          recent,
		Done:            done,
		RemainingTimers: remainingTimers,
		Quiet:           quiet,
		Stats: todayStats{
			RecentCount:         len(recent),
			DoneCount:           len(done),
			ArtifactCount:       totalArtifacts,
			RemainingTimerCount: len(remainingTimers),
			QuietCount:          len(quiet),
			OpenPendingCount:    openPendingCount,
			ActiveWorkerCount:   activeWorkerCount,
			WrappedUp:           wrappedUp,
		},
	}
}

var (
	todayCLIAuthNoticeBinRe = regexp.MustCompile(`(?i)CLI[（(]([^）)\s]+)[）)]`)
	todayRouterWakeKindRe   = regexp.MustCompile(`^Collie\s+已唤醒[（(]([^）)\s]+)[）)]`)
)

func parseCLIAuthNoticeBin(text string) string {
	m := todayCLIAuthNoticeBinRe.FindStringSubmatch(strings.TrimSpace(text))
	if len(m) < 2 {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(m[1]))
}

func parseRouterWakeKind(text string) string {
	m := todayRouterWakeKindRe.FindStringSubmatch(strings.TrimSpace(text))
	if len(m) < 2 {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(m[1]))
}

func canonicalRouterAuthEngine(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		return ""
	}
	if c, ok := kinds[s]; ok && c != "" {
		s = c
	}
	if specBin := strings.ToLower(strings.TrimSpace(cliAuthSpecFor(s).Bin)); specBin != "" {
		if c, ok := kinds[specBin]; ok && c != "" {
			return c
		}
		return specBin
	}
	return s
}

func isSameRouterAuthEngine(errText, wakeKind string) bool {
	errBin := parseCLIAuthNoticeBin(errText)
	wk := strings.ToLower(strings.TrimSpace(wakeKind))
	if errBin == "" || wk == "" {
		return false
	}
	if errBin == wk {
		return true
	}
	return canonicalRouterAuthEngine(errBin) == canonicalRouterAuthEngine(wk)
}

func isNormalCollieRecoveryReply(e *Entry) bool {
	if e == nil || e.Role != "collie" {
		return false
	}
	if e.Tone == "error" || e.Tone == "quota-switch" || e.Tone == "peer-note" || len(e.SwitchOptions) > 0 {
		return false
	}
	if ek, _ := todayFriendlyErrorStrict(e.Text); ek != "" {
		return false
	}
	return true
}

func todayEntryAfter(later, earlier *Entry) bool {
	if later == nil || earlier == nil || later.ID == earlier.ID {
		return false
	}
	if !later.At.Equal(earlier.At) {
		return later.At.After(earlier.At)
	}
	return idNum(later.ID) > idNum(earlier.ID)
}

// isStandaloneRouterErrorRecovered reports whether a standalone router CLI auth
// error event has been superseded by a later recovery signal on the same day in
// chat:main:
//   - a normal non-error Collie reply;
//   - a completed session handoff event (`ref == "h:..."`);
//   - a router wake-up (`Collie 已唤醒（<kind>）`) on a different engine.
//
// When viewing today and a live auth routerErr is still active for the same
// engine (including a deduped repeat error after an earlier normal reply), the
// notice stays in Needs Attention rather than being archived as recovered.
func isStandaloneRouterErrorRecovered(errEntry *Entry, dayEntries []*Entry, isToday bool, activeRouterErr *RouterErrorView) bool {
	if errEntry == nil {
		return false
	}
	errBin := parseCLIAuthNoticeBin(errEntry.Text)
	if errBin == "" {
		return false
	}
	if isToday && activeRouterErr != nil && activeRouterErr.Code == "auth" {
		if strings.TrimSpace(activeRouterErr.Kind) == "" || isSameRouterAuthEngine(errEntry.Text, activeRouterErr.Kind) {
			return false
		}
	}
	for _, later := range dayEntries {
		if !todayEntryAfter(later, errEntry) {
			continue
		}
		if isNormalCollieRecoveryReply(later) {
			return true
		}
		if later.Role == "event" && later.Tone == "info" {
			if strings.HasPrefix(later.Ref, "h:") {
				return true
			}
			if later.Ref == routerName {
				if wakeKind := parseRouterWakeKind(later.Text); wakeKind != "" {
					if !isSameRouterAuthEngine(errEntry.Text, wakeKind) {
						return true
					}
				}
			}
		}
	}
	return false
}

func resolveTodayEntryRoot(e *Entry, lookup func(string) *Entry) string {
	if e == nil {
		return ""
	}
	cur := e
	seen := map[string]bool{cur.ID: true}
	for steps := 0; steps < 64 && cur.Re != nil && cur.Re.Entry != ""; steps++ {
		pid := strings.TrimSpace(cur.Re.Entry)
		if pid == "" || seen[pid] {
			break
		}
		seen[pid] = true
		parent := lookup(pid)
		if parent == nil {
			return pid
		}
		cur = parent
	}
	return cur.ID
}

// collectTodayQuietRuns aggregates genuine zero-output scheduled patrols from
// custom timers (silent check_cmd / zero-reply runs) and official built-in
// timers (silent / skipped routine & dream evaluations) within [dayStart, dayEnd).
func collectTodayQuietRuns(customTimers []*Timer, builtinTimers map[string]*Timer, dayStart, dayEnd time.Time, dateStr string, loc *time.Location) []todayQuietItem {
	out := make([]todayQuietItem, 0, 8)
	runAt := func(r TimerRun) time.Time {
		if !r.FiredAt.IsZero() {
			return r.FiredAt
		}
		if r.EndedAt != nil && !r.EndedAt.IsZero() {
			return *r.EndedAt
		}
		return time.Time{}
	}

	for _, tm := range customTimers {
		if tm == nil || len(tm.Runs) == 0 || strings.TrimSpace(tm.For) != "" {
			continue
		}
		tmTopic := cleanTopic(tm.Topic)
		title := todayGist(tm.Text, 64)
		if title == "" {
			title = tmTopic
		}
		if title == "" {
			title = tm.ID
		}
		for _, r := range tm.Runs {
			// Custom timer "skipped" only occurs when a target worker was stopped/canceled;
			// only "silent" represents a quiet patrol with nothing to report.
			if r.Status != timerRunStatusSilent || strings.TrimSpace(r.EntryID) != "" {
				continue
			}
			if strings.EqualFold(strings.TrimSpace(r.Summary), "linked card closed") {
				continue
			}
			at := runAt(r)
			if at.IsZero() {
				continue
			}
			atLocal := at.In(loc)
			if atLocal.Before(dayStart) || !atLocal.Before(dayEnd) {
				continue
			}
			reasonKind, reason := classifyTodayQuietReason("custom", r.Status, r.Summary)
			out = append(out, todayQuietItem{
				ID:         tm.ID,
				Kind:       "custom",
				Title:      title,
				Time:       atLocal.Format("15:04"),
				FiredAt:    at,
				Status:     r.Status,
				ReasonKind: reasonKind,
				Reason:     reason,
				Topic:      tmTopic,
			})
		}
	}

	for i := range builtinTimerRegistry {
		def := &builtinTimerRegistry[i]
		tm := builtinTimers[def.Kind]
		if tm == nil {
			continue
		}
		matchedRuns := 0
		for _, r := range tm.Runs {
			if (r.Status != timerRunStatusSilent && r.Status != timerRunStatusSkipped) || strings.TrimSpace(r.EntryID) != "" {
				continue
			}
			at := runAt(r)
			if at.IsZero() {
				continue
			}
			atLocal := at.In(loc)
			if atLocal.Before(dayStart) || !atLocal.Before(dayEnd) {
				continue
			}
			matchedRuns++
			reasonKind, reason := classifyTodayQuietReason(def.Kind, r.Status, r.Summary)
			out = append(out, todayQuietItem{
				ID:         builtinTimerID(def.Kind),
				Kind:       def.Kind,
				Title:      def.Label,
				Time:       atLocal.Format("15:04"),
				FiredAt:    at,
				Status:     r.Status,
				ReasonKind: reasonKind,
				Reason:     reason,
			})
		}
		// Legacy migrated builtin row with LastOutcome=="skipped" and no Runs slice.
		if len(tm.Runs) == 0 && matchedRuns == 0 && tm.LastDate == dateStr && tm.LastOutcome == "skipped" && tm.LastRun != nil && !tm.LastRun.IsZero() {
			atLocal := tm.LastRun.In(loc)
			if !atLocal.Before(dayStart) && atLocal.Before(dayEnd) {
				reasonKind, reason := classifyTodayQuietReason(def.Kind, timerRunStatusSkipped, "")
				out = append(out, todayQuietItem{
					ID:         builtinTimerID(def.Kind),
					Kind:       def.Kind,
					Title:      def.Label,
					Time:       atLocal.Format("15:04"),
					FiredAt:    *tm.LastRun,
					Status:     timerRunStatusSkipped,
					ReasonKind: reasonKind,
					Reason:     reason,
				})
			}
		}
	}

	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].FiredAt.Equal(out[j].FiredAt) {
			return out[i].FiredAt.After(out[j].FiredAt)
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func classifyTodayQuietReason(kind, status, rawSummary string) (reasonKind, reason string) {
	sum := strings.TrimSpace(rawSummary)
	low := strings.ToLower(sum)
	if strings.Contains(low, "check_cmd") {
		return "check_cmd", "检查脚本无新增输出"
	}
	if status == timerRunStatusSkipped {
		if kind == routineDream {
			return "dream_skipped", "无需整理"
		}
		return "no_signals", "未检测到需汇报事项"
	}
	if sum != "" {
		if clean := todayGist(sum, 60); clean != "" {
			return "", clean
		}
	}
	return "silent_run", "巡检无异常"
}

func deriveTodayUntitledTopicTitle(entries []*Entry, lookup func(string) *Entry, rootID string) string {
	if rootID != "" {
		if root := lookup(rootID); root != nil {
			if t := todayGist(root.Text, 36); t != "" {
				return t
			}
		}
	}
	for _, e := range entries {
		if e != nil && e.Role == "user" {
			if t := todayGist(e.Text, 36); t != "" {
				return t
			}
		}
	}
	for _, e := range entries {
		if e != nil {
			if t := todayGist(e.Text, 36); t != "" {
				return t
			}
		}
	}
	return ""
}

// extractTodayFallbackSummary selects the latest non-short-receipt Collie reply
// from entries and extracts its purified first sentence without Markdown noise.
func extractTodayFallbackSummary(entries []*Entry) string {
	_, summary := extractTodayFallbackSummaryWithError(entries)
	return summary
}

// extractTodayFallbackSummaryWithError selects the latest substantive outcome
// from entries, applying todayFriendlyError to error/blocked/raw-error entries
// and todayGist to normal prose while skipping pure short receipts.
func extractTodayFallbackSummaryWithError(entries []*Entry) (errorKind string, summary string) {
	// If the newest substantive entry is an error/quota-switch event (with no
	// newer normal Collie reply after it), surface a human-friendly error.
	for i := len(entries) - 1; i >= 0; i-- {
		e := entries[i]
		if e == nil {
			continue
		}
		if e.Role == "collie" {
			if e.Tone == "quota-switch" || e.Tone == "error" {
				if ek, friendly := todayFriendlyError(e.Text); ek != "" {
					return ek, friendly
				}
				return "", todayGist(e.Text, todayFallbackMaxRunes)
			}
			if ek, friendly := todayFriendlyErrorStrict(e.Text); ek != "" {
				return ek, friendly
			}
			// A normal non-receipt Collie reply supersedes any older error event.
			rawFirst := extractFirstSentenceSummary(e.Text, todayFallbackMaxRunes)
			if rawFirst != "" && !isTodayShortReceipt(rawFirst) {
				break
			}
		} else if e.Role == "event" && e.Tone == "error" {
			if ek, friendly := todayFriendlyError(e.Text); ek != "" {
				return ek, friendly
			}
			if g := todayGist(e.Text, todayFallbackMaxRunes); g != "" {
				return "", g
			}
		} else if e.Role == "event" && e.Tone == "blocked" {
			// Only map blocked events that carry an actual underlying error;
			// leave normal waiting-for-approval pings ("wk 等你确认") to Collie's reply.
			if ek, friendly := todayFriendlyErrorStrict(e.Text); ek != "" {
				return ek, friendly
			}
		}
	}

	var shortFallback string
	for i := len(entries) - 1; i >= 0; i-- {
		e := entries[i]
		if e == nil || e.Role != "collie" {
			continue
		}
		if e.Tone == "quota-switch" || e.Tone == "error" {
			if ek, friendly := todayFriendlyError(e.Text); ek != "" {
				return ek, friendly
			}
		}
		if ek, friendly := todayFriendlyErrorStrict(e.Text); ek != "" {
			return ek, friendly
		}
		rawFirst := extractFirstSentenceSummary(e.Text, todayFallbackMaxRunes)
		if rawFirst == "" {
			continue
		}
		if !isTodayShortReceipt(rawFirst) {
			if g := todayGist(e.Text, todayFallbackMaxRunes); g != "" {
				return "", g
			}
			return "", rawFirst
		}
		if shortFallback == "" {
			shortFallback = rawFirst
		}
	}
	if shortFallback != "" {
		return "", shortFallback
	}
	for i := len(entries) - 1; i >= 0; i-- {
		e := entries[i]
		if e == nil || (e.Role != "user" && e.Role != "event") {
			continue
		}
		if e.Role == "event" && e.Tone == "error" {
			if ek, friendly := todayFriendlyError(e.Text); ek != "" {
				return ek, friendly
			}
		} else if ek, friendly := todayFriendlyErrorStrict(e.Text); ek != "" {
			return ek, friendly
		}
		if cand := todayGist(e.Text, todayFallbackMaxRunes); cand != "" {
			return "", cand
		}
	}
	return "", ""
}

// isTodayShortReceipt reports whether cleaned text is a brief acknowledgment
// or dispatch receipt (e.g., "收到", "好的，马上看", "Got it") that should yield
// to an earlier substantive progress reply from the same day.
func isTodayShortReceipt(raw string) bool {
	s := strings.TrimSpace(raw)
	if s == "" {
		return true
	}
	s = strings.TrimRight(s, "。！!.,，、；;~～…· ")
	s = strings.TrimSpace(s)
	if s == "" {
		return true
	}
	n := utf8.RuneCountInString(s)
	if n > 18 {
		return false
	}
	low := strings.ToLower(s)
	exact := map[string]bool{
		"收到": true, "好的": true, "好嘞": true, "好哒": true, "明白": true, "知道了": true,
		"了解": true, "已收到": true, "没问题": true, "可以": true, "行": true, "嗯": true,
		"嗯嗯": true, "马上看": true, "我来看看": true, "正在看": true, "处理中": true, "稍等": true,
		"稍后回复": true, "已开始": true, "已派发": true, "已启动": true, "已安排": true, "在做了": true,
		"正在处理": true, "收到，马上看": true, "收到，我来看看": true, "好的，马上看": true, "好的，我来处理": true,
		"ok": true, "okay": true, "got it": true, "roger": true, "noted": true, "sure": true,
		"will do": true, "on it": true, "working on it": true, "checking": true,
		"looking into it": true, "acknowledged": true, "understood": true,
		"sounds good": true, "copy that": true, "yes": true, "yep": true, "ack": true,
	}
	if exact[low] {
		return true
	}
	receiptTails := map[string]bool{
		"马上看": true, "马上看下": true, "看下": true, "我来看看": true, "来看看": true,
		"正在看": true, "马上处理": true, "我来处理": true, "处理中": true, "正在处理": true,
		"我去查": true, "我去查一下": true, "我查一下": true, "查一下": true, "已开始": true,
		"已派发": true, "已启动": true, "已安排": true, "在做了": true, "稍等": true,
		"稍后回复": true, "马上去看": true, "我去看下": true,
		"on it": true, "checking": true, "checking now": true, "looking into it": true,
		"working on it": true, "will do": true, "will check": true, "started": true,
		"dispatched": true, "in progress": true, "one sec": true, "one moment": true,
	}
	for _, pref := range []string{"收到，", "收到,", "好的，", "好的,", "明白，", "明白,", "了解，", "了解,", "got it,", "ok,", "okay,"} {
		if strings.HasPrefix(low, pref) {
			tail := strings.TrimSpace(strings.TrimPrefix(low, pref))
			if receiptTails[tail] {
				return true
			}
		}
	}
	return false
}

func isASCIIAlnumByte(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9')
}

// stripMarkdownLinksAndImages converts inline Markdown links `[label](dest)`
// and images `![alt](dest)` to their visible text, supporting relative paths
// and balanced parentheses inside destinations (e.g. `Foo_(bar)`).
func stripMarkdownLinksAndImages(s string) string {
	if !strings.Contains(s, "](") {
		return s
	}
	var out strings.Builder
	out.Grow(len(s))
	i := 0
	for i < len(s) {
		isImg := s[i] == '!' && i+1 < len(s) && s[i+1] == '['
		isLink := s[i] == '[' && (i == 0 || !isASCIIAlnumByte(s[i-1]))
		if !isImg && !isLink {
			out.WriteByte(s[i])
			i++
			continue
		}
		labelStart := i + 1
		if isImg {
			labelStart = i + 2
		}
		// Find matching ']' for the label (nesting-safe for brackets inside label).
		bracketDepth := 1
		j := labelStart
		for j < len(s) && bracketDepth > 0 {
			if s[j] == '\\' && j+1 < len(s) {
				j += 2
				continue
			}
			if s[j] == '[' {
				bracketDepth++
			} else if s[j] == ']' {
				bracketDepth--
				if bracketDepth == 0 {
					break
				}
			}
			j++
		}
		if bracketDepth != 0 || j+1 >= len(s) || s[j+1] != '(' {
			out.WriteByte(s[i])
			i++
			continue
		}
		// Find matching ')' for the destination with balanced parentheses.
		parenDepth := 1
		k := j + 2
		for k < len(s) && parenDepth > 0 {
			if s[k] == '\\' && k+1 < len(s) {
				k += 2
				continue
			}
			if s[k] == '(' {
				parenDepth++
			} else if s[k] == ')' {
				parenDepth--
				if parenDepth == 0 {
					break
				}
			}
			k++
		}
		if parenDepth != 0 {
			out.WriteByte(s[i])
			i++
			continue
		}
		label := s[labelStart:j]
		out.WriteString(label)
		i = k + 1
	}
	return out.String()
}

// stripPairedAsteriskItalics removes paired single-asterisk Markdown italic
// delimiters (`*word*`) while preserving globs (`*.go`), math (`2*3`, `a * b`),
// and unmatched asterisks.
func stripPairedAsteriskItalics(s string) string {
	if !strings.ContainsRune(s, '*') {
		return s
	}
	var out strings.Builder
	out.Grow(len(s))
	i := 0
	for i < len(s) {
		if s[i] != '*' {
			out.WriteByte(s[i])
			i++
			continue
		}
		// Reject opening '*' if adjacent to ASCII alnum on the left, followed by
		// space/'*'/EOS, or starting a file-glob extension like `*.go`.
		prevAlnum := i > 0 && isASCIIAlnumByte(s[i-1])
		nextSpaceOrStar := i+1 >= len(s) || s[i+1] == ' ' || s[i+1] == '\t' || s[i+1] == '*'
		nextGlobExt := i+2 < len(s) && s[i+1] == '.' && isASCIIAlnumByte(s[i+2])
		if prevAlnum || nextSpaceOrStar || nextGlobExt {
			out.WriteByte(s[i])
			i++
			continue
		}
		// Search for a valid closing '*'.
		closeIdx := -1
		for j := i + 1; j < len(s); j++ {
			if s[j] != '*' {
				continue
			}
			// Closing '*' must not be preceded by whitespace or '*'.
			if s[j-1] == ' ' || s[j-1] == '\t' || s[j-1] == '*' {
				continue
			}
			// Closing '*' must not be immediately followed by ASCII alnum or a file-glob extension (`.ext`).
			if j+1 < len(s) {
				if isASCIIAlnumByte(s[j+1]) {
					continue
				}
				if s[j+1] == '.' && j+2 < len(s) && isASCIIAlnumByte(s[j+2]) {
					continue
				}
			}
			closeIdx = j
			break
		}
		if closeIdx > i+1 {
			out.WriteString(s[i+1 : closeIdx])
			i = closeIdx + 1
			continue
		}
		out.WriteByte(s[i])
		i++
	}
	return out.String()
}

// stripPairedUnderscoreItalics removes paired `_word_` Markdown emphasis while
// preserving snake_case identifiers (`foo_bar_baz`) and unmatched underscores.
func stripPairedUnderscoreItalics(s string) string {
	if !strings.ContainsRune(s, '_') {
		return s
	}
	var out strings.Builder
	out.Grow(len(s))
	i := 0
	for i < len(s) {
		if s[i] != '_' {
			out.WriteByte(s[i])
			i++
			continue
		}
		prevAlnum := i > 0 && (isASCIIAlnumByte(s[i-1]) || s[i-1] == '_')
		nextBad := i+1 >= len(s) || s[i+1] == ' ' || s[i+1] == '\t' || s[i+1] == '_'
		if prevAlnum || nextBad {
			out.WriteByte(s[i])
			i++
			continue
		}
		closeIdx := -1
		for j := i + 1; j < len(s); j++ {
			if s[j] != '_' {
				continue
			}
			if s[j-1] == ' ' || s[j-1] == '\t' || s[j-1] == '_' {
				continue
			}
			if j+1 < len(s) && (isASCIIAlnumByte(s[j+1]) || s[j+1] == '_') {
				continue
			}
			closeIdx = j
			break
		}
		if closeIdx > i+1 {
			out.WriteString(s[i+1 : closeIdx])
			i = closeIdx + 1
			continue
		}
		out.WriteByte(s[i])
		i++
	}
	return out.String()
}

func cleanTodayInlineMarkdown(line string) string {
	line = todayRichBadgeRe.ReplaceAllString(line, "$1")
	line = todayHighlightRe.ReplaceAllString(line, "$1")
	line = stripMarkdownLinksAndImages(line)
	line = todayRefLinkRe.ReplaceAllString(line, "$1")
	line = todayAutoLinkRe.ReplaceAllString(line, "$1")
	line = todayHTMLBreakRe.ReplaceAllString(line, " ")
	line = todayHTMLTagRe.ReplaceAllString(line, "")
	line = todayEmphStripper.Replace(line)
	line = stripPairedAsteriskItalics(line)
	line = stripPairedUnderscoreItalics(line)
	line = todayMarkdownEscapeRe.ReplaceAllString(line, "$1")
	line = strings.Join(strings.Fields(line), " ")
	line = trimLeadingDecorEmoji(line)
	if strings.HasPrefix(line, "|") && strings.HasSuffix(line, "|") {
		cells := strings.Split(strings.Trim(line, "|"), "|")
		parts := make([]string, 0, len(cells))
		for _, c := range cells {
			if ct := strings.TrimSpace(c); ct != "" {
				parts = append(parts, ct)
			}
		}
		line = strings.Join(parts, " · ")
	}
	return strings.TrimSpace(line)
}

func isTodayPureLeadInLine(line string) bool {
	s := strings.TrimSpace(line)
	if s == "" {
		return true
	}
	return todayLeadZhPureRe.MatchString(s) || todayLeadEnPureRe.MatchString(s)
}

// todayGistWeight measures substantive characters (CJK=2, Latin/digit=1, punct/space=0)
// so pleasantry stripping never wipes out a short reply into a meaningless fragment.
func todayGistWeight(s string) int {
	w := 0
	for _, r := range s {
		switch {
		case (r >= 0x4E00 && r <= 0x9FFF) || (r >= 0x3400 && r <= 0x4DBF) ||
			(r >= 0x3040 && r <= 0x30FF) || (r >= 0xAC00 && r <= 0xD7AF):
			w += 2
		case (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9'):
			w++
		case r > 127 && !strings.ContainsRune("，。！？、；：（）【】《》“”‘’—–…·～", r):
			w++
		}
	}
	return w
}

var todayLowerCLIWords = map[string]bool{
	"go": true, "git": true, "npm": true, "npx": true, "sh": true,
	"bash": true, "curl": true, "ssh": true, "http": true, "https": true,
}

func capitalizeLeadEnglishWord(s string) string {
	if len(s) < 2 || s[0] < 'a' || s[0] > 'z' {
		return s
	}
	end := 0
	for end < len(s) && s[end] != ' ' && s[end] != '\t' {
		end++
	}
	word := s[:end]
	trimmed := strings.TrimRight(word, ".,;:!?")
	if len(trimmed) < 2 || todayLowerCLIWords[trimmed] {
		return s
	}
	for i := 0; i < len(trimmed); i++ {
		if trimmed[i] < 'a' || trimmed[i] > 'z' {
			return s
		}
	}
	return string(s[0]-'a'+'A') + s[1:]
}

// stripTodayLeadIn strips common Chinese and English opening pleasantries or
// conversational lead-ins (e.g. "好的，", "收到，", "有条新的：", "刚查了一下，",
// "我来帮你…", "Heads up:", "Sure,", "Got it,") with a safe fallback guard:
// if the stripped result is empty, too short, or still a pure receipt, it
// returns the original sentence untouched.
func stripTodayLeadIn(raw string) string {
	orig := strings.TrimSpace(raw)
	if orig == "" {
		return ""
	}
	cand := orig
	strippedAny := false
	strippedEn := false
	for pass := 0; pass < 3; pass++ {
		next := cand
		if loc := todayLeadZhDelimRe.FindStringIndex(next); loc != nil && loc[0] == 0 {
			next = strings.TrimSpace(next[loc[1]:])
		} else if loc := todayLeadZhActionRe.FindStringIndex(next); loc != nil && loc[0] == 0 {
			next = strings.TrimSpace(next[loc[1]:])
		} else if loc := todayLeadEnDelimRe.FindStringIndex(next); loc != nil && loc[0] == 0 {
			next = strings.TrimSpace(next[loc[1]:])
			strippedEn = true
		} else if loc := todayLeadEnClauseRe.FindStringIndex(next); loc != nil && loc[0] == 0 {
			next = strings.TrimSpace(next[loc[1]:])
			strippedEn = true
		}
		if next == cand {
			break
		}
		strippedAny = true
		cand = next
	}
	if !strippedAny {
		return orig
	}
	cand = strings.TrimLeft(cand, ",:：，、—–-· ")
	cand = strings.TrimSpace(cand)
	if cand == "" || todayGistWeight(cand) < 5 || isTodayShortReceipt(cand) {
		return orig
	}
	if strippedEn {
		cand = capitalizeLeadEnglishWord(cand)
	}
	return cand
}

// cleanTodayExplicitSummary removes residual Markdown/link shells and opening
// pleasantries from an explicit TopicMeta summary while preserving concise
// multi-clause summaries without cutting at semicolons.
func cleanTodayExplicitSummary(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = todayDetailsBlockRe.ReplaceAllString(s, " ")
	s = todaySVGBlockRe.ReplaceAllString(s, " ")
	s = stripMarkdownFencesForArtifacts(s)
	s = todayStrayFenceRe.ReplaceAllString(s, " ")
	s = strings.ReplaceAll(s, "\n", " ")
	for {
		next := todayQuoteRe.ReplaceAllString(s, "")
		next = todayHeadingRe.ReplaceAllString(next, "")
		next = todayListPrefixRe.ReplaceAllString(next, "")
		next = strings.TrimSpace(next)
		if next == s {
			break
		}
		s = next
	}
	s = cleanTodayInlineMarkdown(s)
	if s == "" {
		return strings.TrimSpace(raw)
	}
	s = stripTodayLeadIn(s)
	return clipRunes(s, topicSummaryMaxRunes)
}

// todayGist deterministically purifies a raw message into a crisp single-line
// gist for the Today view: strips residual Markdown/HTML/link shells, skips
// pure pleasantry lines, removes CN/EN opening pleasantries with an empty/short
// fallback guard, cuts at the first sentence, and bounds length to maxRunes.
func todayGist(raw string, maxRunes int) string {
	chosen := extractTodayCleanedLine(raw, true)
	if chosen == "" {
		return ""
	}
	chosen = stripTodayLeadIn(chosen)
	chosen = firstSentenceCut(chosen)
	if maxRunes > 0 {
		return clipRunes(chosen, maxRunes)
	}
	return chosen
}

// extractFirstSentenceSummary strips Markdown/HTML/code noise and returns a
// single clean first sentence bounded to maxRunes.
func extractFirstSentenceSummary(raw string, maxRunes int) string {
	chosen := extractTodayCleanedLine(raw, false)
	if chosen == "" {
		return ""
	}
	chosen = firstSentenceCut(chosen)
	if maxRunes > 0 {
		return clipRunes(chosen, maxRunes)
	}
	return chosen
}

func extractTodayCleanedLine(raw string, skipPureLeadIn bool) string {
	if strings.TrimSpace(raw) == "" {
		return ""
	}
	text := strings.ReplaceAll(raw, "\r\n", "\n")
	text = todayDetailsBlockRe.ReplaceAllString(text, "\n")
	text = todaySVGBlockRe.ReplaceAllString(text, "\n")
	text = stripMarkdownFencesForArtifacts(text)
	text = todayStrayFenceRe.ReplaceAllString(text, "\n")

	lines := strings.Split(text, "\n")
	var chosen string
	var pendingLabel string
	var leadFallback string
	for _, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if line == "" || todayHRuleRe.MatchString(line) || todayTableSepRe.MatchString(line) {
			continue
		}
		// Strip blockquote / heading / list / step markers.
		isHeading := todayHeadingRe.MatchString(line)
		for {
			next := todayQuoteRe.ReplaceAllString(line, "")
			next = todayHeadingRe.ReplaceAllString(next, "")
			next = todayListPrefixRe.ReplaceAllString(next, "")
			next = strings.TrimSpace(next)
			if next == line {
				break
			}
			line = next
		}
		if line == "" || todayCalloutRe.MatchString(line) {
			continue
		}
		line = cleanTodayInlineMarkdown(line)
		if line == "" {
			continue
		}
		// Skip bare-URL-only lines when better prose follows.
		if strings.HasPrefix(strings.ToLower(line), "http://") || strings.HasPrefix(strings.ToLower(line), "https://") {
			if !strings.Contains(line, " ") {
				continue
			}
		}
		if skipPureLeadIn && pendingLabel == "" && isTodayPureLeadInLine(line) {
			if leadFallback == "" {
				leadFallback = line
			}
			continue
		}
		// If this line is just a short label ending in ":" / "：" or a short Markdown heading,
		// combine with the next substantive line so summaries never stop at a bare heading.
		isColonLabel := (strings.HasSuffix(line, ":") || strings.HasSuffix(line, "：")) && utf8.RuneCountInString(line) <= 18
		isShortHeading := isHeading && utf8.RuneCountInString(line) <= 24 && !strings.HasSuffix(line, "。") && !strings.HasSuffix(line, ".") && !strings.HasSuffix(line, "!") && !strings.HasSuffix(line, "！")
		if (isColonLabel || isShortHeading) && pendingLabel == "" {
			pendingLabel = line
			continue
		}
		if pendingLabel != "" {
			sep := " — "
			if strings.HasSuffix(pendingLabel, ":") || strings.HasSuffix(pendingLabel, "：") {
				sep = " "
			}
			chosen = pendingLabel + sep + line
			pendingLabel = ""
		} else {
			chosen = line
		}
		break
	}
	if chosen == "" {
		chosen = strings.TrimRight(pendingLabel, ":： ")
	}
	if chosen == "" {
		chosen = leadFallback
	}
	return strings.TrimSpace(chosen)
}

var todayFriendlyErrorZh = map[string]string{
	"rate_limit":     "请求过于频繁，稍后会自动重试",
	"quota":          "模型额度已用完，需要切换引擎或补充配额",
	"auth":           "登录或 API 凭据已失效，需要重新认证",
	"timeout":        "请求响应超时，请稍后重试",
	"network":        "网络连接异常，暂时无法连通服务",
	"context_length": "上下文超出模型上限，需精简或新开对话",
	"overloaded":     "模型服务暂时过载，请稍后再试",
	"server_error":   "上游服务暂时异常，请稍后重试",
	"region":         "当前网络地区不支持该模型服务",
	"model_invalid":  "所选模型不可用，请在设置中检查模型配置",
	"unknown":        "执行遇到异常，点进话题查看详情",
}

func isTodayProseLead(s string) bool {
	t := strings.TrimSpace(s)
	if t == "" {
		return false
	}
	return todayErrProseEnRe.MatchString(t) || todayErrProseZhRe.MatchString(t)
}

// looksLikeTodayRawError reports whether unmarked text is clearly a raw API
// error, JSON error payload, stack trace, or transport failure rather than
// normal engineering prose discussing errors (e.g. "Fixed the 429 retry bug",
// "已修复 context deadline exceeded", or a postmortem quoting JSON/stack fences).
func looksLikeTodayRawError(raw string) bool {
	s := strings.TrimSpace(raw)
	if s == "" {
		return false
	}
	// Strip <details> and fenced code blocks first so postmortems / fix notes
	// quoting sample JSON errors or stack traces never misclassify as live errors.
	prose := strings.TrimSpace(stripMarkdownFencesForArtifacts(todayDetailsBlockRe.ReplaceAllString(s, "\n")))
	if prose == "" {
		// Pure fenced-code payload with zero prose outside: inspect inner text so
		// pasted raw stack traces or JSON errors still get humanized.
		inner := strings.TrimSpace(todayStrayFenceRe.ReplaceAllString(s, "\n"))
		if inner == "" {
			return false
		}
		firstInner := strings.TrimSpace(firstLine(inner))
		return todayErrStackRe.MatchString(inner) || (strings.HasPrefix(firstInner, "{") && todayErrRawJSONRe.MatchString(inner))
	}
	firstRaw := strings.TrimSpace(firstLine(prose))
	firstClean := extractTodayCleanedLine(prose, true)
	if isTodayProseLead(firstRaw) || isTodayProseLead(firstClean) || isTodayProseLead(stripTodayLeadIn(firstClean)) {
		return false
	}
	if todayErrStackRe.MatchString(prose) {
		return true
	}
	if strings.HasPrefix(firstRaw, "{") && todayErrRawJSONRe.MatchString(prose) {
		return true
	}
	if todayErrStructLeadRe.MatchString(firstRaw) || workerSummaryLeadRe.MatchString(firstRaw) || todayErrBareLeadRe.MatchString(firstRaw) {
		return true
	}
	return false
}

// todayFriendlyErrorStrict classifies unmarked text only when it unmistakably
// looks like a raw error/stack/JSON failure, avoiding false positives on normal
// engineering discussion.
func todayFriendlyErrorStrict(raw string) (kind string, summary string) {
	if !looksLikeTodayRawError(raw) {
		return "", ""
	}
	return todayFriendlyError(raw)
}

// todayFriendlyError maps raw low-level error strings (HTTP 429/401/403/5xx,
// quota/budget exhaustion, timeout/deadline exceeded, network/connection
// refused, context length, overloaded, stack traces, JSON payloads) into a
// structured error_kind and concise human-readable Chinese fallback phrase.
// Frontend i18n localizes error_kind into zh/en automatically.
func todayFriendlyError(raw string) (kind string, summary string) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", ""
	}
	switch {
	case hardQuotaLineMatches(s) || todayErrBudgetRe.MatchString(s) || (isQuotaExhaustedError(s) && !todayErrRateLimitRe.MatchString(s)):
		kind = "quota"
	case isRegionRestrictedError(s):
		kind = "region"
	case todayErrContextLenRe.MatchString(s):
		kind = "context_length"
	case todayErrOverloadedRe.MatchString(s):
		kind = "overloaded"
	case todayErrRateLimitRe.MatchString(s):
		kind = "rate_limit"
	case isWorkerCLIAuthError(s) || todayErrAuthRe.MatchString(s):
		kind = "auth"
	case todayErrTimeoutRe.MatchString(s):
		kind = "timeout"
	case networkTransportErrRe.MatchString(s):
		kind = "network"
	case todayErrServerRe.MatchString(s):
		kind = "server_error"
	case todayErrModelRe.MatchString(s):
		kind = "model_invalid"
	case todayErrStackRe.MatchString(s) || todayErrRawJSONRe.MatchString(s) || todayErrGenericTechRe.MatchString(s):
		kind = "unknown"
	default:
		return "", ""
	}
	return kind, todayFriendlyErrorZh[kind]
}

func firstSentenceCut(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	runes := []rune(s)
	for i, r := range runes {
		switch r {
		case '。', '！', '？', '；':
			if i >= 4 {
				return strings.TrimSpace(string(runes[:i+1]))
			}
		case '.', '!', '?', ';':
			// Only break on ASCII punctuation when followed by whitespace or end of string,
			// avoiding version strings (v0.5.1), decimals (3.14), and filenames (report.md).
			atEnd := i+1 >= len(runes)
			nextSpace := !atEnd && (runes[i+1] == ' ' || runes[i+1] == '\t')
			prevDigit := i > 0 && runes[i-1] >= '0' && runes[i-1] <= '9'
			if (atEnd || nextSpace) && i >= 6 && !(r == '.' && prevDigit && i < 10) {
				return strings.TrimSpace(string(runes[:i+1]))
			}
		}
	}
	return s
}
