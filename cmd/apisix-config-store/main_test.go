// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestVersion(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"--version"}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	fields := strings.Fields(stdout.String())
	if len(fields) != 2 || fields[0] != "apisix-config-store" || stderr.Len() != 0 {
		t.Fatalf("unexpected version output: stdout=%q stderr=%q", stdout.String(), stderr.String())
	}
}

func TestUsage(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		code int
		want string
	}{
		{"no arguments", nil, 0, "Usage: apisix-config-store"},
		{"help", []string{"--help"}, 0, "Usage: apisix-config-store"},
		{"unknown flag", []string{"--unknown"}, 2, "unknown"},
		{"extra argument", []string{"--version", "extra"}, 2, "unexpected argument"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tc.args, &stdout, &stderr)
			if code != tc.code || !strings.Contains(stdout.String()+stderr.String(), tc.want) {
				t.Fatalf("exit %d: stdout=%q stderr=%q", code, stdout.String(), stderr.String())
			}
			if code != 0 && stdout.Len() != 0 {
				t.Fatalf("unexpected stdout on error: %q", stdout.String())
			}
		})
	}
}
