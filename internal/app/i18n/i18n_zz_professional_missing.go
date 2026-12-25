package i18n

func init() {
	registerTranslations("zh-Hans", map[string]string{
		"%d merged":                   "%d 个已合并",
		"Auto-commit after resolving": "解决后自动提交",
		"View conflicts":              "查看冲突",
		"Show the unresolved conflicts in the file list": "在文件列表中显示未解决的冲突",
		"Open storage and cache settings":                "打开存储和缓存设置",
	})
	registerTranslations("zh-Hant", map[string]string{
		"Show or hide stashed changes in the Changes pane": "在變更頁顯示或隱藏儲藏",
		"%d merged":                   "%d 個已合併",
		"Auto-commit after resolving": "解決後自動提交",
		"View conflicts":              "檢視衝突",
		"Show the unresolved conflicts in the file list": "在檔案清單中顯示未解決的衝突",
		"Open storage and cache settings":                "開啟儲存與快取設定",
	})
	registerTranslations("ja", map[string]string{
		"Show or hide stashed changes in the Changes pane": "変更ペインでスタッシュを表示または非表示",
		"%d merged":                   "マージ済み %d 件",
		"Auto-commit after resolving": "解決後に自動コミット",
		"View conflicts":              "競合を表示",
		"Show the unresolved conflicts in the file list": "ファイル一覧で未解決の競合を表示",
		"Open storage and cache settings":                "ストレージとキャッシュ設定を開く",
	})
	registerTranslations("ko", map[string]string{
		"Show or hide stashed changes in the Changes pane": "변경 사항 창에서 스태시 표시/숨기기",
		"%d merged":                   "병합됨 %d개",
		"Auto-commit after resolving": "해결 후 자동 커밋",
		"View conflicts":              "충돌 보기",
		"Show the unresolved conflicts in the file list": "파일 목록에서 미해결 충돌 표시",
		"Open storage and cache settings":                "저장소 및 캐시 설정 열기",
	})
	registerTranslations("es", map[string]string{
		"Show or hide stashed changes in the Changes pane": "Mostrar u ocultar los cambios en stash en el panel Cambios",
		"%d merged":                   "%d fusionados",
		"Auto-commit after resolving": "Commit automático después de resolver",
		"View conflicts":              "Ver conflictos",
		"Show the unresolved conflicts in the file list": "Mostrar los conflictos sin resolver en la lista de archivos",
		"Open storage and cache settings":                "Abrir la configuración de almacenamiento y caché",
	})
	registerTranslations("fr", map[string]string{
		"Show or hide stashed changes in the Changes pane": "Afficher ou masquer les modifications mises en stash dans le volet Modifications",
		"%d merged":                   "%d fusionnés",
		"Auto-commit after resolving": "Commit automatique après résolution",
		"View conflicts":              "Voir les conflits",
		"Show the unresolved conflicts in the file list": "Afficher les conflits non résolus dans la liste des fichiers",
		"Open storage and cache settings":                "Ouvrir les paramètres de stockage et de cache",
	})
}
