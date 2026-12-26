package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/huliye24/emergenzix/platform/core/historical"
	"io"
	"os"
	"strconv"
)

// Validate by recomputing both legs independently. Keep the final fifth sealed.
func histReplay(ctx context.Context, j histJob) error {
	data, e := histDatasetRead()
	if e != nil {
		return e
	}
	trial := int((j.Seq - 1) % 155)
	end := 365 + trial*7
	for i, sym := range []string{"BTCUSDT", "ETHUSDT"} {
		if e := ctx.Err(); e != nil {
			return e
		}
		day, hour := data[sym]["d1"], data[sym]["h4"]
		if end*5 > len(day)*4 || end*30 > len(hour)*4 {
			return fmt.Errorf("sealed or incomplete")
		}
		d, e := histCheck(sym, "1d", day[end-310:end], trial)
		if e != nil {
			return e
		}
		h, e := histCheck(sym, "4h", hour[(end-90)*6:end*6], trial)
		if e != nil {
			return e
		}
		r, e := historical.Run(sym, h, d, historical.DefaultConfig())
		if e != nil {
			return e
		}
		b, e := json.Marshal(r)
		if e != nil || r.EquityPoints < 1 || r.Trades != len(r.TradesList) || fmt.Sprintf("%x", sha256.Sum256(b)) != [2]string{j.BTC, j.ETH}[i] {
			return fmt.Errorf("replay mismatch")
		}
	}
	return ctx.Err()
}

type histStudyInput struct {
	Trial int
	BTC   int
	ETH   int
	Node  string
}

func histReadStudy(src io.Reader) (histStudyInput, error) {
	var j histStudyInput
	b, e := io.ReadAll(io.LimitReader(src, 257))
	if e != nil || len(b) > 256 || json.Unmarshal(b, &j) != nil {
		return j, fmt.Errorf("bad study")
	}
	canonical, _ := json.Marshal(j)
	if !bytes.Equal(bytes.TrimSpace(b), canonical) || j.Trial < 0 || j.Trial >= 155 || j.BTC < 0 || j.BTC > 4 || j.ETH < 0 || j.ETH > 4 || (j.Node != "khs" && j.Node != "ktb") {
		return j, fmt.Errorf("unapproved")
	}
	return j, nil
}
func histStudy(ctx context.Context, args []string, out io.Writer) error {
	if len(args) != 0 {
		return fmt.Errorf("unexpected args")
	}
	j, e := histReadStudy(os.Stdin)
	if e != nil {
		return e
	}
	file := "/data/kairos-lab/history/inputs/state64-cache.json"
	if j.Node == "ktb" {
		file = "/data/kairos-testbed/cache/state64/state64-cache.json"
	}
	data, e := histReadFrozen(file)
	if e != nil {
		return e
	}
	end := 365 + 7*j.Trial
	results := map[string]historical.HistResultEnvelope{}
	for _, sym := range []string{"BTCUSDT", "ETHUSDT"} {
		if e = ctx.Err(); e != nil {
			return e
		}
		day, hour := data[sym]["d1"], data[sym]["h4"]
		if end*5 > len(day)*4 || end*30 > len(hour)*4 {
			return fmt.Errorf("sealed")
		}
		d, e := histCheck(sym, "1d", day[end-310:end], j.Trial)
		if e != nil {
			return e
		}
		h, e := histCheck(sym, "4h", hour[(end-90)*6:end*6], j.Trial)
		if e != nil {
			return e
		}
		policy := j.BTC
		if sym == "ETHUSDT" {
			policy = j.ETH
		}
		a := historical.HistExperimentAttempt{Request: fmt.Sprintf("%s-%d-%d", sym, j.Trial, policy), Attempt: strconv.Itoa(1), Worker: j.Node, Build: HistModuleBuild, Generation: 1}
		r, err := historical.HistResultV1(sym, policy, histDataset, a, h[len(h)-263:], d)
		if err != nil {
			return err
		}
		results[sym] = r
	}
	return json.NewEncoder(out).Encode(results)
}
