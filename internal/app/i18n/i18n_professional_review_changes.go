package i18n

func init() {
	entries := map[string][6]string{
		"Sort changed files": {
			"变更文件排序", "變更檔案排序", "変更ファイルの並べ替え", "변경 파일 정렬", "Ordenar archivos modificados", "Trier les fichiers modifiés",
		},
		"Add all files to pending commit": {
			"将全部文件添加至待提交", "將全部檔案加入待提交", "すべてのファイルをコミット対象に追加", "모든 파일을 커밋 대상에 추가", "Añadir todos los archivos al commit pendiente", "Ajouter tous les fichiers au commit en attente",
		},
		"Add matching files to pending commit": {
			"将匹配文件添加至待提交", "將符合的檔案加入待提交", "一致するファイルをコミット対象に追加", "일치하는 파일을 커밋 대상에 추가", "Añadir los archivos coincidentes al commit pendiente", "Ajouter les fichiers correspondants au commit en attente",
		},
		"Remove all files from pending commit": {
			"将全部文件移出待提交", "將全部檔案移出待提交", "すべてのファイルをコミット対象から外す", "모든 파일을 커밋 대상에서 제외", "Quitar todos los archivos del commit pendiente", "Retirer tous les fichiers du commit en attente",
		},
		"Remove matching files from pending commit": {
			"将匹配文件移出待提交", "將符合的檔案移出待提交", "一致するファイルをコミット対象から外す", "일치하는 파일을 커밋 대상에서 제외", "Quitar los archivos coincidentes del commit pendiente", "Retirer les fichiers correspondants du commit en attente",
		},
	}
	for key, values := range entries {
		for i, language := range [...]string{"zh-Hans", "zh-Hant", "ja", "ko", "es", "fr"} {
			Translations[language][key] = values[i]
		}
	}
}
