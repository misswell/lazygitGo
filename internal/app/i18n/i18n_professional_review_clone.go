package i18n

func init() {
	const exampleURL = "https://github.com/…"
	const storage = "GitHub CLI manages its own credentials. If the system credential store is unavailable, it may save a token in plain text."
	for language, translation := range map[string]string{
		"zh-Hans": "GitHub CLI 自行管理凭据。系统凭据存储不可用时，它可能以明文保存令牌。",
		"zh-Hant": "GitHub CLI 自行管理憑證。系統憑證儲存區無法使用時，它可能以明文儲存權杖。",
		"ja":      "GitHub CLI は独自に認証情報を管理します。システムの認証情報ストアが使えない場合、トークンを平文で保存することがあります。",
		"ko":      "GitHub CLI는 자격 증명을 직접 관리합니다. 시스템 자격 증명 저장소를 사용할 수 없으면 토큰을 일반 텍스트로 저장할 수 있습니다.",
		"es":      "GitHub CLI gestiona sus propias credenciales. Si el almacén de credenciales del sistema no está disponible, puede guardar un token en texto sin cifrar.",
		"fr":      "GitHub CLI gère ses propres identifiants. Si le gestionnaire d’identifiants du système est indisponible, il peut enregistrer un jeton en clair.",
	} {
		Translations[language][exampleURL] = exampleURL
		Translations[language][storage] = translation
	}
}
