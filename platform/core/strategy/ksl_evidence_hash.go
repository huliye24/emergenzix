package strategy

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
)

// KSLEvidenceHash generates a stable SHA-256 hash for evidence data.
// The input must be a map with at least the keys "id", "version", and "hash".
// All keys are sorted deterministically and nested maps are processed recursively.
// Unsupported or nil values cause an error.
func KSLEvidenceHash(data map[string]interface{}) (string, error) {
	if data == nil {
		return "", errors.New("evidence data is nil")
	}

	// Validate required fields
	required := []string{"id", "version", "hash"}
	for _, k := range required {
		v, ok := data[k]
		if !ok {
			return "", fmt.Errorf("missing required key %q", k)
		}
		switch k {
		case "id":
			strID, ok := v.(string)
			if !ok {
				return "", fmt.Errorf("%q must be a string", k)
			}
			if strings.TrimSpace(strID) == "" {
				return "", errors.New("id cannot be empty or whitespace-only")
			}
		case "version":
			switch v.(type) {
			case float64, int, int64, uint64, float32:
				// valid numeric types
			default:
				return "", fmt.Errorf("%q must be a number", k)
			}
		case "hash":
			s, ok := v.(string)
			if !ok || len(s) != 64 {
				return "", errors.New("hash must be a 64-character hex string")
			}
			if _, err := hex.DecodeString(s); err != nil {
				return "", fmt.Errorf("hash must be a valid hex string: %w", err)
			}
		}
	}

	canon, err := encodeCanonical(data)
	if err != nil {
		return "", err
	}
	h := sha256.Sum256(canon)
	return hex.EncodeToString(h[:]), nil
}

// encodeCanonical serializes the value into a canonical JSON representation with keys sorted.
func encodeCanonical(v interface{}) ([]byte, error) {
	switch t := v.(type) {
	case nil:
		return []byte("null"), nil
	case bool, string, float64, float32, int, int64, uint64:
		return json.Marshal(t)
	case map[string]interface{}:
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		var buf bytes.Buffer
		buf.WriteByte('{')
		for i, k := range keys {
			if i > 0 {
				buf.WriteByte(',')
			}
			keyBytes, _ := json.Marshal(k)
			buf.Write(keyBytes)
			buf.WriteByte(':')
			valBytes, err := encodeCanonical(t[k])
			if err != nil {
				return nil, err
			}
			buf.Write(valBytes)
		}
		buf.WriteByte('}')
		return buf.Bytes(), nil
	case []interface{}:
		var buf bytes.Buffer
		buf.WriteByte('[')
		for i, elem := range t {
			if i > 0 {
				buf.WriteByte(',')
			}
			elemBytes, err := encodeCanonical(elem)
			if err != nil {
				return nil, err
			}
			buf.Write(elemBytes)
		}
		buf.WriteByte(']')
		return buf.Bytes(), nil
	default:
		return nil, fmt.Errorf("unsupported value type %T", v)
	}
}
