package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"syscall"
)

type HistAuthorityStore struct{ Root histStore }
type histAuthority struct {
	Key                   string
	Generation, Watermark uint64
	Expires               int64
	Digest                string
}

// CAS under one coordinator-owned lock. Bounded immutable record per grant and completion.
func (a HistAuthorityStore) change(key string, expected, water uint64, now, expiry int64, result string, exited bool) (histAuthority, error) {
	var current histAuthority
	if !histHex.MatchString(key) || water == 0 || now <= 0 || expiry <= now || result != "" && !histHex.MatchString(result) {
		return current, fmt.Errorf("bad grant")
	}
	unlock, e := a.Root.lock("authority.lock", true)
	if e != nil {
		return current, e
	}
	defer unlock()
	dir := a.Root.file("authority")
	if e = os.Mkdir(dir, 0700); e != nil && !os.IsExist(e) {
		return current, e
	}
	st, e := os.Lstat(dir)
	if e != nil || !st.IsDir() || st.Mode().Perm()&0077 != 0 {
		return current, fmt.Errorf("authority root")
	}
	root := histStore(dir)
	read := func(name string) (x histAuthority, err error) {
		f, e := os.OpenFile(root.file(name), os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
		if e != nil {
			return x, e
		}
		defer f.Close()
		b, e := io.ReadAll(io.LimitReader(f, 1025))
		if e != nil || len(b) > 1024 {
			return x, fmt.Errorf("invalid state")
		}
		return x, json.Unmarshal(b, &x)
	}
	if done, e := read(key + ".done"); e == nil {
		if result != "" && done.Key == key && done.Generation == expected && done.Watermark == water && done.Digest == result {
			return done, nil
		}
		return current, fmt.Errorf("immutable")
	} else if !errors.Is(e, os.ErrNotExist) {
		return current, e
	}
	current, e = read("head")
	if e != nil && !errors.Is(e, os.ErrNotExist) {
		return current, e
	}
	if expected != current.Generation {
		return current, fmt.Errorf("stale generation")
	}
	name := key + ".done"
	if result == "" {
		if current.Generation > 0 && current.Digest == "" {
			// Repair a lost final pointer from a durable receipt before changing ownership.
			if !histHex.MatchString(current.Key) {
				return current, fmt.Errorf("corrupt head")
			}
			prev, e := read(current.Key + ".done")
			if e == nil && prev.Key == current.Key && prev.Generation == current.Generation && histHex.MatchString(prev.Digest) {
				current = prev
			} else if !errors.Is(e, os.ErrNotExist) || !exited || now < current.Expires {
				return current, fmt.Errorf("owner not drained")
			}
		}
		if water <= current.Watermark || expected == ^uint64(0) {
			return current, fmt.Errorf("watermark")
		}
		current = histAuthority{key, expected + 1, water, expiry, ""}
		name = fmt.Sprintf("attempt-%020d", current.Generation)
	} else {
		if current.Key != key || water != current.Watermark || expiry != current.Expires || now >= current.Expires || current.Digest != "" {
			return current, fmt.Errorf("unknown lease")
		}
		current.Digest = result
	}
	f, e := os.CreateTemp(dir, ".stage-")
	if e != nil {
		return current, e
	}
	defer os.Remove(f.Name())
	e = json.NewEncoder(f).Encode(current)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		return current, e
	}
	if e = os.Link(f.Name(), root.file(name)); e != nil {
		old, err := read(name)
		if err != nil || old != current {
			return current, e
		}
	}
	if e = os.Rename(f.Name(), root.file("head")); e != nil {
		return current, e
	}
	folder, e := os.Open(dir)
	if e != nil {
		return current, e
	}
	defer folder.Close()
	return current, folder.Sync()
}
