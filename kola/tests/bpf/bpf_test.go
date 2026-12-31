// Copyright (c) Microsoft Corporation.
// Licensed under the MIT License.

package bpf

import "testing"

func TestHasStdout(t *testing.T) {
	const (
		stderrLine = `{"log":"1 warning generated.\n","stream":"stderr","time":"2026-01-01T00:00:01Z"}`
		stdoutLine = `{"log":"PCOMM            PID     PPID    RET ARGS\n","stream":"stdout","time":"2026-01-01T00:00:04Z"}`
	)

	for _, tt := range []struct {
		name string
		logs string
		want bool
	}{
		{name: "empty"},
		{name: "stderr only", logs: stderrLine + "\n"},
		{name: "stdout only", logs: stdoutLine + "\n", want: true},
		{name: "stdout after stderr", logs: stderrLine + "\n" + stdoutLine + "\n", want: true},
		{name: "not a log line", logs: "stdout\n"},
		{name: "cut off line", logs: stderrLine + "\n" + stdoutLine[:40]},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := hasStdout([]byte(tt.logs)); got != tt.want {
				t.Fatalf("hasStdout(%q) = %t, want %t", tt.logs, got, tt.want)
			}
		})
	}
}
