package i18n

func init() {
	translations := map[string]string{
		"zh-Hans": "更多差异选项",
		"zh-Hant": "更多差異選項",
	}
	for language, translated := range translations {
		if Translations[language] == nil {
			Translations[language] = map[string]string{}
		}
		Translations[language]["More diff options"] = translated
	}
}
