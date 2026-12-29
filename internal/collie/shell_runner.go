package collie

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	defaultShellMaxOutputBytes = 512 * 1024 // 512 KiB per run replay buffer
	defaultShellStopGrace      = 2 * time.Second
	defaultShellMaxCommandLen  = 64 * 1024
	defaultShellMaxRetained    = 64
	defaultShellRetainTTL      = 15 * time.Minute
)

type shellRunner struct {
	mu             sync.Mutex
	runs           map[string]*shellRun
	maxOutputBytes int
	stopGrace      time.Duration
}

type shellRun struct {
	id        string
	command   string
	cwd       string
	startedAt time.Time
	pgid      int

	mu            sync.Mutex
	cmd           *exec.Cmd
	chunks        []string
	bufferedBytes int
	truncated     bool
	stopRequested bool
	done          bool
	status        string // "running" | "done" | "stopped" | "error"
	exitCode      int
	durationMs    int64
	endedAt       time.Time
	subs          map[chan struct{}]struct{}
	doneCh        chan struct{}
}

func newShellRunner() *shellRunner {
	return &shellRunner{
		runs:           make(map[string]*shellRun),
		maxOutputBytes: defaultShellMaxOutputBytes,
		stopGrace:      defaultShellStopGrace,
	}
}

func (s *Server) getShellRunner() *shellRunner {
	s.shellRunnerOnce.Do(func() {
		if s.shellRun == nil {
			s.shellRun = newShellRunner()
		}
	})
	return s.shellRun
}

// CloseShellRuns terminates all active shell runner process groups during Hub shutdown.
func (s *Server) CloseShellRuns() {
	if s == nil {
		return
	}
	r := s.getShellRunner()
	if r != nil {
		r.StopAll()
	}
}

func (sr *shellRunner) StopAll() {
	sr.mu.Lock()
	active := make([]*shellRun, 0, len(sr.runs))
	for _, run := range sr.runs {
		run.mu.Lock()
		running := !run.done
		run.mu.Unlock()
		if running {
			active = append(active, run)
		}
	}
	grace := sr.stopGrace
	sr.mu.Unlock()

	var wg sync.WaitGroup
	for _, run := range active {
		wg.Add(1)
		go func(r *shellRun) {
			defer wg.Done()
			r.stop(grace)
			select {
			case <-r.doneCh:
			case <-time.After(grace + 500*time.Millisecond):
			}
		}(run)
	}
	wg.Wait()
}

func (sr *shellRunner) pruneLocked(now time.Time) {
	if len(sr.runs) <= defaultShellMaxRetained {
		for id, run := range sr.runs {
			run.mu.Lock()
			expired := run.done && !run.endedAt.IsZero() && now.Sub(run.endedAt) > defaultShellRetainTTL
			run.mu.Unlock()
			if expired {
				delete(sr.runs, id)
			}
		}
		return
	}
	// Evict oldest finished runs when above cap.
	for len(sr.runs) > defaultShellMaxRetained {
		var oldestID string
		var oldestAt time.Time
		for id, run := range sr.runs {
			run.mu.Lock()
			done := run.done
			ended := run.endedAt
			run.mu.Unlock()
			if !done {
				continue
			}
			if oldestID == "" || ended.Before(oldestAt) {
				oldestID = id
				oldestAt = ended
			}
		}
		if oldestID == "" {
			break
		}
		delete(sr.runs, oldestID)
	}
}

func newShellRunID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err == nil {
		return "sh_" + hex.EncodeToString(b[:])
	}
	return fmt.Sprintf("sh_%d", time.Now().UnixNano())
}

func (sr *shellRunner) start(command, cwd string) (*shellRun, error) {
	cmd := exec.Command("bash", "-c", command)
	cmd.Dir = cwd
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	pr, pw, err := os.Pipe()
	if err != nil {
		return nil, fmt.Errorf("create output pipe: %w", err)
	}
	cmd.Stdout = pw
	cmd.Stderr = pw

	if err := cmd.Start(); err != nil {
		_ = pr.Close()
		_ = pw.Close()
		return nil, fmt.Errorf("start bash: %w", err)
	}
	_ = pw.Close()

	run := &shellRun{
		id:        newShellRunID(),
		command:   command,
		cwd:       cwd,
		startedAt: time.Now(),
		pgid:      cmd.Process.Pid,
		cmd:       cmd,
		status:    "running",
		subs:      make(map[chan struct{}]struct{}),
		doneCh:    make(chan struct{}),
	}

	sr.mu.Lock()
	sr.pruneLocked(run.startedAt)
	sr.runs[run.id] = run
	maxOut := sr.maxOutputBytes
	if maxOut <= 0 {
		maxOut = defaultShellMaxOutputBytes
	}
	sr.mu.Unlock()

	go run.pumpAndWait(pr, maxOut)
	return run, nil
}

func (r *shellRun) notifyLocked() {
	for ch := range r.subs {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

func (r *shellRun) appendChunk(data []byte, maxBytes int) {
	if len(data) == 0 {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.bufferedBytes >= maxBytes {
		r.truncated = true
		return
	}
	rem := maxBytes - r.bufferedBytes
	if len(data) > rem {
		data = data[:rem]
		r.truncated = true
	}
	r.chunks = append(r.chunks, string(data))
	r.bufferedBytes += len(data)
	r.notifyLocked()
}

func (r *shellRun) pumpAndWait(pr *os.File, maxBytes int) {
	readDone := make(chan struct{})
	go func() {
		defer close(readDone)
		defer pr.Close()
		buf := make([]byte, 4096)
		for {
			n, err := pr.Read(buf)
			if n > 0 {
				r.appendChunk(buf[:n], maxBytes)
			}
			if err != nil {
				return
			}
		}
	}()

	waitErr := r.cmd.Wait()
	// If the main process exited, wait briefly for the pipe reader to drain any
	// remaining buffered bytes; if an orphaned grandchild still holds the pipe
	// open after a stop, force-close pr after a short deadline.
	select {
	case <-readDone:
	case <-time.After(250 * time.Millisecond):
		_ = pr.Close()
		<-readDone
	}

	ended := time.Now()
	durMs := ended.Sub(r.startedAt).Milliseconds()
	if durMs < 0 {
		durMs = 0
	}

	exitCode := 0
	if waitErr != nil {
		var exitErr *exec.ExitError
		if errors.As(waitErr, &exitErr) {
			exitCode = exitErr.ExitCode()
			if exitCode < 0 {
				if ws, ok := exitErr.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
					exitCode = 128 + int(ws.Signal())
				}
			}
		} else {
			exitCode = -1
		}
	}

	r.mu.Lock()
	r.endedAt = ended
	r.durationMs = durMs
	r.exitCode = exitCode
	if r.stopRequested {
		r.status = "stopped"
	} else if waitErr != nil || exitCode != 0 {
		r.status = "error"
	} else {
		r.status = "done"
	}
	r.done = true
	r.notifyLocked()
	r.mu.Unlock()
	close(r.doneCh)
}

func (r *shellRun) stop(grace time.Duration) string {
	r.mu.Lock()
	if r.done {
		st := r.status
		r.mu.Unlock()
		return st
	}
	alreadyStopping := r.stopRequested
	r.stopRequested = true
	pgid := r.pgid
	r.mu.Unlock()

	if pgid > 0 && !alreadyStopping {
		_ = syscall.Kill(-pgid, syscall.SIGTERM)
		if grace <= 0 {
			grace = defaultShellStopGrace
		}
		go func() {
			timer := time.NewTimer(grace)
			defer timer.Stop()
			select {
			case <-r.doneCh:
				return
			case <-timer.C:
				_ = syscall.Kill(-pgid, syscall.SIGKILL)
			}
		}()
	}
	return "stopping"
}

func (sr *shellRunner) get(id string) (*shellRun, bool) {
	sr.mu.Lock()
	defer sr.mu.Unlock()
	run, ok := sr.runs[id]
	return run, ok
}

func (s *Server) resolveShellCwd(raw string) (string, error) {
	home := strings.TrimSpace(s.home)
	if home == "" {
		if h, err := os.UserHomeDir(); err == nil {
			home = h
		}
	}
	dir := strings.TrimSpace(raw)
	if dir == "" || dir == "~" {
		if home != "" {
			dir = home
		} else {
			dir = "."
		}
	} else if strings.HasPrefix(dir, "~/") && home != "" {
		dir = filepath.Join(home, dir[2:])
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("invalid cwd: %w", err)
	}
	fi, err := os.Stat(abs)
	if err != nil {
		return "", fmt.Errorf("cwd not accessible: %w", err)
	}
	if !fi.IsDir() {
		return "", fmt.Errorf("cwd is not a directory")
	}
	return abs, nil
}

func (s *Server) displayShellCwd(abs string) string {
	home := strings.TrimSpace(s.home)
	if home == "" {
		if h, err := os.UserHomeDir(); err == nil {
			home = h
		}
	}
	if home != "" {
		cleanHome := filepath.Clean(home)
		cleanAbs := filepath.Clean(abs)
		if cleanAbs == cleanHome {
			return "~"
		}
		if strings.HasPrefix(cleanAbs, cleanHome+string(filepath.Separator)) {
			return "~/" + strings.TrimPrefix(cleanAbs, cleanHome+string(filepath.Separator))
		}
	}
	return abs
}

type shellRunRequest struct {
	Command string `json:"command"`
	Cwd     string `json:"cwd"`
}

func (s *Server) handleShellRun(w http.ResponseWriter, r *http.Request) {
	var req shellRunRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, defaultShellMaxCommandLen+4096)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid request body"})
		return
	}
	cmd := strings.TrimSpace(req.Command)
	if cmd == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "command is required"})
		return
	}
	if len(cmd) > defaultShellMaxCommandLen {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "command too long"})
		return
	}
	cwd, err := s.resolveShellCwd(req.Cwd)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	run, err := s.getShellRunner().start(cmd, cwd)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"id":          run.id,
		"cwd":         run.cwd,
		"display_cwd": s.displayShellCwd(run.cwd),
		"started_at":  run.startedAt.UTC().Format(time.RFC3339Nano),
	})
}

func (s *Server) handleShellStream(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	run, ok := s.getShellRunner().get(id)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "shell run not found"})
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "streaming unsupported"})
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	notifyCh := make(chan struct{}, 1)
	run.mu.Lock()
	run.subs[notifyCh] = struct{}{}
	run.mu.Unlock()
	defer func() {
		run.mu.Lock()
		delete(run.subs, notifyCh)
		run.mu.Unlock()
	}()

	writeEvent := func(event string, payload any) bool {
		b, err := json.Marshal(payload)
		if err != nil {
			return false
		}
		if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, b); err != nil {
			return false
		}
		flusher.Flush()
		return true
	}

	sentIdx := 0
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	for {
		run.mu.Lock()
		var batch []string
		if sentIdx < len(run.chunks) {
			batch = append(batch, run.chunks[sentIdx:]...)
			sentIdx = len(run.chunks)
		}
		done := run.done
		status := run.status
		exitCode := run.exitCode
		durationMs := run.durationMs
		truncated := run.truncated
		run.mu.Unlock()

		for _, chunk := range batch {
			if !writeEvent("output", map[string]any{"chunk": chunk}) {
				return
			}
		}
		if done {
			_ = writeEvent("end", map[string]any{
				"status":      status,
				"exit_code":   exitCode,
				"duration_ms": durationMs,
				"truncated":   truncated,
			})
			return
		}

		select {
		case <-r.Context().Done():
			return
		case <-notifyCh:
		case <-run.doneCh:
		case <-ticker.C:
			if _, err := fmt.Fprint(w, ": ping\n\n"); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}

func (s *Server) handleShellStop(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	sr := s.getShellRunner()
	run, ok := sr.get(id)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "shell run not found"})
		return
	}
	sr.mu.Lock()
	grace := sr.stopGrace
	sr.mu.Unlock()
	st := run.stop(grace)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":     true,
		"id":     id,
		"status": st,
	})
}
