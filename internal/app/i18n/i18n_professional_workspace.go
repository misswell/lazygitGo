package i18n

// The parity workspace file browser. Simplified Chinese has dedicated wording;
// the other catalogs keep the English text until translated.
func init() {
	zhHans := map[string]string{
		"Invalid folder path":                    "文件夹路径无效",
		"Enter a folder inside this repository.": "请输入此仓库内的文件夹。",
		"Modified":                               "已修改",
		"Added":                                  "已添加",
		"Untracked":                              "未跟踪",
		"Deleted":                                "已删除",
		"Conflict":                               "冲突",
		"Name":                                   "名称",
		"Size":                                   "大小",
		"Locked by":                              "锁定者",
		"Status":                                 "状态",
		"List view":                              "列表视图",
		"Grid view":                              "网格视图",
		"Show directory tree":                    "显示目录树",
		"Hide directory tree":                    "隐藏目录树",
		"Directory tree":                         "目录树",
		"Workspace files":                        "工作区文件",
		"Path":                                   "路径",
		"Enter a folder path":                    "输入文件夹路径",
		"Editor":                                 "编辑器",
		"Open in editor":                         "在编辑器中打开",
		"Open or close":                          "展开或折叠",
		"Workspace":                              "工作区",
		"Loading files":                          "正在加载文件",
		"Loading files…":                         "正在加载文件…",
		"The file list could not be read.":       "无法读取文件列表。",
		"Try again":                              "重试",
		"This folder is empty":                   "此文件夹为空",
		"Open folder":                            "打开文件夹",
		"Open in built-in editor":                "在内置编辑器中打开",
		"Show in file manager":                   "在文件管理器中显示",
		"Refresh":                                "刷新",
		"Showing the first %d entries in this folder": "仅显示此文件夹的前 %d 个条目",
	}
	catalogs := map[string]map[string]string{"zh-Hans": {}}
	for _, language := range []string{"zh-Hant", "ja", "ko", "es", "fr"} {
		catalogs[language] = map[string]string{}
	}
	for label, translated := range zhHans {
		catalogs["zh-Hans"][label] = translated
		for _, language := range []string{"zh-Hant", "ja", "ko", "es", "fr"} {
			catalogs[language][label] = label
		}
	}
	for language, entries := range catalogs {
		catalog := Translations[language]
		if catalog == nil {
			catalog = map[string]string{}
			Translations[language] = catalog
		}
		for label, translated := range entries {
			if _, exists := catalog[label]; !exists {
				catalog[label] = translated
			}
		}
	}
}
