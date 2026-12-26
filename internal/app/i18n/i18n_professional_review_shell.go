package i18n

func init() {
	registerTranslations("zh-Hans", map[string]string{
		"Workspace settings": "工作区设置",
		"Move %s up":         "上移%s",
		"Move %s down":       "下移%s",
		"Enable this page in Workspace settings first": "请先在工作区设置中启用此页面",
	})
	registerTranslations("zh-Hant", map[string]string{
		"Workspace settings": "工作區設定",
		"Move %s up":         "上移%s",
		"Move %s down":       "下移%s",
		"Enable this page in Workspace settings first": "請先在工作區設定中啟用此頁面",
	})
	registerTranslations("ja", map[string]string{
		"Workspace settings": "ワークスペース設定",
		"Move %s up":         "%s を上に移動",
		"Move %s down":       "%s を下に移動",
		"Enable this page in Workspace settings first": "先にワークスペース設定でこのページを有効にしてください",
	})
	registerTranslations("ko", map[string]string{
		"Workspace settings": "작업 공간 설정",
		"Move %s up":         "%s 위로 이동",
		"Move %s down":       "%s 아래로 이동",
		"Enable this page in Workspace settings first": "먼저 작업 공간 설정에서 이 페이지를 활성화하세요",
	})
	registerTranslations("es", map[string]string{
		"Workspace settings": "Ajustes del espacio de trabajo",
		"Move %s up":         "Subir %s",
		"Move %s down":       "Bajar %s",
		"Enable this page in Workspace settings first": "Activa primero esta página en los ajustes del espacio de trabajo",
	})
	registerTranslations("fr", map[string]string{
		"Workspace settings": "Réglages de l’espace de travail",
		"Move %s up":         "Remonter %s",
		"Move %s down":       "Descendre %s",
		"Enable this page in Workspace settings first": "Activez d’abord cette page dans les réglages de l’espace de travail",
	})
}
