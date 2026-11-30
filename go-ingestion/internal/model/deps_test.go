package model_test

import (
	"os/exec"
	"strings"
	"testing"
)

// store / server / pipeline は engine 配下 (共通 interface・exec・gRPC 実装) に
// 依存してはならない (issue #187, #164)。
func TestNoEngineDependency(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go コマンドが見つからない")
	}
	const engine = "github.com/flipslidersand-labs/dataguard-rail/internal/engine"
	for _, pkg := range []string{"store", "server", "pipeline"} {
		out, err := exec.Command("go", "list", "-deps", "../"+pkg).CombinedOutput()
		if err != nil {
			t.Fatalf("go list %s: %v\n%s", pkg, err, out)
		}
		for _, dep := range strings.Fields(string(out)) {
			if dep == engine || strings.HasPrefix(dep, engine+"/") {
				t.Errorf("internal/%s が %s に依存している", pkg, dep)
			}
		}
	}
}

// engine (共通 interface) と engine/execrunner は gRPC スタックを引き込んではならない (issue #164)。
func TestExecEngineNoGrpcDependency(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go コマンドが見つからない")
	}
	for _, pkg := range []string{"engine", "engine/execrunner"} {
		out, err := exec.Command("go", "list", "-deps", "../"+pkg).CombinedOutput()
		if err != nil {
			t.Fatalf("go list %s: %v\n%s", pkg, err, out)
		}
		for _, dep := range strings.Fields(string(out)) {
			if strings.HasPrefix(dep, "google.golang.org/grpc") ||
				dep == "github.com/flipslidersand-labs/dataguard-rail/internal/engine/grpcclient" {
				t.Errorf("internal/%s が %s に依存している", pkg, dep)
			}
		}
	}
}
