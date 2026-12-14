package local

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"xn--gckvb8fzb.com/glides/errs"
	"xn--gckvb8fzb.com/glides/services/config"
)

func testLocal(t *testing.T) *Local {
	t.Helper()

	st, err := New(config.Storage{ID: "l", Type: "Local", Local: config.StorageLocal{
		Path:      filepath.Join(t.TempDir(), "files"),
		PublicURI: "/media",
	}})
	if err != nil {
		t.Fatal(err)
	}
	if err = st.Startup(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Shutdown() })

	return st
}

func TestStartupNeedsAPath(t *testing.T) {
	st, err := New(config.Storage{ID: "l", Type: "Local"})
	if err != nil {
		t.Fatal(err)
	}
	if err = st.Startup(); !errors.Is(err, errs.ErrFilePathInvalid) {
		t.Errorf("Startup without a path = %v", err)
	}
}

func TestResolvePathStaysInsideTheBase(t *testing.T) {
	st := testLocal(t)

	for _, dest := range []string{"../x", "a/../../x", "../../etc/passwd"} {
		if _, err := st.resolvePath(dest); !errors.Is(err, errs.ErrFilePathInvalid) {
			t.Errorf("resolvePath(%q) = %v, want %v", dest, err, errs.ErrFilePathInvalid)
		}
	}

	for _, dest := range []string{"a/b.txt", "/a/b.txt", "a/../b.txt"} {
		got, err := st.resolvePath(dest)
		if err != nil || !strings.HasPrefix(got, st.cfg.Local.Path+string(os.PathSeparator)) {
			t.Errorf("resolvePath(%q) = %q, %v", dest, got, err)
		}
	}
}

func TestStoreGetDelete(t *testing.T) {
	st := testLocal(t)

	if err := st.StoreFile(strings.NewReader("hello"), "2026/10/hello.txt"); err != nil {
		t.Fatal(err)
	}

	url, abs, err := st.GetFileDownloadURL("2026/10/hello.txt")
	if err != nil || abs || url != "/media/2026/10/hello.txt" {
		t.Errorf("GetFileDownloadURL = %q, %v, %v", url, abs, err)
	}

	reader, err := st.GetFile("2026/10/hello.txt")
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(reader)
	reader.Close()
	if err != nil || string(body) != "hello" {
		t.Errorf("GetFile = %q, %v", body, err)
	}

	if err = st.DeleteFile("2026/10/hello.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err = st.GetFile("2026/10/hello.txt"); err == nil {
		t.Error("GetFile found a deleted file")
	}

	for _, dest := range []string{"", "../escape.txt"} {
		if err = st.StoreFile(strings.NewReader("x"), dest); !errors.Is(err, errs.ErrFilePathInvalid) {
			t.Errorf("StoreFile(%q) = %v", dest, err)
		}
	}
}

func TestLinksOutOfTheRootAreRejected(t *testing.T) {
	st := testLocal(t)

	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("outside"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(st.cfg.Local.Path, "escape")); err != nil {
		t.Fatal(err)
	}

	if reader, err := st.GetFile("escape/secret.txt"); err == nil {
		reader.Close()
		t.Error("GetFile followed a link out of the root")
	}
	if err := st.StoreFile(strings.NewReader("x"), "escape/new.txt"); err == nil {
		t.Error("StoreFile followed a link out of the root")
	}
	if _, err := os.Stat(filepath.Join(outside, "new.txt")); err == nil {
		t.Error("a file was written outside the root")
	}
	if err := st.DeleteFile("escape/secret.txt"); err == nil {
		t.Error("DeleteFile followed a link out of the root")
	}
}

func TestMethodsBeforeStartupAreUnavailable(t *testing.T) {
	st, err := New(config.Storage{ID: "l", Type: "Local", Local: config.StorageLocal{Path: t.TempDir()}})
	if err != nil {
		t.Fatal(err)
	}

	if err = st.StoreFile(strings.NewReader("x"), "a.txt"); !errors.Is(err, errs.ErrUnavailable) {
		t.Errorf("StoreFile before Startup = %v", err)
	}
	if _, err = st.GetFile("a.txt"); !errors.Is(err, errs.ErrUnavailable) {
		t.Errorf("GetFile before Startup = %v", err)
	}
	if err = st.Shutdown(); err != nil {
		t.Errorf("Shutdown before Startup = %v", err)
	}
}

func TestShutdownDuringFileOperations(t *testing.T) {
	st := testLocal(t)

	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			for j := range 50 {
				_ = st.StoreFile(strings.NewReader("x"), fmt.Sprintf("race/%d-%d.txt", i, j))
				if reader, err := st.GetFile(fmt.Sprintf("race/%d-%d.txt", i, j)); err == nil {
					reader.Close()
				}
			}
		})
	}
	if err := st.Shutdown(); err != nil {
		t.Error(err)
	}
	wg.Wait()

	if err := st.StoreFile(strings.NewReader("x"), "after.txt"); !errors.Is(err, errs.ErrUnavailable) {
		t.Errorf("StoreFile after Shutdown = %v", err)
	}
	if err := st.Shutdown(); err != nil {
		t.Errorf("a second Shutdown = %v", err)
	}
}
