package i18n

// The professional shell's repository and branch controls. Other locales keep
// the English wording as their fallback where no dedicated translation is
// needed yet.
func init() {
	registerTranslations("zh-Hans", map[string]string{
		"Repository actions":       "仓库操作",
		"Switch branch":            "切换分支",
		"Manage branches":          "管理分支",
		"Directory tree":           "目录树",
		"Toggle directory tree":    "切换目录树",
		"All tabs":                 "所有标签页",
		"Pull options":             "拉取选项",
		"Not fetched":              "尚未获取",
		"No remote":                "无远端",
		"Changes navigation":       "变更",
		"Navigation configuration": "导航配置",
		"Open branch comparison":   "打开分支比较",
		"Publish repository":       "发布仓库",
	})
	registerTranslations("zh-Hant", map[string]string{
		"Repository actions":       "倉庫操作",
		"Switch branch":            "切換分支",
		"Manage branches":          "管理分支",
		"Directory tree":           "目錄樹",
		"Toggle directory tree":    "切換目錄樹",
		"All tabs":                 "所有分頁",
		"Pull options":             "拉取選項",
		"Not fetched":              "尚未取得",
		"No remote":                "無遠端",
		"Changes navigation":       "變更",
		"Navigation configuration": "導覽配置",
		"Open branch comparison":   "開啟分支比較",
		"Publish repository":       "發佈儲存庫",
	})
	registerTranslations("ja", map[string]string{
		"Repository actions":       "リポジトリ操作",
		"Switch branch":            "ブランチを切り替え",
		"Manage branches":          "ブランチを管理",
		"Directory tree":           "ディレクトリツリー",
		"Toggle directory tree":    "ディレクトリツリーを切り替え",
		"All tabs":                 "すべてのタブ",
		"Pull options":             "プルオプション",
		"Not fetched":              "未取得",
		"No remote":                "リモートなし",
		"Changes navigation":       "変更",
		"Navigation configuration": "ナビゲーション設定",
		"Open branch comparison":   "ブランチ比較を開く",
		"Publish repository":       "リポジトリを公開",
	})
	registerTranslations("ko", map[string]string{
		"Repository actions":       "저장소 작업",
		"Switch branch":            "브랜치 전환",
		"Manage branches":          "브랜치 관리",
		"Directory tree":           "디렉터리 트리",
		"Toggle directory tree":    "디렉터리 트리 전환",
		"All tabs":                 "모든 탭",
		"Pull options":             "풀 옵션",
		"Not fetched":              "가져오지 않음",
		"No remote":                "원격 없음",
		"Changes navigation":       "변경 사항",
		"Navigation configuration": "탐색 구성",
		"Open branch comparison":   "브랜치 비교 열기",
		"Publish repository":       "저장소 게시",
	})
	registerTranslations("es", map[string]string{
		"Repository actions":       "Acciones del repositorio",
		"Switch branch":            "Cambiar rama",
		"Manage branches":          "Administrar ramas",
		"Directory tree":           "Árbol de directorios",
		"Toggle directory tree":    "Alternar árbol de directorios",
		"All tabs":                 "Todas las pestañas",
		"Pull options":             "Opciones de pull",
		"Not fetched":              "Sin obtener",
		"No remote":                "Sin remoto",
		"Changes navigation":       "Cambios",
		"Navigation configuration": "Configuración de navegación",
		"Open branch comparison":   "Abrir comparación de ramas",
		"Publish repository":       "Publicar repositorio",
	})
	registerTranslations("fr", map[string]string{
		"Repository actions":       "Actions du dépôt",
		"Switch branch":            "Changer de branche",
		"Manage branches":          "Gérer les branches",
		"Directory tree":           "Arborescence des dossiers",
		"Toggle directory tree":    "Afficher ou masquer l’arborescence",
		"All tabs":                 "Tous les onglets",
		"Pull options":             "Options de tirage",
		"Not fetched":              "Non récupéré",
		"No remote":                "Aucun dépôt distant",
		"Changes navigation":       "Modifications",
		"Navigation configuration": "Configuration de la navigation",
		"Open branch comparison":   "Ouvrir la comparaison des branches",
		"Publish repository":       "Publier le dépôt",
	})
}
