package syscheck

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestDockerfileRuntimeInstalls32BitLibrariesOnAMD64(t *testing.T) {
	dockerfile, err := os.ReadFile(filepath.Join("..", "..", "Dockerfile"))
	if errors.Is(err, os.ErrNotExist) {
		t.Skip("Dockerfile is not present")
	}
	if err != nil {
		t.Fatalf("read Dockerfile: %v", err)
	}

	runtimeStage, ok := dockerfileStage(string(dockerfile), "runtime")
	if !ok {
		t.Fatal("Dockerfile has no runtime stage")
	}

	if !regexp.MustCompile(`(?im)^ARG\s+TARGETARCH(?:\s*=\s*\S+)?\s*$`).MatchString(runtimeStage) {
		t.Fatal("runtime stage must declare the TARGETARCH build argument")
	}

	runtimeCommands := normalizeDockerfileContinuations(runtimeStage)
	condition := `\bif\s*\[\s*"?\$TARGETARCH"?\s*=\s*"amd64"\s*\]\s*;\s*then\b`
	archGates := regexp.MustCompile(`(?is)` + condition + `(.*?)\bfi\b`).FindAllStringSubmatch(runtimeCommands, -1)

	addsI386 := false
	for _, block := range archGates {
		thenBranch := block[1]
		if regexp.MustCompile(`(?i)\bdpkg\s+--add-architecture\s+i386\b`).MatchString(thenBranch) {
			addsI386 = true
		}
	}

	installGates := regexp.MustCompile(`(?is)` + condition + `(.*?)\belse\b(.*?)\bfi\b`).FindAllStringSubmatch(runtimeCommands, -1)
	installsLibraries := false
	for _, block := range installGates {
		thenBranch := block[1]
		elseBranch := block[2]
		if regexp.MustCompile(`(?i)\bapt-get\s+install\b`).MatchString(thenBranch) &&
			strings.Contains(thenBranch, "lib32gcc-s1") &&
			strings.Contains(thenBranch, "lib32stdc++6") &&
			regexp.MustCompile(`(?i)\bapt-get\s+install\b`).MatchString(elseBranch) &&
			!strings.Contains(elseBranch, "lib32gcc-s1") &&
			!strings.Contains(elseBranch, "lib32stdc++6") {
			installsLibraries = true
		}
	}

	if !addsI386 {
		t.Error("runtime stage must add the i386 architecture inside an amd64-only condition")
	}
	if !installsLibraries {
		t.Error("runtime stage must install lib32gcc-s1 and lib32stdc++6 inside an amd64-only condition")
	}
}

func dockerfileStage(dockerfile, name string) (string, bool) {
	lines := strings.Split(dockerfile, "\n")
	start := -1
	end := len(lines)

	for i, line := range lines {
		fields := strings.Fields(line)
		if len(fields) == 0 || !strings.EqualFold(fields[0], "FROM") {
			continue
		}
		if start >= 0 {
			end = i
			break
		}
		if len(fields) >= 4 && strings.EqualFold(fields[len(fields)-2], "AS") && strings.EqualFold(fields[len(fields)-1], name) {
			start = i
		}
	}

	if start < 0 {
		return "", false
	}
	return strings.Join(lines[start:end], "\n"), true
}

func normalizeDockerfileContinuations(stage string) string {
	continuation := regexp.MustCompile(`\\\r?\n\s*`)
	return strings.Join(strings.Fields(continuation.ReplaceAllString(stage, " ")), " ")
}
