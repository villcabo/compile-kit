package tui

import (
	"fmt"
	"strings"

	"github.com/compile-kit/compile-kit/internal/output"
)

const (
	colSeparator = "  "
	summaryWidth = 70
)

// RenderSummary returns a formatted lipgloss summary table with build results.
// Shows: Project | Status | Duration | Artifact | Tags Pushed
// Last row shows TOTAL with aggregates.
func RenderSummary(results []output.ProjectResult) string {
	if len(results) == 0 {
		return StyleDim.Render("No results to display.\n")
	}

	var sb strings.Builder

	// Header
	header := StyleBold.Render("BUILD SUMMARY")
	sb.WriteString(header)
	sb.WriteString("\n")
	sb.WriteString(StyleDim.Render(strings.Repeat("─", summaryWidth)))
	sb.WriteString("\n")

	// Column headers
	colHeader := fmt.Sprintf("  %-3s  %-28s  %-10s  %-20s  %s",
		"   ",
		"PROJECT",
		"DURATION",
		"ARTIFACT",
		"TAGS",
	)
	sb.WriteString(StyleDim.Render(colHeader))
	sb.WriteString("\n")
	sb.WriteString(StyleDim.Render(strings.Repeat("─", summaryWidth)))
	sb.WriteString("\n")

	// Results
	var totalDuration int64
	var succeeded, failed, skipped int

	for _, r := range results {
		statusStr := renderStatusBadge(r.Status)
		name := truncate(r.Name, 28)
		duration := r.Duration.Round(1e6).String()
		artifact := truncate(r.ArtifactPath, 20)
		if artifact == "" {
			artifact = StyleDim.Render("—")
		}

		tags := ""
		if len(r.TagsPushed) > 0 {
			tags = truncate(strings.Join(r.TagsPushed, ", "), 25)
		} else {
			tags = StyleDim.Render("—")
		}

		row := fmt.Sprintf("  %s  %-28s  %-10s  %-20s  %s",
			statusStr,
			name,
			duration,
			artifact,
			tags,
		)
		sb.WriteString(row)
		sb.WriteString("\n")

		totalDuration += r.Duration.Nanoseconds()
		switch r.Status {
		case output.StatusSuccess:
			succeeded++
		case output.StatusFailed:
			failed++
		case output.StatusSkipped:
			skipped++
		}
	}

	// Footer
	sb.WriteString(StyleDim.Render(strings.Repeat("─", summaryWidth)))
	sb.WriteString("\n")

	// Totals row
	successStr := StyleSuccess.Render(fmt.Sprintf("✓ %d", succeeded))
	failedStr := StyleError.Render(fmt.Sprintf("✗ %d", failed))
	skippedStr := StyleDim.Render(fmt.Sprintf("⊘ %d", skipped))

	footer := fmt.Sprintf(
		"  Total: %d  %s  %s  %s\n",
		len(results), successStr, failedStr, skippedStr,
	)
	sb.WriteString(footer)

	return sb.String()
}

// renderStatusBadge returns a styled 3-char status indicator.
func renderStatusBadge(status output.ProjectStatus) string {
	switch status {
	case output.StatusSuccess:
		return StyleSuccess.Render(" ✓ ")
	case output.StatusFailed:
		return StyleError.Render(" ✗ ")
	case output.StatusSkipped:
		return StyleDim.Render(" ⊘ ")
	case output.StatusRunning:
		return StyleInfo.Render(" ⟳ ")
	default:
		return StyleDim.Render(" · ")
	}
}

// truncate shortens a string to maxLen with "…" suffix if needed.
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 1 {
		return "…"
	}
	return s[:maxLen-1] + "…"
}
