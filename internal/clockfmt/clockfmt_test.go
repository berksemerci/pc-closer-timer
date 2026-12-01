package clockfmt

import "testing"

func TestLocaleUses12Hour(t *testing.T) {
	for locale, want := range map[string]bool{
		"en_US.UTF-8": true,
		"en-US":       true,
		"en_GB.UTF-8": false,
		"tr_TR.UTF-8": false,
		"de_DE@euro":  false,
		"C":           false,
		"":            false,
		"en_AU":       true,
	} {
		if got := localeUses12Hour(locale); got != want {
			t.Errorf("localeUses12Hour(%q) = %v, want %v", locale, got, want)
		}
	}
}
