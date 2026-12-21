package arena

import (
    "bytes"
    "encoding/json"
    "errors"
    "fmt"
    "io"
)

// DirectorSpec_Proposal represents a game master scenario proposal.
// exported types/functions use DirectorSpec_ prefix.
// Only one JSON object is accepted per file.
// A proposal consists of seed, symbol, base_world, axis, level, and hypothesis.
// Axis can be one of adoption_pct, delay_ticks, or depth_pct.
// Additional keys are rejected.
// Duplicate keys or multiple JSON values are rejected.
// No eval or executable fields are allowed.

type DirectorSpec_Proposal struct {
    Seed       int                `json:"seed"`
    Symbol     string             `json:"symbol"`
    BaseWorld  string             `json:"base_world"`
    Axis       DirectorSpec_Axis  `json:"axis"`
    Level      int                `json:"level"`
    Hypothesis string             `json:"hypothesis"`
}

type DirectorSpec_Axis struct {
    AdoptionPct *int `json:"adoption_pct,omitempty"`
    DelayTicks  *int `json:"delay_ticks,omitempty"`
    DepthPct    *int `json:"depth_pct,omitempty"`
}

// DirectorSpec_Validate validates a proposal according to business rules.
func (p *DirectorSpec_Proposal) DirectorSpec_Validate() error {
    if p.Seed < 0 {
        return errors.New("seed must be non-negative")
    }
    if p.Symbol != "BTC" && p.Symbol != "ETH" {
        return errors.New("symbol must be BTC or ETH")
    }
    if len(p.BaseWorld) == 0 || len(p.BaseWorld) > 256 {
        return errors.New("base_world must be 1-256 characters")
    }
    // Exactly one axis field must be set
    setCount := 0
    if p.Axis.AdoptionPct != nil {
        setCount++
        if *p.Axis.AdoptionPct != 0 && *p.Axis.AdoptionPct != 25 && *p.Axis.AdoptionPct != 50 && *p.Axis.AdoptionPct != 75 && *p.Axis.AdoptionPct != 100 {
            return errors.New("adoption_pct must be one of 0,25,50,75,100")
        }
    }
    if p.Axis.DelayTicks != nil {
        setCount++
        if *p.Axis.DelayTicks != 0 && *p.Axis.DelayTicks != 1 && *p.Axis.DelayTicks != 2 && *p.Axis.DelayTicks != 4 {
            return errors.New("delay_ticks must be one of 0,1,2,4")
        }
    }
    if p.Axis.DepthPct != nil {
        setCount++
        if *p.Axis.DepthPct != 25 && *p.Axis.DepthPct != 50 && *p.Axis.DepthPct != 100 {
            return errors.New("depth_pct must be one of 25,50,100")
        }
    }
    if setCount != 1 {
        return errors.New("axis must have exactly one of adoption_pct, delay_ticks, depth_pct")
    }
    if p.Level <= 0 || p.Level > 10 {
        return errors.New("level must be 1-10")
    }
    if len(p.Hypothesis) == 0 || len(p.Hypothesis) > 1024 {
        return errors.New("hypothesis must be 1-1024 characters")
    }
    return nil
}

// DirectorSpec_Decode decodes a JSON proposal from data.
func DirectorSpec_Decode(data []byte) (*DirectorSpec_Proposal, error) {
    // Detect duplicate keys and multiple top-level objects
    if err := directorSpecCheckDuplicates(data); err != nil {
        return nil, err
    }
    var p DirectorSpec_Proposal
    dec := json.NewDecoder(bytes.NewReader(data))
    dec.DisallowUnknownFields()
    if err := dec.Decode(&p); err != nil {
        return nil, fmt.Errorf("json decode: %w", err)
    }
    // Ensure no extra data after the JSON object
    if t, err := dec.Token(); err != io.EOF {
        if err != nil {
            return nil, fmt.Errorf("json trailing data: %w", err)
        }
        return nil, fmt.Errorf("unexpected token after JSON object: %v", t)
    }
    if err := p.DirectorSpec_Validate(); err != nil {
        return nil, err
    }
    return &p, nil
}

// directorSpecCheckDuplicates checks for duplicate keys and multiple top-level objects.
func directorSpecCheckDuplicates(data []byte) error {
    dec := json.NewDecoder(bytes.NewReader(data))
    stack := []map[string]struct{}{}
    firstObjectDone := false
    for {
        t, err := dec.Token()
        if err == io.EOF {
            if len(stack) != 0 {
                return errors.New("unexpected EOF while parsing JSON")
            }
            if !firstObjectDone {
                return errors.New("no JSON object found")
            }
            break
        }
        if err != nil {
            return fmt.Errorf("token error: %w", err)
        }
        switch v := t.(type) {
        case json.Delim:
            switch v {
            case '{':
                if len(stack) == 0 && firstObjectDone {
                    return errors.New("multiple top-level JSON objects")
                }
                stack = append(stack, make(map[string]struct{}))
            case '}':
                if len(stack) == 0 {
                    return errors.New("unexpected '}'")
                }
                stack = stack[:len(stack)-1]
                if len(stack) == 0 {
                    firstObjectDone = true
                }
            case '[':
                // ignore arrays
            case ']':
            }
        case string:
            if len(stack) == 0 {
                return errors.New("object key outside of object")
            }
            cur := stack[len(stack)-1]
            if _, ok := cur[v]; ok {
                return fmt.Errorf("duplicate key: %s", v)
            }
            cur[v] = struct{}{}
        }
    }
    return nil
}
