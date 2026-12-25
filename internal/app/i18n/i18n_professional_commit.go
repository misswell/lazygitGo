package i18n

// Strings of the Changes section's professional commit box.
var professionalCommitTranslations = map[string]map[string]string{
	"zh-Hans": {
		"Commit to %s": "提交到 %s",
		"Push the commit to the remote after committing": "提交成功后推送到远程",
		"Check out a branch to push.":                    "请先检出分支再推送。",
	},
	"zh-Hant": {
		"Commit to %s": "提交到 %s",
		"Push the commit to the remote after committing": "提交成功後推送至遠端",
		"Check out a branch to push.":                    "請先檢出分支再推送。",
	},
	"ja": {
		"Commit to %s": "%s にコミット",
		"Push the commit to the remote after committing": "コミット後にリモートへプッシュ",
		"Check out a branch to push.":                    "プッシュするにはブランチをチェックアウトしてください。",
	},
	"ko": {
		"Commit to %s": "%s에 커밋",
		"Push the commit to the remote after committing": "커밋 후 원격에 푸시",
		"Check out a branch to push.":                    "푸시하려면 브랜치를 체크아웃하세요.",
	},
	"es": {
		"Commit to %s": "Confirmar en %s",
		"Push the commit to the remote after committing": "Hacer push al remoto después de confirmar",
		"Check out a branch to push.":                    "Cambia a una rama para hacer push.",
	},
	"fr": {
		"Commit to %s": "Valider sur %s",
		"Push the commit to the remote after committing": "Pousser vers le dépôt distant après le commit",
		"Check out a branch to push.":                    "Extrayez une branche pour pousser.",
	},
}

func init() {
	for language, additions := range professionalCommitTranslations {
		catalog := Translations[language]
		for english, translated := range additions {
			catalog[english] = translated
		}
	}
}
