package main

import "testing"

func TestRenderThemeUsesDarkerLightPalette(t *testing.T) {
	theme := newRenderTheme()

	if theme.Light.RowBase != "#1F2937" {
		t.Fatalf("Light.RowBase = %q, want #1F2937", theme.Light.RowBase)
	}
	if theme.Dark.RowBase != "#FAFAF9" {
		t.Fatalf("Dark.RowBase = %q, want #FAFAF9", theme.Dark.RowBase)
	}
	if theme.Light.TableHeader == theme.Dark.TableHeader {
		t.Fatal("expected light/dark table header colors to differ")
	}
	if theme.Light.SeverityMute == theme.Dark.SeverityMute {
		t.Fatal("expected light/dark muted colors to differ")
	}
}

func TestRenderThemePercentColorUsesAdaptivePalette(t *testing.T) {
	theme := newRenderTheme()

	cases := []struct {
		name      string
		pct       float64
		wantLight string
		wantDark  string
	}{
		{name: "start", pct: 0, wantLight: "#B91C1C", wantDark: "#EF4444"},
		{name: "first-stop", pct: 30, wantLight: "#B45309", wantDark: "#F59E0B"},
		{name: "second-stop", pct: 70, wantLight: "#15803D", wantDark: "#10B981"},
		{name: "end", pct: 100, wantLight: "#4D7C0F", wantDark: "#84CC16"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			color := theme.percentColor(tc.pct)
			if color.Light != tc.wantLight {
				t.Fatalf("percentColor(%v).Light = %q, want %q", tc.pct, color.Light, tc.wantLight)
			}
			if color.Dark != tc.wantDark {
				t.Fatalf("percentColor(%v).Dark = %q, want %q", tc.pct, color.Dark, tc.wantDark)
			}
		})
	}
}
