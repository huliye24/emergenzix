package historical

import "fmt"

func HistTransferPlan(source HistBundle, existing map[string]HistChunk) (todo []HistChunk, err error) {
	if e := source.Validate(); e != nil {
		return nil, e
	}
	for _, c := range source.Chunks {
		old, ok := existing[c.Hash]
		if ok && old == c {
			continue
		}
		if ok && old.Sealed && old.Hash == c.Hash {
			return nil, fmt.Errorf("immutable metadata conflict")
		}
		todo = append(todo, c)
	}
	return todo, nil
}
