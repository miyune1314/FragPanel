package server

import (
	"fmt"
	"net/http"
	"runtime"
	"strings"
	"time"
)

// checklistReport serves GET /api/checklist/report (operator+): a
// copy-pasteable deployment self-check report the user can hand to
// whoever is helping them debug. It must never contain secrets —
// no passwords, GSLT, RCON passwords or tokens. Instances are listed
// by name/port/status only, and checklist details only state whether
// credentials are configured, never their values.
func (s *Server) checklistReport(w http.ResponseWriter, _ *http.Request) {
	generatedAt := time.Now().UTC()
	writeJSON(w, http.StatusOK, map[string]any{
		"generatedAt": generatedAt.Format(time.RFC3339),
		"version":     version,
		"os":          runtime.GOOS,
		"arch":        runtime.GOARCH,
		"text":        s.buildReportText(generatedAt),
	})
}

func (s *Server) buildReportText(generatedAt time.Time) string {
	var b strings.Builder
	b.WriteString("# FragPanel 部署自检报告\n\n")
	fmt.Fprintf(&b, "- 生成时间: %s\n", generatedAt.Format(time.RFC3339))
	fmt.Fprintf(&b, "- 面板版本: %s\n", version)
	fmt.Fprintf(&b, "- 系统: %s/%s\n", runtime.GOOS, runtime.GOARCH)
	b.WriteString("\n## 检查项\n\n")
	for _, item := range s.checklistItems() {
		fmt.Fprintf(&b, "- [%s] %s (%s): %s\n", item.Status, item.Label, item.ID, item.Detail)
		if item.Hint != "" {
			fmt.Fprintf(&b, "  - 提示: %s\n", item.Hint)
		}
		for _, cmd := range item.FixCommands {
			fmt.Fprintf(&b, "  - 修复: `%s`\n", cmd)
		}
	}
	items := s.manager.List()
	running := 0
	for _, item := range items {
		if item.Status == "running" {
			running++
		}
	}
	b.WriteString("\n## 实例\n\n")
	fmt.Fprintf(&b, "- 总数: %d，运行中: %d\n", len(items), running)
	for _, item := range items {
		fmt.Fprintf(&b, "- %s（端口 %d，状态 %s）\n", item.Name, item.Port, item.Status)
	}
	b.WriteString("\n（本报告不含密码、GSLT、RCON 密码等敏感信息，可放心转发。）\n")
	return b.String()
}
