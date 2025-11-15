package transliteration

import (
	"strings"
	"unicode"
)

var exceptions = map[string]string{
	"mash": "масҳ",
	"Mash": "Масҳ",
}

var letters = map[string]string{
	"sh": "ш", "Sh": "Ш",
	"ch": "ч", "Ch": "Ч",
	"a": "а", "b": "б", "d": "д", "e": "е", "f": "ф", "g": "г", "h": "ҳ",
	"i": "и", "j": "ж", "k": "к", "l": "л", "m": "м", "n": "н",
	"o": "о", "p": "п", "q": "қ", "r": "р", "s": "с", "t": "т",
	"u": "у", "v": "в", "x": "х", "y": "й", "z": "з",
	"A": "А", "B": "Б", "D": "Д", "E": "Е", "F": "Ф", "G": "Г",
	"H": "Ҳ", "I": "И", "J": "Ж", "K": "К", "L": "Л", "M": "М",
	"N": "Н", "O": "О", "P": "П", "Q": "Қ", "R": "Р", "S": "С",
	"T": "Т", "U": "У", "V": "В", "X": "Х", "Y": "Й", "Z": "З",
}

func toLatinSmart(text string) string {
	cyrToLat := map[string]string{
		"ё": "yo", "Ё": "Yo",
		"ғ": "g'", "Ғ": "G'",
		"ў": "o'", "Ў": "O'",
		"ш": "sh", "Ш": "Sh",
		"ч": "ch", "Ч": "Ch",
		"я": "ya", "Я": "Ya",
		"Э": "E", "э": "e",
		"а": "a", "А": "A",
		"б": "b", "Б": "B",
		"д": "d", "Д": "D",
		"е": "e", "Е": "E",
		"ф": "f", "Ф": "F",
		"г": "g", "Г": "G",
		"ҳ": "h", "Ҳ": "H",
		"и": "i", "И": "I",
		"ж": "j", "Ж": "J",
		"к": "k", "К": "K",
		"л": "l", "Л": "L",
		"м": "m", "М": "M",
		"н": "n", "Н": "N",
		"о": "o", "О": "O",
		"п": "p", "П": "P",
		"қ": "q", "Қ": "Q",
		"р": "r", "Р": "R",
		"с": "s", "С": "S",
		"т": "t", "Т": "T",
		"у": "u", "У": "U",
		"в": "v", "В": "V",
		"х": "x", "Х": "X",
		"й": "y", "Й": "Y",
		"з": "z", "З": "Z",
		"ь": "", "Ь": "",
		"ъ": "'", "Ъ": "'",
	}

	var result strings.Builder
	for _, r := range text {
		ch := string(r)
		if val, ok := cyrToLat[ch]; ok {
			result.WriteString(val)
		} else {
			result.WriteString(ch)
		}
	}
	return result.String()
}

func normalizeApostrophes(text string) string {
	replacements := []string{
		"’", "'", // U+2019
		"‘", "'", // U+2018
		"`", "'", // Backtick
		"ʼ", "'", // U+02BC
		"ʹ", "'", // U+02B9
		"ʽ", "'", // U+02BD
		"ˈ", "'", // U+02C8
		"ʻ", "'", // U+02BB
	}

	for i := 0; i < len(replacements); i += 2 {
		text = strings.ReplaceAll(text, replacements[i], replacements[i+1])
	}
	return text
}

func toCyrillicSmart(text string) string {
	text = normalizeApostrophes(text)

	var result strings.Builder
	words := strings.Fields(text) // so‘zlarga bo‘lish

	for wIdx, word := range words {
		// Istisnolarni tekshirish
		if val, ok := exceptions[word]; ok {
			result.WriteString(val)
		} else {
			runes := []rune(word)
			i := 0
			for i < len(runes) {
				// 3-harfli kombinatsiya: y + o + '
				if i+2 < len(runes) && (runes[i] == 'y' || runes[i] == 'Y') && runes[i+1] == 'o' && runes[i+2] == '\'' {
					if runes[i] == 'y' {
						result.WriteString("й")
					} else {
						result.WriteString("Й")
					}
					result.WriteString("ў")
					i += 3
					continue
				}

				// 2-harfli kombinatsiyalar
				if i+1 < len(runes) {
					pair := string(runes[i : i+2])
					switch pair {
					case "yo":
						result.WriteString("ё")
						i += 2
						continue
					case "Yo":
						result.WriteString("Ё")
						i += 2
						continue
					case "YO":
						result.WriteString("Ё")
						i += 2
						continue
					case "ye":
						result.WriteString("е") // har doim е
						i += 2
						continue
					case "Ye":
						result.WriteString("Е")
						i += 2
						continue
					case "YE":
						result.WriteString("Е")
						i += 2
						continue
					case "ya":
						result.WriteString("я")
						i += 2
						continue
					case "Ya":
						result.WriteString("Я")
						i += 2
						continue
					case "YA":
						result.WriteString("Я")
						i += 2
						continue
					case "o'":
						result.WriteString("ў")
						i += 2
						continue
					case "O'":
						result.WriteString("Ў")
						i += 2
						continue
					case "g'":
						result.WriteString("ғ")
						i += 2
						continue
					case "G'":
						result.WriteString("Ғ")
						i += 2
						continue
					case "sh":
						result.WriteString("ш")
						i += 2
						continue
					case "Sh":
						result.WriteString("Ш")
						i += 2
						continue
					case "SH":
						result.WriteString("Ш")
						i += 2
						continue
					case "ch":
						result.WriteString("ч")
						i += 2
						continue
					case "Ch":
						result.WriteString("Ч")
						i += 2
						continue
					case "CH":
						result.WriteString("Ч")
						i += 2
						continue
					}
				}

				// 1-harfli oddiy harf
				ch := string(runes[i])
				if ch == "'" {
					// Oldingi harfni topish (resultda emas, aynan runes ichidan)
					if i > 0 {
						prev := runes[i-1]
						if unicode.IsUpper(prev) {
							result.WriteString("Ъ")
						} else {
							result.WriteString("ъ")
						}
					} else {
						result.WriteString("ъ")
					}
				} else if (ch == "e" || ch == "E") && i == 0 {
					if ch == "e" {
						result.WriteString("э")
					} else {
						result.WriteString("Э")
					}
				} else if val, ok := letters[ch]; ok {
					result.WriteString(val)
				} else {
					result.WriteString(ch)
				}
				i++
			}
		}
		// So‘zlar orasiga bo‘sh joy qo‘yish
		if wIdx < len(words)-1 {
			result.WriteString(" ")
		}
	}

	return result.String()
}

func skipHtml(input string) string {
	var result strings.Builder
	runes := []rune(input)

	inTag := false

	for i := 0; i < len(runes); i++ {
		r := runes[i]

		if r == '<' {
			inTag = true
			continue
		}

		if r == '>' {
			inTag = false
			continue
		}

		if !inTag {
			result.WriteRune(r)
		}
	}

	// Natija
	output := result.String()

	// HTML entity larni tozalash
	output = strings.NewReplacer(
		"&nbsp;", " ", // non-breaking space
		"\u00A0", " ", // Unicode no-break space
	).Replace(output)

	// Ortiqcha bo'shliqlarni tozalash
	return strings.TrimSpace(output)
}

func TransliterateTextCyrLat(input string) (string, string) {
	var clearInput string = skipHtml(input)
	return toCyrillicSmart(clearInput), toLatinSmart(clearInput)
}
