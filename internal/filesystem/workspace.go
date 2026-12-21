package filesystem

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

var ErrBusy = errors.New("movie directory is busy")

// Lock the directory inode itself so aliases contend and no lock file is left.
// Close releases the lock after all inherited copies have closed.
type DirectoryLock struct {
	file *os.File
}

func (l *DirectoryLock) File() *os.File { return l.file }
func (l *DirectoryLock) Close() error   { return l.file.Close() }

func LockDirectory(dir string) (*DirectoryLock, error) {
	f, err := os.Open(dir)
	if err != nil {
		return nil, err
	}
	if err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		if errors.Is(err, syscall.EWOULDBLOCK) {
			err = ErrBusy
		}
		return nil, errors.Join(fmt.Errorf("lock %s: %w", dir, err), f.Close())
	}
	return &DirectoryLock{file: f}, nil
}

func AvailableBytes(dir string) (uint64, error) {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(dir, &stat); err != nil {
		return 0, fmt.Errorf("free space in %s: %w", dir, err)
	}
	return uint64(stat.Bavail) * uint64(stat.Bsize), nil
}

const workPrefix = ".ular-job-"
const marker = "owner"

type Workspace struct{ dir string }

func (w Workspace) Movie() string    { return filepath.Join(w.dir, "movie.mp4") }
func (w Workspace) List() string     { return filepath.Join(w.dir, "parts.txt") }
func (w Workspace) Metadata() string { return filepath.Join(w.dir, "metadata.json") }

func NewWorkspace(dir string) (Workspace, error) {
	w := Workspace{filepath.Join(dir, workPrefix+rand.Text())}
	if err := os.Mkdir(w.dir, 0700); err != nil {
		return Workspace{}, err
	}
	if err := os.WriteFile(filepath.Join(w.dir, marker), w.signature(), 0600); err != nil {
		return Workspace{}, errors.Join(err, w.Cleanup())
	}
	return w, nil
}

func (w Workspace) signature() []byte {
	return []byte("Ular workspace v1\n" + filepath.Base(w.dir) + "\n")
}

func (w Workspace) WriteList(paths []string) error {
	f, err := os.OpenFile(w.List(), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	return errors.Join(WriteList(f, paths), f.Close())
}

// Never recurse or remove arbitrary contents of a directory matching the prefix.
func (w Workspace) Cleanup() error {
	if w.dir == "" {
		return errors.New("uninitialized workspace")
	}
	info, err := os.Lstat(w.dir)
	if err != nil {
		return err
	}
	if !info.IsDir() || !owned(info) {
		return fmt.Errorf("unsafe workspace: %s", w.dir)
	}
	var problems []error
	for _, path := range []string{w.Movie(), w.List(), w.Metadata()} {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			problems = append(problems, err)
		}
	}
	if len(problems) > 0 {
		return errors.Join(problems...)
	}
	if err := os.Remove(filepath.Join(w.dir, marker)); err != nil && !os.IsNotExist(err) {
		return err
	}
	return os.Remove(w.dir)
}

func owned(info os.FileInfo) bool {
	st, ok := info.Sys().(*syscall.Stat_t)
	return ok && st.Uid == uint32(os.Geteuid())
}

func workspaceName(name string) bool {
	id, ok := strings.CutPrefix(name, workPrefix)
	return ok && len(id) == 26 && strings.Trim(id, "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567") == ""
}

func recognizedWorkspace(parent, name string) bool {
	return workspaceName(name) && (Workspace{filepath.Join(parent, name)}).recognized()
}

func (w Workspace) recognized() bool {
	info, err := os.Lstat(w.dir)
	if err != nil || !info.IsDir() || !owned(info) || info.Mode().Perm() != 0700 {
		return false
	}
	entries, err := os.ReadDir(w.dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		switch e.Name() {
		case marker, "movie.mp4", "parts.txt", "metadata.json":
		default:
			return false
		}
		fi, err := e.Info()
		if err != nil || !fi.Mode().IsRegular() || !owned(fi) {
			return false
		}
		if e.Name() == marker && fi.Size() != int64(len(w.signature())) {
			return false
		}
	}
	data, err := os.ReadFile(filepath.Join(w.dir, marker))
	return err == nil && string(data) == string(w.signature())
}

// Hold protects only this staged output while the movie directory is unlocked.
// A crash releases the advisory lock, allowing normal recovery.
func (w Workspace) Hold() (*DirectoryLock, error) { return LockDirectory(w.dir) }

func (w Workspace) CheckHold(hold *DirectoryLock) error {
	info, err := os.Lstat(w.dir)
	if err != nil {
		return err
	}
	locked, err := hold.File().Stat()
	if err != nil {
		return err
	}
	if !info.IsDir() || !os.SameFile(info, locked) {
		return fmt.Errorf("workspace changed: %s", w.dir)
	}
	return nil
}

// Recover requires the exclusive directory lock. FFmpeg inherits that lock,
// so a surviving encoder also prevents recovery after the parent dies.
func (l *DirectoryLock) Recover() error {
	locked, err := l.file.Stat()
	if err != nil {
		return err
	}
	dir := l.file.Name()
	current, err := os.Stat(dir)
	if err != nil {
		return err
	}
	if !os.SameFile(locked, current) {
		return fmt.Errorf("locked directory changed: %s", dir)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	var problems []error
	for _, e := range entries {
		if !e.IsDir() || !workspaceName(e.Name()) {
			continue
		}
		w := Workspace{filepath.Join(dir, e.Name())}
		if w.recognized() {
			hold, err := w.Hold()
			if errors.Is(err, ErrBusy) {
				continue
			}
			if err != nil {
				problems = append(problems, err)
				continue
			}
			if err = w.CheckHold(hold); err == nil {
				err = w.Cleanup()
			}
			problems = append(problems, err, hold.Close())
		}
	}
	return errors.Join(problems...)
}
