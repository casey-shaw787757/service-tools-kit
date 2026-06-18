package main

import "testing"

func TestBasics(t *testing.T) {
	if 1+1 != 2 {
		t.Fatal("math broke")
	}
}
