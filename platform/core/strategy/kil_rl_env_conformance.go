package strategy

import "errors"

// Token represents a symbolic token in the episode.
type KILRL14Token string

const (
	KILRL14TokenBegin KILRL14Token = "BEGIN"
	KILRL14TokenSEP   KILRL14Token = "SEP"
	KILRL14TokenEND   KILRL14Token = "END"
)

var KILRL14legalTokens = map[KILRL14Token]bool{
	"A": true,
	"B": true,
	"C": true,
}

// Episode models a simple RL episode with a token budget.
// The episode records the sequence of tokens, enforces a maximum number
// of regular tokens (budget), and tracks completion when TokenEND is
// added.
// It also rewards the exact sequence: A B SEP END with score 1.0.
// All other sequences score 0.0.
// The design is intentionally minimal and deterministic, suitable for
// offline conformance testing.
//
// Note: TokenBegin is considered illegal and will cause AddToken to
// return an error.

type KILRL14Episode struct {
	budget   int
	tokens   []KILRL14Token
	finished bool
	tokenCnt int
}

// NewEpisode creates a new episode with the given token budget.
func KILRL14NewEpisode(budget int) *KILRL14Episode {
	return &KILRL14Episode{budget: budget}
}

// Finished returns true when TokenEND has been added.
func (e *KILRL14Episode) Finished() bool {
	return e.finished
}

// AddToken appends a token to the episode. It performs basic checks
// ensuring budget limits, token legality, and that no tokens are
// appended after the episode has finished.
func (e *KILRL14Episode) AddToken(t KILRL14Token) error {
	if e.finished {
		return errors.New("cannot add token after episode finished")
	}
	// BEGIN token is explicitly disallowed.
	if t == KILRL14TokenBegin {
		return errors.New("BEGIN token is illegal in this context")
	}
	// Handle special tokens.
	if t == KILRL14TokenSEP {
		e.tokens = append(e.tokens, t)
		return nil
	}
	if t == KILRL14TokenEND {
		e.tokens = append(e.tokens, t)
		e.finished = true
		return nil
	}
	// Regular token: check budget and legality.
	if !KILRL14legalTokens[t] {
		return errors.New("illegal token")
	}
	if e.tokenCnt >= e.budget {
		return errors.New("overbudget token added")
	}
	e.tokens = append(e.tokens, t)
	e.tokenCnt++
	return nil
}

// Score computes the episode reward. It returns 1.0 for the exact
// sequence A B SEP END when finished; otherwise it returns 0.0.
func (e *KILRL14Episode) Score() float64 {
	if !e.finished {
		return 0.0
	}
	if len(e.tokens) != 4 {
		return 0.0
	}
	if e.tokens[0] == KILRL14Token("A") && e.tokens[1] == KILRL14Token("B") && e.tokens[2] == KILRL14TokenSEP && e.tokens[3] == KILRL14TokenEND {
		return 1.0
	}
	return 0.0
}
