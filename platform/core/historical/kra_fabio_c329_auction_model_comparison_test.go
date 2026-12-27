package historical

import (
	"testing"

	"github.com/huliye24/emergenzix/platform/core/ledger"
)

func TestKRAFABIOC329CompareModels(t *testing.T) {
	book, err := ledger.NewBook(100000)
	if err != nil {
		t.Fatalf("NewBook error: %v", err)
	}

	res := KRAFABIOC329CompareModels(book)
	if len(res) != 3 {
		t.Fatalf("expected 3 models, got %d", len(res))
	}
	for name, r := range res {
		if name == "" {
			t.Errorf("model name is empty")
		}
		t.Logf("model %s result: %+v", name, r)
	}
}
