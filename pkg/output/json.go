package output

import (
	"encoding/json"
	"fmt"

	"github.com/freedom07/envdiff/pkg/diff"
)

type jsonOutput struct {
	Source    string      `json:"source"`
	Target   string      `json:"target"`
	Missing  []jsonEntry `json:"missing,omitempty"`
	Extra    []jsonEntry `json:"extra,omitempty"`
	Different []jsonEntry `json:"different,omitempty"`
	Empty    []jsonEntry `json:"empty,omitempty"`
	OK       bool        `json:"ok"`
}

type jsonEntry struct {
	Key string `json:"key"`
}

// PrintJSON prints the diff result as JSON to stdout.
func PrintJSON(result *diff.Result) {
	out := jsonOutput{
		Source: result.SourcePath,
		Target: result.TargetPath,
		OK:     !result.HasIssues,
	}

	for _, e := range result.Missing {
		out.Missing = append(out.Missing, jsonEntry{Key: e.Key})
	}
	for _, e := range result.Extra {
		out.Extra = append(out.Extra, jsonEntry{Key: e.Key})
	}
	for _, e := range result.Different {
		out.Different = append(out.Different, jsonEntry{Key: e.Key})
	}
	for _, e := range result.Empty {
		out.Empty = append(out.Empty, jsonEntry{Key: e.Key})
	}

	data, _ := json.MarshalIndent(out, "", "  ")
	fmt.Println(string(data))
}
