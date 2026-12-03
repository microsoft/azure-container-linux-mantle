// Copyright (c) Microsoft Corporation.
// Licensed under the MIT License.

package misc

import "regexp"

// Recognize the proprietary x86_64 module's NVRM version header, not merely
// NVIDIA's name (which is also present in the open module's version file).
var proprietaryNvidiaModule = regexp.MustCompile(`(?m)^NVRM version:\s+NVIDIA UNIX x86_64 Kernel Module\s+[0-9]+\.[0-9]+(?:\.[0-9]+)?(?:\s|$)`)

func isProprietaryNvidiaModule(version string) bool {
	return proprietaryNvidiaModule.MatchString(version)
}
