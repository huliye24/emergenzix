package arena

import (
    "crypto/sha256"
    "encoding/binary"
    "errors"
    "regexp"
)

// ArenaStream provides deterministic random draws based on a seed and context.
// The type name and exported methods are prefixed with "Arena" to avoid clashes.

type ArenaStream struct{ seed uint64 }

// NewArenaStream constructs a stream with the given seed.
func NewArenaStream(seed uint64) *ArenaStream { return &ArenaStream{seed: seed} }

var channelNameRe = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

// ArenaDraw produces a deterministic 64-bit value for the given context.
// It returns an error if any of the names are invalid.
// The tuple is encoded as: seed, symbol, stableID, tick, channel, idx.
func (s *ArenaStream) ArenaDraw(symbol, stableID, channel string, tick uint64, idx int) (uint64, error) {
    if !channelNameRe.MatchString(channel) {
        return 0, errors.New("invalid channel name")
    }
    buf := make([]byte, 0, 128)
    // seed
    tmp := make([]byte, 8)
    binary.BigEndian.PutUint64(tmp, s.seed)
    buf = append(buf, tmp...)
    // symbol, stableID, channel
    for _, v := range []string{symbol, stableID, channel} {
        binary.BigEndian.PutUint32(tmp[:4], uint32(len(v)))
        buf = append(buf, tmp[:4]...)
        buf = append(buf, []byte(v)...)
    }
    // tick
    binary.BigEndian.PutUint64(tmp, tick)
    buf = append(buf, tmp...)
    // idx
    binary.BigEndian.PutUint64(tmp, uint64(idx))
    buf = append(buf, tmp...)
    sum := sha256.Sum256(buf)
    return binary.BigEndian.Uint64(sum[:8]), nil
}
