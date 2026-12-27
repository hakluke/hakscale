package main

import (
	"reflect"
	"testing"
)

func collectCommands(fileSlices [][]string, placeholders []string, command string) ([]string, error) {
	if err := validateCombinationInputs(fileSlices, placeholders); err != nil {
		return nil, err
	}
	var commands []string
	forEachCommand(fileSlices, placeholders, command, func(line string) {
		commands = append(commands, line)
	})
	return commands, nil
}

func TestGenerateCommandsPreservesTwoFileOrder(t *testing.T) {
	got, err := collectCommands(
		[][]string{{"a1", "a2"}, {"b1", "b2"}},
		[]string{"p1", "p2"},
		"echo _p1_ _p2_",
	)
	if err != nil {
		t.Fatalf("collectCommands returned error: %v", err)
	}
	want := []string{
		"echo a2 b2",
		"echo a1 b2",
		"echo a2 b1",
		"echo a1 b1",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestGenerateCommandsThreeFiles(t *testing.T) {
	got, err := collectCommands(
		[][]string{{"a1", "a2"}, {"b1", "b2"}, {"c1", "c2"}},
		[]string{"p1", "p2", "p3"},
		"cmd _p1_ _p2_ _p3_",
	)
	if err != nil {
		t.Fatalf("collectCommands returned error: %v", err)
	}
	want := []string{
		"cmd a2 b2 c2",
		"cmd a1 b2 c2",
		"cmd a2 b1 c2",
		"cmd a1 b1 c2",
		"cmd a2 b2 c1",
		"cmd a1 b2 c1",
		"cmd a2 b1 c1",
		"cmd a1 b1 c1",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestGenerateCommandsRejectsEmptyFile(t *testing.T) {
	_, err := collectCommands(
		[][]string{{"a1"}, {}},
		[]string{"p1", "p2"},
		"echo _p1_ _p2_",
	)
	if err == nil {
		t.Fatal("expected error for empty parameter file")
	}
}

func TestGenerateCommandsSingleFileOrder(t *testing.T) {
	got, err := collectCommands(
		[][]string{{"google.com", "bing.com", "hakluke.com"}},
		[]string{"host"},
		"ping _host_",
	)
	if err != nil {
		t.Fatalf("collectCommands returned error: %v", err)
	}
	want := []string{
		"ping hakluke.com",
		"ping bing.com",
		"ping google.com",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestForEachCommandStreamsWithoutCollecting(t *testing.T) {
	var first string
	count := 0
	forEachCommand(
		[][]string{{"a1", "a2"}, {"b1", "b2"}, {"c1", "c2"}},
		[]string{"p1", "p2", "p3"},
		"cmd _p1_ _p2_ _p3_",
		func(line string) {
			count++
			if count == 1 {
				first = line
			}
		},
	)
	if first != "cmd a2 b2 c2" {
		t.Fatalf("first streamed command = %q, want %q", first, "cmd a2 b2 c2")
	}
	if count != 8 {
		t.Fatalf("streamed %d commands, want 8", count)
	}
}
