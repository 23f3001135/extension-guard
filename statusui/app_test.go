package main

import (
	"testing"

	"github.com/codepurse/extension-guard/internal/policy"
)

func TestExtensionRowsReportEachExtensionsPolicy(t *testing.T) {
	target := policy.Target{ExtensionID: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", UpdateURL: "https://example.com/update"}
	cfg := policy.Config{Extensions: []policy.Extension{
		{Name: "blocknsfw", Chrome: target, Edge: target},
		{Name: "sieve", Chrome: target, Edge: target, Disabled: true},
	}}
	browsers := []policy.Status{
		{Kind: policy.Chrome, Installed: true, Locked: true},
		{Kind: policy.Edge, Installed: true, Locked: true},
	}
	rows := extensionRows(cfg, browsers, func(single policy.Config) []policy.Status {
		if len(single.Extensions) != 1 || single.Extensions[0].Name != "blocknsfw" {
			t.Fatalf("unexpected extension policy lookup: %+v", single.Extensions)
		}
		return []policy.Status{
			{Kind: policy.Chrome, Installed: true, Locked: true},
			{Kind: policy.Edge, Installed: true},
		}
	})
	if row := rows[0]; !row.Enabled || row.Locked != 1 || row.Total != 2 {
		t.Errorf("BlockNSFW row = %+v, want enabled and 1 of 2 locked", row)
	}
	if row := rows[1]; row.Enabled || row.Locked != 0 || row.Total != 2 {
		t.Errorf("Sieve row = %+v, want disabled and 0 of 2 locked", row)
	}
}
