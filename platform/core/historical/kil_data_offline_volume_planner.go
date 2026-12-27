package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"sort"
)

var (
	// KILDA11ErrOversize is returned when an asset cannot fit into a volume capacity.
	KILDA11ErrOversize = errors.New("asset size exceeds volume capacity")
	// KILDA11ErrDuplicate is returned when duplicate assets are detected.
	KILDA11ErrDuplicate = errors.New("duplicate asset detected")
)

type KILDA11Asset struct {
	Name string
	Size int64
	Hash string
}

type KILDA11Chunk struct {
	File   string
	Offset int64
	Size   int64
	Hash   string
}

type KILDA11Volume struct {
	ID        int
	BytesUsed int64
	Chunks    []KILDA11Chunk
}

type KILDA11Manifest struct {
	Volumes      []KILDA11Volume
	ManifestHash string
}

// KILDA11Planner holds configuration for planning offline volume exports.
// VolumeCap is the maximum bytes per volume. Overhead is the per-file metadata overhead added during planning.
// All arithmetic is in bytes.
// The planner is stateless; call Plan with the asset slice.

type KILDA11Planner struct {
	VolumeCap int64
	Overhead  int64
}

// kilda11MakeVol creates a new volume with the provided id.
func kilda11MakeVol(id int) KILDA11Volume {
	return KILDA11Volume{ID: id, BytesUsed: 0, Chunks: []KILDA11Chunk{}}
}

// Plan partitions the given assets into volumes according to the planner configuration.
// Returns an error if any asset cannot fit into the capacity or duplicates are found.
func (p *KILDA11Planner) Plan(assets []KILDA11Asset) (*KILDA11Manifest, error) {
	if p.VolumeCap <= p.Overhead {
		return nil, KILDA11ErrOversize
	}
	// Sort assets for deterministic ordering.
	sort.SliceStable(assets, func(i, j int) bool { return assets[i].Name < assets[j].Name })
	// Detect duplicates by name+hash.
	seen := make(map[string]struct{})
	for _, a := range assets {
		key := a.Name + a.Hash
		if _, exists := seen[key]; exists {
			return nil, KILDA11ErrDuplicate
		}
		seen[key] = struct{}{}
	}

	volID := 0
	curVol := kilda11MakeVol(volID)
	var volumes []KILDA11Volume

	for _, a := range assets {
		// size needed in current volume
		needed := a.Size + p.Overhead
		if needed > p.VolumeCap {
			return nil, KILDA11ErrOversize
		}
		if curVol.BytesUsed+needed > p.VolumeCap {
			// Finalize current volume
			if len(curVol.Chunks) > 0 {
				volumes = append(volumes, curVol)
			}
			volID++
			curVol = kilda11MakeVol(volID)
		}
		offset := curVol.BytesUsed
		ch := KILDA11Chunk{File: a.Name, Offset: offset, Size: a.Size, Hash: a.Hash}
		curVol.Chunks = append(curVol.Chunks, ch)
		curVol.BytesUsed += needed
	}
	if len(curVol.Chunks) > 0 {
		volumes = append(volumes, curVol)
	}

	// Compute manifest-level hash: SHA256 of concatenated chunk hashes, using "UNKNOWN" when hash empty.
	var raw []byte
	for _, v := range volumes {
		for _, c := range v.Chunks {
			if c.Hash != "" {
				raw = append(raw, []byte(c.Hash)...)
			} else {
				raw = append(raw, "UNKNOWN"...)
			}
		}
	}
	mh := sha256.Sum256(raw)
	mHash := hex.EncodeToString(mh[:])
	return &KILDA11Manifest{Volumes: volumes, ManifestHash: mHash}, nil
}
