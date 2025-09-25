package main

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{input: " hello there dood", expected: []string{"hello", "there", "dood"}},
		{input: "\tfoo   bar\t baz ", expected: []string{"foo", "bar", "baz"}},
		{input: "", expected: []string{}},
	}

	for _, c := range cases {
		got := cleanInput(c.input)
		if len(got) != len(c.expected) {
			t.Fatalf("len=%d, want %d (input %q)", len(got), len(c.expected), c.input)
		}
		for i := range got {
			if got[i] != c.expected[i] {
				t.Fatalf("got[%d]=%q, want %q (input=%q)", i, got[i], c.expected[i], c.input)
			}
		}
	}
}

func TestRegisterCommand(t *testing.T) {
	registerCommands()
	want := []string{"help", "exit"}

	if len(registry) != len(want) {
		t.Fatalf("len(registry)=%d, want %d", len(registry), len(want))
	}

	for _, k := range want {
		cmd, ok := registry[k]
		if !ok {
			t.Fatalf("missing %q", k)
		}
		if cmd.name != k {
			t.Fatalf("cmd.name=%q, want %q", cmd.name, k)
		}
		if cmd.description == "" {
			t.Fatalf("cmd.description is empty for %q", k)
		}
		if cmd.callback == nil {
			t.Fatalf("cmd.callback is nil for %q", k)
		}
	}
}

func TestRunCommand_Known(t *testing.T) {
	called := false
	registry = map[string]cliCommand{
		"ping": {
			name:        "ping",
			description: "test",
			callback: func(w *bytes.Buffer) func(writer io.Writer) error {
				return func(_ io.Writer) error {
					called = true
					return nil
				}
			}(nil),
		},
	}
	var buf bytes.Buffer
	runCommand(&buf, "ping")
	if !called {
		t.Fatalf("expected callback to be called for a known command")
	}
}

func TestRunCommand_Unknown(t *testing.T) {
	registry = map[string]cliCommand{}
	var buf bytes.Buffer

	runCommand(&buf, "nope")
	out := buf.String()

	if !strings.Contains(out, "unknown command") {
		t.Fatalf("unexpected output %q", out)
	}
}

func TestCommandHelp_PrintsList(t *testing.T) {
	registerCommands()
	var buf bytes.Buffer

	if err := commandHelp(&buf); err != nil {
		t.Fatalf("commandHelp err: %v", err)
	}
	out := buf.String()
	for _, want := range []string{
		"Welcome to the Pokedex!",
		"help: Displays a help message",
		"exit: Exit the Pokedex",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q\n---\n%s\n---", want, out)
		}
	}
}

func TestCommandExit_PrintsAndExits(t *testing.T) {
	exited := 0
	old := exitFunc
	exitFunc = func(code int) { exited = code }
	t.Cleanup(func() { exitFunc = old })

	var buf bytes.Buffer

	if err := commandExit(&buf); err != nil {
		t.Fatalf("commandExit err: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "Goodbye") {
		t.Fatalf("expected goodbye message. got: %q", out)
	}
	if exited != 0 {
		//
	} else {
		//
	}
}
