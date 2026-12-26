package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"syscall"
)

const histRoot = "/data/kairos-lab/history/state/kil-dispatch-v1"

type histStore string

func (s histStore) file(name string) string { return filepath.Join(string(s), name) }
func (s histStore) lock(name string, wait bool) (func(), error) {
	f, e := os.OpenFile(s.file(name), os.O_RDWR|os.O_CREATE|syscall.O_NOFOLLOW, 0600)
	if e != nil {
		return nil, e
	}
	mode := syscall.LOCK_EX
	if !wait {
		mode |= syscall.LOCK_NB
	}
	if e = syscall.Flock(int(f.Fd()), mode); e != nil {
		f.Close()
		return nil, e
	}
	return func() { f.Close() }, nil
}
func (s histStore) read(name string, dst any) error {
	f, e := os.OpenFile(s.file(name), os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if e != nil {
		return e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || !st.Mode().IsRegular() || st.Size() > 8192 {
		return fmt.Errorf("bad state")
	}
	buf, e := io.ReadAll(io.LimitReader(f, 8193))
	if e != nil {
		return e
	}
	return json.Unmarshal(buf, dst)
}

var histStoreName = regexp.MustCompile("^(current[.]json|done-[0-9]{16}[.]json)$")

func (s histStore) save(name string, v any, once bool) error {
	if !histStoreName.MatchString(name) || once != (name != "current.json") {
		return fmt.Errorf("invalid target")
	}
	buf, err := json.Marshal(v)
	if err != nil || len(buf) > 8191 {
		return fmt.Errorf("invalid size")
	}
	if once {
		var prev histRecord
		if e := s.read(name, &prev); e == nil {
			prior, _ := json.Marshal(prev)
			if bytes.Equal(prior, buf) {
				return nil
			}
			return fmt.Errorf("immutable receipt")
		} else if !errors.Is(e, os.ErrNotExist) {
			return e
		}
	}
	if stat, e := os.Lstat(s.file(name)); e == nil && !stat.Mode().IsRegular() {
		return fmt.Errorf("invalid destination")
	}
	var st syscall.Statfs_t
	if e := syscall.Statfs(string(s), &st); e != nil || st.Bavail*uint64(st.Bsize) < 16<<20 {
		return fmt.Errorf("insufficient disk")
	}
	f, e := os.CreateTemp(string(s), ".pending-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	e = json.NewEncoder(f).Encode(v)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	if once {
		e = os.Link(f.Name(), s.file(name))
	} else {
		e = os.Rename(f.Name(), s.file(name))
	}
	if e != nil {
		return e
	}
	dir, e := os.Open(string(s))
	if e != nil {
		return e
	}
	defer dir.Close()
	return dir.Sync()
}
func (s histStore) current() (histRecord, error) {
	var r histRecord
	e := s.read("current.json", &r)
	if errors.Is(e, os.ErrNotExist) {
		return histRecord{State: "idle"}, nil
	}
	if e != nil || !r.Job.valid() {
		return histRecord{}, fmt.Errorf("invalid state")
	}
	var done histRecord
	e = s.read(r.Job.receipt(), &done)
	if errors.Is(e, os.ErrNotExist) {
		return r, nil
	}
	if e != nil || r.Job != done.Job || done.State != "done" || done.Digest != done.Job.result() {
		return histRecord{}, fmt.Errorf("receipt mismatch")
	}
	return done, nil
}
