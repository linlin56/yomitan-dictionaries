package taigi

import (
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/linlin56/yomitan-dictionaries/internal/text"
)

// HanjiIndex finds the Taiwanese hanji of a word from its Tâi-lô, for the sources that have none.
// Maryknoll and Embree have a Chinese column, but it is a Mandarin translation (眼睛 for ba̍k-tsiu, not 目睭).
//
// The old dictionaries (台日大辭典, 甘字典) sometimes write a syllable with the Mandarin character of the same meaning.
// For example they write 美 for suí, where iTaigi writes 媠.
// The readings modern words give each character rule those out, and the modern sources settle the ties that remain.
type HanjiIndex struct {
	byKey    map[string]map[string]*votes // Key(tl) → hanji → votes
	readings map[rune]map[string]int      // character → toneless syllable → times a modern word reads it so
}

type votes struct{ all, modern int }

// Kinds of source for Add.
const (
	Old = iota
	Modern
)

// A character's modern readings rule out another reading once modern words use the character this often (美: bí 101 times).
// Literary readings are often missing from modern words (窮 kiông, 跡 tsik), so this stays high and only applies to single characters.
const knownReadings = 20

func NewHanjiIndex() *HanjiIndex {
	return &HanjiIndex{byKey: map[string]map[string]*votes{}, readings: map[rune]map[string]int{}}
}

// tonelessSyllables splits a Tâi-lô form into toneless syllables.
func tonelessSyllables(tl string) []string {
	return syllables.FindAllString(Toneless(Key(tl)), -1)
}

// Add records a pair; only hanji made of Han characters count (no 漢羅, no romanization, no unknown character).
func (index *HanjiIndex) Add(kind int, tl, hanji string) {
	hanji = text.Clean(hanji)
	if !text.IsHan(hanji) {
		return
	}
	for _, form := range strings.Split(text.Clean(tl), "/") {
		key := Key(form)
		// One character per syllable: anything else is a mismatched pair (kù → 大數據).
		if key == "" || len(tonelessSyllables(form)) != utf8.RuneCountInString(hanji) {
			continue
		}
		if index.byKey[key] == nil {
			index.byKey[key] = map[string]*votes{}
		}
		tally := index.byKey[key][hanji]
		if tally == nil {
			tally = &votes{}
			index.byKey[key][hanji] = tally
		}
		tally.all++
		if kind == Modern {
			tally.modern++
			index.learnReadings(form, hanji)
		}
	}
}

// learnReadings records the reading of each character when the word has one syllable per character.
func (index *HanjiIndex) learnReadings(tl, hanji string) {
	syl := tonelessSyllables(tl)
	if len(syl) != utf8.RuneCountInString(hanji) {
		return
	}
	position := 0
	for _, character := range hanji {
		if index.readings[character] == nil {
			index.readings[character] = map[string]int{}
		}
		index.readings[character][syl[position]]++
		position++
	}
}

// implausible tells whether a single character is well known in modern words, never with this syllable.
func (index *HanjiIndex) implausible(tl, hanji string) bool {
	syl := tonelessSyllables(tl)
	if len(syl) != 1 || utf8.RuneCountInString(hanji) != 1 {
		return false
	}
	character, _ := utf8.DecodeRuneInString(hanji)
	total := 0
	for _, times := range index.readings[character] {
		total += times
	}
	return total >= knownReadings && index.readings[character][syl[0]] == 0
}

// Choose gives the hanji of a word, never an implausible one. With several candidates, in order:
//   - the only one sharing a character with the Mandarin translation among those at least half as voted as the first;
//   - the most voted, with at least twice the votes of any other;
//   - the same among the modern sources' votes;
//   - else none.
//
// Implausible candidates still count as rivals.
// 甘字典 gives lin 乳, 鈴 and 鼟 once each, and ruling out 乳 and 鈴 must not make 鼟 the answer.
func (index *HanjiIndex) Choose(tl, mandarin string) (string, bool) {
	candidates := index.byKey[Key(tl)]
	if len(candidates) == 0 {
		return "", false
	}
	all := ranked(candidates, func(tally *votes) int { return tally.all })
	// The translation tells apart the hanji of a syllable's meanings (娶 "take a wife", 𤆬 "lead" for tshuā).
	// It only chooses among candidates the sources agree about well enough.
	var sharing []string
	for _, hanji := range all {
		if strings.ContainsAny(mandarin, hanji) && 2*candidates[hanji].all >= candidates[all[0]].all && !index.implausible(tl, hanji) {
			sharing = append(sharing, hanji)
		}
	}
	if len(sharing) == 1 {
		return sharing[0], true
	}
	for _, count := range []func(*votes) int{
		func(tally *votes) int { return tally.all },
		func(tally *votes) int { return tally.modern },
	} {
		if hanji, ok := index.clearFirst(tl, candidates, count); ok {
			return hanji, true
		}
	}
	return "", false
}

// clearFirst gives the most counted candidate when it is plausible and has at least twice the count of any other.
func (index *HanjiIndex) clearFirst(tl string, candidates map[string]*votes, count func(*votes) int) (string, bool) {
	list := ranked(candidates, count)
	first := count(candidates[list[0]])
	if first == 0 || index.implausible(tl, list[0]) {
		return "", false
	}
	if len(list) > 1 && first < 2*count(candidates[list[1]]) {
		return "", false
	}
	return list[0], true
}

// ranked sorts the candidates by a count, most first, then by text for a stable order.
func ranked(candidates map[string]*votes, count func(*votes) int) []string {
	list := make([]string, 0, len(candidates))
	for hanji := range candidates {
		list = append(list, hanji)
	}
	sort.Slice(list, func(first, second int) bool {
		firstCount, secondCount := count(candidates[list[first]]), count(candidates[list[second]])
		if firstCount != secondCount {
			return firstCount > secondCount
		}
		return list[first] < list[second]
	})
	return list
}

// Compose builds an expression's hanji word by word (tē-hā thih-lōo → 地下鐵路).
// It only does so when every word has exactly one hanji, and a plausible one.
func (index *HanjiIndex) Compose(tl string) (string, bool) {
	words := strings.Fields(tl)
	if len(words) < 2 || strings.ContainsAny(tl, ",;") {
		return "", false
	}
	var composed strings.Builder
	for _, word := range words {
		candidates := index.byKey[Key(word)]
		if len(candidates) != 1 {
			return "", false
		}
		for hanji := range candidates {
			if index.implausible(word, hanji) {
				return "", false
			}
			composed.WriteString(hanji)
		}
	}
	return composed.String(), true
}

// Modern tells how common a word is in the modern sources, by how many of them write it so.
// For a single character it also counts how many modern words read it so (我: guá 209 times, ngóo 6).
func (index *HanjiIndex) Modern(tl, hanji string) int {
	count := 0
	if tally := index.byKey[Key(tl)][hanji]; tally != nil {
		count = tally.modern
	}
	if syl := tonelessSyllables(tl); len(syl) == 1 && utf8.RuneCountInString(hanji) == 1 {
		character, _ := utf8.DecodeRuneInString(hanji)
		count += index.readings[character][syl[0]]
	}
	return count
}

// wrongHanji are the pairs, by Key(tl)+"|"+hanji, that match by sound but not by meaning, found by reading the entries.
// Choose can't see them, because it accepts the only candidate of a word whatever its meaning.
var wrongHanji = map[string]bool{
	// 台日大辭典 has 反死 for a result that turns out badly, while Maryknoll's huán-sí means "in disguised form".
	"huán-sí|反死": true,
}

// Pick is Choose, then Compose, without the pairs known to be wrong.
func (index *HanjiIndex) Pick(tl, mandarin string) string {
	hanji, ok := index.Choose(tl, mandarin)
	if !ok {
		hanji, _ = index.Compose(tl)
	}
	if wrongHanji[Key(tl)+"|"+hanji] {
		return ""
	}
	return hanji
}
