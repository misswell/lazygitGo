package i18n

// Classic layout settings and descriptions.
func init() {
	registerTranslations("zh-Hans", map[string]string{
		"Workspace layout": "工作区布局",
		"Choose the classic or professional workspace layout": "选择经典或专业工作区布局",
		"Classic layout": "经典布局",
		"Use the original sidebar, header, animations, home page, Git index, side-by-side diff mode and advanced tools": "使用原有侧栏、标题栏、动画、首页、Git 索引、并排差异模式和高级工具",
		"Applies immediately. Turn it off to return to the professional layout.":                                        "立即生效。关闭后返回专业布局。",
	})
	registerTranslations("zh-Hant", map[string]string{
		"Workspace layout": "工作區佈局",
		"Choose the classic or professional workspace layout": "選擇經典或專業工作區佈局",
		"Classic layout": "經典佈局",
		"Use the original sidebar, header, animations, home page, Git index, side-by-side diff mode and advanced tools": "使用原有側欄、標題列、動畫、首頁、Git 索引、並排差異模式與進階工具",
		"Applies immediately. Turn it off to return to the professional layout.":                                        "立即生效。關閉後返回專業佈局。",
	})
	registerTranslations("ja", map[string]string{
		"Workspace layout": "ワークスペースレイアウト",
		"Choose the classic or professional workspace layout": "クラシックまたはプロフェッショナルのワークスペースレイアウトを選択",
		"Classic layout": "クラシックレイアウト",
		"Use the original sidebar, header, animations, home page, Git index, side-by-side diff mode and advanced tools": "元のサイドバー、ヘッダー、アニメーション、ホーム、Git インデックス、並列 diff モード、高度なツールを使用します",
		"Applies immediately. Turn it off to return to the professional layout.":                                        "すぐに適用されます。オフにするとプロフェッショナルレイアウトに戻ります。",
	})
	registerTranslations("ko", map[string]string{
		"Workspace layout": "워크스페이스 레이아웃",
		"Choose the classic or professional workspace layout": "클래식 또는 프로페셔널 워크스페이스 레이아웃 선택",
		"Classic layout": "클래식 레이아웃",
		"Use the original sidebar, header, animations, home page, Git index, side-by-side diff mode and advanced tools": "원래 사이드바, 헤더, 애니메이션, 홈, Git 인덱스, 나란히 보기 diff 모드 및 고급 도구 사용",
		"Applies immediately. Turn it off to return to the professional layout.":                                        "즉시 적용됩니다. 끄면 프로페셔널 레이아웃으로 돌아갑니다.",
	})
	registerTranslations("es", map[string]string{
		"Workspace layout": "Diseño del espacio de trabajo",
		"Choose the classic or professional workspace layout": "Elige el diseño clásico o profesional del espacio de trabajo",
		"Classic layout": "Diseño clásico",
		"Use the original sidebar, header, animations, home page, Git index, side-by-side diff mode and advanced tools": "Usa la barra lateral, el encabezado, las animaciones, la página de inicio, el índice de Git, el modo de diferencias en paralelo y las herramientas avanzadas originales",
		"Applies immediately. Turn it off to return to the professional layout.":                                        "Se aplica de inmediato. Desactívalo para volver al diseño profesional.",
	})
	registerTranslations("fr", map[string]string{
		"Workspace layout": "Disposition de l’espace de travail",
		"Choose the classic or professional workspace layout": "Choisissez la disposition classique ou professionnelle de l’espace de travail",
		"Classic layout": "Disposition classique",
		"Use the original sidebar, header, animations, home page, Git index, side-by-side diff mode and advanced tools": "Utilise la barre latérale, l’en-tête, les animations, la page d’accueil, l’index Git, le mode de comparaison côte à côte et les outils avancés d’origine",
		"Applies immediately. Turn it off to return to the professional layout.":                                        "S’applique immédiatement. Désactivez-le pour revenir à la disposition professionnelle.",
	})
}
