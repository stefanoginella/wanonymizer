package dump_test

import (
	"bytes"
	"errors"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"

	"github.com/stefanoginella/wanonymizer/internal/dump"
)

const oldReport = "old report"

// copiedWithOldReport copies a small dump in a new folder, which then also
// has an old report. WriteReport may replace the old one.
func copiedWithOldReport(t *testing.T) *dump.Files {
	t.Helper()
	folder := t.TempDir()
	files := &dump.Files{
		Input:  filepath.Join(folder, "dump.sql"),
		Output: filepath.Join(folder, "copy.sql"),
		Report: filepath.Join(folder, "report.json"),
		Force:  true,
	}
	for path, content := range map[string]string{files.Input: "CREATE TABLE `t` (`a` text);\n", files.Report: oldReport} {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := files.Copy(func([]dump.Column) *dump.TableRules { return &dump.TableRules{Users: true} }); err != nil {
		t.Fatal(err)
	}
	return files
}

// checkOldReport fails when the old report changed, or when the folder has
// another file than the dump, its copy, and the old report.
func checkOldReport(t *testing.T, files *dump.Files) {
	t.Helper()
	entries, err := os.ReadDir(filepath.Dir(files.Report))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 {
		t.Errorf("the folder has the files %v, want only the dump, its copy, and the old report", entries)
	}
	content, err := os.ReadFile(files.Report)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != oldReport {
		t.Errorf("the old report now has %d bytes that start with %.20q, want %q", len(content), content, oldReport)
	}
}

// The limit for the size of a file stops the report in the middle, at the
// same byte in each run, as a full disk would.
//
// Risk: a part of a report looks like a complete one.
//
// M-004.AC-08 (F-19)
func TestReportGetsItsNameOnlyWhenItIsComplete(t *testing.T) {
	files := copiedWithOldReport(t)
	var before syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_FSIZE, &before); err != nil {
		t.Fatal(err)
	}
	low := before
	low.Cur = 1 << 20
	if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &low); err != nil {
		t.Fatal(err)
	}

	err := files.WriteReport(bytes.Repeat([]byte("a"), 2<<20))

	if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &before); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(err, syscall.EFBIG) {
		t.Errorf("the error is %v, want %v", err, syscall.EFBIG)
	}
	checkOldReport(t, files)
}

// M-004.AC-08 (F-19)
func TestOnlyTheOwnerCanReadAReportThatReplacesAnOpenOne(t *testing.T) {
	files := copiedWithOldReport(t)
	if err := os.Chmod(files.Report, 0o644); err != nil { //nolint:gosec // the mode that the new report must not keep
		t.Fatal(err)
	}

	if err := files.WriteReport([]byte("new report")); err != nil {
		t.Fatal(err)
	}

	info, err := os.Stat(files.Report)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode() != 0o600 {
		t.Errorf("the mode of the new report is %v, want -rw-------", info.Mode())
	}
}

// Signals come one after the other for as long as WriteReport runs. One that
// comes only at the very end is too late, and then the report is complete. So
// after a success, the test tries again with a report of double size. The
// first size is enough on most computers, and the last one also on a slow one
// with a single processor.
//
// M-004.AC-08 (F-19)
func TestSignalStopsTheReportAndKeepsTheOldOne(t *testing.T) {
	received := make(chan os.Signal, 1)
	signal.Notify(received, syscall.SIGTERM) // Without it, a signal would end the test.
	defer signal.Stop(received)
	// With only one, Go passes no signal on while WriteReport is busy.
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(max(2, runtime.GOMAXPROCS(0))))
	const largest = 128 << 20
	for size := 1 << 20; size <= largest; size *= 2 {
		files := copiedWithOldReport(t)
		text := bytes.Repeat([]byte("a"), size)
		ended := make(chan error, 1)
		go func() { ended <- files.WriteReport(text) }()

		var err error
		for running := true; running; {
			if err := syscall.Kill(os.Getpid(), syscall.SIGTERM); err != nil {
				t.Fatal(err)
			}
			<-received // So no signal is on its way when the test ends.
			select {
			case err = <-ended:
				running = false
			default:
			}
		}

		if err == nil {
			continue
		}
		if want := files.Report + ": stopped by a signal (terminated)"; err.Error() != want {
			t.Errorf("the error is %q, want %q", err, want)
		}
		checkOldReport(t, files)
		return
	}
	t.Errorf("WriteReport wrote a report of %d MB during many signals, want it to stop", largest>>20)
}
