package tui

import (
	"fmt"
	"strings"
)

func renderProgressBar(percent float64, width int) string {
	if percent < 0 {
		percent = 0
	}
	if percent > 1 {
		percent = 1
	}
	
	filled := int(percent * float64(width))
	empty := width - filled
	
	bar := styleProgressBarFull.Render(strings.Repeat("█", filled)) +
		styleProgressBarEmpty.Render(strings.Repeat("░", empty))
		
	return bar
}

func renderMetric(name, value string) string {
	return fmt.Sprintf("%s %s", styleMetricName.Render(name+":"), styleMetricValue.Render(value))
}
