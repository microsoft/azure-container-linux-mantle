// Copyright (c) Microsoft Corporation.
// Licensed under the MIT License.

package misc

import "testing"

func TestIsProprietaryNvidiaModule(t *testing.T) {
	for _, tt := range []struct {
		name    string
		version string
		want    bool
	}{
		{
			name:    "proprietary",
			version: "NVRM version: NVIDIA UNIX x86_64 Kernel Module  580.95.05  Wed Oct 1 08:40:00 UTC 2025\nGCC version: gcc version 13.2.0\n",
			want:    true,
		},
		{
			name:    "open",
			version: "NVRM version: NVIDIA UNIX Open Kernel Module for x86_64  580.95.05  Release Build\nGCC version: gcc version 13.2.0\n",
		},
		{name: "empty"},
		{name: "unknown", version: "NVRM version: unknown\n"},
		{name: "smi is not module evidence", version: "NVIDIA-SMI 580.95.05 Driver Version: 580.95.05 CUDA Version: 13.0\n"},
		{name: "missing version", version: "NVRM version: NVIDIA UNIX x86_64 Kernel Module\n"},
		{name: "unknown module kind", version: "NVRM version: NVIDIA UNIX Future Kernel Module  580.95.05\n"},
		{name: "unrecognized version", version: "NVRM version: NVIDIA UNIX x86_64 Kernel Module  unknown\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := isProprietaryNvidiaModule(tt.version); got != tt.want {
				t.Fatalf("isProprietaryNvidiaModule(%q) = %t, want %t", tt.version, got, tt.want)
			}
		})
	}
}
