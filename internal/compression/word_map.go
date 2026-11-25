package compression

import (
    "sort"
    "strings"
)

var (
	compressor   *strings.Replacer
	decompressor *strings.Replacer
)

var wordMap = map[string]string{
		"understand": "я",
		"because": "ю",
		"people":  "э",
		"about": "ь",
		"after": "ы",
		"could": "щ", 
		"first": "ш", 
		"other": "ч", 
		"their": "ц",
		"there": "ф", 
		"these": "х",
		"think": "т",
		"thing": "с",
		"every": "р", 
		"interest": "п",
		"under": "о",
		"stand": "н",
		"and": "м",
		"the": "л",
		"which": "к",
		"would": "й",
		"they": "и",
		"where": "з",
		"being": "ж",
		"those": "е",
		"while": "ё",
		"never": "д",
		"world": "г",
		"still": "в",
		"great": "б",
		"right": "а",
		"just": "ъ", 
		"through": "у", 
		"between":    "А",
		"without":    "Б",
		"another":    "В",
		"against":    "Г",
		"nothing":    "Д",
		"someone":    "Е",
		"thought":    "Ё",
		"already":    "Ж",
		"always":     "З",
		"around":     "И",
		"before":     "Й",
		"better":     "К",
		"change":     "Л",
		"course":     "М",
		"during":     "Н",
		"enough":     "О",
		"family":     "П",
		"friend":     "Р",
		"having":     "С",
		"little":     "Т",
		"moment":     "У",
		"number":     "Ф",
		"person":     "Х",
		"please":     "Ц",
		"really":     "Ч",
		"reason":     "Ш",
		"second":     "Щ",
		"should":     "Ъ",
		"system":     "Ы",
		"though":     "Ь",
		"toward":     "Э",
		"within":     "Ю",
		"what": "Я",

	"nderstand": "カ",
    "ecause":    "β",
    "eople":     "γ",
    "bout":      "δ",
    "fter":      "ε",
    "ould":      "ζ",
    "irst":      "η",
    "ther":      "θ",
    "heir":      "ι",
    "together":      "κ",
    "hese":      "λ",
    "hink":      "μ",
    "hing":      "ν",
    "very":      "ξ",
    "nterest":   "ο",
    "nder":      "π",
    "tand":      "ρ",
    "hich":      "σ",
    "ogether":      "τ",
    "here":      "υ",
    "eing":      "φ",
    "hose":      "χ",
    "hile":      "ψ",
    "ever":      "ω",

    "orld":      "Α",
    "till":      "Β",
    "reat":      "Γ",
    "ight":      "Δ",
    "hrough":    "Ε",
    "etween":    "タ",
    "ithout":    "Η",
    "nother":    "Θ",
    "gainst":    "Ι",
    "othing":    "Κ",
    "omeone":    "Λ",
    "hought":    "Μ",
    "lready":    "Ν",
    "lways":     "Ξ",
    "round":     "Ο",
    "efore":     "Π",
    "etter":     "Ρ",
    "hange":     "Σ",
    "ourse":     "Τ",
    "uring":     "Υ",
    "nough":     "Φ",
    "amily":     "Χ",
    "riend":     "Ψ",
    "aving":     "Ω",
    "ittle":     "Ϣ",
    "oment":     "Ϥ",
    "umber":     "Ϧ",
    "erson":     "Ϩ",
    "lease":     "Ϫ",
    "eally":     "Ϭ",
    "eason":     "Ϯ",
    "econd":     "Ϡ",
    "hould":     "Ϟ",
    "ystem":     "Ϙ",
    "hough":     "Ϛ",
    "oward":     "Ϝ",
    "ithin":     "ϰ",

	"that":  "Ζ",
	"with":  "ϥ",
	"have":  "ϧ",
	"this":  "ϩ",
	"from":  "ϫ",
	"will":  "ϭ", 
	"been":  "ϯ",
	"were":  "ϡ",
	"when":  "ϟ",
	"your":  "α",
	"you": "ϙ"
	"more":  "ϛ",
	"some":  "ϝ",
	"time":  "ϐ",
	"than":  "ϑ",
	"into":  "ϒ",
	"tion":  "ϕ",
	"ment":  "ϖ",
	"ness":  "ϱ",
	"able":  "ϵ",
	"ing": "ϣ",
	}

	func init() {

    keys := make([]string, 0, len(wordMap))

    for word := range wordMap {
        keys = append(keys, word)
    }

    // Longest matches first.

    sort.Slice(keys, func(i, j int) bool {
        if len(keys[i]) == len(keys[j]) {
            return keys[i] < keys[j]
        }
        return len(keys[i]) > len(keys[j])
    })

    var compressPairs []string
    var decompressPairs []string

    seen := make(map[string]string)

    for _, word := range keys {
        code := wordMap[word]

        // Every token must be unique for decompression. (here for testing)
        if previous, exists := seen[code]; exists {
            panic("duplicate compression token: " + previous + " and " + word)
        }

        seen[code] = word

        compressPairs = append(compressPairs, word, code)
        decompressPairs = append(decompressPairs, code, word)
    }

    compressor = strings.NewReplacer(compressPairs...)
    decompressor = strings.NewReplacer(decompressPairs...)
}
