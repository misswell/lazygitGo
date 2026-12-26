package i18n

// professionalSettingsTranslations fill the settings navigation labels shared
// by every supported language.
var professionalSettingsTranslations = map[string]map[string]string{
	"zh-Hans": {
		"Use commit templates": "使用提交模板",
		"Initialize a new empty commit message from the applicable template.": "使用适用的模板初始化新的空提交消息。",
		"Personal template":   "个人模板",
		"Repository template": "仓库模板",
		"Repository templates take precedence over the personal template.": "仓库模板优先于个人模板。",
		"Open a Git repository to edit its template.":                      "打开 Git 仓库以编辑其模板。",
		"Account (settings)": "账户",
		"SSH keys":           "SSH 密钥",
		"Commit templates":   "提交模板",
		"Advanced":           "高级",
	},
	"zh-Hant": {
		"Use commit templates": "使用提交範本",
		"Initialize a new empty commit message from the applicable template.": "使用適用的範本初始化新的空白提交訊息。",
		"Personal template":   "個人範本",
		"Repository template": "儲存庫範本",
		"Repository templates take precedence over the personal template.": "儲存庫範本優先於個人範本。",
		"Open a Git repository to edit its template.":                      "開啟 Git 儲存庫以編輯其範本。",
		"Account (settings)": "帳戶",
		"SSH keys":           "SSH 金鑰",
		"Commit templates":   "提交範本",
		"Advanced":           "進階",
	},
	"ja": {
		"Account (settings)": "アカウント",
		"SSH keys":           "SSH キー",
		"Commit templates":   "コミットテンプレート",
		"Advanced":           "詳細設定",
	},
	"ko": {
		"Account (settings)": "계정",
		"SSH keys":           "SSH 키",
		"Commit templates":   "커밋 템플릿",
		"Advanced":           "고급",
	},
	"es": {
		"Account (settings)": "Cuenta",
		"SSH keys":           "Claves SSH",
		"Commit templates":   "Plantillas de commit",
		"Advanced":           "Avanzado",
	},
	"fr": {
		"Account (settings)": "Compte",
		"SSH keys":           "Clés SSH",
		"Commit templates":   "Modèles de commit",
		"Advanced":           "Avancé",
	},
}

func init() {
	for language, additions := range professionalSettingsTranslations {
		catalog := Translations[language]
		for english, translated := range additions {
			catalog[english] = translated
		}
	}
}
