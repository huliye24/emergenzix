package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

const (
	BeginMarker = "BEGIN"
	EndMarker   = "END"
)

var (
	natLitRE = regexp.MustCompile(`^(\d+)(\(([a-zA-Z0-9-]+)\))?$`)
)

type Token struct {
	Text string
}

type TokenCodec struct {
	Version string
}

func NewTokenCodec() *TokenCodec {
	return &TokenCodec{Version: "v0"}
}

// Parse validates and tokenizes the input string according to the DSL rules.
func (c *TokenCodec) Parse(input string) ([]Token, error) {
	if !strings.HasPrefix(input, BeginMarker+" ") && input != BeginMarker {
		return nil, errors.New("does not start with BEGIN")
	}
	fields := strings.Fields(input)
	if len(fields) < 3 { // at least BEGIN, a token, END
		return nil, errors.New("too few tokens")
	}
	if fields[0] != BeginMarker {
		return nil, fmt.Errorf("first token is %q, want %q", fields[0], BeginMarker)
	}
	if fields[len(fields)-1] != EndMarker {
		return nil, fmt.Errorf("last token is %q, want %q", fields[len(fields)-1], EndMarker)
	}
	// Ensure no duplicate BEGIN or END tokens elsewhere
	for i := 1; i < len(fields)-1; i++ {
		if fields[i] == BeginMarker || fields[i] == EndMarker {
			return nil, fmt.Errorf("duplicate %q token at position %d", fields[i], i)
		}
	}

	tokens := make([]Token, len(fields))
	for i, t := range fields {
		// Validate literal and identifiers
		if natLitRE.MatchString(t) {
			// ok
		} else if t == BeginMarker || t == EndMarker {
			// ok
		} else if strings.ContainsAny(t, ",()") {
			return nil, fmt.Errorf("token contains invalid char %q", t)
		}
		tokens[i] = Token{Text: t}
	}
	return tokens, nil
}

// Encode re-creates the DSL string from tokens.
func (c *TokenCodec) Encode(tokens []Token) string {
	var parts []string
	for _, t := range tokens {
		parts = append(parts, t.Text)
	}
	return strings.Join(parts, " ")
}

// Hash computes a SHA256 digest over the encoded string plus the codec version.
func (c *TokenCodec) Hash(tokens []Token) string {
	encoded := c.Encode(tokens)
	data := []byte(encoded + c.Version)
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}
