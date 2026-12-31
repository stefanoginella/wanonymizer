package dump_test

import (
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/dump"
)

// copyFile copies dump.sql to copy.sql in a new folder, and calls during
// while the output is unfinished.
func copyFile(t *testing.T, during func(folder string)) (folder string, err error) {
	t.Helper()
	folder = t.TempDir()
	input := filepath.Join(folder, "dump.sql")
	if err := os.WriteFile(input, []byte("CREATE TABLE `t` (`a` int);\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	rules := func(columns []dump.Column) []dump.Change {
		during(folder)
		return make([]dump.Change, len(columns))
	}
	_, err = dump.CopyFile(input, filepath.Join(folder, "copy.sql"), false, rules)
	return folder, err
}

// otherFiles returns the files in the folder, without the dump.
func otherFiles(t *testing.T, folder string) []os.DirEntry {
	t.Helper()
	files, err := os.ReadDir(folder)
	if err != nil {
		t.Fatal(err)
	}
	var others []os.DirEntry
	for _, file := range files {
		if file.Name() != "dump.sql" {
			others = append(others, file)
		}
	}
	return others
}

// M-003 D-14
func TestUnfinishedOutputHasAnotherNameAndOnlyItsOwnerCanReadIt(t *testing.T) {
	folder, err := copyFile(t, func(folder string) {
		files := otherFiles(t, folder)
		if len(files) != 1 || files[0].Name() == "copy.sql" {
			t.Fatalf("the files next to the dump are %v, want one with another name than copy.sql", files)
		}
		info, err := files[0].Info()
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode() != 0o600 {
			t.Errorf("the mode of the unfinished file is %v, want -rw-------", info.Mode())
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if files := otherFiles(t, folder); len(files) != 1 || files[0].Name() != "copy.sql" {
		t.Errorf("the files next to the dump are %v, want only copy.sql", files)
	}
}

// M-003 D-14
func TestSignalStopsTheRunAndLeavesNoFile(t *testing.T) {
	for _, s := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT} {
		t.Run(s.String(), func(t *testing.T) {
			received := make(chan os.Signal, 1)
			signal.Notify(received, s)
			defer signal.Stop(received)

			folder, err := copyFile(t, func(string) {
				if err := syscall.Kill(os.Getpid(), s); err != nil {
					t.Fatal(err)
				}
				<-received
				signal.Stop(received) // It waits until CopyFile has the signal too.
			})

			if err == nil {
				t.Error("the run did not stop")
			}
			if files := otherFiles(t, folder); len(files) != 0 {
				t.Errorf("the run left %v", files)
			}
		})
	}
}

// M-003.AC-08
func TestFileThatGetsTheNameOfTheOutputDuringTheRunStays(t *testing.T) {
	folder, err := copyFile(t, func(folder string) {
		if err := os.WriteFile(filepath.Join(folder, "copy.sql"), []byte("other"), 0o600); err != nil {
			t.Fatal(err)
		}
	})
	if err == nil {
		t.Error("the run did not stop")
	}
	if files := otherFiles(t, folder); len(files) != 1 {
		t.Errorf("the files next to the dump are %v, want only copy.sql", files)
	}
	content, err := os.ReadFile(filepath.Join(folder, "copy.sql")) //nolint:gosec // a file of the test
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "other" {
		t.Errorf("copy.sql holds %q, want %q", content, "other")
	}
}
