package ui

import "testing"

func TestTextFieldEditsAtCaretAndSelection(t *testing.T) {
	field := NewTextInput("dev.exmple.org")
	field.move(len("dev.ex"), false)
	if !field.Insert("a", 120) || field.value != "dev.example.org" {
		t.Fatalf("insertion did not use the caret: %q", field.value)
	}
	field.move(0, false)
	field.move(3, true)
	if !field.Insert("prod", 120) || field.value != "prod.example.org" {
		t.Fatalf("typing did not replace selection: %q", field.value)
	}
	field.move(4, false)
	if !field.erase(1) || field.value != "prodexample.org" {
		t.Fatalf("forward delete did not remove the next character: %q", field.value)
	}
}

func TestTextFieldEditsWholeGraphemes(t *testing.T) {
	field := NewTextInput("a\u0301👩‍💻")
	field.erase(-1)
	if field.value != "a\u0301" {
		t.Fatalf("backspace split a joined emoji: %q", field.value)
	}
	field.move(0, false)
	field.step(1, true)
	if !field.Insert("e\u0301", 6) || field.value != "e\u0301" || field.caret != 3 {
		t.Fatalf("could not replace a composed letter: %+v", field)
	}
	field.Insert("🎵zo", 6)
	if field.value != "e\u0301" {
		t.Fatalf("length limit split a grapheme: %q", field.value)
	}
}

func TestTextFieldPasteStaysSingleLine(t *testing.T) {
	field := NewTextInput("")
	field.Insert("uno\r\ndos\ttres\x1b", 120)
	if field.value != "uno dos tres" {
		t.Fatalf("single-line field accepted control characters: %q", field.value)
	}
}
