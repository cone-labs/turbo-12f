package agyrpc_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/huyle-gradion/turbo-12f/internal/agyrpc"
	"github.com/huyle-gradion/turbo-12f/internal/omprpc"
	"github.com/huyle-gradion/turbo-12f/tests/support/fakeomp"
)

type panicStarter struct{ t *testing.T }

func (s panicStarter) Start([]string, string, []string) (omprpc.Proc, error) {
	s.t.Fatal("agy process must not be spawned when image attachment is invalid")
	return nil, nil
}

type capturingStarter struct {
	inner *fakeStarter
	argv  []string
	env   []string
}

func (s *capturingStarter) Start(argv []string, dir string, env []string) (omprpc.Proc, error) {
	s.argv = append([]string(nil), argv...)
	s.env = append([]string(nil), env...)
	return s.inner.Start(argv, dir, env)
}

func TestRunWorkerStagesImagesForAgyReadFile(t *testing.T) {
	t.Parallel()
	imgBytes := []byte("fake-png-bytes-123")
	var capturedPrompt string
	var stagedDir string

	var st *capturingStarter
	st = &capturingStarter{
		inner: &fakeStarter{t: t, script: func(t *testing.T, p *fakeProc, in <-chan map[string]any) {
			emit(p, map[string]any{
				"event": "init",
				"init":  map[string]any{"model": "gemini-4-hydrogen", "tools": []any{"read_file", "finish"}},
			})
			msg := <-in
			if m, ok := msg["message"].(map[string]any); ok {
				capturedPrompt, _ = m["content"].(string)
			}
			for _, kv := range st.env {
				if dir, ok := strings.CutPrefix(kv, agyrpc.AttachedImagesDirEnv+"="); ok {
					stagedDir = dir
				}
			}
			if stagedDir == "" {
				t.Error("expected T12_ATTACHED_IMAGES_DIR in env")
				return
			}
			stagedPath := filepath.Join(stagedDir, "01-shot.png")
			got, err := os.ReadFile(stagedPath)
			if err != nil {
				t.Errorf("read staged image %s: %v", stagedPath, err)
			} else if !bytes.Equal(got, imgBytes) {
				t.Errorf("staged image bytes = %q, want %q", got, imgBytes)
			}
			emit(p, map[string]any{
				"event": "result",
				"result": map[string]any{
					"status": "SUCCESS", "num_turns": 1,
					"structured_output": map[string]any{
						"tool": "explain_answer",
						"args": map[string]any{"answer": "I read the screenshot."},
					},
				},
			})
		}},
	}

	out := agyrpc.RunWorker(omprpc.Spec{
		Argv:       []string{"agy", "--input-format", "stream-json"},
		Dir:        t.TempDir(),
		Prompt:     "Inspect screenshot",
		Images:     []omprpc.Image{{Name: "../shot.png", MIMEType: "image/png", Data: imgBytes}},
		Timeout:    10 * time.Second,
		Transcript: filepath.Join(t.TempDir(), "transcript.jsonl"),
		Starter:    st,
		Clock:      fakeomp.NewClock(),
		OnCall: func(name string, args map[string]any) (bool, string, bool) {
			return name == "explain_answer", "ok", true
		},
	})
	if out.Status != omprpc.StatusAccepted {
		t.Fatalf("status = %s (%s), want accepted", out.Status, out.Detail)
	}
	if stagedDir == "" {
		t.Fatal("stagedDir was not set")
	}
	foundAddDir := false
	for i := 0; i+1 < len(st.argv); i++ {
		if st.argv[i] == "--add-dir" && st.argv[i+1] == stagedDir {
			foundAddDir = true
			break
		}
	}
	if !foundAddDir {
		t.Fatalf("argv %v missing --add-dir %s", st.argv, stagedDir)
	}
	if !strings.Contains(capturedPrompt, filepath.Join(stagedDir, "01-shot.png")) || !strings.Contains(capturedPrompt, "read_file") {
		t.Fatalf("prompt %q should list staged image path and read_file instruction", capturedPrompt)
	}
	if _, err := os.Stat(stagedDir); !os.IsNotExist(err) {
		t.Fatalf("expected stagedDir %s to be removed after RunWorker, stat err=%v", stagedDir, err)
	}
}

func TestRunWorkerHandsAgyAPromptTooLongForOneInputLineAsAFile(t *testing.T) {
	t.Parallel()
	prompt := strings.Repeat("Review <this> & that line.\n", 3000)
	var sent, staged string
	var st *capturingStarter
	st = &capturingStarter{inner: &fakeStarter{t: t, script: func(t *testing.T, p *fakeProc, in <-chan map[string]any) {
		msg := <-in
		if m, ok := msg["message"].(map[string]any); ok {
			sent, _ = m["content"].(string)
		}
		for i := 0; i+1 < len(st.argv); i++ {
			if st.argv[i] == "--add-dir" {
				if b, err := os.ReadFile(filepath.Join(st.argv[i+1], "prompt.md")); err == nil {
					staged = string(b)
				}
			}
		}
		emit(p, map[string]any{"event": "result", "result": map[string]any{
			"status": "SUCCESS", "structured_output": map[string]any{"tool": "done", "args": map[string]any{}},
		}})
	}}}
	out := agyrpc.RunWorker(omprpc.Spec{
		Argv: []string{"agy"}, Dir: t.TempDir(), Prompt: prompt, Timeout: 10 * time.Second,
		Transcript: filepath.Join(t.TempDir(), "transcript.jsonl"), Starter: st, Clock: fakeomp.NewClock(),
		OnCall: func(string, map[string]any) (bool, string, bool) { return true, "ok", true },
	})
	if out.Status != omprpc.StatusAccepted {
		t.Fatalf("status = %s (%s), want accepted", out.Status, out.Detail)
	}
	if staged != prompt {
		t.Fatalf("the --add-dir prompt file holds %d bytes, want the %d-byte prompt", len(staged), len(prompt))
	}
	if len(sent) > 1000 || !strings.Contains(sent, "prompt.md") || !strings.Contains(sent, "read_file") {
		t.Fatalf("inline message = %q, want a short pointer to prompt.md", sent)
	}
}

func TestRunWorkerRejectsInvalidImageAttachment(t *testing.T) {
	t.Parallel()
	out := agyrpc.RunWorker(omprpc.Spec{
		Argv:       []string{"agy"},
		Dir:        t.TempDir(),
		Prompt:     "Inspect screenshot",
		Images:     []omprpc.Image{{Name: "empty.png", MIMEType: "image/png", Data: nil}},
		Timeout:    10 * time.Second,
		Transcript: filepath.Join(t.TempDir(), "transcript.jsonl"),
		Starter:    panicStarter{t},
		Clock:      fakeomp.NewClock(),
	})
	if out.Status != omprpc.StatusError {
		t.Fatalf("status = %s, want error", out.Status)
	}
	if !strings.Contains(strings.ToLower(out.Detail), "image") {
		t.Fatalf("detail %q should mention image attachment error", out.Detail)
	}
}
