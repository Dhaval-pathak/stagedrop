package main

import (
	"strings"
	"testing"
)

func TestRedactBrokerURL(t *testing.T) {
	got := redactBrokerURL("rediss://:secretpassword123@ec2-100-60-106-91.compute-1.amazonaws.com:20310")
	if strings.Contains(got, "secretpassword123") {
		t.Fatalf("expected password redacted, got %q", got)
	}
	if got != "rediss://***@ec2-100-60-106-91.compute-1.amazonaws.com:20310" {
		t.Fatalf("unexpected redacted URL: %q", got)
	}

	local := redactBrokerURL("redis://localhost:6379")
	if local != "redis://localhost:6379" {
		t.Fatalf("expected local non-auth URL unchanged, got %q", local)
	}
}
