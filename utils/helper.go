package utils

func SplitMessage(text string, limit int) []string {
	runes := []rune(text)
	if len(runes) <= limit {
		return []string{text}
	}

	var parts []string
	for len(runes) > limit {
		splitAt := limit

		for j := limit - 1; j >= 0; j-- {
			if runes[j] == '\n' {
				splitAt = j
				break
			}
		}

		parts = append(parts, string(runes[:splitAt]))
		runes = runes[splitAt:]

		/* for len(runes) > 0 && (runes[0] == '\n' || runes[0] == ' ') {
			runes = runes[1:]
		} */
	}

	if len(runes) > 0 {
		parts = append(parts, string(runes))
	}

	return parts
}

func ResolveMuName(muId string) string {
	switch muId {
	case "69984e07e1d491834f0772fa":
		return "Armija RBiH"
	case "69b1cb6f36fe96b9890c2cb0":
		return "Oruzane snage BiH"
	case "69b14c684e7dee1e1ff3b774":
		return "Bedem Islama"
	case "69c7c021f66291c9d766daa7":
		return "Zelene Beretke"
	default:
		return "N/A"
	}
}
