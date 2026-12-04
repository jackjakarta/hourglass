// Package theme holds hourglass's palettes, styles and glyphs. Views take
// every color and style from a Theme and never hardcode them.
package theme

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

// Glyphs used everywhere (spec §6.1).
const (
	GlyphEnabled = "●"
	GlyphPaused  = "○"
	GlyphRunning = "◐"
	GlyphOK      = "✓"
	GlyphFail    = "✗"
	GlyphTimeout = "⏱"
	GlyphSkipped = "↷"
	GlyphUnknown = "?"
	GlyphWarn    = "⚠"
	GlyphBar     = "▌"
	GlyphReload  = "↻"
	GlyphInfo    = "·"
	GlyphClock   = "◷"
	GlyphCell    = "■" // one run in a run strip
)

// Spinner is the running glyph's animation, one frame per tick.
var Spinner = []string{"◐", "◓", "◑", "◒"}

// Sparks are the bar heights of a duration sparkline, lowest first.
var Sparks = []string{"▁", "▂", "▃", "▄", "▅", "▆", "▇"}

// Theme is a palette and the styles built from it.
type Theme struct {
	Name string
	Mono bool

	Accent, Accent2, TextColor, MutedColor, BorderColor, OKColor, FailColor, WarnColor, SelBg color.Color

	Text, Muted, Heading, Label, Schedule, Key, OK, Fail, Warn, AccentText lipgloss.Style
	Selected, SelectionBar                                                 lipgloss.Style
	TabActive, Tab, Title                                                  lipgloss.Style
	Button, ButtonFocused, ButtonDanger                                    lipgloss.Style
	// Diffs and the raw crontab.
	DiffAdd, DiffDel, DiffHunk, Meta lipgloss.Style
}

// Theme names, as config.toml spells them.
const (
	NameNightshift = "nightshift"
	NameDaybreak   = "daybreak"
	NameCatppuccin = "catppuccin"
	NameDracula    = "dracula"
	NameEverforest = "everforest"
	NameGruvbox    = "gruvbox"
	NameNord       = "nord"
	NameRosePine   = "rose-pine"
	NameSolarized  = "solarized"
	NameTokyoNight = "tokyo-night"
	NameMono       = "mono"
)

// palette is one variant of a colored theme, as #RRGGBB hex.
type palette struct {
	accent, accent2, text, muted, border, ok, fail, warn, selBg string
}

// scheme is a colored theme: its name, its display title, and its light and
// dark variants.
type scheme struct {
	name, title string
	light, dark palette
}

// schemes are the colored themes in the order the palette offers them.
var schemes = []scheme{
	// Nightshift is the default: a mint accent on quiet neutrals.
	{NameNightshift, "Nightshift",
		palette{"#0D9488", "#7C3AED", "#18181B", "#71717A", "#D4D4D8", "#16A34A", "#DC2626", "#D97706", "#F4F4F5"},
		palette{"#5EEAD4", "#C4B5FD", "#E4E4E7", "#71717A", "#3F3F46", "#4ADE80", "#F87171", "#FBBF24", "#27272A"}},
	// Daybreak is made for light terminals: a sky-blue accent with rose
	// highlights on warm stone neutrals, and a tinted selection. Its dark
	// variant keeps the same hues for when the background turns out dark.
	{NameDaybreak, "Daybreak",
		palette{"#0369A1", "#BE185D", "#1C1917", "#78716C", "#D6D3D1", "#15803D", "#B91C1C", "#B45309", "#E0F2FE"},
		palette{"#7DD3FC", "#F9A8D4", "#F5F5F4", "#A8A29E", "#44403C", "#86EFAC", "#FCA5A5", "#FCD34D", "#292524"}},
	// Catppuccin: Latte when light, Mocha when dark.
	{NameCatppuccin, "Catppuccin",
		palette{"#8839EF", "#1E66F5", "#4C4F69", "#8C8FA1", "#BCC0CC", "#40A02B", "#D20F39", "#DF8E1D", "#CCD0DA"},
		palette{"#CBA6F7", "#89B4FA", "#CDD6F4", "#7F849C", "#45475A", "#A6E3A1", "#F38BA8", "#F9E2AF", "#313244"}},
	// Dracula: the official Alucard palette when light.
	{NameDracula, "Dracula",
		palette{"#644AC9", "#A3144D", "#1F1F1F", "#6C664B", "#CFCFDE", "#14710A", "#CB3A2A", "#A34D14", "#CFCFDE"},
		palette{"#BD93F9", "#FF79C6", "#F8F8F2", "#6272A4", "#44475A", "#50FA7B", "#FF5555", "#FFB86C", "#44475A"}},
	{NameEverforest, "Everforest",
		palette{"#3A94C5", "#DF69BA", "#5C6A72", "#939F91", "#E0DCC7", "#8DA101", "#F85552", "#DFA000", "#F4F0D9"},
		palette{"#7FBBB3", "#D699B6", "#D3C6AA", "#859289", "#475258", "#A7C080", "#E67E80", "#DBBC7F", "#343F44"}},
	{NameGruvbox, "Gruvbox",
		palette{"#AF3A03", "#076678", "#3C3836", "#7C6F64", "#D5C4A1", "#79740E", "#9D0006", "#B57614", "#EBDBB2"},
		palette{"#FE8019", "#83A598", "#EBDBB2", "#928374", "#504945", "#B8BB26", "#FB4934", "#FABD2F", "#3C3836"}},
	// Nord is dark-first; its light variant darkens the hues for contrast.
	{NameNord, "Nord",
		palette{"#5E81AC", "#8B5E83", "#2E3440", "#4C566A", "#D8DEE9", "#6E8B57", "#BF616A", "#D08770", "#E5E9F0"},
		palette{"#88C0D0", "#B48EAD", "#ECEFF4", "#616E88", "#434C5E", "#A3BE8C", "#BF616A", "#EBCB8B", "#3B4252"}},
	// Rosé Pine: Dawn when light. Its title has no accent so the palette's
	// fuzzy match finds it by typing "rose".
	{NameRosePine, "Rose Pine",
		palette{"#D7827E", "#907AA9", "#575279", "#9893A5", "#CECACD", "#286983", "#B4637A", "#EA9D34", "#DFDAD9"},
		palette{"#EBBCBA", "#C4A7E7", "#E0DEF4", "#6E6A86", "#524F67", "#9CCFD8", "#EB6F92", "#F6C177", "#403D52"}},
	{NameSolarized, "Solarized",
		palette{"#268BD2", "#6C71C4", "#586E75", "#93A1A1", "#EEE8D5", "#859900", "#DC322F", "#B58900", "#EEE8D5"},
		palette{"#268BD2", "#6C71C4", "#93A1A1", "#586E75", "#073642", "#859900", "#DC322F", "#B58900", "#073642"}},
	// Tokyo Night: Day when light, Night when dark.
	{NameTokyoNight, "Tokyo Night",
		palette{"#2E7DE9", "#9854F1", "#3760BF", "#848CB5", "#A8AECB", "#587539", "#F52A65", "#8C6C3E", "#C4C8DA"},
		palette{"#7AA2F7", "#BB9AF7", "#C0CAF5", "#565F89", "#3B4261", "#9ECE6A", "#F7768E", "#E0AF68", "#283457"}},
}

// Names are the themes in the order the palette offers them.
var Names = func() []string {
	out := make([]string, 0, len(schemes)+1)
	for _, s := range schemes {
		out = append(out, s.name)
	}
	return append(out, NameMono)
}()

// Title is a theme's display name, e.g. "Tokyo Night" for tokyo-night.
func Title(name string) string {
	for _, s := range schemes {
		if s.name == name {
			return s.title
		}
	}
	if name == NameMono {
		return "Mono"
	}
	return name
}

// Select returns the theme called name for the terminal's background.
// NO_COLOR forces Mono; an unknown name gives Nightshift.
func Select(name string, noColor, isDark bool) *Theme {
	if noColor || name == NameMono {
		return Mono()
	}
	for _, s := range schemes {
		if s.name == name {
			return fromScheme(s, isDark)
		}
	}
	return Nightshift(isDark)
}

// Nightshift is the default theme.
func Nightshift(isDark bool) *Theme { return fromScheme(schemes[0], isDark) }

// Daybreak is the light-first theme.
func Daybreak(isDark bool) *Theme { return fromScheme(schemes[1], isDark) }

// fromScheme picks a scheme's variant for the background and builds its styles.
func fromScheme(s scheme, isDark bool) *Theme {
	ld := lipgloss.LightDark(isDark)
	pick := func(light, dark string) color.Color { return ld(lipgloss.Color(light), lipgloss.Color(dark)) }
	l, d := s.light, s.dark
	t := &Theme{
		Name:        s.name,
		Accent:      pick(l.accent, d.accent),
		Accent2:     pick(l.accent2, d.accent2),
		TextColor:   pick(l.text, d.text),
		MutedColor:  pick(l.muted, d.muted),
		BorderColor: pick(l.border, d.border),
		OKColor:     pick(l.ok, d.ok),
		FailColor:   pick(l.fail, d.fail),
		WarnColor:   pick(l.warn, d.warn),
		SelBg:       pick(l.selBg, d.selBg),
	}
	build(t)
	return t
}

// build derives a colored theme's styles from its palette.
func build(t *Theme) {
	s := lipgloss.NewStyle
	t.Text = s().Foreground(t.TextColor)
	t.Muted = s().Foreground(t.MutedColor)
	t.Heading = s().Foreground(t.Accent2).Bold(true)
	t.Label = s().Foreground(t.MutedColor).Bold(true)
	t.Schedule = s().Foreground(t.Accent2)
	t.Key = s().Foreground(t.Accent)
	t.AccentText = s().Foreground(t.Accent)
	t.OK = s().Foreground(t.OKColor)
	t.Fail = s().Foreground(t.FailColor)
	t.Warn = s().Foreground(t.WarnColor)
	t.Selected = s().Background(t.SelBg)
	t.SelectionBar = s().Foreground(t.Accent)
	t.TabActive = s().Foreground(t.Accent).Bold(true).Underline(true)
	t.Tab = s().Foreground(t.MutedColor)
	t.Title = s().Foreground(t.TextColor).Bold(true)
	t.Button = s().Foreground(t.TextColor).Background(t.SelBg).Padding(0, 2)
	t.ButtonFocused = s().Foreground(t.SelBg).Background(t.Accent).Bold(true).Padding(0, 2)
	t.ButtonDanger = s().Foreground(t.SelBg).Background(t.FailColor).Bold(true).Padding(0, 2)
	t.DiffAdd = s().Foreground(t.OKColor)
	t.DiffDel = s().Foreground(t.FailColor)
	t.DiffHunk = s().Foreground(t.Accent2)
	t.Meta = s().Foreground(t.MutedColor).Faint(true)
}

// Mono uses no color at all, only bold, faint, underline and reverse.
func Mono() *Theme {
	none := lipgloss.NoColor{}
	t := &Theme{
		Name: NameMono, Mono: true,
		Accent: none, Accent2: none, TextColor: none, MutedColor: none, BorderColor: none,
		OKColor: none, FailColor: none, WarnColor: none, SelBg: none,
	}
	s := lipgloss.NewStyle
	t.Text = s()
	t.Muted = s().Faint(true)
	t.Heading = s().Bold(true)
	t.Label = s().Faint(true)
	t.Schedule = s()
	t.Key = s().Bold(true)
	t.AccentText = s().Bold(true)
	t.OK = s()
	t.Fail = s().Bold(true)
	t.Warn = s().Bold(true)
	t.Selected = s().Bold(true)
	t.SelectionBar = s().Bold(true)
	t.TabActive = s().Bold(true).Underline(true)
	t.Tab = s().Faint(true)
	t.Title = s().Bold(true)
	t.Button = s().Padding(0, 2)
	t.ButtonFocused = s().Reverse(true).Bold(true).Padding(0, 2)
	t.ButtonDanger = t.ButtonFocused
	t.DiffAdd = s()
	t.DiffDel = s().Faint(true)
	t.DiffHunk = s().Bold(true)
	t.Meta = s().Faint(true)
	return t
}
