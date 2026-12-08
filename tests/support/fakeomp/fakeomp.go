package fakeomp

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	maxLoopTurns = 2000
	spinPause    = 5 * time.Millisecond
	rateError    = `429 {"type":"error","error":{"type":"rate_limit_error",` +
		`"message":"Number of request tokens has exceeded your per-minute rate limit"}}`
)

type exitStatus int

type frame = map[string]any

func Main(args []string, env func(string) string, stdin io.Reader, stdout, stderr io.Writer) int {
	return run(args, env, stdin, stdout, stderr, time.Sleep, func(dir string) { _ = os.Chdir(dir) }, nil)
}

func run(args []string, env func(string) string, stdin io.Reader, stdout, stderr io.Writer,
	sleep func(time.Duration), chdir func(string), killed <-chan struct{}) (code int) {
	f := &fake{
		args: args, env: env, out: stdout, errw: stderr, sleep: sleep, chdir: chdir,
		in: newLineReader(stdin, killed), mode: env("FAKE_OMP_MODE"), logPath: env("FAKE_OMP_LOG"),
	}
	defer func() {
		switch v := recover().(type) {
		case nil:
		case exitStatus:
			code = int(v)
		default:
			panic(v)
		}
	}()
	f.run()
	return 0
}

type fake struct {
	args    []string
	env     func(string) string
	out     io.Writer
	errw    io.Writer
	sleep   func(time.Duration)
	chdir   func(string)
	in      *lineReader
	mode    string
	logPath string

	hostTools   []string
	builtin     []string
	steps       []map[string]any
	haveSteps   bool
	firstPrompt *string
	nextStep    int
	badSent     bool
	prompts     int
	promptID    any
	active      bool
	callN       int
	currentCall string
	uiPending   func()
	uiSent      bool
	errorText   *string
	lastBad     bool
	callTool    any
	toolsSent   bool
	toolNames   map[string]any
}

func (f *fake) die(code int, format string, a ...any) {
	fmt.Fprintf(f.errw, format+"\n", a...)
	panic(exitStatus(code))
}

func (f *fake) emit(obj frame) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(obj)
	if _, err := f.out.Write(buf.Bytes()); err != nil {
		panic(exitStatus(141))
	}
	if ms, _ := strconv.Atoi(f.env("FAKE_OMP_PAUSE_MS")); ms > 0 {
		f.sleep(time.Duration(ms) * time.Millisecond)
	}
}

func (f *fake) log(record frame) {
	if f.logPath == "" {
		return
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(record)
	file, err := os.OpenFile(f.logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		f.die(1, "fake omp: cannot write the log: %v", err)
	}
	defer file.Close()
	_, _ = file.Write(buf.Bytes())
}

func decode(text string, v any) error {
	dec := json.NewDecoder(strings.NewReader(text))
	dec.UseNumber()
	return dec.Decode(v)
}

type lineReader struct {
	lines  chan string
	killed <-chan struct{}
}

type lineState int

const (
	haveLine lineState = iota
	noLine
	endOfInput
)

func newLineReader(r io.Reader, killed <-chan struct{}) *lineReader {
	lr := &lineReader{lines: make(chan string, 4096), killed: killed}
	go func() {
		defer close(lr.lines)
		br := bufio.NewReader(r)
		for {
			line, err := br.ReadString('\n')
			if line != "" {
				select {
				case lr.lines <- line:
				case <-killed:
					return
				}
			}
			if err != nil {
				return
			}
		}
	}()
	return lr
}

func (lr *lineReader) readline(wait bool) (string, lineState) {
	if !wait {
		select {
		case line, ok := <-lr.lines:
			if !ok {
				return "", endOfInput
			}
			return line, haveLine
		default:
			return "", noLine
		}
	}
	select {
	case line, ok := <-lr.lines:
		if !ok {
			return "", endOfInput
		}
		return line, haveLine
	case <-lr.killed:
		panic(exitStatus(137))
	}
}

func (f *fake) runDelegate(text string) map[string]any {
	words, err := shellSplit(f.env("FAKE_OMP_DELEGATE"))
	if err != nil || len(words) == 0 {
		f.die(1, "fake omp: bad FAKE_OMP_DELEGATE: %v", err)
	}
	cmd := exec.Command(words[0], words[1:]...)
	cmd.Stdin = strings.NewReader(text)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		exit, ok := err.(*exec.ExitError)
		if !ok {
			f.die(1, "fake omp: cannot run the delegate: %v", err)
		}
		f.errw.Write(stderr.Bytes())
		fmt.Fprintf(f.errw, "fake omp: delegate exited %d\n", exit.ExitCode())
		panic(exitStatus(4))
	}
	var step map[string]any
	if err := decode(stdout.String(), &step); err != nil {
		f.die(1, "fake omp: delegate printed no JSON step: %v", err)
	}
	return step
}

func (f *fake) scriptSteps() []map[string]any {
	if f.haveSteps {
		return f.steps
	}
	script, delegate := f.env("FAKE_OMP_SCRIPT"), f.env("FAKE_OMP_DELEGATE")
	switch {
	case script != "":
		data, err := os.ReadFile(script)
		if err == nil {
			err = decode(string(data), &f.steps)
		}
		if err != nil {
			f.die(1, "fake omp: cannot read FAKE_OMP_SCRIPT: %v", err)
		}
	case delegate != "":
		prompt := ""
		if f.firstPrompt != nil {
			prompt = *f.firstPrompt
		}
		f.steps = []map[string]any{f.runDelegate(prompt)}
	default:
		f.steps = []map[string]any{{"tool": "done", "args": map[string]any{}}}
	}
	f.haveSteps = true
	return f.steps
}

func (f *fake) respond(in frame, data frame) {
	out := frame{"id": in["id"], "type": "response", "command": in["type"], "success": true}
	if len(data) > 0 {
		out["data"] = data
	}
	f.emit(out)
}

func (f *fake) turn() {
	f.emit(frame{"type": "turn_start"})
	f.thinking()
	if cost := f.env("FAKE_OMP_COST"); cost != "" {
		f.emit(frame{"type": "message_end", "message": assistantMessage(cost)})
	}
	if cost := f.env("FAKE_OMP_WARM_COST"); cost != "" {
		f.emit(frame{"type": "cache_warming_end", "phase": "idle", "provider": "fake", "model": "model",
			"outcome": "miss", "usage": usage(cost)})
	}
	f.emit(frame{"type": "turn_end"})
}

// thinking replays FAKE_OMP_THINKING, a JSON list of {"text", "stream"}: each thought is one assistant message whose
// thinking block is streamed (thinking_start, thinking_end) unless "stream" is false, then ended with the full message.
func (f *fake) thinking() {
	text := f.env("FAKE_OMP_THINKING")
	if text == "" {
		return
	}
	var items []map[string]any
	if err := decode(text, &items); err != nil {
		f.die(1, "fake omp: bad FAKE_OMP_THINKING: %v", err)
	}
	for i, item := range items {
		id := fmt.Sprintf("msg-%d", i+1)
		thought, _ := item["text"].(string)
		message := frame{"role": "assistant", "model": "fake-model", "content": []any{frame{"type": "thinking", "thinking": thought}}}
		f.emit(frame{"type": "message_start", "messageId": id, "message": frame{"role": "assistant"}})
		if stream, ok := item["stream"].(bool); !ok || stream {
			f.emit(frame{"type": "message_update", "messageId": id, "message": message,
				"assistantMessageEvent": frame{"type": "thinking_start", "contentIndex": 0}})
			f.emit(frame{"type": "message_update", "messageId": id, "message": message,
				"assistantMessageEvent": frame{"type": "thinking_end", "contentIndex": 0, "content": thought}})
		}
		f.emit(frame{"type": "message_end", "messageId": id, "message": message})
	}
}

func usage(cost string) frame {
	total := json.Number(cost)
	return frame{"input": 10, "output": 5, "reasoningTokens": 4, "cacheRead": 3, "cacheWrite": 2,
		"orchestration": frame{"cacheRead": 1}, "cost": frame{"input": total, "output": 0, "total": total}}
}

func assistantMessage(cost string) frame {
	return frame{"role": "assistant", "model": "fake-model", "content": []any{}, "stopReason": "stop", "usage": usage(cost)}
}

func (f *fake) finish(status string) {
	f.active = false
	f.currentCall = ""
	f.emit(frame{"type": "prompt_result", "id": f.promptID, "agentInvoked": true,
		"status": status, "sessionSettled": true})
	f.emit(frame{"type": "session_settled"})
}

func (f *fake) handle(in frame) {
	f.log(frame{"frame": in, "pid": os.Getpid()})
	kind, _ := in["type"].(string)
	switch kind {
	case "set_host_tools":
		f.hostTools = []string{}
		tools, _ := in["tools"].([]any)
		for _, t := range tools {
			tool, _ := t.(map[string]any)
			name, _ := tool["name"].(string)
			f.hostTools = append(f.hostTools, name)
		}
		f.respond(in, frame{"toolNames": f.hostTools})
	case "get_state":
		dump := []any{}
		for _, name := range append(append([]string{}, f.builtin...), f.hostTools...) {
			dump = append(dump, frame{"name": name, "description": ""})
		}
		f.respond(in, frame{"systemPrompt": []any{"fake omp system prompt"}, "dumpTools": dump,
			"model": "fake/model", "sessionId": "fake-session"})
	case "abort":
		f.respond(in, nil)
		if f.active {
			f.finish("aborted")
		}
	case "prompt":
		f.onPrompt(in)
	case "host_tool_result":
		f.onResult(in)
	case "extension_ui_response":
		if f.uiPending != nil {
			resume := f.uiPending
			f.uiPending = nil
			resume()
		}
	}
}

func (f *fake) onPrompt(in frame) {
	f.respond(in, nil)
	f.prompts++
	f.promptID = in["id"]
	if f.firstPrompt == nil {
		message, _ := in["message"].(string)
		f.firstPrompt = &message
	}
	f.active = true
	f.emit(frame{"type": "agent_start"})
	if f.prompts == 1 && f.env("FAKE_OMP_NOISE") != "" {
		f.emit(frame{"type": "extension_error", "event": "tool_call", "extensionPath": "/ext/guard.ts", "error": "boom"})
	}
	switch {
	case f.mode == "rate-limit" && f.prompts == 1 && f.claimRateLimit():
		f.rateLimit()
	case f.mode == "supersede" && f.prompts == 1 && f.claim("supersede"):
		cmd := exec.Command("sh", "-c", f.env("FAKE_OMP_BEFORE_CALL"))
		cmd.Stdout, cmd.Stderr = f.out, f.errw
		if err := cmd.Run(); err != nil {
			f.die(1, "fake omp: FAKE_OMP_BEFORE_CALL failed: %v", err)
		}
		if f.chdir != nil {
			f.chdir("/")
		}
		f.startCall()
	case f.mode == "loop":
		f.spin()
	case f.mode == "never" || (f.mode == "silent" && f.prompts == 1):
		f.turn()
		f.finish("completed")
	default:
		f.startCall()
	}
}

func (f *fake) spin() {
	for range maxLoopTurns {
		f.turn()
		f.sleep(spinPause)
		line, state := f.in.readline(false)
		for state == haveLine {
			f.handle(f.parse(line))
			if !f.active {
				return
			}
			line, state = f.in.readline(false)
		}
		if state == endOfInput {
			return
		}
	}
	f.finish("completed")
}

func (f *fake) parse(line string) frame {
	var in frame
	if err := decode(line, &in); err != nil {
		f.die(1, "fake omp: input is not a JSON object: %v", err)
	}
	return in
}

func (f *fake) claim(name string) bool {
	return f.claimFile(filepath.Join(f.env("FAKE_OMP_STATE"), name))
}

func (f *fake) claimFile(path string) bool {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		if os.IsExist(err) {
			return false
		}
		f.die(1, "fake omp: cannot claim %s: %v", path, err)
	}
	file.Close()
	return true
}

func (f *fake) claimRateLimit() bool {
	limits := f.env("FAKE_OMP_RATE_LIMITS")
	if limits == "" {
		return true
	}
	n, err := strconv.Atoi(limits)
	if err != nil {
		f.die(1, "fake omp: bad FAKE_OMP_RATE_LIMITS: %v", err)
	}
	for i := range n {
		if f.claim(fmt.Sprintf("rate-limit-%d", i)) {
			return true
		}
	}
	return false
}

func (f *fake) rateLimit() {
	text := f.env("FAKE_OMP_RATE_ERROR")
	if text == "" {
		text = rateError
	}
	message := frame{"role": "assistant", "model": "fake-model", "content": []any{}, "stopReason": "error", "errorMessage": text,
		"usage": frame{"input": 0, "output": 0, "cacheRead": 0, "cacheWrite": 0, "totalTokens": 0, "cost": frame{"total": 0}}}
	f.emit(frame{"type": "turn_start"})
	f.emit(frame{"type": "message_end", "message": message})
	f.emit(frame{"type": "turn_end", "message": message, "toolResults": []any{}})
	style := f.env("FAKE_OMP_RATE_STYLE")
	if style == "" {
		style = "retry"
	}
	if style == "stop" {
		f.finish("completed")
		return
	}
	f.emit(frame{"type": "auto_retry_start", "attempt": 1, "maxAttempts": 3, "delayMs": 1, "errorMessage": text})
	if style == "stall" {
		f.spin()
		return
	}
	if style == "recovered" {
		f.emit(frame{"type": "auto_retry_end", "success": true, "attempt": 2})
		f.finish("completed")
		return
	}
	f.emit(frame{"type": "auto_retry_end", "success": false, "attempt": 3, "finalError": text})
}

func (f *fake) startCall() {
	f.turn()
	f.builtinTools()
	if f.mode == "ui" && !f.uiSent {
		f.uiSent = true
		f.uiPending = f.emitCall
		f.emit(frame{"type": "extension_ui_request", "id": "ui_1", "method": "confirm",
			"title": "Proceed?", "message": "fake omp asks a question"})
		return
	}
	f.emitCall()
}

func (f *fake) builtinTools() {
	text := f.env("FAKE_OMP_TOOLS")
	if text == "" || f.toolsSent {
		return
	}
	f.toolsSent = true
	var items []map[string]any
	if err := decode(text, &items); err != nil {
		f.die(1, "fake omp: bad FAKE_OMP_TOOLS: %v", err)
	}
	f.toolNames = map[string]any{}
	for _, item := range items {
		if id, ok := item["start"]; ok {
			f.toolNames[fmt.Sprint(id)] = item["tool"]
			args, _ := item["args"].(map[string]any)
			if args == nil {
				args = map[string]any{}
			}
			f.emit(frame{"type": "tool_execution_start", "toolCallId": id, "toolName": item["tool"],
				"args": args, "intent": "fake"})
			continue
		}
		id := item["end"]
		isError, _ := item["error"].(bool)
		output, ok := item["output"].(string)
		if !ok {
			output = "fake result"
		}
		f.emit(frame{"type": "tool_execution_end", "toolCallId": id, "toolName": f.toolNames[fmt.Sprint(id)],
			"isError": isError, "result": frame{"content": []any{frame{"type": "text", "text": output}}}})
	}
}

func (f *fake) emitCall() {
	steps := f.scriptSteps()
	if f.env("FAKE_OMP_DELEGATE") != "" && f.env("FAKE_OMP_SCRIPT") == "" && f.errorText != nil && !f.lastBad {
		f.steps = append(steps, f.runDelegate("TOOL ERROR: "+*f.errorText))
		steps = f.steps
		f.nextStep = len(steps) - 1
	}
	f.errorText = nil
	step := steps[min(f.nextStep, len(steps)-1)]
	args, _ := step["args"].(map[string]any)
	if args == nil {
		args = map[string]any{}
	}
	f.lastBad = false
	if f.mode == "bad-then-good" && !f.badSent {
		f.badSent = true
		f.lastBad = true
		args = map[string]any{"wrong": true}
	} else {
		f.nextStep++
	}
	f.callN++
	f.currentCall = fmt.Sprintf("host_%d", f.callN)
	f.callTool = step["tool"]
	f.emit(frame{"type": "tool_execution_start", "toolCallId": fmt.Sprintf("tc_%d", f.callN),
		"toolName": step["tool"], "args": args})
	f.emit(frame{"type": "host_tool_call", "id": f.currentCall, "toolCallId": fmt.Sprintf("tc_%d", f.callN),
		"toolName": step["tool"], "arguments": args})
}

func (f *fake) onResult(in frame) {
	if id, _ := in["id"].(string); id != f.currentCall {
		return
	}
	f.currentCall = ""
	text := ""
	result, _ := in["result"].(map[string]any)
	if content, _ := result["content"].([]any); len(content) > 0 {
		first, _ := content[0].(map[string]any)
		text, _ = first["text"].(string)
	}
	isError, _ := in["isError"].(bool)
	id := fmt.Sprintf("tc_%d", f.callN)
	f.emit(frame{"type": "tool_execution_end", "toolCallId": id, "toolName": f.callTool, "isError": isError,
		"result": frame{"content": []any{frame{"type": "text", "text": text}}}})
	if isError {
		f.errorText = &text
		f.startCall()
		return
	}
	if f.env("FAKE_OMP_DELEGATE_RESULTS") != "" && f.env("FAKE_OMP_DELEGATE") != "" && f.env("FAKE_OMP_SCRIPT") == "" {
		if step := f.runDelegate("TOOL RESULT: " + text); step["tool"] != nil && step["tool"] != "" {
			f.steps = append(f.scriptSteps(), step)
			f.nextStep = len(f.steps) - 1
			f.startCall()
			return
		}
	}
	f.finish("completed")
}

func (f *fake) run() {
	if rejectUnknownFlags(f.args, f.errw) {
		panic(exitStatus(2))
	}
	if i := indexOf(f.args, "--tools"); i >= 0 && i+1 < len(f.args) {
		for name := range strings.SplitSeq(f.args[i+1], ",") {
			if name != "" {
				f.builtin = append(f.builtin, name)
			}
		}
	}
	argv := f.args
	if argv == nil {
		argv = []string{}
	}
	f.log(frame{"argv": argv, "pid": os.Getpid(), "ts": float64(time.Now().UnixNano()) / 1e9,
		"role": f.env("T12_ROLE"), "session": f.env("T12_SESSION")})
	f.snapshot()
	if f.env("FAKE_OMP_NOISE") != "" {
		io.WriteString(f.out, "fake omp: warming up (not JSON)\n[1, 2]\n")
	}
	f.emit(frame{"type": "ready", "protocolVersion": 1})
	if f.mode == "crash" {
		var lines, width int
		fmt.Sscanf(f.env("FAKE_OMP_STDERR_NOISE"), "%dx%d", &lines, &width)
		for i := range lines {
			fmt.Fprintf(f.errw, "noise %03d %s\n", i, strings.Repeat("x", width))
		}
		fmt.Fprintln(f.errw, "fake omp crashed: no model configured")
		panic(exitStatus(3))
	}
	for {
		line, state := f.in.readline(true)
		if state == endOfInput {
			if f.mode == "stubborn" {
				<-f.in.killed
			}
			return
		}
		if strings.TrimSpace(line) == "" {
			continue
		}
		f.handle(f.parse(line))
	}
}

func (f *fake) snapshot() {
	dir := f.env("FAKE_OMP_SNAPSHOT")
	if dir == "" {
		return
	}
	for _, flag := range []string{"--system-prompt", "-e", "--config"} {
		i := indexOf(f.args, flag)
		if i < 0 || i+1 >= len(f.args) {
			continue
		}
		data, err := os.ReadFile(f.args[i+1])
		if err == nil {
			err = os.WriteFile(filepath.Join(dir, f.env("T12_SESSION")+"."+strings.TrimLeft(flag, "-")), data, 0o644)
		}
		if err != nil {
			f.die(1, "fake omp: cannot snapshot %s: %v", flag, err)
		}
	}
}

func indexOf(list []string, want string) int {
	for i, s := range list {
		if s == want {
			return i
		}
	}
	return -1
}

func shellSplit(s string) ([]string, error) {
	var words []string
	var word strings.Builder
	inWord := false
	runes := []rune(s)
	for i := 0; i < len(runes); i++ {
		switch r := runes[i]; {
		case r == ' ' || r == '\t' || r == '\n':
			if inWord {
				words = append(words, word.String())
				word.Reset()
				inWord = false
			}
		case r == '\'':
			inWord = true
			i++
			for ; i < len(runes) && runes[i] != '\''; i++ {
				word.WriteRune(runes[i])
			}
			if i == len(runes) {
				return nil, fmt.Errorf("no closing quotation")
			}
		case r == '"':
			inWord = true
			i++
			for ; i < len(runes) && runes[i] != '"'; i++ {
				if runes[i] == '\\' && i+1 < len(runes) && (runes[i+1] == '"' || runes[i+1] == '\\') {
					i++
				}
				word.WriteRune(runes[i])
			}
			if i == len(runes) {
				return nil, fmt.Errorf("no closing quotation")
			}
		case r == '\\':
			inWord = true
			i++
			if i == len(runes) {
				return nil, fmt.Errorf("no escaped character")
			}
			word.WriteRune(runes[i])
		default:
			inWord = true
			word.WriteRune(r)
		}
	}
	if inWord {
		words = append(words, word.String())
	}
	return words, nil
}
