package main

import "testing"

func TestHello(t *testing.T) {
	got := Hello("Shane")
	want := "Hello, Shane"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestHelloEmpty(t *testing.T) {
	got := Hello("")
	want := "Hello, world"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}
