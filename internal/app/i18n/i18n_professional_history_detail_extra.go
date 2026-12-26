package i18n

func init() {
	registerTranslations("zh-Hans", map[string]string{
		"Edit message":             "修改说明",
		"Edit this commit message": "修改此提交的说明",
	})
	registerTranslations("zh-Hant", map[string]string{
		"Edit message":             "修改說明",
		"Edit this commit message": "修改此提交的說明",
	})
}
