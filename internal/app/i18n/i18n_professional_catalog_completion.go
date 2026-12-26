package i18n

// Professional-layout additions introduced alongside the original Chinese
// catalogs. Keep every supported language in the same order as Choices.
var professionalCatalogCompletion = map[string][4]string{
	"Copy preview commit hash":                     {"プレビュー中のコミットハッシュをコピー", "미리 보기 커밋 해시 복사", "Copiar el hash del commit de vista previa", "Copier le hash du commit prévisualisé"},
	"Select a branch to merge into %s":             {"%s にマージするブランチを選択", "%s에 병합할 브랜치 선택", "Seleccionar una rama para fusionarla en %s", "Sélectionner une branche à fusionner dans %s"},
	"Merge selected branch into %s":                {"選択したブランチを %s にマージ", "선택한 브랜치를 %s에 병합", "Fusionar la rama seleccionada en %s", "Fusionner la branche sélectionnée dans %s"},
	"More diff options":                            {"その他の差分オプション", "추가 차이 옵션", "Más opciones de diferencias", "Plus d’options de comparaison"},
	"Base version":                                 {"基準バージョン", "기준 버전", "Versión base", "Version de base"},
	"Local changes":                                {"ローカルの変更", "로컬 변경 사항", "Cambios locales", "Modifications locales"},
	"Staged changes":                               {"ステージ済みの変更", "스테이징된 변경 사항", "Cambios preparados", "Modifications indexées"},
	"Mixed":                                        {"混在", "혼합", "Mixto", "Mixte"},
	"Edit message":                                 {"メッセージを編集", "메시지 편집", "Editar mensaje", "Modifier le message"},
	"Edit this commit message":                     {"このコミットメッセージを編集", "이 커밋 메시지 편집", "Editar el mensaje de este commit", "Modifier le message de ce commit"},
	"All file types":                               {"すべてのファイル形式", "모든 파일 유형", "Todos los tipos de archivo", "Tous les types de fichiers"},
	"Files without extension":                      {"拡張子のないファイル", "확장자가 없는 파일", "Archivos sin extensión", "Fichiers sans extension"},
	"Filter changed files by type":                 {"変更ファイルを種類で絞り込む", "변경된 파일을 유형별로 필터링", "Filtrar archivos modificados por tipo", "Filtrer les fichiers modifiés par type"},
	"History file type":                            {"履歴のファイル形式", "기록 파일 유형", "Tipo de archivo del historial", "Type de fichier de l’historique"},
	"File type":                                    {"ファイル形式", "파일 유형", "Tipo de archivo", "Type de fichier"},
	"Show branches":                                {"ブランチを表示", "브랜치 표시", "Mostrar ramas", "Afficher les branches"},
	"Show committed file sizes":                    {"コミット内のファイルサイズを表示", "커밋된 파일 크기 표시", "Mostrar tamaños de archivos del commit", "Afficher la taille des fichiers du commit"},
	"Show file sizes":                              {"ファイルサイズを表示", "파일 크기 표시", "Mostrar tamaños de archivo", "Afficher la taille des fichiers"},
	"File sizes unavailable":                       {"ファイルサイズを取得できません", "파일 크기를 가져올 수 없음", "Tamaños de archivo no disponibles", "Tailles des fichiers indisponibles"},
	"Size unavailable":                             {"サイズを取得できません", "크기를 가져올 수 없음", "Tamaño no disponible", "Taille indisponible"},
	"More history detail actions":                  {"履歴の詳細に関するその他の操作", "기록 상세 추가 작업", "Más acciones de detalles del historial", "Plus d’actions sur les détails de l’historique"},
	"Initialize Git to create the selected files.": {"選択したファイルを作成するには Git を初期化してください。", "선택한 파일을 만들려면 Git을 초기화하세요.", "Inicializa Git para crear los archivos seleccionados.", "Initialisez Git pour créer les fichiers sélectionnés."},
	"Safe initial file creation is unavailable on this platform.":                                      {"このプラットフォームでは初期ファイルの安全な作成を利用できません。", "이 플랫폼에서는 초기 파일을 안전하게 만들 수 없습니다.", "La creación segura de archivos iniciales no está disponible en esta plataforma.", "La création sécurisée des fichiers initiaux n’est pas disponible sur cette plateforme."},
	"Initial files cannot be added to an existing repository.":                                         {"既存のリポジトリに初期ファイルを追加することはできません。", "기존 저장소에는 초기 파일을 추가할 수 없습니다.", "No se pueden añadir archivos iniciales a un repositorio existente.", "Les fichiers initiaux ne peuvent pas être ajoutés à un dépôt existant."},
	"Git initialization started and cannot be automatically undone. Check the folder before retrying.": {"Git の初期化は開始済みのため、自動的に元に戻せません。再試行する前にフォルダーを確認してください。", "Git 초기화가 시작되어 자동으로 되돌릴 수 없습니다. 다시 시도하기 전에 폴더를 확인하세요.", "La inicialización de Git ya ha comenzado y no se puede deshacer automáticamente. Comprueba la carpeta antes de reintentar.", "L’initialisation Git a commencé et ne peut pas être annulée automatiquement. Vérifiez le dossier avant de réessayer."},
	"Repository initialization already started":                                                        {"リポジトリの初期化は開始済みです", "저장소 초기화가 이미 시작됨", "La inicialización del repositorio ya ha comenzado", "L’initialisation du dépôt a déjà commencé"},
	"Choose a folder for this repository":                                                              {"このリポジトリのフォルダーを選択", "이 저장소의 폴더 선택", "Elegir una carpeta para este repositorio", "Choisir un dossier pour ce dépôt"},
	"Optional group":                                                                                   {"グループ（任意）", "그룹(선택 사항)", "Grupo opcional", "Groupe facultatif"},
	"Choose group":                                                                                     {"グループを選択", "그룹 선택", "Elegir grupo", "Choisir un groupe"},
	"No group":                                                                                         {"グループなし", "그룹 없음", "Sin grupo", "Aucun groupe"},
	"Alias and group are applied when opening a local repository.":                                     {"エイリアスとグループはローカルリポジトリを開くときに適用されます。", "별칭과 그룹은 로컬 저장소를 열 때 적용됩니다.", "El alias y el grupo se aplican al abrir un repositorio local.", "L’alias et le groupe sont appliqués à l’ouverture d’un dépôt local."},
	"Safe initial file creation is unavailable on this platform; ordinary repository creation remains available.": {"このプラットフォームでは初期ファイルの安全な作成を利用できません。通常のリポジトリ作成は引き続き利用できます。", "이 플랫폼에서는 초기 파일을 안전하게 만들 수 없지만 일반 저장소 생성은 계속 사용할 수 있습니다.", "La creación segura de archivos iniciales no está disponible en esta plataforma; aún puedes crear repositorios normalmente.", "La création sécurisée des fichiers initiaux n’est pas disponible sur cette plateforme ; la création ordinaire de dépôts reste disponible."},
	"Restore repositories":                {"リポジトリを復元", "저장소 복원", "Restaurar repositorios", "Restaurer les dépôts"},
	"Close restore repositories":          {"リポジトリの復元を閉じる", "저장소 복원 닫기", "Cerrar restauración de repositorios", "Fermer la restauration des dépôts"},
	"Reopen saved or recent repositories": {"保存済みまたは最近のリポジトリを再度開く", "저장된 저장소 또는 최근 저장소 다시 열기", "Volver a abrir repositorios guardados o recientes", "Rouvrir les dépôts enregistrés ou récents"},
	"Select known repositories to reopen. Git history and files are not changed.": {"再度開く登録済みリポジトリを選択します。Git の履歴やファイルは変更されません。", "다시 열 저장소를 선택하세요. Git 기록과 파일은 변경되지 않습니다.", "Selecciona repositorios conocidos para volver a abrirlos. El historial de Git y los archivos no se modifican.", "Sélectionnez les dépôts connus à rouvrir. L’historique Git et les fichiers ne sont pas modifiés."},
	"Previously open repositories":                                        {"前回開いていたリポジトリ", "이전에 열었던 저장소", "Repositorios abiertos anteriormente", "Dépôts ouverts précédemment"},
	"No saved open repositories":                                          {"保存された開いていたリポジトリはありません", "저장된 열린 저장소가 없습니다", "No hay repositorios abiertos guardados", "Aucun dépôt ouvert enregistré"},
	"No other recent repositories":                                        {"他に最近使用したリポジトリはありません", "다른 최근 저장소가 없습니다", "No hay otros repositorios recientes", "Aucun autre dépôt récent"},
	"Restore selected repositories":                                       {"選択したリポジトリを開く", "선택한 저장소 열기", "Abrir los repositorios seleccionados", "Ouvrir les dépôts sélectionnés"},
	"Repository templates take precedence over the personal template.":    {"リポジトリのテンプレートは個人のテンプレートより優先されます。", "저장소 템플릿이 개인 템플릿보다 우선합니다.", "Las plantillas del repositorio tienen prioridad sobre la plantilla personal.", "Les modèles du dépôt sont prioritaires sur le modèle personnel."},
	"Initialize a new empty commit message from the applicable template.": {"新しい空のコミットメッセージに適用可能なテンプレートを設定します。", "새 빈 커밋 메시지를 해당 템플릿으로 초기화합니다.", "Inicializar un mensaje de commit nuevo y vacío con la plantilla correspondiente.", "Initialiser un nouveau message de commit vide avec le modèle applicable."},
	"Use commit templates":                                                {"コミットテンプレートを使用", "커밋 템플릿 사용", "Usar plantillas de commit", "Utiliser les modèles de commit"},
	"Personal template":                                                   {"個人のテンプレート", "개인 템플릿", "Plantilla personal", "Modèle personnel"},
	"Open a Git repository to edit its template.":                         {"テンプレートを編集するには Git リポジトリを開いてください。", "템플릿을 편집하려면 Git 저장소를 여세요.", "Abre un repositorio Git para editar su plantilla.", "Ouvrez un dépôt Git pour modifier son modèle."},
	"Repository template":                                                 {"リポジトリのテンプレート", "저장소 템플릿", "Plantilla del repositorio", "Modèle du dépôt"},
}

func init() {
	languages := [...]string{"ja", "ko", "es", "fr"}
	for english, translations := range professionalCatalogCompletion {
		for index, language := range languages {
			if _, exists := Translations[language][english]; !exists {
				Translations[language][english] = translations[index]
			}
		}
	}
}
