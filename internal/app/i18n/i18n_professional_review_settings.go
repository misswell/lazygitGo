package i18n

// Columns follow the language codes in init.
var professionalFileToolLabels = map[string][6]string{
	"Discard unsaved merge result": {"丢弃未保存的合并结果", "捨棄尚未儲存的合併結果", "未保存のマージ結果を破棄", "저장하지 않은 병합 결과 버리기", "Descartar la fusión sin guardar", "Abandonner la fusion non enregistrée"},
	"Diff and merge tools":         {"差异与合并工具", "差異與合併工具", "差分・マージツール", "비교 및 병합 도구", "Herramientas de comparación y fusión", "Outils de comparaison et de fusion"},
	"Merge tools":                  {"合并工具", "合併工具", "マージツール", "병합 도구", "Herramientas de fusión", "Outils de fusion"},
	"Diff tools":                   {"差异工具", "差異工具", "差分ツール", "비교 도구", "Herramientas de comparación", "Outils de comparaison"},
	"File extension":               {"后缀", "副檔名", "拡張子", "확장자", "Extensión", "Extension"},
	"e.g. .txt":                    {"例如 .txt", "例如 .txt", "例 .txt", "예 .txt", "p. ej. .txt", "ex. .txt"},
	"Tool":                         {"工具", "工具", "ツール", "도구", "Herramienta", "Outil"},
	"Arguments":                    {"参数", "參數", "引数", "인수", "Argumentos", "Arguments"},
	"Add diff tool":                {"添加差异工具", "新增差異工具", "差分ツールを追加", "비교 도구 추가", "Añadir herramienta de comparación", "Ajouter un outil de comparaison"},
	"Add merge tool":               {"添加合并工具", "新增合併工具", "マージツールを追加", "병합 도구 추가", "Añadir herramienta de fusión", "Ajouter un outil de fusion"},
	"Choose executable":            {"选择可执行文件", "選擇執行檔", "実行ファイルを選択", "실행 파일 선택", "Elegir ejecutable", "Choisir un exécutable"},
	"Open selected change":         {"打开所选变更", "開啟選取的變更", "選択した変更を開く", "선택한 변경 사항 열기", "Abrir el cambio seleccionado", "Ouvrir la modification sélectionnée"},
	"No tools configured":          {"尚未配置工具", "尚未設定工具", "ツールが未設定です", "설정된 도구 없음", "No hay herramientas configuradas", "Aucun outil configuré"},
	"Choose a local executable outside repositories. Scripts and shells are not supported.":                      {"请选择仓库外的本机可执行文件。不支持脚本或命令解释器。", "請選擇儲存庫外的本機執行檔。不支援指令碼或命令殼層。", "リポジトリ外のローカル実行ファイルを選択してください。スクリプトとシェルは使えません。", "저장소 외부의 로컬 실행 파일을 선택하세요. 스크립트와 셸은 지원되지 않습니다.", "Elige un ejecutable local fuera de los repositorios. No se admiten scripts ni intérpretes de comandos.", "Choisissez un exécutable local hors des dépôts. Les scripts et les interpréteurs de commandes ne sont pas pris en charge."},
	"Use a unique extension, a selected executable and each file placeholder exactly once.":                      {"请使用未重复的后缀，选择程序，并将每个文件占位符各填一次。", "請使用不重複的副檔名，選擇程式，並將每個檔案預留位置各填一次。", "重複しない拡張子と実行ファイルを指定し、各ファイルのプレースホルダーを一度ずつ使ってください。", "중복되지 않는 확장자와 실행 파일을 지정하고 각 파일 자리표시자를 한 번씩 사용하세요.", "Elige una extensión única y un ejecutable. Usa cada marcador de archivo una sola vez.", "Sélectionnez une extension unique et un exécutable. Utilisez chaque paramètre de fichier une seule fois."},
	"Select a complete local text diff or a three-stage conflict in Changes, then open Settings.":                {"请先在「变更」中选择完整的本地文本差异或含三个阶段的冲突，再打开设置。", "請先在「變更」中選取完整的本機文字差異或含三個階段的衝突，再開啟設定。", "変更画面でローカルの完全なテキスト差分または全3ステージがある競合を選択し、設定を開いてください。", "변경 사항에서 전체 로컬 텍스트 비교 또는 세 단계가 있는 충돌을 선택한 후 설정을 여세요.", "Selecciona en Cambios una comparación de texto local completa o un conflicto con tres etapas y abre Configuración.", "Dans Modifications, sélectionnez une comparaison de texte locale complète ou un conflit à trois versions, puis ouvrez les réglages."},
	"No valid tool matches this extension.":                                                                      {"没有匹配该后缀的有效工具。", "沒有符合此副檔名的有效工具。", "この拡張子に対応する有効なツールがありません。", "이 확장자에 맞는 유효한 도구가 없습니다.", "No hay una herramienta válida para esta extensión.", "Aucun outil valide pour cette extension."},
	"Check the executable, arguments and output. Select the executable again after updates.":                     {"请检查程序、参数和输出。程序更新后需要重新选择。", "請檢查程式、參數和輸出。程式更新後須重新選擇。", "実行ファイル、引数、出力を確認してください。更新後は実行ファイルを選び直してください。", "실행 파일, 인수 및 출력을 확인하세요. 업데이트 후 실행 파일을 다시 선택하세요.", "Comprueba el ejecutable, los argumentos y la salida. Vuelve a elegir el ejecutable tras actualizarlo.", "Vérifiez l’exécutable, les arguments et la sortie. Sélectionnez à nouveau l’exécutable après une mise à jour."},
	"Only temporary copies are passed to the tool. Wait for it to close. Merge results can be saved separately.": {"仅向工具传入临时副本。请等待工具关闭，合并结果可另存为新文件。", "僅將暫存副本傳給工具。請等候工具關閉，合併結果可另存新檔。", "ツールには一時コピーのみを渡します。ツールが終了すると、マージ結果を別名で保存できます。", "도구에는 임시 복사본만 전달됩니다. 도구가 종료되면 병합 결과를 별도로 저장할 수 있습니다.", "La herramienta solo recibe copias temporales. Espera a que se cierre para guardar la fusión por separado.", "L’outil ne reçoit que des copies temporaires. Attendez sa fermeture pour enregistrer la fusion dans un nouveau fichier."},
	"Could not create the merged copy. Choose a new local file.":                                                 {"无法创建合并副本，请选择新的本地文件。", "無法建立合併副本，請選擇新的本機檔案。", "マージしたコピーを作成できません。新しいローカルファイルを指定してください。", "병합 복사본을 만들 수 없습니다. 새 로컬 파일을 선택하세요.", "No se pudo crear la copia fusionada. Elige un archivo local nuevo.", "Impossible de créer la copie fusionnée. Choisissez un nouveau fichier local."},
}

func init() {
	for i, code := range []string{"zh-Hans", "zh-Hant", "ja", "ko", "es", "fr"} {
		for key, labels := range professionalFileToolLabels {
			Translations[code][key] = labels[i]
		}
	}
}
