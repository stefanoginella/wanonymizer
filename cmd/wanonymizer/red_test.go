package main

import "testing"

func TestTemporaryFailure(t *testing.T) {
	t.Fatal("this test fails on purpose")
}
