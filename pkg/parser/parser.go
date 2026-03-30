package parser

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Entry represents a single key-value pair from an .env file.
type Entry struct {
	Key   string
	Value string
	Empty bool // true if KEY= with no value
}

// EnvFile represents a parsed .env file.
type EnvFile struct {
	Path    string
	Entries map[string]Entry
	Order   []string // preserves insertion order
}

// Parse reads an .env file and returns structured entries.
func Parse(path string) (*EnvFile, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("cannot open %s: %w", path, err)
	}
	defer f.Close()

	env := &EnvFile{
		Path:    path,
		Entries: make(map[string]Entry),
	}

	scanner := bufio.NewScanner(f)
	var multilineKey string
	var multilineValue strings.Builder

	for scanner.Scan() {
		line := scanner.Text()

		// Handle multiline continuation (inside double quotes)
		if multilineKey != "" {
			if strings.HasSuffix(strings.TrimRight(line, " \t"), `"`) {
				// End of multiline value
				multilineValue.WriteString("\n")
				multilineValue.WriteString(strings.TrimRight(line, " \t"))
				raw := multilineValue.String()
				// Remove surrounding quotes
				val := raw[1 : len(raw)-1]
				val = unescapeValue(val)
				env.addEntry(multilineKey, val)
				multilineKey = ""
				multilineValue.Reset()
			} else {
				multilineValue.WriteString("\n")
				multilineValue.WriteString(line)
			}
			continue
		}

		trimmed := strings.TrimSpace(line)

		// Skip empty lines and comments
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		// Strip optional "export " prefix
		if strings.HasPrefix(trimmed, "export ") {
			trimmed = strings.TrimPrefix(trimmed, "export ")
			trimmed = strings.TrimSpace(trimmed)
		}

		// Split on first "="
		idx := strings.Index(trimmed, "=")
		if idx < 0 {
			continue // not a valid key=value line
		}

		key := strings.TrimSpace(trimmed[:idx])
		val := trimmed[idx+1:]

		// Check for multiline start (double-quoted, no closing quote on same line)
		if strings.HasPrefix(val, `"`) && !strings.HasSuffix(val, `"`) {
			multilineKey = key
			multilineValue.Reset()
			multilineValue.WriteString(val)
			continue
		}

		// Strip surrounding quotes
		val = stripQuotes(val)
		val = unescapeValue(val)

		env.addEntry(key, val)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading %s: %w", path, err)
	}

	return env, nil
}

func (e *EnvFile) addEntry(key, value string) {
	entry := Entry{
		Key:   key,
		Value: value,
		Empty: value == "",
	}
	e.Entries[key] = entry
	e.Order = append(e.Order, key)
}

func stripQuotes(s string) string {
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
			return s[1 : len(s)-1]
		}
	}
	return s
}

func unescapeValue(s string) string {
	s = strings.ReplaceAll(s, `\"`, `"`)
	s = strings.ReplaceAll(s, `\n`, "\n")
	return s
}
