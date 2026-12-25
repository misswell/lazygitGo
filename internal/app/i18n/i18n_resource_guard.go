package i18n

// The resource readout in the status bar, and the question the app asks when
// the window stops answering or the machine is overloaded.
var resourceGuardTranslations = map[string]map[string]string{
	"zh-Hans": {
		"CPU": "CPU", "RAM": "内存", "CPU and memory usage": "CPU 和内存使用", "Hide CPU and memory usage": "隐藏 CPU 和内存使用",
		"The last second, git processes started by the app included. Memory is what the app holds for itself, without shared libraries. CPU is the share of the whole computer. Right-click to hide.": "最近 1 秒的数据，包含应用启动的 git 进程。内存为应用自身占用，不含共享库。CPU 为占整台电脑的比例。右键可隐藏。",
		"ugitgo is not responding.":                               "ugitgo 没有响应。",
		"ugitgo is using most of the computer's memory.":          "ugitgo 占用了电脑的大部分内存。",
		"ugitgo is using almost all of the computer's processor.": "ugitgo 几乎占满了电脑的处理器。",
		"Restart it, or keep waiting?":                            "要重新启动，还是继续等待？",
		"Restart":                                                 "重新启动", "Keep waiting": "继续等待",
	},
	"zh-Hant": {
		"CPU": "CPU", "RAM": "記憶體", "CPU and memory usage": "CPU 與記憶體使用", "Hide CPU and memory usage": "隱藏 CPU 與記憶體使用",
		"The last second, git processes started by the app included. Memory is what the app holds for itself, without shared libraries. CPU is the share of the whole computer. Right-click to hide.": "最近 1 秒的資料，包含應用程式啟動的 git 處理程序。記憶體為應用程式自身佔用，不含共用函式庫。CPU 為佔整台電腦的比例。按右鍵可隱藏。",
		"ugitgo is not responding.":                               "ugitgo 沒有回應。",
		"ugitgo is using most of the computer's memory.":          "ugitgo 佔用了電腦的大部分記憶體。",
		"ugitgo is using almost all of the computer's processor.": "ugitgo 幾乎佔滿了電腦的處理器。",
		"Restart it, or keep waiting?":                            "要重新啟動，還是繼續等待？",
		"Restart":                                                 "重新啟動", "Keep waiting": "繼續等待",
	},
	"ja": {
		"CPU": "CPU", "RAM": "メモリ", "CPU and memory usage": "CPU とメモリの使用量", "Hide CPU and memory usage": "CPU とメモリの使用量を隠す",
		"The last second, git processes started by the app included. Memory is what the app holds for itself, without shared libraries. CPU is the share of the whole computer. Right-click to hide.": "直近 1 秒の値です。アプリが起動した git プロセスを含みます。メモリはアプリ自身の使用量で、共有ライブラリは含みません。CPU はコンピューター全体に対する割合です。右クリックで非表示にできます。",
		"ugitgo is not responding.":                               "ugitgo が応答していません。",
		"ugitgo is using most of the computer's memory.":          "ugitgo がコンピューターのメモリの大半を使っています。",
		"ugitgo is using almost all of the computer's processor.": "ugitgo がコンピューターのプロセッサをほぼ使い切っています。",
		"Restart it, or keep waiting?":                            "再起動しますか、それとも待ち続けますか？",
		"Restart":                                                 "再起動", "Keep waiting": "待ち続ける",
	},
	"es": {
		"CPU": "CPU", "RAM": "RAM", "CPU and memory usage": "Uso de CPU y memoria", "Hide CPU and memory usage": "Ocultar el uso de CPU y memoria",
		"The last second, git processes started by the app included. Memory is what the app holds for itself, without shared libraries. CPU is the share of the whole computer. Right-click to hide.": "Último segundo, con los procesos git que inicia la aplicación. La memoria es la que la aplicación retiene para sí, sin bibliotecas compartidas. La CPU es la parte de todo el equipo. Clic derecho para ocultarlo.",
		"ugitgo is not responding.":                               "ugitgo no responde.",
		"ugitgo is using most of the computer's memory.":          "ugitgo está usando casi toda la memoria del equipo.",
		"ugitgo is using almost all of the computer's processor.": "ugitgo está usando casi todo el procesador del equipo.",
		"Restart it, or keep waiting?":                            "¿Reiniciarlo o seguir esperando?",
		"Restart":                                                 "Reiniciar", "Keep waiting": "Seguir esperando",
	},
	"fr": {
		"CPU": "CPU", "RAM": "RAM", "CPU and memory usage": "Utilisation du CPU et de la mémoire", "Hide CPU and memory usage": "Masquer l'utilisation du CPU et de la mémoire",
		"The last second, git processes started by the app included. Memory is what the app holds for itself, without shared libraries. CPU is the share of the whole computer. Right-click to hide.": "Dernière seconde, processus git lancés par l'application compris. La mémoire est celle que l'application garde pour elle, sans les bibliothèques partagées. Le CPU est la part de tout l'ordinateur. Clic droit pour masquer.",
		"ugitgo is not responding.":                               "ugitgo ne répond pas.",
		"ugitgo is using most of the computer's memory.":          "ugitgo utilise presque toute la mémoire de l'ordinateur.",
		"ugitgo is using almost all of the computer's processor.": "ugitgo utilise presque tout le processeur de l'ordinateur.",
		"Restart it, or keep waiting?":                            "Le redémarrer ou continuer à attendre ?",
		"Restart":                                                 "Redémarrer", "Keep waiting": "Continuer à attendre",
	},
}

func init() {
	for language, additions := range resourceGuardTranslations {
		catalog := Translations[language]
		for english, translated := range additions {
			catalog[english] = translated
		}
	}
}
