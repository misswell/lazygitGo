package i18n

func init() {
	registerTranslations("zh-Hans", map[string]string{
		"Automatic merge commit stopped":                                                                                      "自动合并提交已停止",
		"The index or merge changed. Review the staged files and commit manually.":                                            "索引或合并状态已改变。请检查暂存文件并手动提交。",
		"Automatic commit cannot safely verify Git hooks and HEAD. Review the staged files and commit manually.":              "无法安全验证 Git 钩子和 HEAD，自动提交不可用。请检查暂存文件并手动提交。",
		"The index baseline is not ready. Review the staged files and commit manually.":                                       "索引基线尚未就绪。请检查暂存文件并手动提交。",
		"Available for an ordinary Git merge in the professional layout while conflicts remain.":                              "专业布局下，普通 Git 合并存在未解决冲突时可用。",
		"Commit the merge locally after the last conflict is resolved. Hooks still run, and nothing is pushed automatically.": "解决最后一个冲突后在本地提交合并。仍会运行钩子，不会自动推送。",
	})
	registerTranslations("zh-Hant", map[string]string{
		"Automatic merge commit stopped":                                                                                      "自動合併提交已停止",
		"The index or merge changed. Review the staged files and commit manually.":                                            "索引或合併狀態已變更。請檢查暫存檔案並手動提交。",
		"Automatic commit cannot safely verify Git hooks and HEAD. Review the staged files and commit manually.":              "無法安全驗證 Git 鉤子和 HEAD，自動提交不可用。請檢查暫存檔案並手動提交。",
		"The index baseline is not ready. Review the staged files and commit manually.":                                       "索引基準尚未就緒。請檢查暫存檔案並手動提交。",
		"Available for an ordinary Git merge in the professional layout while conflicts remain.":                              "專業版面下，普通 Git 合併仍有衝突時可用。",
		"Commit the merge locally after the last conflict is resolved. Hooks still run, and nothing is pushed automatically.": "解決最後一個衝突後在本機提交合併。仍會執行鉤子，不會自動推送。",
	})
	registerTranslations("ja", map[string]string{
		"Automatic merge commit stopped":                                                                                      "自動マージコミットを停止しました",
		"The index or merge changed. Review the staged files and commit manually.":                                            "インデックスまたはマージが変更されました。ステージ済みファイルを確認し手動でコミットしてください。",
		"Automatic commit cannot safely verify Git hooks and HEAD. Review the staged files and commit manually.":              "Git フックと HEAD を安全に検証できません。ステージ済みファイルを確認し手動でコミットしてください。",
		"The index baseline is not ready. Review the staged files and commit manually.":                                       "インデックスの基準が準備できていません。ステージ済みファイルを確認し手動でコミットしてください。",
		"Available for an ordinary Git merge in the professional layout while conflicts remain.":                              "プロフェッショナルレイアウトで通常の Git マージに競合が残っている場合に利用できます。",
		"Commit the merge locally after the last conflict is resolved. Hooks still run, and nothing is pushed automatically.": "最後の競合を解決した後、マージをローカルにコミットします。フックは実行され、自動プッシュは行いません。",
	})
	registerTranslations("ko", map[string]string{
		"Automatic merge commit stopped":                                                                                      "자동 병합 커밋이 중지됨",
		"The index or merge changed. Review the staged files and commit manually.":                                            "인덱스 또는 병합이 변경되었습니다. 스테이징된 파일을 확인하고 수동으로 커밋하세요.",
		"Automatic commit cannot safely verify Git hooks and HEAD. Review the staged files and commit manually.":              "Git 훅과 HEAD를 안전하게 확인할 수 없습니다. 스테이징된 파일을 확인하고 수동으로 커밋하세요.",
		"The index baseline is not ready. Review the staged files and commit manually.":                                       "인덱스 기준이 아직 준비되지 않았습니다. 스테이징된 파일을 확인하고 수동으로 커밋하세요.",
		"Available for an ordinary Git merge in the professional layout while conflicts remain.":                              "전문가 레이아웃에서 일반 Git 병합의 충돌이 남아 있을 때 사용할 수 있습니다.",
		"Commit the merge locally after the last conflict is resolved. Hooks still run, and nothing is pushed automatically.": "마지막 충돌을 해결한 뒤 로컬에서 병합을 커밋합니다. 훅은 실행되며 자동 푸시는 하지 않습니다.",
	})
	registerTranslations("es", map[string]string{
		"Automatic merge commit stopped":                                                                                      "Commit automático de fusión detenido",
		"The index or merge changed. Review the staged files and commit manually.":                                            "El índice o la fusión cambió. Revisa los archivos preparados y haz el commit manualmente.",
		"Automatic commit cannot safely verify Git hooks and HEAD. Review the staged files and commit manually.":              "No se pueden verificar con seguridad los hooks de Git y HEAD. Revisa los archivos preparados y haz el commit manualmente.",
		"The index baseline is not ready. Review the staged files and commit manually.":                                       "La base del índice no está lista. Revisa los archivos preparados y haz el commit manualmente.",
		"Available for an ordinary Git merge in the professional layout while conflicts remain.":                              "Disponible para una fusión normal de Git con conflictos pendientes en el diseño profesional.",
		"Commit the merge locally after the last conflict is resolved. Hooks still run, and nothing is pushed automatically.": "Confirma la fusión localmente tras resolver el último conflicto. Los hooks se ejecutan y no se hace push automáticamente.",
	})
	registerTranslations("fr", map[string]string{
		"Automatic merge commit stopped":                                                                                      "Commit automatique de fusion arrêté",
		"The index or merge changed. Review the staged files and commit manually.":                                            "L’index ou la fusion a changé. Vérifiez les fichiers indexés et validez manuellement.",
		"Automatic commit cannot safely verify Git hooks and HEAD. Review the staged files and commit manually.":              "Impossible de vérifier sûrement les hooks Git et HEAD. Vérifiez les fichiers indexés et validez manuellement.",
		"The index baseline is not ready. Review the staged files and commit manually.":                                       "La référence de l’index n’est pas prête. Vérifiez les fichiers indexés et validez manuellement.",
		"Available for an ordinary Git merge in the professional layout while conflicts remain.":                              "Disponible pour une fusion Git ordinaire avec des conflits restants dans la disposition professionnelle.",
		"Commit the merge locally after the last conflict is resolved. Hooks still run, and nothing is pushed automatically.": "Valide la fusion localement après résolution du dernier conflit. Les hooks s'exécutent et aucun push automatique n'est effectué.",
	})
}
