package i18n

func init() {
	entries := map[string][6]string{
		"Active":               {"活跃", "活躍", "アクティブ", "활성", "Activas", "Actives"},
		"Inactive":             {"不活跃", "不活躍", "非アクティブ", "비활성", "Inactivas", "Inactives"},
		"Tracking":             {"跟踪", "追蹤", "追跡先", "추적", "Seguimiento", "Suivi"},
		"Time":                 {"时间", "時間", "日時", "시간", "Fecha y hora", "Date et heure"},
		"Close branch manager": {"关闭分支管理", "關閉分支管理", "ブランチ管理を閉じる", "브랜치 관리 닫기", "Cerrar el gestor de ramas", "Fermer le gestionnaire de branches"},
		"Loading branch tips…": {"正在读取分支最新提交…", "正在讀取分支最新提交…", "ブランチの最新コミットを読み込み中…", "브랜치 최신 커밋을 읽는 중…", "Leyendo los últimos commits de las ramas…", "Lecture des derniers commits des branches…"},
		"Unknown date (%d)":    {"时间未知 (%d)", "時間未知 (%d)", "日時不明 (%d)", "날짜 미상 (%d)", "Fecha desconocida (%d)", "Date inconnue (%d)"},
		"Active branches have a commit in the last %d days.": {
			"最近 %d 天内有提交的分支视为活跃。", "最近 %d 天內有提交的分支視為活躍。",
			"過去 %d 日間にコミットがあるブランチがアクティブです。", "최근 %d일 이내에 커밋이 있는 브랜치가 활성 상태입니다.",
			"Las ramas activas tienen un commit en los últimos %d días.", "Les branches actives ont reçu un commit au cours des %d derniers jours.",
		},
		"Select branch %s":      {"选择分支 %s", "選擇分支 %s", "ブランチ %s を選択", "브랜치 %s 선택", "Seleccionar rama %s", "Sélectionner la branche %s"},
		"Branch actions for %s": {"分支 %s 的操作", "分支 %s 的操作", "ブランチ %s の操作", "브랜치 %s 작업", "Acciones de la rama %s", "Actions de la branche %s"},
	}
	for key, values := range entries {
		for i, language := range [...]string{"zh-Hans", "zh-Hant", "ja", "ko", "es", "fr"} {
			Translations[language][key] = values[i]
		}
	}
}
