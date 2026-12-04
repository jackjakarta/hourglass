package theme

import (
	"regexp"
	"slices"
	"testing"

	"github.com/jackjakarta/hourglass/internal/config"
)

func TestNamesMatchConfig(t *testing.T) {
	if !slices.Equal(Names, config.Themes) {
		t.Errorf("theme.Names = %v\nconfig.Themes = %v", Names, config.Themes)
	}
}

func TestSelectEveryTheme(t *testing.T) {
	for _, name := range Names {
		for _, dark := range []bool{false, true} {
			th := Select(name, false, dark)
			if th.Name != name {
				t.Errorf("Select(%q, dark=%v).Name = %q", name, dark, th.Name)
			}
			if th.Mono != (name == NameMono) {
				t.Errorf("Select(%q).Mono = %v", name, th.Mono)
			}
		}
		if Title(name) == name && name != NameMono {
			t.Errorf("theme %q has no title", name)
		}
	}
	if th := Select("bogus", false, true); th.Name != NameNightshift {
		t.Errorf("unknown theme gave %q", th.Name)
	}
	if th := Select(NameGruvbox, true, true); !th.Mono {
		t.Error("NO_COLOR must give mono")
	}
}

func TestSchemesAreValid(t *testing.T) {
	hex := regexp.MustCompile(`^#[0-9A-F]{6}$`)
	seen := map[string]bool{}
	for _, s := range schemes {
		if seen[s.name] {
			t.Errorf("duplicate scheme %q", s.name)
		}
		seen[s.name] = true
		for variant, p := range map[string]palette{"light": s.light, "dark": s.dark} {
			for i, c := range []string{p.accent, p.accent2, p.text, p.muted, p.border, p.ok, p.fail, p.warn, p.selBg} {
				if !hex.MatchString(c) {
					t.Errorf("%s %s color %d = %q, want #RRGGBB", s.name, variant, i, c)
				}
			}
		}
		// The variants must differ; Solarized shares its accents by design.
		if s.light.text == s.dark.text {
			t.Errorf("%s: light and dark text are the same", s.name)
		}
		if s.name != NameSolarized && s.light.accent == s.dark.accent {
			t.Errorf("%s: light and dark accents are the same", s.name)
		}
	}
}
