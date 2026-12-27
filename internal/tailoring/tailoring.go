// Package tailoring writes docket's schema version 3 tailoring format.
// It is the output half of burden-of-proof/internal/tailoring; keep them in step.
package tailoring

import (
	"fmt"
	"strings"
)

const SchemaVersion = 3

type Layer string

const (
	Root Layer = "root"
	Host Layer = "host"
)

// Rule is one partial-inventory row.
type Rule struct {
	RuleName string
	STIGID   string
	SVID     string
	Status   string
	Comment  string
}

// File is a schema v3 tailoring document.
type File struct {
	SchemaVersion   int
	BenchmarkID     string
	BenchmarkSHA256 string
	Rules           []Rule
	Layer           Layer
}

// Format renders a schema v3 file. The root layer includes benchmark_sha256.
// The host layer does not. rule_name is omitted when empty.
func Format(f File) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "schema_version: %d\n", SchemaVersion)
	fmt.Fprintf(&b, "benchmark_id: %s\n", f.BenchmarkID)
	if f.Layer != Host {
		hash := f.BenchmarkSHA256
		if hash == "" {
			hash = "rehash-me"
		}
		fmt.Fprintf(&b, "benchmark_sha256: %s\n", hash)
	}
	if len(f.Rules) == 0 {
		b.WriteString("rules: []\n")
		return []byte(b.String())
	}
	b.WriteString("rules:\n")
	for _, rule := range f.Rules {
		b.WriteString("  - stig_id: " + rule.STIGID + "\n")
		b.WriteString("    sv_id: " + rule.SVID + "\n")
		if rule.RuleName != "" {
			b.WriteString("    rule_name: " + rule.RuleName + "\n")
		}
		b.WriteString("    status: " + rule.Status + "\n")
		if strings.TrimSpace(rule.Comment) != "" {
			b.WriteString("    comment: " + quoteYAML(rule.Comment) + "\n")
		}
	}
	return []byte(b.String())
}

func quoteYAML(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '"':
			b.WriteString(`\"`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if r < 0x20 {
				fmt.Fprintf(&b, `\u%04x`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}
