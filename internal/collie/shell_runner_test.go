package collie

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

type sseEvent struct {
	Event string
	Data  string
}

func readShellSSE(t *testing.T, resp *http.Response) []sseEvent {
	t.Helper()
	var events []sseEvent
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var curEvent string
	var curData []string
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			if curEvent != "" || len(curData) > 0 {
				events = append(events, sseEvent{
					Event: curEvent,
					Data:  strings.Join(curData, "\n"),
				})
				curEvent = ""
				curData = nil
			}
			continue
		}
		if strings.HasPrefix(line, ":") {
			continue
		}
		if strings.HasPrefix(line, "event:") {
			curEvent = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
		} else if strings.HasPrefix(line, "data:") {
			curData = append(curData, strings.TrimSpace(strings.TrimPrefix(line, "data:")))
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("read SSE stream: %v", err)
	}
	return events
}

func newShellTestServer(t *testing.T) (*Server, *httptest.Server, string) {
	t.Helper()
	tok := "test-shell-token"
	srv := &Server{
		token: tok,
		home:  t.TempDir(),
	}
	ts := httptest.NewServer(srv.Routes())
	t.Cleanup(func() {
		srv.CloseShellRuns()
		ts.Close()
	})
	return srv, ts, tok
}

func TestShellRunnerStreamOutput(t *testing.T) {
	_, ts, tok := newShellTestServer(t)

	body, _ := json.Marshal(map[string]string{
		"command": "echo hello-stdout; echo hello-stderr >&2; printf 'line3\\n'",
		"cwd":     "~",
	})
	req, _ := http.NewRequest("POST", ts.URL+"/api/shell/run", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("POST /api/shell/run: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", res.StatusCode)
	}
	var startResp struct {
		ID        string `json:"id"`
		Cwd       string `json:"cwd"`
		StartedAt string `json:"started_at"`
	}
	if err := json.NewDecoder(res.Body).Decode(&startResp); err != nil {
		t.Fatalf("decode start response: %v", err)
	}
	if startResp.ID == "" || startResp.Cwd == "" || startResp.StartedAt == "" {
		t.Fatalf("incomplete start response: %+v", startResp)
	}

	sreq, _ := http.NewRequest("GET", ts.URL+"/api/shell/run/"+startResp.ID+"/stream", nil)
	sreq.Header.Set("Authorization", "Bearer "+tok)
	sres, err := http.DefaultClient.Do(sreq)
	if err != nil {
		t.Fatalf("GET stream: %v", err)
	}
	defer sres.Body.Close()
	if sres.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 stream, got %d", sres.StatusCode)
	}

	events := readShellSSE(t, sres)
	var out strings.Builder
	var endPayload struct {
		Status     string `json:"status"`
		ExitCode   int    `json:"exit_code"`
		DurationMs int64  `json:"duration_ms"`
		Truncated  bool   `json:"truncated"`
	}
	sawEnd := false
	for _, ev := range events {
		switch ev.Event {
		case "output":
			var p struct {
				Chunk string `json:"chunk"`
			}
			if err := json.Unmarshal([]byte(ev.Data), &p); err != nil {
				t.Fatalf("unmarshal output: %v", err)
			}
			out.WriteString(p.Chunk)
		case "end":
			if err := json.Unmarshal([]byte(ev.Data), &endPayload); err != nil {
				t.Fatalf("unmarshal end: %v", err)
			}
			sawEnd = true
		}
	}
	if !sawEnd {
		t.Fatalf("expected end event, got events: %+v", events)
	}
	if endPayload.Status != "done" || endPayload.ExitCode != 0 || endPayload.Truncated {
		t.Fatalf("unexpected end payload: %+v", endPayload)
	}
	got := out.String()
	for _, want := range []string{"hello-stdout", "hello-stderr", "line3"} {
		if !strings.Contains(got, want) {
			t.Fatalf("stream output missing %q: %q", want, got)
		}
	}
}

func TestShellRunnerNonZeroExit(t *testing.T) {
	_, ts, tok := newShellTestServer(t)

	body, _ := json.Marshal(map[string]string{
		"command": "echo boom >&2; exit 7",
	})
	req, _ := http.NewRequest("POST", ts.URL+"/api/shell/run", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+tok)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("POST /api/shell/run: %v", err)
	}
	defer res.Body.Close()
	var startResp struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(res.Body).Decode(&startResp); err != nil {
		t.Fatalf("decode: %v", err)
	}

	sreq, _ := http.NewRequest("GET", ts.URL+"/api/shell/run/"+startResp.ID+"/stream", nil)
	sreq.Header.Set("Authorization", "Bearer "+tok)
	sres, err := http.DefaultClient.Do(sreq)
	if err != nil {
		t.Fatalf("GET stream: %v", err)
	}
	defer sres.Body.Close()
	events := readShellSSE(t, sres)

	var endPayload struct {
		Status   string `json:"status"`
		ExitCode int    `json:"exit_code"`
	}
	var out strings.Builder
	for _, ev := range events {
		if ev.Event == "output" {
			var p struct{ Chunk string }
			_ = json.Unmarshal([]byte(ev.Data), &p)
			out.WriteString(p.Chunk)
		} else if ev.Event == "end" {
			_ = json.Unmarshal([]byte(ev.Data), &endPayload)
		}
	}
	if endPayload.Status != "error" || endPayload.ExitCode != 7 {
		t.Fatalf("expected status=error exit_code=7, got %+v", endPayload)
	}
	if !strings.Contains(out.String(), "boom") {
		t.Fatalf("expected stderr 'boom', got %q", out.String())
	}
}

func TestShellRunnerStopProcessGroup(t *testing.T) {
	_, ts, tok := newShellTestServer(t)

	body, _ := json.Marshal(map[string]string{
		"command": "sleep 30 & child=$!; echo CHILD_PID=$child; wait $child",
	})
	req, _ := http.NewRequest("POST", ts.URL+"/api/shell/run", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+tok)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("POST /api/shell/run: %v", err)
	}
	defer res.Body.Close()
	var startResp struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(res.Body).Decode(&startResp); err != nil {
		t.Fatalf("decode: %v", err)
	}

	sreq, _ := http.NewRequest("GET", ts.URL+"/api/shell/run/"+startResp.ID+"/stream", nil)
	sreq.Header.Set("Authorization", "Bearer "+tok)
	sres, err := http.DefaultClient.Do(sreq)
	if err != nil {
		t.Fatalf("GET stream: %v", err)
	}
	defer sres.Body.Close()

	// Wait until CHILD_PID is streamed, then call /stop.
	scanner := bufio.NewScanner(sres.Body)
	var childPID int
	var endStatus string
	var curEvent string
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "event:") {
			curEvent = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
			continue
		}
		if strings.HasPrefix(line, "data:") {
			raw := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			if curEvent == "output" {
				var p struct{ Chunk string }
				_ = json.Unmarshal([]byte(raw), &p)
				if childPID == 0 && strings.Contains(p.Chunk, "CHILD_PID=") {
					for _, ln := range strings.Split(p.Chunk, "\n") {
						if strings.HasPrefix(ln, "CHILD_PID=") {
							childPID, _ = strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(ln, "CHILD_PID=")))
						}
					}
					if childPID > 0 {
						stopReq, _ := http.NewRequest("POST", ts.URL+"/api/shell/run/"+startResp.ID+"/stop", nil)
						stopReq.Header.Set("Authorization", "Bearer "+tok)
						stopRes, err := http.DefaultClient.Do(stopReq)
						if err != nil {
							t.Fatalf("POST stop: %v", err)
						}
						stopRes.Body.Close()
						if stopRes.StatusCode != http.StatusOK {
							t.Fatalf("stop status %d", stopRes.StatusCode)
						}
					}
				}
			} else if curEvent == "end" {
				var p struct{ Status string }
				_ = json.Unmarshal([]byte(raw), &p)
				endStatus = p.Status
			}
		}
	}
	if childPID == 0 {
		t.Fatalf("did not receive CHILD_PID from stream")
	}
	if endStatus != "stopped" {
		t.Fatalf("expected status=stopped, got %q", endStatus)
	}
	// Verify child process in the process group was also terminated.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if err := syscall.Kill(childPID, 0); err != nil {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("child process %d is still alive after process group SIGTERM", childPID)
}

func TestShellRunnerOutputBufferLimit(t *testing.T) {
	srv, ts, tok := newShellTestServer(t)
	srv.shellRun = &shellRunner{
		runs:           make(map[string]*shellRun),
		maxOutputBytes: 1024,
		stopGrace:      500 * time.Millisecond,
	}

	body, _ := json.Marshal(map[string]string{
		"command": "head -c 8192 /dev/zero | tr '\\0' 'A'",
	})
	req, _ := http.NewRequest("POST", ts.URL+"/api/shell/run", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+tok)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("POST /api/shell/run: %v", err)
	}
	defer res.Body.Close()
	var startResp struct {
		ID string `json:"id"`
	}
	_ = json.NewDecoder(res.Body).Decode(&startResp)

	sreq, _ := http.NewRequest("GET", ts.URL+"/api/shell/run/"+startResp.ID+"/stream", nil)
	sreq.Header.Set("Authorization", "Bearer "+tok)
	sres, err := http.DefaultClient.Do(sreq)
	if err != nil {
		t.Fatalf("GET stream: %v", err)
	}
	defer sres.Body.Close()

	events := readShellSSE(t, sres)
	totalLen := 0
	truncated := false
	status := ""
	for _, ev := range events {
		if ev.Event == "output" {
			var p struct{ Chunk string }
			_ = json.Unmarshal([]byte(ev.Data), &p)
			totalLen += len(p.Chunk)
		} else if ev.Event == "end" {
			var p struct {
				Status    string `json:"status"`
				Truncated bool   `json:"truncated"`
			}
			_ = json.Unmarshal([]byte(ev.Data), &p)
			truncated = p.Truncated
			status = p.Status
		}
	}
	if status != "done" {
		t.Fatalf("expected status=done, got %q", status)
	}
	if !truncated {
		t.Fatalf("expected truncated=true when output exceeds maxOutputBytes")
	}
	if totalLen > 1024 {
		t.Fatalf("expected buffered output <= 1024 bytes, got %d", totalLen)
	}
}

func TestShellRunnerAuthRequired(t *testing.T) {
	_, ts, _ := newShellTestServer(t)
	body, _ := json.Marshal(map[string]string{"command": "echo hi"})
	res, err := http.Post(ts.URL+"/api/shell/run", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("POST without auth: %v", err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 without auth, got %d", res.StatusCode)
	}
	_ = fmt.Sprint()
}
