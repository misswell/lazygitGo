package i18n

import "testing"

func TestParityProfessionalPendingTranslationsCoverEveryLanguage(t *testing.T) {
	keys := make(map[string]bool)
	for _, entries := range professionalPendingTranslations {
		for english, translated := range entries {
			if english == "" || translated == "" {
				t.Errorf("empty professional pending translation entry %q -> %q", english, translated)
			}
			keys[english] = true
		}
	}
	for _, choice := range Choices {
		if choice.Code == "en" {
			continue
		}
		entries, ok := professionalPendingTranslations[choice.Code]
		if !ok {
			t.Errorf("no professional pending catalog for %s", choice.Code)
			continue
		}
		for english := range keys {
			translated := entries[english]
			if translated == "" || Translations[choice.Code][english] != translated {
				t.Errorf("%s: missing professional pending translation for %q", choice.Code, english)
			}
		}
	}
	if len(professionalPendingTranslations) != len(Choices)-1 {
		t.Fatalf("catalogs = %d, languages except English = %d",
			len(professionalPendingTranslations), len(Choices)-1)
	}
}
