package taigi

import (
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/linlin56/yomitan-dictionaries/internal/text"
)

var (
	separators = regexp.MustCompile(`[\s\-]+`)
	syllables  = regexp.MustCompile(`[\p{L}\p{M}\d]+`)
	parens     = regexp.MustCompile(`\(([^)]*)\)`)
	// Embree marks a variant with a star, and a few headwords keep a stray $, &, # or %.
	strayMarks = strings.NewReplacer("*", "", "$", "", "&", "", "#", "", "%", "")
)

// Key is the form that matches a word between sources, in NFC and lower case, with each run of spaces and hyphens made one hyphen.
func Key(value string) string {
	value = strings.ToLower(norm.NFC.String(value))
	return strings.Trim(separators.ReplaceAllString(value, "-"), "-")
}

// Toneless removes every combining mark, which are the tones and the dot of POJ's o͘ (ba̍k-tsiu gives bak-tsiu).
func Toneless(value string) string {
	var builder strings.Builder
	for _, character := range norm.NFD.String(value) {
		if !unicode.Is(unicode.Mn, character) {
			builder.WriteRune(character)
		}
	}
	return norm.NFC.String(builder.String())
}

// PlainNasal writes POJ's ⁿ as nn, which any keyboard can type (thiⁿ gives thinn).
func PlainNasal(value string) string {
	return strings.ReplaceAll(value, "ⁿ", "nn")
}

// Joined removes the spaces and hyphens between syllables (tng-khi gives tngkhi).
func Joined(value string) string {
	return separators.ReplaceAllString(value, "")
}

// Form is one spelling of a word, in Tâi-lô and in POJ.
type Form struct {
	TL  string
	POJ string
}

func validForm(value string) bool {
	if value == "" || strings.ContainsAny(value, "+=\u2026") || strings.Contains(value, "...") {
		return false
	}
	letter := false
	for _, character := range value {
		switch {
		case unicode.IsLetter(character):
			if character > unicode.MaxLatin1 && !unicode.In(character, unicode.Latin) && character != 'ⁿ' {
				return false
			}
			letter = true
		case unicode.Is(unicode.Mn, character), character == '-', character == ' ', character == '\'':
		default:
			return false
		}
	}
	return letter
}

// splitVariants separates a headword cell into its spellings ("a-bú/a-bó") and what it has in parentheses.
// A parenthesis holds a variant (ba̍k-chiu-khang (ba̍k-chiu-khū)) as often as a synonym (gán (ba̍k-chiu)), so it is never a lookup key.
func splitVariants(cell string) (variants, parenthesized []string) {
	cell = strayMarks.Replace(text.Clean(cell))
	for _, match := range parens.FindAllStringSubmatch(cell, -1) {
		parenthesized = append(parenthesized, strings.Split(match[1], "/")...)
	}
	variants = strings.Split(parens.ReplaceAllString(cell, ""), "/")
	tidy := func(list []string) {
		for position := range list {
			list[position] = strings.Trim(strings.Join(strings.Fields(list[position]), " "), " ,;")
		}
	}
	tidy(variants)
	tidy(parenthesized)
	return variants, parenthesized
}

// completeVariants gives a shortened variant the first syllables of the main spelling (hū-lú-tseh/tsueh gives hū-lú-tsueh).
// Spellings with spaces stay as they are, because the part that a variant replaces is not always the last one.
func completeVariants(variants []string) []string {
	if strings.Contains(variants[0], " ") {
		return variants
	}
	mainSyllables := strings.Split(strings.TrimRight(variants[0], "-"), "-")
	completed := []string{variants[0]}
	for _, variant := range variants[1:] {
		missing := len(mainSyllables) - len(strings.Split(variant, "-"))
		if variant != "" && !strings.Contains(variant, " ") && missing > 0 {
			variant = strings.Join(mainSyllables[:missing], "-") + "-" + variant
		}
		completed = append(completed, variant)
	}
	return completed
}

// ParseForms reads a headword's POJ and Tâi-lô columns ("a-bú/a-bó"), whose first form is the main one.
// Pattern entries (tû + N + í-gōa, bô…bô…) give no form.
func ParseForms(poj, tl string) []Form {
	pojs, _ := splitVariants(poj)
	tls, _ := splitVariants(tl)
	pojs, tls = completeVariants(pojs), completeVariants(tls)
	var forms []Form
	seen := map[string]bool{}
	for position := 0; position < max(len(pojs), len(tls)); position++ {
		form := Form{}
		if position < len(pojs) {
			form.POJ = pojs[position]
		}
		if position < len(tls) {
			form.TL = tls[position]
		}
		if !validForm(form.TL) {
			continue
		}
		if !validForm(form.POJ) {
			form.POJ = ""
		}
		if seen[Key(form.TL)+"|"+form.POJ] {
			continue
		}
		seen[Key(form.TL)+"|"+form.POJ] = true
		forms = append(forms, form)
	}
	return forms
}

// Maryknoll writes these sayings and lists like its synonyms, but their words only make sense together.
var commaPhrases = map[string]bool{
	"tshâ, bí, iû, iâm":                 true,
	"phiâu, tóo, ím":                    true,
	"tì, jîn, ióng":                     true,
	"tshit-tsē, peh-pê, káu-huat-gê":    true,
	"tshian-put-kai, bān-put-kai":       true,
	"tsia̍h-kōng-kōng, jiáng-kōng-kōng": true,
	"tsia̍h-puî, tsáu-sán":              true,
	"huè-kè, ūn-huì, pó-hiám, tsāi-lāi": true,
	"thàn-ē-tio̍h, tsia̍h-bē-tio̍h":     true,
}

// ParseSynonyms reads a Maryknoll headword, which may hold synonyms separated by commas (bó-kok, tsóo-kok).
// A part with a space gives no form, because most of those headwords are proverbs.
func ParseSynonyms(poj, tl string) []Form {
	if forms := ParseForms(poj, tl); len(forms) > 0 {
		return forms
	}
	pojWords, tlWords := splitCommas(poj), splitCommas(tl)
	if len(pojWords) != len(tlWords) || commaPhrases[strings.Join(tlWords, ", ")] {
		return nil
	}
	var forms []Form
	for position, word := range tlWords {
		parsed := ParseForms(pojWords[position], word)
		if len(parsed) == 0 || strings.Contains(word, " ") {
			return nil
		}
		forms = append(forms, parsed...)
	}
	return forms
}

// splitCommas gives the parts of a headword cell between commas, without its parentheses.
func splitCommas(cell string) []string {
	parts := strings.Split(parens.ReplaceAllString(text.Clean(cell), ""), ",")
	for position := range parts {
		parts[position] = strings.TrimSpace(parts[position])
	}
	return parts
}

// Related gives the Tâi-lô words that a headword cell has in parentheses, which are shown next to the word.
func Related(tl string) []string {
	_, parenthesized := splitVariants(tl)
	var related []string
	for _, word := range parenthesized {
		if validForm(word) {
			related = append(related, word)
		}
	}
	return related
}

// IsSentence tells Maryknoll's example sentences from its headwords.
func IsSentence(poj string) bool {
	trimmed := strings.TrimSpace(poj)
	return strings.HasSuffix(trimmed, ".") || strings.HasSuffix(trimmed, "?") || strings.HasSuffix(trimmed, "!") ||
		strings.HasSuffix(trimmed, "。")
}

// SyllableMap converts text syllable by syllable into Tâi-lô, as learnt from pairs of spellings in the data (ji7 gives jī, chhiu gives tshiu).
type SyllableMap struct {
	votes map[string]map[string]int
	best  map[string]string
}

// NewSyllableMap gives an empty map.
func NewSyllableMap() *SyllableMap {
	return &SyllableMap{votes: map[string]map[string]int{}}
}

// Learn aligns the syllables of the same word in two spellings, when they have as many syllables.
func (syllableMap *SyllableMap) Learn(from, to string) {
	fromSyllables := syllables.FindAllString(strings.ToLower(norm.NFC.String(from)), -1)
	toSyllables := syllables.FindAllString(strings.ToLower(norm.NFC.String(to)), -1)
	if len(fromSyllables) == 0 || len(fromSyllables) != len(toSyllables) {
		return
	}
	for position := range fromSyllables {
		if syllableMap.votes[fromSyllables[position]] == nil {
			syllableMap.votes[fromSyllables[position]] = map[string]int{}
		}
		syllableMap.votes[fromSyllables[position]][toSyllables[position]]++
	}
	syllableMap.best = nil
}

func (syllableMap *SyllableMap) settle() {
	syllableMap.best = map[string]string{}
	for from, counts := range syllableMap.votes {
		candidates := make([]string, 0, len(counts))
		for to := range counts {
			candidates = append(candidates, to)
		}
		sort.Slice(candidates, func(left, right int) bool {
			if counts[candidates[left]] != counts[candidates[right]] {
				return counts[candidates[left]] > counts[candidates[right]]
			}
			return candidates[left] < candidates[right]
		})
		syllableMap.best[from] = candidates[0]
	}
}

// Convert rewrites every known syllable and keeps a capital first letter, while unknown syllables stay as they are.
func (syllableMap *SyllableMap) Convert(value string) string {
	if syllableMap.best == nil {
		syllableMap.settle()
	}
	value = norm.NFC.String(value)
	return syllables.ReplaceAllStringFunc(value, func(syllable string) string {
		to, ok := syllableMap.best[strings.ToLower(syllable)]
		if !ok {
			return syllable
		}
		first, _ := utf8.DecodeRuneInString(syllable)
		if unicode.IsUpper(first) {
			character, size := utf8.DecodeRuneInString(to)
			return string(unicode.ToUpper(character)) + to[size:]
		}
		return to
	})
}
