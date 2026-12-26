package i18n

func init() {
	labels := map[string]map[string]string{
		"zh-Hans": {
			"Select a branch to merge into %s": "选择一个分支合并到 %s",
			"Merge selected branch into %s":    "将所选分支合并到 %s",
		},
		"zh-Hant": {
			"Select a branch to merge into %s": "選擇分支合併到 %s",
			"Merge selected branch into %s":    "將所選分支合併到 %s",
		},
	}
	for language, entries := range labels {
		if Translations[language] == nil {
			Translations[language] = map[string]string{}
		}
		for label, translated := range entries {
			Translations[language][label] = translated
		}
	}
}
