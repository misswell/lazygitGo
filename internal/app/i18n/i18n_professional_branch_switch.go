package i18n

// Strings for the professional layout's branch switcher overlay.
func init() {
	registerTranslations("zh-Hans", map[string]string{
		"Double-click to switch branches":           "双击切换分支",
		"↑↓ Navigate · Enter Switch · Escape Close": "↑↓ 导航 · Enter 切换 · Escape 关闭",
		"When on, clicking a branch selects it and double-clicking switches. When off, a single click switches.": "开启后，单击分支仅选择，双击才会切换。关闭后，单击即可切换。",
	})
	registerTranslations("zh-Hant", map[string]string{
		"Double-click to switch branches":           "按兩下切換分支",
		"↑↓ Navigate · Enter Switch · Escape Close": "↑↓ 導覽 · Enter 切換 · Escape 關閉",
		"When on, clicking a branch selects it and double-clicking switches. When off, a single click switches.": "開啟後，單擊分支僅選取，按兩下才會切換。關閉後，單擊即可切換。",
	})
	registerTranslations("ja", map[string]string{
		"Double-click to switch branches":           "ダブルクリックでブランチを切り替える",
		"↑↓ Navigate · Enter Switch · Escape Close": "↑↓ 移動 · Enter 切替 · Escape 閉じる",
		"When on, clicking a branch selects it and double-clicking switches. When off, a single click switches.": "オンでは、クリックでブランチを選択し、ダブルクリックで切り替えます。オフでは、シングルクリックで切り替えます。",
	})
	registerTranslations("ko", map[string]string{
		"Double-click to switch branches":           "더블클릭으로 브랜치 전환",
		"↑↓ Navigate · Enter Switch · Escape Close": "↑↓ 이동 · Enter 전환 · Escape 닫기",
		"When on, clicking a branch selects it and double-clicking switches. When off, a single click switches.": "켜면 클릭은 브랜치를 선택하고 더블클릭으로 전환합니다. 끄면 클릭 한 번으로 전환합니다.",
	})
	registerTranslations("es", map[string]string{
		"Double-click to switch branches":           "Cambiar de rama con doble clic",
		"↑↓ Navigate · Enter Switch · Escape Close": "↑↓ Navegar · Enter Cambiar · Escape Cerrar",
		"When on, clicking a branch selects it and double-clicking switches. When off, a single click switches.": "Activado: hacer clic selecciona la rama y hacer doble clic cambia. Desactivado: un solo clic cambia.",
	})
	registerTranslations("fr", map[string]string{
		"Double-click to switch branches":           "Changer de branche par double-clic",
		"↑↓ Navigate · Enter Switch · Escape Close": "↑↓ Naviguer · Entrée Basculer · Échap Fermer",
		"When on, clicking a branch selects it and double-clicking switches. When off, a single click switches.": "Activé : un clic sélectionne la branche et un double-clic bascule. Désactivé : un simple clic bascule.",
	})
}
