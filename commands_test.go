package finch

import (
	"testing"
)

func TestSimpleCommand(t *testing.T) {
	goodMessage := "/start"
	goodMessage2 := "/start param1 param2"
	goodMessage3 := "/start@FinchExampleBot"
	goodMessage4 := "/start@FinchExampleBot param1 param2"
	badMessage := "/stop"

	if !SimpleCommand("start", goodMessage) {
		t.Error("goodMessage did not return true")
	}

	if !SimpleCommand("start", goodMessage2) {
		t.Error("goodMessage2 did not return true")
	}

	if !SimpleCommand("start", goodMessage3) {
		t.Error("goodMessage3 did not return true")
	}

	if !SimpleCommand("start", goodMessage4) {
		t.Error("goodMessage4 did not return true")
	}

	if SimpleCommand("start", badMessage) {
		t.Error("badMessage did not return false")
	}
}

func TestSimpleArgCommand(t *testing.T) {
	goodMessage := "/start arg1 arg2"
	goodMessage2 := "/start@FinchExampleBot arg1 arg2"
	badMessage := "/start arg1"
	badMessage2 := "/start arg1 arg2 arg3"

	if !SimpleArgCommand("start", 2, goodMessage) {
		t.Error("goodMessage did not return true")
	}

	if !SimpleArgCommand("start", 2, goodMessage2) {
		t.Error("goodMessage2 did not return true")
	}

	if SimpleArgCommand("start", 2, badMessage) {
		t.Error("badMessage did not return false")
	}

	if SimpleArgCommand("start", 2, badMessage2) {
		t.Error("badMessage2 did not return false")
	}
}

func TestSimpleArgCommandEdgeCases(t *testing.T) {
	// No arguments given, none expected.
	if !SimpleArgCommand("start", 0, "/start") {
		t.Error("no args, 0 expected: did not return true")
	}

	// Repeated whitespace between arguments should still count 2 args.
	if !SimpleArgCommand("start", 2, "/start arg1  arg2") {
		t.Error("double space between args: did not return true")
	}

	// Repeated whitespace after the trigger, before the args.
	if !SimpleArgCommand("start", 2, "/start  arg1 arg2") {
		t.Error("double space after trigger: did not return true")
	}

	// Trailing whitespace should not add an argument.
	if !SimpleArgCommand("start", 1, "/start arg1 ") {
		t.Error("trailing space: did not return true")
	}
}
