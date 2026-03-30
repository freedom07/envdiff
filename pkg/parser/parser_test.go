package parser

import (
	"os"
	"testing"
)

func writeTemp(t *testing.T, content string) string {
	t.Helper()
	f, err := os.CreateTemp("", "envdiff-test-*.env")
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString(content)
	f.Close()
	t.Cleanup(func() { os.Remove(f.Name()) })
	return f.Name()
}

func TestBasicKeyValue(t *testing.T) {
	path := writeTemp(t, "FOO=bar\nBAZ=qux\n")
	env, err := Parse(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(env.Entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(env.Entries))
	}
	if env.Entries["FOO"].Value != "bar" {
		t.Errorf("FOO = %q, want %q", env.Entries["FOO"].Value, "bar")
	}
}

func TestComments(t *testing.T) {
	path := writeTemp(t, "# this is a comment\nFOO=bar\n# another comment\n")
	env, err := Parse(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(env.Entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(env.Entries))
	}
}

func TestEmptyLines(t *testing.T) {
	path := writeTemp(t, "\nFOO=bar\n\nBAZ=qux\n\n")
	env, err := Parse(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(env.Entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(env.Entries))
	}
}

func TestEmptyValue(t *testing.T) {
	path := writeTemp(t, "EMPTY_KEY=\n")
	env, err := Parse(path)
	if err != nil {
		t.Fatal(err)
	}
	e := env.Entries["EMPTY_KEY"]
	if !e.Empty {
		t.Error("expected Empty=true for EMPTY_KEY")
	}
}

func TestExportPrefix(t *testing.T) {
	path := writeTemp(t, "export MY_VAR=hello\n")
	env, err := Parse(path)
	if err != nil {
		t.Fatal(err)
	}
	if env.Entries["MY_VAR"].Value != "hello" {
		t.Errorf("MY_VAR = %q, want %q", env.Entries["MY_VAR"].Value, "hello")
	}
}

func TestDoubleQuotes(t *testing.T) {
	path := writeTemp(t, `KEY="hello world"` + "\n")
	env, err := Parse(path)
	if err != nil {
		t.Fatal(err)
	}
	if env.Entries["KEY"].Value != "hello world" {
		t.Errorf("KEY = %q, want %q", env.Entries["KEY"].Value, "hello world")
	}
}

func TestSingleQuotes(t *testing.T) {
	path := writeTemp(t, `KEY='hello world'` + "\n")
	env, err := Parse(path)
	if err != nil {
		t.Fatal(err)
	}
	if env.Entries["KEY"].Value != "hello world" {
		t.Errorf("KEY = %q, want %q", env.Entries["KEY"].Value, "hello world")
	}
}

func TestMultilineValue(t *testing.T) {
	content := `KEY="line1
line2
line3"
OTHER=simple
`
	path := writeTemp(t, content)
	env, err := Parse(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(env.Entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(env.Entries))
	}
	val := env.Entries["KEY"].Value
	if val != "line1\nline2\nline3" {
		t.Errorf("KEY = %q, want multiline value", val)
	}
}

func TestEscapeSequences(t *testing.T) {
	path := writeTemp(t, `KEY="hello \"world\""` + "\n")
	env, err := Parse(path)
	if err != nil {
		t.Fatal(err)
	}
	if env.Entries["KEY"].Value != `hello "world"` {
		t.Errorf("KEY = %q, want %q", env.Entries["KEY"].Value, `hello "world"`)
	}
}

func TestOrderPreserved(t *testing.T) {
	path := writeTemp(t, "C=3\nA=1\nB=2\n")
	env, err := Parse(path)
	if err != nil {
		t.Fatal(err)
	}
	expected := []string{"C", "A", "B"}
	for i, key := range env.Order {
		if key != expected[i] {
			t.Errorf("Order[%d] = %q, want %q", i, key, expected[i])
		}
	}
}
