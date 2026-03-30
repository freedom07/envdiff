package diff

import (
	"sort"

	"github.com/freedom07/envdiff/pkg/parser"
)

// DiffType categorizes a difference between two env files.
type DiffType int

const (
	Missing   DiffType = iota // key in source but not in target
	Extra                     // key in target but not in source
	Different                 // key in both but values differ
	EmptyVal                  // key exists in target but value is empty
)

// DiffEntry represents a single difference.
type DiffEntry struct {
	Type DiffType
	Key  string
	// SourceValue and TargetValue hold the actual values (for masking decisions upstream)
	SourceValue string
	TargetValue string
}

// Result holds the full comparison result.
type Result struct {
	SourcePath string
	TargetPath string
	Missing    []DiffEntry
	Extra      []DiffEntry
	Different  []DiffEntry
	Empty      []DiffEntry
	HasIssues  bool // true if any MISSING keys exist (exit code trigger)
}

// Compare compares source (e.g. .env.example) against target (e.g. .env).
// "Missing" means in source but not in target.
// "Extra" means in target but not in source.
func Compare(source, target *parser.EnvFile) *Result {
	r := &Result{
		SourcePath: source.Path,
		TargetPath: target.Path,
	}

	// Find missing and different keys
	for _, key := range source.Order {
		srcEntry := source.Entries[key]
		tgtEntry, exists := target.Entries[key]

		if !exists {
			r.Missing = append(r.Missing, DiffEntry{
				Type:        Missing,
				Key:         key,
				SourceValue: srcEntry.Value,
			})
			continue
		}

		if tgtEntry.Empty {
			r.Empty = append(r.Empty, DiffEntry{
				Type:        EmptyVal,
				Key:         key,
				TargetValue: tgtEntry.Value,
			})
			continue
		}

		if srcEntry.Value != tgtEntry.Value && srcEntry.Value != "" {
			r.Different = append(r.Different, DiffEntry{
				Type:        Different,
				Key:         key,
				SourceValue: srcEntry.Value,
				TargetValue: tgtEntry.Value,
			})
		}
	}

	// Find extra keys (in target but not in source)
	targetKeys := make([]string, 0)
	for _, key := range target.Order {
		if _, exists := source.Entries[key]; !exists {
			targetKeys = append(targetKeys, key)
		}
	}
	sort.Strings(targetKeys)
	for _, key := range targetKeys {
		tgtEntry := target.Entries[key]
		r.Extra = append(r.Extra, DiffEntry{
			Type:        Extra,
			Key:         key,
			TargetValue: tgtEntry.Value,
		})
	}

	r.HasIssues = len(r.Missing) > 0

	return r
}
