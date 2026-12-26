package i18n

func init() {
	translations := map[string]map[string]string{
		"zh-Hans": {"Base version": "基础版本", "Local changes": "本地修改", "Staged changes": "暂存版本", "Mixed": "混合"},
		"zh-Hant": {"Base version": "基礎版本", "Local changes": "本機修改", "Staged changes": "暫存版本", "Mixed": "混合"},
	}
	for language, entries := range translations {
		for key, value := range entries {
			Translations[language][key] = value
		}
	}
}
