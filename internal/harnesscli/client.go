// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package harnesscli

import (
	"context"
	"encoding/json"
	"fmt"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/NVIDIA/NemoCUA/internal/mcpbroker"
	"github.com/NVIDIA/NemoCUA/internal/openshell"
	"github.com/NVIDIA/NemoCUA/internal/sandboxpkg"
)

const (
	DefaultRunsDir    = "/app/.nemocua_runs"
	DefaultLogPath    = "/sandbox/logs/run_with_harness.log"
	noTTYFlag         = "--no-tty"
	pythonBinary      = "python3"
	sandboxCommand    = "sandbox"
	taskIDFlag        = "--task-id"
	targetMetadataRel = ".nemocua_cli_target.json"
	timeoutFlag       = "--timeout"
)

var activeStates = map[string]struct{}{
	"starting":          {},
	"running":           {},
	"awaiting_feedback": {},
	"paused":            {},
	"interrupted":       {},
}

type Runner interface {
	Run(context.Context, ...string) (openshell.Result, error)
}

type Client struct {
	Runtime       Runner
	AgentRuntime  string
	ModelProfiles map[string]string
	ApproveTools  bool
	MCPBroker     *mcpbroker.Client
	// Capabilities are scoped to this client's sandbox targets, not package versions.
	nativeMCPSupport *sync.Map
}

var nativeCacheInitMu sync.Mutex

func (c *Client) nativeCapabilityCache() *sync.Map {
	// Some callers copy Client values. Keep the concurrent cache behind a pointer
	// and guard its lazy initialization instead of embedding a non-copyable lock.
	nativeCacheInitMu.Lock()
	defer nativeCacheInitMu.Unlock()
	if c.nativeMCPSupport == nil {
		c.nativeMCPSupport = &sync.Map{}
	}
	return c.nativeMCPSupport
}

type TaskSummary struct {
	TaskID        string `json:"task_id"`
	State         string `json:"state"`
	OriginalQuery string `json:"original_query"`
}

type LiteRequest struct {
	Service string
	Method  string
	Path    string
	JSON    string
	Params  []string
	// Timeout is the response wait in seconds; zero uses the agent default.
	Timeout int
}

type LiteSessionStartOptions struct {
	SessionID string
	Force     bool
}

type LiteSessionTerminateOptions struct {
	Status string
}

type LiteSessionStatusOptions struct {
	SessionID string
	Limit     int
}

type listResponse struct {
	Tasks []map[string]any `json:"tasks"`
}

type statusResponse struct {
	TaskID string `json:"task_id"`
	State  string `json:"state"`
}

func (c *Client) Start(ctx context.Context, target, taskID, query, runsDir string) error {
	if c.ApproveTools {
		if c.AgentRuntime != sandboxpkg.RuntimeNative {
			return fmt.Errorf("--approve-tools requires the native agent runtime")
		}
		if query == "" {
			return fmt.Errorf("--approve-tools applies only to new tasks; omit it on resume to retain the saved approval policy")
		}
	}
	if c.AgentRuntime == sandboxpkg.RuntimeNative {
		return c.nativeStart(ctx, target, taskID, query, runsDir)
	}
	runsDir = normalizeRunsDir(runsDir)
	if err := c.rejectConflictingActiveTask(ctx, target, taskID, runsDir); err != nil {
		return err
	}
	if query == "" {
		ok, err := c.taskExists(ctx, target, taskID, runsDir)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("task %s does not exist; pass --query to create a new task", taskID)
		}
	}

	command := buildBackgroundStartCommand(target, taskID, query, runsDir)
	if _, err := c.execShell(ctx, target, 5, command); err != nil {
		return err
	}

	_, err := c.waitForRunnableStatus(ctx, target, taskID, runsDir)
	return err
}

func (c *Client) Pause(ctx context.Context, target, taskID, runsDir string) error {
	_, err := c.execHarness(ctx, target, 30, runsDir, "pause", taskIDFlag, taskID)
	return err
}

func (c *Client) Stop(ctx context.Context, target, taskID, runsDir string) error {
	_, err := c.execHarness(ctx, target, 30, runsDir, "stop", taskIDFlag, taskID)
	if err == nil && c.AgentRuntime == sandboxpkg.RuntimeNative {
		err = c.nativeWaitStopped(ctx, target, taskID, runsDir)
	}
	return err
}

func (c *Client) Inject(ctx context.Context, target, taskID, message, runsDir string) error {
	_, err := c.execHarness(ctx, target, 30, runsDir, "inject", taskIDFlag, taskID, "--message", message)
	return err
}

func (c *Client) Respond(ctx context.Context, target, taskID, requestID, message, runsDir string) error {
	_, err := c.execHarness(ctx, target, 30, runsDir, "respond", taskIDFlag, taskID, "--request-id", requestID, "--message", message)
	return err
}

func (c *Client) Destroy(ctx context.Context, target, taskID, runsDir string) error {
	_, err := c.execHarness(ctx, target, 30, runsDir, "destroy", taskIDFlag, taskID)
	return err
}

func (c *Client) List(ctx context.Context, target, runsDir string) (json.RawMessage, error) {
	raw, err := c.readHarnessJSON(ctx, target, runsDir, "list")
	if err != nil {
		return nil, err
	}
	if c.AgentRuntime == sandboxpkg.RuntimeNative {
		return raw, nil
	}

	var payload listResponse
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, fmt.Errorf("decode harness list response: %w", err)
	}

	filtered := make([]map[string]any, 0, len(payload.Tasks))
	for _, task := range payload.Tasks {
		taskID, _ := task["task_id"].(string)
		if taskID == "" {
			continue
		}
		taskTarget, err := c.readTaskTarget(ctx, target, runsDir, taskID)
		if err != nil {
			return nil, err
		}
		if taskTarget == target {
			filtered = append(filtered, task)
		}
	}

	out, err := json.Marshal(listResponse{Tasks: filtered})
	if err != nil {
		return nil, fmt.Errorf("encode filtered harness list response: %w", err)
	}
	return out, nil
}

func (c *Client) Status(ctx context.Context, target, taskID, runsDir string) (json.RawMessage, error) {
	return c.readHarnessJSON(ctx, target, runsDir, "status", taskIDFlag, taskID)
}

func (c *Client) Result(ctx context.Context, target, taskID, runsDir string) (json.RawMessage, error) {
	return c.readHarnessJSON(ctx, target, runsDir, "result", taskIDFlag, taskID)
}

func (c *Client) Events(ctx context.Context, target, taskID string, limit int, runsDir string) (json.RawMessage, error) {
	if c.AgentRuntime == sandboxpkg.RuntimeNative {
		return c.nativeEvents(ctx, target, taskID, limit, runsDir)
	}
	args := []string{"events", taskIDFlag, taskID}
	if limit > 0 {
		args = append(args, "--limit", fmt.Sprintf("%d", limit))
	}
	return c.readHarnessJSON(ctx, target, runsDir, args...)
}

func (c *Client) Logs(ctx context.Context, target, taskID, runsDir, agentRuntime string, limit int) (string, error) {
	command := buildLogsCommand(taskID, runsDir, agentRuntime)
	if c.AgentRuntime == sandboxpkg.RuntimeNative {
		logPath := shellQuote(nativeLogPath(taskID, runsDir))
		command = "if [ -f " + logPath + " ]; then cat " + logPath + "; fi"
	}
	result, err := c.execShell(ctx, target, 5, command)
	if err != nil {
		return "", err
	}
	output := strings.TrimRight(result.Stdout, "\n")
	if limit > 0 {
		output = tailLines(output, limit)
	}
	return output, nil
}

func (c *Client) LiteRequest(ctx context.Context, target string, req LiteRequest) (json.RawMessage, error) {
	req.Method = strings.ToUpper(strings.TrimSpace(req.Method))
	req.Service = strings.TrimSpace(req.Service)
	req.Path = strings.TrimSpace(req.Path)
	if err := ValidateLiteRequest(req); err != nil {
		return nil, err
	}
	args := []string{"--service", req.Service, "--method", req.Method, "--path", req.Path}
	if strings.TrimSpace(req.JSON) != "" {
		args = append(args, "--json", req.JSON)
	}
	for _, param := range req.Params {
		args = append(args, "--param", param)
	}
	if c.AgentRuntime == sandboxpkg.RuntimeNative {
		timeout := liteDefaultTimeout
		if req.Timeout > 0 {
			args = append(args, "--timeout", strconv.Itoa(req.Timeout))
			timeout = req.Timeout
		}
		return c.nativeLite(ctx, target, timeout+liteExecMargin, append([]string{"lite-request"}, args...)...)
	}
	return c.legacyLite(ctx, target, append([]string{"request"}, args...)...)
}

// LiteView captures a screenshot in the running Lite session.
func (c *Client) LiteView(ctx context.Context, target string) (json.RawMessage, error) {
	if c.AgentRuntime == sandboxpkg.RuntimeNative {
		return c.nativeLite(ctx, target, liteDefaultTimeout+liteExecMargin, "lite-view")
	}
	return c.legacyLite(ctx, target, "request", "--service", "computer", "--method", "GET", "--path", "/screenshot/")
}

func (c *Client) LiteSessionStart(ctx context.Context, target string, opts LiteSessionStartOptions) (json.RawMessage, error) {
	var args []string
	if sessionID := strings.TrimSpace(opts.SessionID); sessionID != "" {
		args = append(args, "--session-id", sessionID)
	}
	if opts.Force {
		args = append(args, "--force")
	}
	if c.AgentRuntime == sandboxpkg.RuntimeNative {
		return c.nativeLite(ctx, target, 30, append([]string{"lite-start"}, args...)...)
	}
	return c.legacyLite(ctx, target, append([]string{"start"}, args...)...)
}

func (c *Client) LiteSessionTerminate(ctx context.Context, target string, opts LiteSessionTerminateOptions) (json.RawMessage, error) {
	opts.Status = strings.TrimSpace(opts.Status)
	if err := ValidateLiteSessionTerminate(opts); err != nil {
		return nil, err
	}
	if c.AgentRuntime == sandboxpkg.RuntimeNative {
		return c.nativeLite(ctx, target, 30, "lite-terminate", "--status", opts.Status)
	}
	// run_lite.py names a successful session "success".
	status := opts.Status
	if status == "succeeded" {
		status = "success"
	}
	return c.legacyLite(ctx, target, "terminate", "--status", status, "--cleanup-policy", "preserve")
}

// LiteSessionStatus reports a Lite session and its recent requests.
func (c *Client) LiteSessionStatus(ctx context.Context, target string, opts LiteSessionStatusOptions) (json.RawMessage, error) {
	if c.AgentRuntime != sandboxpkg.RuntimeNative {
		return nil, errLegacyLite("lite session status")
	}
	args := []string{"lite-status"}
	if sessionID := strings.TrimSpace(opts.SessionID); sessionID != "" {
		args = append(args, "--session-id", sessionID)
	}
	if opts.Limit > 0 {
		args = append(args, "--limit", strconv.Itoa(opts.Limit))
	}
	return c.nativeLite(ctx, target, 30, args...)
}

func (c *Client) ToolCatalog(ctx context.Context, target string, lite bool) (json.RawMessage, error) {
	if c.AgentRuntime == sandboxpkg.RuntimeNative {
		if !lite {
			return nil, nativeUnsupported("tool catalog")
		}
		return c.nativeLite(ctx, target, 30, "lite-tools")
	}
	if lite {
		return c.legacyLite(ctx, target, "tools")
	}
	result, err := c.Runtime.Run(ctx, sandboxCommand, "exec", "-n", target, noTTYFlag, timeoutFlag, "30", "--",
		pythonBinary, "/app/run.py", "--tools")
	if err != nil {
		return nil, err
	}
	return json.RawMessage(strings.TrimSpace(result.Stdout)), nil
}

func liteExecArgs(target string, runLiteArgs ...string) []string {
	args := []string{
		sandboxCommand, "exec",
		"-n", target,
		noTTYFlag,
		timeoutFlag, "30",
		"--",
		pythonBinary, "/app/run_lite.py",
	}
	args = append(args, runLiteArgs...)
	return args
}

func (c *Client) FeedbackList(ctx context.Context, target, taskID, runsDir string) (json.RawMessage, error) {
	return c.readHarnessJSON(ctx, target, runsDir, "feedback", "list", taskIDFlag, taskID)
}

func (c *Client) FeedbackShow(ctx context.Context, target, taskID, requestID, runsDir string) (json.RawMessage, error) {
	return c.readHarnessJSON(ctx, target, runsDir, "feedback", "show", taskIDFlag, taskID, "--request-id", requestID)
}

func (c *Client) PlanList(ctx context.Context, target, taskID, runsDir string) (json.RawMessage, error) {
	return c.readHarnessJSON(ctx, target, runsDir, "plan", "list", taskIDFlag, taskID)
}

func (c *Client) PlanShowLatest(ctx context.Context, target, taskID, runsDir string) (json.RawMessage, error) {
	return c.readHarnessJSON(ctx, target, runsDir, "plan", "show", taskIDFlag, taskID, "--latest")
}

func (c *Client) PlanShowVersion(ctx context.Context, target, taskID, version, runsDir string) (json.RawMessage, error) {
	return c.readHarnessJSON(ctx, target, runsDir, "plan", "show", taskIDFlag, taskID, "--version", version)
}

func (c *Client) ActiveTask(ctx context.Context, target, runsDir string) (*TaskSummary, error) {
	raw, err := c.List(ctx, target, runsDir)
	if err != nil {
		return nil, err
	}

	var payload listResponse
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, fmt.Errorf("decode filtered task list: %w", err)
	}

	for _, task := range payload.Tasks {
		taskID, _ := task["task_id"].(string)
		state, _ := task["state"].(string)
		query, _ := task["original_query"].(string)
		reason, _ := task["reason"].(string)
		if isActiveTaskState(state, reason) {
			return &TaskSummary{
				TaskID:        taskID,
				State:         state,
				OriginalQuery: query,
			}, nil
		}
	}
	return nil, nil
}

func isActiveTaskState(state, reason string) bool {
	state = strings.ToLower(strings.TrimSpace(state))
	reason = strings.ToLower(strings.TrimSpace(reason))
	if state == "paused" && reason == "stopped" {
		return false
	}
	_, ok := activeStates[state]
	return ok
}

func (c *Client) rejectConflictingActiveTask(ctx context.Context, target, taskID, runsDir string) error {
	active, err := c.ActiveTask(ctx, target, runsDir)
	if err != nil {
		return err
	}
	if active == nil || active.TaskID == "" || active.TaskID == taskID {
		return nil
	}
	return fmt.Errorf("sandbox %s already has active task %s in state %s; stop, destroy, or resume that task before starting %s", target, active.TaskID, active.State, taskID)
}

func (c *Client) taskExists(ctx context.Context, target, taskID, runsDir string) (bool, error) {
	raw, err := c.List(ctx, target, runsDir)
	if err != nil {
		return false, err
	}

	var payload listResponse
	if err := json.Unmarshal(raw, &payload); err != nil {
		return false, fmt.Errorf("decode filtered task list: %w", err)
	}
	for _, task := range payload.Tasks {
		if got, _ := task["task_id"].(string); got == taskID {
			return true, nil
		}
	}
	return false, nil
}

func (c *Client) waitForRunnableStatus(ctx context.Context, target, taskID, runsDir string) (json.RawMessage, error) {
	deadline := time.Now().Add(3 * time.Second)
	var lastErr error
	for time.Now().Before(deadline) {
		raw, err := c.Status(ctx, target, taskID, runsDir)
		if err == nil {
			var payload statusResponse
			if json.Unmarshal(raw, &payload) == nil {
				if _, ok := activeStates[payload.State]; ok || payload.State == "completed" || payload.State == "failed" || payload.State == "stopped" {
					return raw, nil
				}
			}
		}
		lastErr = err
		time.Sleep(200 * time.Millisecond)
	}
	if lastErr != nil {
		return nil, lastErr
	}
	return nil, fmt.Errorf("task %s did not become visible in harness status before timeout", taskID)
}

func (c *Client) readTaskTarget(ctx context.Context, target, runsDir, taskID string) (string, error) {
	script := fmt.Sprintf(
		"if [ -f %s ]; then cat %s; fi",
		shellQuote(taskMetadataPath(runsDir, taskID)),
		shellQuote(taskMetadataPath(runsDir, taskID)),
	)
	result, err := c.execShell(ctx, target, 5, script)
	if err != nil {
		return "", err
	}

	type taskMetadata struct {
		TargetID string `json:"target_id"`
	}
	var metadata taskMetadata
	if strings.TrimSpace(result.Stdout) == "" {
		return "", nil
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(result.Stdout)), &metadata); err != nil {
		return "", fmt.Errorf("decode task target metadata for %s: %w", taskID, err)
	}
	return metadata.TargetID, nil
}

func (c *Client) readHarnessJSON(ctx context.Context, target, runsDir string, harnessArgs ...string) (json.RawMessage, error) {
	result, err := c.execHarness(ctx, target, 30, runsDir, harnessArgs...)
	if err != nil {
		return nil, err
	}
	return json.RawMessage(strings.TrimSpace(result.Stdout)), nil
}

func (c *Client) execHarness(ctx context.Context, target string, timeoutSeconds int, runsDir string, harnessArgs ...string) (openshell.Result, error) {
	if c.AgentRuntime == sandboxpkg.RuntimeNative {
		return c.nativeCommand(ctx, target, timeoutSeconds, runsDir, harnessArgs...)
	}
	args := []string{
		sandboxCommand, "exec",
		"-n", target,
		noTTYFlag,
		timeoutFlag, fmt.Sprintf("%d", timeoutSeconds),
		"--",
		pythonBinary,
		"/app/run_with_harness.py",
		"--runs-dir", normalizeRunsDir(runsDir),
	}
	args = append(args, harnessArgs...)
	return c.Runtime.Run(ctx, args...)
}

func (c *Client) execShell(ctx context.Context, target string, timeoutSeconds int, command string) (openshell.Result, error) {
	return c.Runtime.Run(
		ctx,
		sandboxCommand, "exec",
		"-n", target,
		noTTYFlag,
		timeoutFlag, fmt.Sprintf("%d", timeoutSeconds),
		"--",
		"sh", "-lc", command,
	)
}

func ValidateLiteRequest(req LiteRequest) error {
	req.Method = strings.ToUpper(strings.TrimSpace(req.Method))
	req.Service = strings.TrimSpace(req.Service)
	req.Path = strings.TrimSpace(req.Path)
	switch req.Service {
	case "computer", "browser", "terminal":
	default:
		return fmt.Errorf("lite request --service must be one of computer, browser, or terminal")
	}
	switch req.Method {
	case "GET", "POST", "DELETE":
	case "":
		return fmt.Errorf("lite request --method is required")
	default:
		return fmt.Errorf("lite request --method must be GET, POST, or DELETE")
	}
	if req.Path == "" {
		return fmt.Errorf("lite request --path is required")
	}
	if !strings.HasPrefix(req.Path, "/") {
		return fmt.Errorf("lite request --path must start with /")
	}
	if req.Timeout < 0 || req.Timeout > 600 {
		return fmt.Errorf("lite request --timeout must be between 1 and 600 seconds")
	}
	if strings.TrimSpace(req.JSON) != "" && !json.Valid([]byte(req.JSON)) {
		return fmt.Errorf("lite request --json must be valid JSON")
	}
	for _, param := range req.Params {
		if !strings.Contains(param, "=") {
			return fmt.Errorf("lite request --param must use key=value")
		}
	}
	return nil
}

func ValidateLiteSessionTerminate(opts LiteSessionTerminateOptions) error {
	switch strings.TrimSpace(opts.Status) {
	case "succeeded", "failed", "interrupted":
	default:
		return fmt.Errorf("lite session terminate --status must be one of succeeded, failed, or interrupted")
	}
	return nil
}

func buildBackgroundStartCommand(target, taskID, query, runsDir string) string {
	metadataJSON := fmt.Sprintf(`{"target_id":%q}`, target)
	args := []string{
		pythonBinary,
		"/app/run_with_harness.py",
		"--runs-dir", normalizeRunsDir(runsDir),
		"start",
		taskIDFlag, taskID,
	}
	if query != "" {
		args = append(args, "--query", query)
	}

	quotedArgs := make([]string, 0, len(args))
	for _, arg := range args {
		quotedArgs = append(quotedArgs, shellQuote(arg))
	}

	return fmt.Sprintf(
		"mkdir -p /sandbox/logs %s && printf '%%s\\n' %s > %s && if [ -f /app/runtime.env ]; then . /app/runtime.env; fi && nohup %s >%s 2>&1 </dev/null &",
		shellQuote(path.Join(normalizeRunsDir(runsDir), taskID)),
		shellQuote(metadataJSON),
		shellQuote(taskMetadataPath(runsDir, taskID)),
		strings.Join(quotedArgs, " "),
		shellQuote(DefaultLogPath),
	)
}

func normalizeRunsDir(runsDir string) string {
	if strings.TrimSpace(runsDir) == "" {
		return DefaultRunsDir
	}
	return runsDir
}

func taskMetadataPath(runsDir, taskID string) string {
	return path.Join(normalizeRunsDir(runsDir), taskID, targetMetadataRel)
}

func buildLogsCommand(taskID, runsDir, agentRuntime string) string {
	parts := []string{
		"emit_file() { label=\"$1\"; path=\"$2\"; if [ -f \"$path\" ]; then printf '===== %s =====\\n' \"$label\"; cat \"$path\"; printf '\\n'; fi; }",
		"emit_file 'harness' " + shellQuote(DefaultLogPath),
	}
	if agentRuntime == "codex" {
		manifestPath := path.Join(normalizeRunsDir(runsDir), taskID, "manifest.json")
		python := strings.Join([]string{
			"import json,sys",
			"m=json.load(open(sys.argv[1]))",
			"ref=m.get('latest_log_ref') or {}",
			"pairs=(('codex stdout', ref.get('stdout_path')), ('codex stderr', ref.get('stderr_path')))",
			"[print(label+'\\t'+path) for label,path in pairs if path]",
		}, "; ")
		parts = append(parts,
			"manifest="+shellQuote(manifestPath),
			"if [ -f \"$manifest\" ]; then python3 -c "+shellQuote(python)+" \"$manifest\" | while IFS=\"$(printf '\\t')\" read -r label path; do emit_file \"$label\" \"$path\"; done; fi",
		)
	}
	return strings.Join(parts, "; ")
}

func tailLines(output string, limit int) string {
	if limit <= 0 || output == "" {
		return output
	}
	lines := strings.Split(output, "\n")
	if len(lines) <= limit {
		return output
	}
	return strings.Join(lines[len(lines)-limit:], "\n")
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'"'"'`) + "'"
}
