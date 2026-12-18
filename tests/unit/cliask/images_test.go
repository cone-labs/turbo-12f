package cliask_test

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/cone-labs/turbo-12f/internal/cli"
	"github.com/cone-labs/turbo-12f/internal/omprpc"
	"github.com/cone-labs/turbo-12f/internal/project"
	"github.com/cone-labs/turbo-12f/internal/record"
	"github.com/cone-labs/turbo-12f/internal/record/recordtest"
	"github.com/cone-labs/turbo-12f/internal/roles/devops"
)

func makePNGFile(t *testing.T, dir, name string) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestAskImageFlagUsageAndValidationErrors(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	h := recordtest.New(t)
	home := h.Dir
	svg := filepath.Join(tmp, "icon.svg")
	if err := os.WriteFile(svg, []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`), 0o600); err != nil {
		t.Fatal(err)
	}
	pngPath := makePNGFile(t, tmp, "ok.png")
	prodDir := filepath.Join(tmp, "repo")
	if err := os.MkdirAll(prodDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := exec.Command("git", "init", "-q", prodDir).Run(); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name     string
		args     []string
		wantCode int
	}{
		{"empty-start", []string{"ask", "--home", home}, 2},
		{"missing-project-dir", []string{"ask", "--home", home, "build"}, 2},
		{"empty-answer", []string{"ask", "--home", home, "--request", "r-1"}, 2},
		{"resume-with-image", []string{"ask", "--home", home, "--request", "r-1", "--resume", "--image", pngPath}, 2},
		{"invalid-svg-image", []string{"ask", "--home", home, "--project-dir", prodDir, "--image", svg, "build"}, 1},
		{"too-many-images", []string{"ask", "--home", home, "--project-dir", prodDir, "--image", pngPath, "--image", pngPath, "--image", pngPath, "--image", pngPath, "--image", pngPath, "--image", pngPath}, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var out, errb bytes.Buffer
			code := cli.Main(tc.args, &out, &errb, cli.Deps{DB: h.DB})
			if code != tc.wantCode {
				t.Fatalf("code = %d, want %d; stderr=%q", code, tc.wantCode, errb.String())
			}
		})
	}
}

func TestAskImageOnlyStartAndAnswerReachTheModelViaCLI(t *testing.T) {
	h := recordtest.New(t)
	var sent [][]string
	deps := cli.Deps{DB: h.DB, AskSession: func(s omprpc.Spec) omprpc.Outcome {
		var names []string
		for _, img := range s.Images {
			names = append(names, img.Name)
		}
		sent = append(sent, names)
		return omprpc.Outcome{Status: omprpc.StatusError, Detail: "the model is down"}
	}}
	imgDir := t.TempDir()
	shot := makePNGFile(t, imgDir, "wireframe.png")
	prodDir := filepath.Join(t.TempDir(), "repo")
	cat, err := project.Embedded("web-app")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := devops.InitProject(prodDir, cat, "bakery-blog", ""); err != nil {
		t.Fatal(err)
	}

	var out, errb bytes.Buffer
	const reqID = "r-20261125-120000-aa11"
	code := cli.Main([]string{"ask", "--home", h.Dir, "--id", reqID, "--project-dir", prodDir, "--image", shot}, &out, &errb, deps)
	if code == 0 {
		t.Fatal("ask succeeded although the model session failed")
	}
	if len(sent) != 1 || !slices.Equal(sent[0], []string{"wireframe.png"}) {
		t.Fatalf("images sent to the model = %v, want [[wireframe.png]]", sent)
	}

	events, err := h.Events(reqID)
	if err != nil {
		t.Fatal(err)
	}
	var sawInput bool
	for _, ev := range events {
		if ev.Type == record.EvInput {
			rawImgs, ok := ev.Detail["images"].([]any)
			if !ok || len(rawImgs) != 1 {
				t.Fatalf("EvInput images = %#v, want 1", ev.Detail["images"])
			}
			sawInput = true
		}
	}
	if !sawInput {
		t.Fatalf("expected EvInput recorded for image-only start; events=%v", events)
	}

	stateDoc, err := h.DB.GetDoc(context.Background(), "context-state", reqID)
	if err != nil {
		t.Fatal(err)
	}
	var state struct {
		Messages []struct {
			Images []struct {
				Name string `json:"name"`
			} `json:"images"`
		} `json:"messages"`
	}
	if err := stateDoc.Decode(&state); err != nil {
		t.Fatal(err)
	}
	if len(state.Messages) == 0 || len(state.Messages[0].Images) != 1 || state.Messages[0].Images[0].Name != "wireframe.png" {
		t.Fatalf("state messages = %+v, want wireframe.png", state.Messages)
	}

	out.Reset()
	errb.Reset()
	shot2 := makePNGFile(t, imgDir, "detail.png")
	code = cli.Main([]string{"ask", "--home", h.Dir, "--request", reqID, "--image", shot2}, &out, &errb, deps)
	if code == 0 {
		t.Fatal("answer succeeded although the model session failed")
	}
	if len(sent) != 2 || !slices.Contains(sent[1], "detail.png") {
		t.Fatalf("images sent to the model = %v, want detail.png in the answer turn", sent)
	}
	events, err = h.Events(reqID)
	if err != nil {
		t.Fatal(err)
	}
	inputCount := 0
	for _, ev := range events {
		if ev.Type == record.EvInput {
			inputCount++
		}
	}
	if inputCount != 2 {
		t.Fatalf("EvInput count = %d, want 2 (start + --answer image-only)", inputCount)
	}
}
