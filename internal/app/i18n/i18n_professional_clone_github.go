package i18n

// Public GitHub labels use the existing catalogs for shared clone and account
// terminology. A domain name is kept verbatim in every language.
func init() {
	entries := map[string][6]string{
		"github.com": {
			"github.com", "github.com", "github.com", "github.com", "github.com", "github.com",
		},
		"Clone from GitHub": {
			"从 GitHub 克隆", "從 GitHub 複製", "GitHub からクローン", "GitHub에서 클론", "Clonar desde GitHub", "Cloner depuis GitHub",
		},
		"Cloning %s": {
			"正在克隆 %s", "正在複製 %s", "%s をクローン中", "%s 클론 중", "Clonando %s", "Clonage de %s",
		},
		"Cancel Git task": {
			"取消 Git 任务", "取消 Git 工作", "Git タスクをキャンセル", "Git 작업 취소", "Cancelar tarea de Git", "Annuler la tâche Git",
		},
		"Clone submodules": {
			"克隆子模块", "複製子模組", "サブモジュールをクローン", "서브모듈 클론", "Clonar submódulos", "Cloner les sous-modules",
		},
		"GitHub CLI identity": {
			"GitHub CLI 身份", "GitHub CLI 身分", "GitHub CLI の認証情報", "GitHub CLI 계정", "Identidad de GitHub CLI", "Identité GitHub CLI",
		},
		"Using GitHub CLI identity": {
			"正在使用 GitHub CLI 身份", "正在使用 GitHub CLI 身分", "GitHub CLI の認証情報を使用中", "GitHub CLI 계정 사용 중", "Usando la identidad de GitHub CLI", "Identité GitHub CLI utilisée",
		},
		"GitHub account: %s": {
			"GitHub 账户：%s", "GitHub 帳戶：%s", "GitHub アカウント: %s", "GitHub 계정: %s", "Cuenta de GitHub: %s", "Compte GitHub : %s",
		},
		"Use GitHub account %s": {
			"使用 GitHub 账户 %s", "使用 GitHub 帳戶 %s", "GitHub アカウント %s を使用", "GitHub 계정 %s 사용", "Usar la cuenta de GitHub %s", "Utiliser le compte GitHub %s",
		},
		"Could not load GitHub repositories": {
			"无法加载 GitHub 仓库", "無法載入 GitHub 儲存庫", "GitHub リポジトリを読み込めませんでした", "GitHub 저장소를 불러올 수 없습니다", "No se pudieron cargar los repositorios de GitHub", "Impossible de charger les dépôts GitHub",
		},
		"Could not read saved GitHub credentials": {
			"无法读取已保存的 GitHub 凭据", "無法讀取已儲存的 GitHub 憑證", "保存済みの GitHub 認証情報を読み取れませんでした", "저장된 GitHub 자격 증명을 읽을 수 없습니다", "No se pudieron leer las credenciales de GitHub guardadas", "Impossible de lire les identifiants GitHub enregistrés",
		},
		"No saved credentials for this GitHub account. Edit the account or choose another identity.": {
			"此 GitHub 账户没有保存的凭据。请编辑账户或选择其他身份。",
			"此 GitHub 帳戶沒有已儲存的憑證。請編輯帳戶或選擇其他身分。",
			"この GitHub アカウントには保存済みの認証情報がありません。アカウントを編集するか、別の認証情報を選択してください。",
			"이 GitHub 계정에 저장된 자격 증명이 없습니다. 계정을 수정하거나 다른 계정을 선택하세요.",
			"No hay credenciales guardadas para esta cuenta de GitHub. Edita la cuenta o elige otra identidad.",
			"Aucun identifiant n’est enregistré pour ce compte GitHub. Modifiez le compte ou choisissez une autre identité.",
		},
		"The selected GitHub account is no longer available.": {
			"所选 GitHub 账户已不可用。", "所選 GitHub 帳戶已無法使用。", "選択した GitHub アカウントは利用できなくなりました。", "선택한 GitHub 계정을 더 이상 사용할 수 없습니다.", "La cuenta de GitHub seleccionada ya no está disponible.", "Le compte GitHub sélectionné n’est plus disponible.",
		},
		"Sign in to github.com to access your repositories": {
			"登录github.com，访问你的代码仓库",
			"登入 github.com 以存取你的程式碼儲存庫",
			"github.com にサインインしてリポジトリにアクセス",
			"github.com에 로그인하여 저장소에 접근하세요",
			"Inicia sesión en github.com para acceder a tus repositorios",
			"Connectez-vous à github.com pour accéder à vos dépôts",
		},
		"Sign in": {
			"登录", "登入", "サインイン", "로그인", "Iniciar sesión", "Se connecter",
		},
		"Sign in with your browser": {
			"用浏览器登录", "使用瀏覽器登入", "ブラウザーでサインイン", "브라우저로 로그인", "Iniciar sesión con el navegador", "Se connecter avec le navigateur",
		},
		"github.com requires authentication through your browser.": {
			"github.com 要求通过浏览器进行登录认证。",
			"github.com 要求透過瀏覽器進行登入認證。",
			"github.com ではブラウザーでの認証が必要です。",
			"github.com은 브라우저를 통한 인증이 필요합니다.",
			"github.com requiere autenticación mediante el navegador.",
			"github.com exige une authentification par navigateur.",
		},
		"GitHub CLI requests authorization and stores its credentials. If the system credential store is unavailable, cancel and handle login in a terminal. GitHub CLI may otherwise store credentials in a plain text file.": {
			"GitHub CLI 会请求授权并保存凭据。如果系统凭据存储不可用，请取消并在终端中自行处理登录。否则 GitHub CLI 可能将凭据以明文保存在文件中。",
			"GitHub CLI 會要求授權並儲存憑證。若系統憑證儲存空間無法使用，請取消並在終端機自行處理登入。否則 GitHub CLI 可能將憑證以明文儲存在檔案中。",
			"GitHub CLI は認可を要求して認証情報を保存します。システムの認証情報ストアを利用できない場合は、キャンセルしてターミナルでログインしてください。そうしないと、GitHub CLI は認証情報を平文ファイルに保存する可能性があります。",
			"GitHub CLI가 권한을 요청하고 자격 증명을 저장합니다. 시스템 자격 증명 저장소를 사용할 수 없으면 취소하고 터미널에서 로그인하세요. 그렇지 않으면 GitHub CLI가 자격 증명을 일반 텍스트 파일에 저장할 수 있습니다.",
			"GitHub CLI solicita autorización y guarda las credenciales. Si el almacén de credenciales del sistema no está disponible, cancela e inicia sesión en un terminal. De lo contrario, GitHub CLI podría guardar las credenciales en un archivo de texto sin cifrar.",
			"GitHub CLI demande une autorisation et enregistre ses identifiants. Si le stockage des identifiants du système est indisponible, annulez et connectez-vous dans un terminal. Sinon, GitHub CLI peut enregistrer les identifiants dans un fichier en texte brut.",
		},
		"Sign in with browser": {
			"用浏览器登录", "使用瀏覽器登入", "ブラウザーでサインイン", "브라우저로 로그인", "Iniciar sesión con el navegador", "Se connecter avec le navigateur",
		},
		"Waiting for GitHub authorization…": {
			"正在等待 GitHub 授权…", "正在等候 GitHub 授權…", "GitHub の認可を待っています…", "GitHub 권한 부여를 기다리는 중…", "Esperando la autorización de GitHub…", "En attente de l’autorisation GitHub…",
		},
		"Device code": {
			"设备码", "裝置碼", "デバイスコード", "기기 코드", "Código del dispositivo", "Code de l’appareil",
		},
		"Open github.com/login/device": {
			"打开 github.com/login/device", "開啟 github.com/login/device", "github.com/login/device を開く", "github.com/login/device 열기", "Abrir github.com/login/device", "Ouvrir github.com/login/device",
		},
		"GitHub sign-in timed out. Try again or use a terminal.": {
			"GitHub 登录超时。请重试或使用终端。", "GitHub 登入逾時。請重試或使用終端機。", "GitHub へのサインインがタイムアウトしました。再試行するか、ターミナルを使用してください。", "GitHub 로그인 시간이 초과되었습니다. 다시 시도하거나 터미널을 사용하세요.", "Se agotó el tiempo de inicio de sesión en GitHub. Inténtalo de nuevo o usa un terminal.", "La connexion à GitHub a expiré. Réessayez ou utilisez un terminal.",
		},
		"GitHub sign-in could not be completed. Check GitHub CLI and its credential store, then retry or use a terminal.": {
			"无法完成 GitHub 登录。请检查 GitHub CLI 和凭据存储，然后重试或使用终端。", "無法完成 GitHub 登入。請檢查 GitHub CLI 和憑證儲存空間，然後重試或使用終端機。", "GitHub へのサインインを完了できませんでした。GitHub CLI と認証情報ストアを確認して再試行するか、ターミナルを使用してください。", "GitHub 로그인을 완료할 수 없습니다. GitHub CLI와 자격 증명 저장소를 확인한 후 다시 시도하거나 터미널을 사용하세요.", "No se pudo completar el inicio de sesión en GitHub. Comprueba GitHub CLI y su almacén de credenciales; después, vuelve a intentarlo o usa un terminal.", "La connexion à GitHub n’a pas pu être terminée. Vérifiez GitHub CLI et son stockage d’identifiants, puis réessayez ou utilisez un terminal.",
		},
	}
	languages := [...]string{"zh-Hans", "zh-Hant", "ja", "ko", "es", "fr"}
	for english, translations := range entries {
		for index, language := range languages {
			if _, exists := Translations[language][english]; !exists {
				Translations[language][english] = translations[index]
			}
		}
	}
	// The existing home catalog supplies Chinese for this shared account
	// action and otherwise falls back to English where no translation exists.
	const manageHosting = "Manage Git hosting settings"
	for language, translated := range map[string]string{
		"ja": "Git ホスティング設定を管理",
		"ko": "Git 호스팅 설정 관리",
		"es": "Administrar la configuración del alojamiento Git",
		"fr": "Gérer les paramètres de l’hébergement Git",
	} {
		if existing, ok := Translations[language][manageHosting]; !ok || existing == manageHosting {
			Translations[language][manageHosting] = translated
		}
	}
	// This exact wording was explicitly requested; the other languages use
	// their existing Repository URL translations, and Local path is shared.
	Translations["zh-Hans"]["Repository URL"] = "仓库URL"
}
