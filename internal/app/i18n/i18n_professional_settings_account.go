package i18n

// professionalSettingsAccountTranslations describes the selected host only;
// other hosts may already have saved configurations.
var professionalSettingsAccountTranslations = map[string]string{
	"zh-Hans": "此主机尚无配置",
	"zh-Hant": "此主機尚無設定",
	"ja":      "このホストの設定はまだありません",
	"ko":      "이 호스트에 대한 설정이 없습니다",
	"es":      "Aún no hay configuraciones para este host",
	"fr":      "Aucune configuration pour cet hôte",
}

func init() {
	for language, value := range professionalSettingsAccountTranslations {
		Translations[language]["No configurations for this host"] = value
	}
}
