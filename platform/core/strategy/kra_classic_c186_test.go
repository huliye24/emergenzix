package strategy

import (
    "testing"
    "github.com/huliye24/emergenzix/platform/core/domain"
)

func TestCheckConfirmationWithinWindow(t *testing.T) {
    // Signal at 100000 ms, confirmation at 10 minutes later
    bars := []domain.Bar{ {
        CloseTime: 100000,
    }, {
        CloseTime: 100000 + 10*60*1000, // 10 minutes later
    } }
    if !CheckConfirmation(bars, 0) {
        t.Fatalf("expected confirmation within window to be true")
    }
}

func TestCheckConfirmationOutsideWindow(t *testing.T) {
    bars := []domain.Bar{ {
        CloseTime: 100000,
    }, {
        CloseTime: 100000 + 20*60*1000, // 20 minutes later
    } }
    if CheckConfirmation(bars, 0) {
        t.Fatalf("expected confirmation beyond window to be false")
    }
}

func TestCheckConfirmationExactBoundary(t *testing.T) {
    bars := []domain.Bar{ {
        CloseTime: 0,
    }, {
        CloseTime: maxIntervalMilliseconds,
    } }
    if !CheckConfirmation(bars, 0) {
        t.Fatalf("expected confirmation at exact boundary to be true")
    }
}

func TestCheckConfirmationInsufficientBars(t *testing.T) {
    bars := []domain.Bar{ {
        CloseTime: 100000,
    } }
    if CheckConfirmation(bars, 0) {
        t.Fatalf("expected false when no following bar exists")
    }
}
