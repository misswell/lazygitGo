package i18n

func init() {
	registerTranslations("zh-Hans", map[string]string{
		"Initial files cannot be added to an existing repository.":                    "不能通过新建操作向已有仓库添加初始文件。",
		"Initialize Git to create the selected files.":                                "请先选择初始化 Git，才能创建所选文件。",
		"Restore repositories":                                                        "恢复仓库列表",
		"Select known repositories to reopen. Git history and files are not changed.": "选择已有记录重新打开，不会更改 Git 历史或文件。",
		"Close restore repositories":                                                  "关闭恢复仓库列表",
		"Previously open repositories":                                                "上次打开的仓库",
		"No saved open repositories":                                                  "没有保存的打开仓库",
		"No other recent repositories":                                                "没有其他最近仓库",
		"Restore selected repositories":                                               "打开所选仓库",
		"Reopen saved or recent repositories":                                         "重新打开已保存或最近的仓库",
		"Safe initial file creation is unavailable on this platform; ordinary repository creation remains available.": "此平台暂不支持安全创建初始文件；仍可普通创建仓库。",
		"Safe initial file creation is unavailable on this platform.":                                                 "此平台暂不支持安全创建初始文件。",
		"Repository initialization already started":                                                                   "仓库初始化已开始",
		"Git initialization started and cannot be automatically undone. Check the folder before retrying.":            "Git 初始化已开始，无法自动撤销。请检查目录后再重试。",
		"Safety journal": "安全日记",
	})
	registerTranslations("zh-Hant", map[string]string{
		"Initial files cannot be added to an existing repository.":                    "不能透過新增操作向既有儲存庫加入初始檔案。",
		"Initialize Git to create the selected files.":                                "請先選擇初始化 Git，才能建立所選檔案。",
		"Restore repositories":                                                        "恢復儲存庫列表",
		"Select known repositories to reopen. Git history and files are not changed.": "選擇既有記錄重新開啟，不會更改 Git 歷史或檔案。",
		"Close restore repositories":                                                  "關閉恢復儲存庫列表",
		"Previously open repositories":                                                "上次開啟的儲存庫",
		"No saved open repositories":                                                  "沒有儲存的開啟儲存庫",
		"No other recent repositories":                                                "沒有其他最近儲存庫",
		"Restore selected repositories":                                               "開啟所選儲存庫",
		"Reopen saved or recent repositories":                                         "重新開啟已儲存或最近的儲存庫",
		"Safe initial file creation is unavailable on this platform; ordinary repository creation remains available.": "此平台暫不支援安全建立初始檔案；仍可一般建立儲存庫。",
		"Safe initial file creation is unavailable on this platform.":                                                 "此平台暫不支援安全建立初始檔案。",
		"Repository initialization already started":                                                                   "儲存庫初始化已開始",
		"Git initialization started and cannot be automatically undone. Check the folder before retrying.":            "Git 初始化已開始，無法自動復原。請檢查目錄後再重試。",
		"Safety journal": "安全日誌",
	})
}
