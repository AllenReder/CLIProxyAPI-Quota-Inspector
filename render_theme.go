package main

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type gradientPalette struct {
	LowStart string
	LowEnd   string
	MidStart string
	HighEnd  string
}

type themePalette struct {
	Title        string
	Subtitle     string
	Dim          string
	TableHeader  string
	RowBase      string
	RowAlt       string
	SectionTitle string
	DefaultPlan  string
	SeverityFull string
	SeverityHigh string
	SeverityMed  string
	SeverityLow  string
	SeverityBad  string
	SeverityMute string
	BarUnfilled  string
	PercentBar   gradientPalette
	PlanPlus     string
	PlanTeam     string
}

type renderTheme struct {
	Light themePalette
	Dark  themePalette
}

func newRenderTheme() renderTheme {
	return renderTheme{
		Light: themePalette{
			Title:        "#B45309",
			Subtitle:     "#92400E",
			Dim:          "#57534E",
			TableHeader:  "#9A3412",
			RowBase:      "#1F2937",
			RowAlt:       "#334155",
			SectionTitle: "#A16207",
			DefaultPlan:  "#1F2937",
			SeverityFull: "#4D7C0F",
			SeverityHigh: "#15803D",
			SeverityMed:  "#0369A1",
			SeverityLow:  "#B45309",
			SeverityBad:  "#B91C1C",
			SeverityMute: "#57534E",
			BarUnfilled:  "#78716C",
			PercentBar: gradientPalette{
				LowStart: "#B91C1C",
				LowEnd:   "#B45309",
				MidStart: "#15803D",
				HighEnd:  "#4D7C0F",
			},
			PlanPlus: "#1D4ED8",
			PlanTeam: "#A16207",
		},
		Dark: themePalette{
			Title:        "#F59E0B",
			Subtitle:     "#FCD34D",
			Dim:          "#A8A29E",
			TableHeader:  "#FED7AA",
			RowBase:      "#FAFAF9",
			RowAlt:       "#F5F5F4",
			SectionTitle: "#FDE68A",
			DefaultPlan:  "#F5F5F4",
			SeverityFull: "#65A30D",
			SeverityHigh: "#16A34A",
			SeverityMed:  "#38BDF8",
			SeverityLow:  "#D97706",
			SeverityBad:  "#DC2626",
			SeverityMute: "#A8A29E",
			BarUnfilled:  "#A8A29E",
			PercentBar: gradientPalette{
				LowStart: "#EF4444",
				LowEnd:   "#F59E0B",
				MidStart: "#10B981",
				HighEnd:  "#84CC16",
			},
			PlanPlus: "#60A5FA",
			PlanTeam: "#FACC15",
		},
	}
}

func (t renderTheme) adaptiveColor(light, dark string) lipgloss.AdaptiveColor {
	return lipgloss.AdaptiveColor{Light: light, Dark: dark}
}

func (t renderTheme) titleStyle() lipgloss.Style {
	return lipgloss.NewStyle().Bold(true).Foreground(t.adaptiveColor(t.Light.Title, t.Dark.Title))
}

func (t renderTheme) subtitleStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(t.adaptiveColor(t.Light.Subtitle, t.Dark.Subtitle))
}

func (t renderTheme) dimStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(t.adaptiveColor(t.Light.Dim, t.Dark.Dim))
}

func (t renderTheme) tableHeaderStyle() lipgloss.Style {
	return lipgloss.NewStyle().Bold(true).Foreground(t.adaptiveColor(t.Light.TableHeader, t.Dark.TableHeader))
}

func (t renderTheme) rowStyle(alt bool) lipgloss.Style {
	if alt {
		return lipgloss.NewStyle().Foreground(t.adaptiveColor(t.Light.RowAlt, t.Dark.RowAlt))
	}
	return lipgloss.NewStyle().Foreground(t.adaptiveColor(t.Light.RowBase, t.Dark.RowBase))
}

func (t renderTheme) sectionTitleStyle() lipgloss.Style {
	return lipgloss.NewStyle().Bold(true).Foreground(t.adaptiveColor(t.Light.SectionTitle, t.Dark.SectionTitle))
}

func (t renderTheme) planStyle(plan string) lipgloss.Style {
	switch strings.ToLower(strings.TrimSpace(plan)) {
	case "plus":
		return lipgloss.NewStyle().Foreground(t.adaptiveColor(t.Light.PlanPlus, t.Dark.PlanPlus))
	case "team":
		return lipgloss.NewStyle().Foreground(t.adaptiveColor(t.Light.PlanTeam, t.Dark.PlanTeam))
	default:
		return lipgloss.NewStyle().Foreground(t.adaptiveColor(t.Light.DefaultPlan, t.Dark.DefaultPlan))
	}
}

func (t renderTheme) statusStyle(status string) lipgloss.Style {
	return t.severityStyle(status).Bold(true)
}

func (t renderTheme) severityStyle(severity string) lipgloss.Style {
	switch strings.ToLower(strings.TrimSpace(severity)) {
	case "full":
		return lipgloss.NewStyle().Foreground(t.adaptiveColor(t.Light.SeverityFull, t.Dark.SeverityFull))
	case "high", "ok":
		return lipgloss.NewStyle().Foreground(t.adaptiveColor(t.Light.SeverityHigh, t.Dark.SeverityHigh))
	case "medium":
		return lipgloss.NewStyle().Foreground(t.adaptiveColor(t.Light.SeverityMed, t.Dark.SeverityMed))
	case "low", "limited":
		return lipgloss.NewStyle().Foreground(t.adaptiveColor(t.Light.SeverityLow, t.Dark.SeverityLow))
	case "exhausted", "error":
		return lipgloss.NewStyle().Foreground(t.adaptiveColor(t.Light.SeverityBad, t.Dark.SeverityBad))
	case "unknown", "missing", "muted":
		return lipgloss.NewStyle().Foreground(t.adaptiveColor(t.Light.SeverityMute, t.Dark.SeverityMute))
	default:
		return lipgloss.NewStyle().Foreground(t.adaptiveColor(t.Light.DefaultPlan, t.Dark.DefaultPlan))
	}
}

func (t renderTheme) percentColor(pct float64) lipgloss.AdaptiveColor {
	return t.adaptiveColor(
		colorAtPercentForPalette(pct, t.Light.PercentBar),
		colorAtPercentForPalette(pct, t.Dark.PercentBar),
	)
}

func (t renderTheme) unfilledBarStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(t.adaptiveColor(t.Light.BarUnfilled, t.Dark.BarUnfilled))
}
