package i18n

func init() {
	labels := []string{
		"Stashed Changes",
		"Commit area",
		"Open stashed changes",
		"Resolve this conflict first",
		"Use the conflict actions to choose a side or mark it resolved.",
		"Keep the line selection",
		"Use the diff actions to stage or unstage the selected lines.",
		"Change a partly staged file",
		"This file has both staged and unstaged changes. Continuing will stage the remaining unstaged changes as well, so the whole file becomes staged.",
		"This file has both staged and unstaged changes. Continuing will unstage the staged part and keep all changes in the working tree.",
		"Changes toolbar",
		"Default",
		"Add to pending commit",
		"Remove from pending commit",
		"Stashes",
		"No stash selected",
		"Return to diff",
		"Show the selected file diff (Ctrl+H)",
		"Previous diff hunk",
		"Next diff hunk",
		"Show or hide stashed changes in the Changes pane",
	}
	zhHans := []string{
		"储藏的变更",
		"提交区",
		"打开储藏的变更",
		"请先解决这个冲突",
		"使用冲突操作选择一侧，或标记为已解决。",
		"保留行选择",
		"请使用差异操作暂存或取消暂存所选行。",
		"更改部分暂存的文件",
		"此文件同时包含已暂存和未暂存更改。继续还会暂存剩余的未暂存更改，使整个文件变为已暂存。",
		"此文件同时包含已暂存和未暂存更改。继续会取消暂存已暂存部分，并将所有更改保留在工作区。",
		"变更工具栏",
		"默认",
		"添加至待提交",
		"移出待提交",
		"储藏",
		"未选择储藏",
		"返回差异",
		"显示所选文件的差异 (Ctrl+H)",
		"上一处差异",
		"下一处差异",
		"在变更页显示或隐藏储藏",
	}
	catalogs := map[string]map[string]string{"zh-Hans": {}}
	for _, language := range []string{"zh-Hant", "ja", "ko", "es", "fr"} {
		catalogs[language] = map[string]string{}
	}
	for index, label := range labels {
		catalogs["zh-Hans"][label] = zhHans[index]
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
