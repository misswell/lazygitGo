package i18n

func init() {
	registerTranslations("zh-Hans", map[string]string{
		"Optional group": "可选分组", "Choose group": "选择分组", "No group": "未分组",
		"Choose a folder for this repository": "选择仓库文件夹", "Alias and group are applied when opening a local repository.": "别名和分组在打开本地仓库时应用。",
	})
	registerTranslations("zh-Hant", map[string]string{
		"Optional group": "可選分組", "Choose group": "選擇分組", "No group": "未分組",
		"Choose a folder for this repository": "選擇儲存庫資料夾", "Alias and group are applied when opening a local repository.": "別名與分組會在開啟本機儲存庫時套用。",
	})
}
