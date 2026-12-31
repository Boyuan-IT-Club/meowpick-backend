// Copyright 2026 Boyuan-IT-Club
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// Invoke the test binary because the CLI terminates invalid commands via os.Exit.
func TestCLIArguments(t *testing.T) {
	if os.Getenv("MEOWPICK_CLI_TEST_CHILD") == "1" {
		os.Args = append([]string{"meowpick"}, os.Args[3:]...)
		main()
		return
	}
	for _, tc := range []struct{ args, want string }{
		{"", "meowpick apikey create|list|update|revoke"},
		{"apikey other", "unknown command"},
		{"apikey update", "missing key ID"},
		{"apikey revoke invalid", "invalid key ID"},
		{"apikey list extra", "unexpected arguments"},
		{"apikey create -name test -username admin -ttl=-1h", "require username, name and nonnegative ttl"},
		{"apikey create -name test -username admin -scopes unknown", "invalid or missing scope"},
		{"apikey list", "cannot open MongoDB or initialize indexes"},
	} {
		t.Run(tc.args, func(t *testing.T) {
			args := append([]string{"-test.run=^TestCLIArguments$", "--"}, strings.Fields(tc.args)...)
			cmd := exec.CommandContext(t.Context(), os.Args[0], args...)
			cmd.Env = []string{"MEOWPICK_CLI_TEST_CHILD=1"}
			out, err := cmd.CombinedOutput()
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 1 || !strings.Contains(string(out), tc.want) {
				t.Fatalf("args=%q err=%v output=%s", tc.args, err, out)
			}
		})
	}
}
