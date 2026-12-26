package main

import "fmt"

// Temporary fixture acceptance only. This never issues a deployment or promotion.
type HistPackageSmoke struct {
	Binary, Input, Output, Schema, Build string
	Units                                HistWakeTemplate
	Tests                                map[string]bool
}

func (s HistPackageSmoke) Verify(b HistPackageSmoke) error {
	for _, k := range []string{s.Binary, s.Input, s.Output} {
		if !histHex.MatchString(k) {
			return fmt.Errorf("digest")
		}
	}
	if s.Binary != b.Binary || s.Input != b.Input || s.Output != b.Output || s.Schema != HistModuleProtocol || s.Schema != b.Schema || s.Build == "" || s.Build != b.Build || s.Units != HistWakeUnits() || s.Units != b.Units {
		return fmt.Errorf("package mismatch")
	}
	for _, test := range []string{"core", "worker", "build", "vet", "template", "transport", "replay"} {
		if !s.Tests[test] || !b.Tests[test] {
			return fmt.Errorf("missing %s", test)
		}
	}
	return nil
}
