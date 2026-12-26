package i18n

func init() {
	registerTranslations("zh-Hans", map[string]string{
		"History file type": "历史文件类型", "File type": "文件类型", "Filter changed files by type": "按类型筛选变更文件",
		"All file types": "全部文件类型", "Files without extension": "无扩展名文件", "Show branches": "显示分支",
		"Show file sizes": "显示文件大小", "Show committed file sizes": "显示提交中的文件大小", "Size": "大小",
		"File sizes unavailable": "文件大小不可用", "Size unavailable": "大小不可用", "More history detail actions": "更多历史详情操作",
	})
	registerTranslations("zh-Hant", map[string]string{
		"History file type": "歷史檔案類型", "File type": "檔案類型", "Filter changed files by type": "依類型篩選變更檔案",
		"All file types": "全部檔案類型", "Files without extension": "無副檔名檔案", "Show branches": "顯示分支",
		"Show file sizes": "顯示檔案大小", "Show committed file sizes": "顯示提交中的檔案大小", "Size": "大小",
		"File sizes unavailable": "檔案大小無法取得", "Size unavailable": "大小無法取得", "More history detail actions": "更多歷史詳情操作",
	})
}
