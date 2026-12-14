package record_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/cone-labs/turbo-12f/internal/db"
	"github.com/cone-labs/turbo-12f/internal/record"
	"github.com/cone-labs/turbo-12f/internal/record/recordtest"
)

type bucket struct {
	mu sync.Mutex
	m  map[string][]byte
}

func (b *bucket) Get(_ context.Context, key string) ([]byte, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	d, ok := b.m[key]
	if !ok {
		return nil, db.ErrNotFound
	}
	return bytes.Clone(d), nil
}

func (b *bucket) Put(_ context.Context, key string, data []byte) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.m == nil {
		b.m = map[string][]byte{}
	}
	b.m[key] = bytes.Clone(data)
	return nil
}

func TestReadFilesReadsFilesWhoseBytesMovedToTheBucket(t *testing.T) {
	home := recordtest.New(t)
	report := []byte(`{"step":"ui-check","verdict":"pass"}`)
	shot := make([]byte, 300_000)
	for i := range shot {
		shot[i] = byte(i*7919 + i>>3)
	}
	files := map[string][]byte{"reports/0360-ui-check.json": report, "evidence/shot.png": shot, "empty.txt": {}}
	for p, data := range files {
		if _, err := home.WriteFile("request:r-1", p, data); err != nil {
			t.Fatalf("write %s: %v", p, err)
		}
	}
	b := &bucket{}
	if moved, _, err := home.DB.WithObjects(b).MoveBlobs(context.Background(), nil); err != nil || moved != len(files) {
		t.Fatalf("moved %d blobs, err %v", moved, err)
	}
	fresh, err := home.DB.WithSchema(home.DB.Schema())
	if err != nil {
		t.Fatal(err)
	}
	cold, err := record.Open(fresh.WithObjects(b), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	got, err := cold.ReadFiles("request:r-1", []string{"reports/0360-ui-check.json", "evidence/shot.png", "empty.txt", "missing.txt"})
	if err != nil {
		t.Fatal(err)
	}
	for p, want := range files {
		if !bytes.Equal(got[p], want) {
			t.Fatalf("%s: read %d bytes, want %d identical bytes", p, len(got[p]), len(want))
		}
	}
	if _, ok := got["missing.txt"]; ok {
		t.Fatal("a path with no file read as present")
	}
	if data, err := cold.ReadFile("request:r-1", "reports/0360-ui-check.json"); err != nil || !bytes.Equal(data, report) {
		t.Fatalf("ReadFile: %q, %v", data, err)
	}
}

func TestReadFilesReturnsCompressedAndRawFilesIntact(t *testing.T) {
	home := recordtest.New(t)
	transcript := []byte(strings.Repeat(`{"type":"message","text":"the same line again"}`+"\n", 50000))
	tiny := []byte("ok")
	png := make([]byte, 4096)
	for i := range png {
		png[i] = byte(i*7919 + i>>3)
	}
	files := map[string][]byte{"sessions/transcript.jsonl": transcript, "tiny.txt": tiny, "shot.bin": png}
	for p, data := range files {
		if _, err := home.WriteFile("request:r-1", p, data); err != nil {
			t.Fatalf("write %s: %v", p, err)
		}
	}
	got, err := home.ReadFiles("request:r-1", []string{"sessions/transcript.jsonl", "tiny.txt", "shot.bin"})
	if err != nil {
		t.Fatal(err)
	}
	for p, want := range files {
		if !bytes.Equal(got[p], want) {
			t.Fatalf("%s: read %d bytes, want %d identical bytes", p, len(got[p]), len(want))
		}
	}
}

func TestAMissingFileIsNamedAndStillMatchesErrNoFile(t *testing.T) {
	home := recordtest.New(t)
	for name, call := range map[string]func() error{
		"ReadFile": func() error { _, err := home.ReadFile("request:r-1", "reports/gone.json"); return err },
		"FileSum":  func() error { _, err := home.FileSum("request:r-1", "reports/gone.json"); return err },
	} {
		err := call()
		if !errors.Is(err, record.ErrNoFile) {
			t.Fatalf("%s: %v does not match record.ErrNoFile", name, err)
		}
		if msg := err.Error(); !strings.Contains(msg, "request:r-1") || !strings.Contains(msg, "reports/gone.json") {
			t.Fatalf("%s: %q names neither the scope nor the path", name, msg)
		}
	}
}

func TestADamagedChunkKeepsItsCauseMatchable(t *testing.T) {
	home := recordtest.New(t)
	sum, err := home.WriteFile("request:r-1", "notes.txt", []byte("hello"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := home.DB.Exec(context.Background(), `UPDATE blob_chunks SET data = $2, encoding = 'gzip' WHERE sha256 = $1`, sum, []byte("this is not gzip data at all")); err != nil {
		t.Fatal(err)
	}
	_, err = home.ReadFile("request:r-1", "notes.txt")
	if !errors.Is(err, gzip.ErrHeader) {
		t.Fatalf("got %v, want a wrapped gzip.ErrHeader", err)
	}
	if !strings.Contains(err.Error(), "file notes.txt is damaged in the database") {
		t.Fatalf("got %q", err)
	}
}
