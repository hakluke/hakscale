package main

import (
	"reflect"
	"testing"
)

func TestGenerateCommandsPreservesTwoFileOrder(t *testing.T) {
	got, err := generateCommands(
		[][]string{{"a1", "a2"}, {"b1", "b2"}},
		[]string{"p1", "p2"},
		"echo _p1_ _p2_",
	)
	if err != nil {
		t.Fatalf("generateCommands returned error: %v", err)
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
	got, err := generateCommands(
		[][]string{{"a1", "a2"}, {"b1", "b2"}, {"c1", "c2"}},
		[]string{"p1", "p2", "p3"},
		"cmd _p1_ _p2_ _p3_",
	)
	if err != nil {
		t.Fatalf("generateCommands returned error: %v", err)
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
	_, err := generateCommands(
		[][]string{{"a1"}, {}},
		[]string{"p1", "p2"},
		"echo _p1_ _p2_",
	)
	if err == nil {
		t.Fatal("expected error for empty parameter file")
	}
}

func TestGenerateCommandsSingleFileOrder(t *testing.T) {
	got, err := generateCommands(
		[][]string{{"google.com", "bing.com", "hakluke.com"}},
		[]string{"host"},
		"ping _host_",
	)
	if err != nil {
		t.Fatalf("generateCommands returned error: %v", err)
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
