// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package packaging

import (
	"crypto/sha256"
	"encoding/pem"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

// TestAppSignJava: app-sign.sh has apksigner run on JAVA_HOME's Java where
// that is set, and on the PATH's where it is not. apksigner itself runs the
// PATH's java and reads no JAVA_HOME, so that a job which sets JAVA_HOME
// alone signed with the runner image's default.
func TestAppSignJava(t *testing.T) {
	t.Parallel()
	bash := scriptShell(t)
	for _, tool := range []string{"openssl", "sha256sum"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip("no " + tool)
		}
	}
	cert := filepath.Join("..", "app", "android", "signing", "app-cert.pem")
	b, err := os.ReadFile(cert)
	if err != nil {
		t.Fatal(err)
	}
	block, _ := pem.Decode(b)
	if block == nil {
		t.Fatalf("%s is no PEM file", cert)
	}

	for _, c := range []struct {
		name     string
		javaHome bool
		want     string
	}{
		{"JAVA_HOME set", true, "java of JAVA_HOME: sign\njava of JAVA_HOME: verify\n"},
		{"no JAVA_HOME", false, "java of the PATH: sign\njava of the PATH: verify\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			write := func(name, text string) string {
				t.Helper()
				p := filepath.Join(dir, name)
				if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(p, []byte(text), 0o755); err != nil {
					t.Fatal(err)
				}
				return p
			}
			calls := filepath.Join(dir, "calls")
			write("jdk/bin/java", "#!/bin/sh\necho \"java of JAVA_HOME: $1\" >>\"$CALLS\"\n")
			write("path/java", "#!/bin/sh\necho \"java of the PATH: $1\" >>\"$CALLS\"\n")
			// as build-tools' own script, which ends in `exec java … -jar`
			write("build-tools/apksigner", `#!/usr/bin/env bash
java "$@"
if [ "$1" = verify ]; then
	echo "Verified using v3 scheme (APK Signature Scheme v3): true"
	echo "Signer #1 certificate SHA-256 digest: $DIGEST"
	exit 0
fi
while [ "$1" != --out ]; do shift; done
cp "$3" "$2"
`)
			in, ks := write("in.apk", "an app"), write("keys.p12", "keys")
			out := filepath.Join(dir, "out.apk")

			cmd := exec.Command(bash, "app-sign.sh", "apk", in, out, ks, "alias", cert)
			cmd.Env = slices.Concat(os.Environ(), []string{
				"APP_KS_PASS=test", "BUILD_TOOLS=" + filepath.Join(dir, "build-tools"),
				"CALLS=" + calls, fmt.Sprintf("DIGEST=%x", sha256.Sum256(block.Bytes)),
				"PATH=" + filepath.Join(dir, "path") + string(os.PathListSeparator) + os.Getenv("PATH"),
				"JAVA_HOME=",
			})
			if c.javaHome {
				cmd.Env = append(cmd.Env, "JAVA_HOME="+filepath.Join(dir, "jdk"))
			}
			if got, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("app-sign.sh: %v\n%s", err, got)
			}
			got, err := os.ReadFile(calls)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != c.want {
				t.Errorf("apksigner ran on\n%swant\n%s", got, c.want)
			}
			if _, err := os.Stat(out); err != nil {
				t.Error(err)
			}
		})
	}
}
