// Package taigi builds the Taiwanese (Taigi) dictionaries, one per definition language.
package taigi

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/linlin56/yomitan-dictionaries/internal/text"
)

// Segment is a piece of definition text; Taigi pieces are romanized words inside an English definition.
type Segment struct {
	Text  string
	Taigi bool
}

// Sense is one definition from one source.
type Sense struct {
	Source     string
	English    []Segment
	Chinese    string
	Tags       []Tag
	Classifier string
	Synonym    string
	Confer     string
}

// Example is one of Maryknoll's sentences, kept under the word it illustrates.
type Example struct {
	TL, POJ          string
	English, Chinese string
}

// Group is one entry of the dictionaries: a word (main Tâi-lô) with one hanji, or none.
type Group struct {
	Forms    []Form // the first is the main spelling
	Hanji    string
	Common   int      // how many modern sources write the word so: the most common words come first
	Literary bool     // a literary reading of a character, as 台日大辭典 marks it (文): 我 ngóo
	Related  []string // words the source gives in parentheses (variants or synonyms)
	Senses   []Sense
	Examples []Example
}

func (group *Group) TL() string { return group.Forms[0].TL }

// hasTag tells whether a sense already has one of these Embree tags (R: literary reading, Lit: literary term).
func (group *Group) hasTag(codes ...string) bool {
	for _, sense := range group.Senses {
		for _, tag := range sense.Tags {
			for _, code := range codes {
				if tag.Code == code {
					return true
				}
			}
		}
	}
	return false
}

// withoutLiterary is Related without the literary readings of the same hanji.
// Maryknoll's "góa (ngó͘)" must not show ngóo next to guá 我 as if it were said too.
func (group *Group) withoutLiterary(literary map[string]bool) []string {
	var kept []string
	for _, word := range group.Related {
		if group.Hanji == "" || !literary[Key(word)+"|"+group.Hanji] {
			kept = append(kept, word)
		}
	}
	return kept
}

// literaryWords are the single characters 台日大辭典 marks (文) as a whole (我 ngóo beside guá), by Key(tl)+"|"+hanji.
// The explanation must start with the mark, which then covers the whole word and not one numbered sense ("(1)姓。(2)(文)").
// Longer words marked so came from the written language of the 1930s and are often common today (暗殺 àm-sat), so they get no tag.
func literaryWords(taijit []Record) map[string]bool {
	words := map[string]bool{}
	for _, record := range taijit {
		explanation := strings.TrimSpace(record["KaisoehHanLoKip"])
		if !strings.HasPrefix(explanation, "(文)") && !strings.HasPrefix(explanation, "\uff08文\uff09") {
			continue
		}
		hanji := text.Clean(record["HanLoTaibunKip"])
		if utf8.RuneCountInString(hanji) != 1 {
			continue
		}
		for _, form := range strings.Split(text.Clean(record["KipUnicode"]), "/") {
			if key := Key(form); key != "" && len(tonelessSyllables(form)) == 1 {
				words[key+"|"+hanji] = true
			}
		}
	}
	return words
}
func (group *Group) POJ() string { return group.Forms[0].POJ }

// Stats are counted while building, for the report and the release checks.
type Stats struct {
	Headwords         int // Maryknoll and Embree headword rows kept
	HeadwordsHanji    int // of which with a hanji
	SentencesMatched  int // Maryknoll sentences attached to a word they contain
	SentencesFollowed int // attached to the word just before them
	SentencesDropped  int
	SkippedRows       int // rows without a usable form
	DroppedTexts      int // definitions with unknown characters
}

// Entries are all the words, in source order (Maryknoll, Embree, iTaigi).
type Entries struct {
	Groups []*Group
	Stats  Stats
}

type builder struct {
	byKey   map[string]*Group
	entries Entries
}

func (group *Group) addRelated(words []string) {
	for _, word := range words {
		known := Key(word) == Key(group.TL())
		for _, have := range group.Related {
			known = known || Key(have) == Key(word)
		}
		if !known {
			group.Related = append(group.Related, word)
		}
	}
}

func (builder *builder) group(forms []Form, hanji string) *Group {
	key := Key(forms[0].TL) + "|" + hanji
	group, ok := builder.byKey[key]
	if !ok {
		group = &Group{Forms: forms, Hanji: hanji}
		builder.byKey[key] = group
		builder.entries.Groups = append(builder.entries.Groups, group)
		return group
	}
	for _, form := range forms {
		known := false
		for _, have := range group.Forms {
			if Key(have.TL) == Key(form.TL) && have.POJ == form.POJ {
				known = true
				break
			}
		}
		if !known {
			group.Forms = append(group.Forms, form)
		}
	}
	return group
}

// cleanText cleans a definition; an unknown character drops it.
func (builder *builder) cleanText(value string) string {
	value = text.Clean(value)
	if text.HasUnknown(value) {
		builder.entries.Stats.DroppedTexts++
		return ""
	}
	return value
}

var (
	// Taigi in numeric POJ inside Embree's English: [ji7-a2-sann], *[boe5].
	embreeTaigi = regexp.MustCompile(`\*?\[([^\[\]]*)\]`)
	embreeMarks = strings.NewReplacer("<", "", ">", "", "*", "")
	spaceRuns   = regexp.MustCompile(`\s+`)
)

// embreeEnglish turns Embree's bracketed numeric POJ into Tâi-lô segments.
func embreeEnglish(value string, numeric *SyllableMap) []Segment {
	var out []Segment
	last := 0
	for _, match := range embreeTaigi.FindAllStringSubmatchIndex(value, -1) {
		if match[0] > last {
			out = append(out, Segment{Text: embreeMarks.Replace(value[last:match[0]])})
		}
		out = append(out, Segment{Text: numeric.Convert(value[match[2]:match[3]]), Taigi: true})
		last = match[1]
	}
	if last < len(value) {
		out = append(out, Segment{Text: embreeMarks.Replace(value[last:])})
	}
	// One space between words, none at the ends: the spaces around Taigi pieces stay in the plain ones.
	var kept []Segment
	for _, seg := range out {
		seg.Text = spaceRuns.ReplaceAllString(seg.Text, " ")
		if strings.TrimSpace(seg.Text) != "" {
			kept = append(kept, seg)
		}
	}
	if count := len(kept); count > 0 {
		kept[0].Text = strings.TrimLeft(kept[0].Text, " ")
		kept[count-1].Text = strings.TrimRight(kept[count-1].Text, " ")
	}
	return kept
}

// romanizedList converts Embree's POJ lists (classifiers, synonyms: "bé/*bóe") into Tâi-lô.
func romanizedList(value string, poj *SyllableMap) string {
	value = strings.ReplaceAll(text.Clean(value), "*", "")
	if value == "" || strings.ContainsAny(value, "[]") {
		return ""
	}
	var parts []string
	for _, part := range strings.Split(value, "/") {
		if part = strings.TrimSpace(part); part != "" {
			parts = append(parts, poj.Convert(part))
		}
	}
	return strings.Join(parts, ", ")
}

// writtenForm is iTaigi's own written form: hanji or 漢羅 (gín仔), without spaces or unknown characters.
func writtenForm(value string) string {
	value = text.Clean(value)
	if value == "" || text.HasUnknown(value) || strings.ContainsAny(value, " ,.;:?!()，。？！（）") {
		return ""
	}
	for _, character := range value {
		if unicode.Is(unicode.Han, character) {
			return value
		}
	}
	return ""
}

// Build reads every source and gathers the words.
// English definitions come from Maryknoll and Embree, Mandarin ones from Maryknoll, Embree and iTaigi.
func Build(sources *Sources, tags *Tags) Entries {
	poj, numeric := NewSyllableMap(), NewSyllableMap()
	for _, rows := range [][]Record{sources.Maryknoll, sources.Embree, sources.ITaigi} {
		for _, record := range rows {
			poj.Learn(record["PojUnicode"], record["KipUnicode"])
			if record["PojInput"] != "" {
				numeric.Learn(record["PojInput"], record["KipUnicode"])
			}
		}
	}

	index := NewHanjiIndex()
	for _, record := range sources.ITaigi {
		index.Add(Modern, record["KipUnicode"], record["HanLoTaibunKip"])
	}
	for _, record := range sources.Taijit {
		index.Add(Old, record["KipUnicode"], record["HanLoTaibunKip"])
	}
	for _, record := range sources.Kam {
		index.Add(Old, record["KipUnicode"], record["HanLoTaibunPoj"])
	}
	for _, pair := range sources.Keyboard {
		index.Add(Modern, pair[0], pair[1])
	}

	wordBuilder := &builder{byKey: map[string]*Group{}}
	stats := &wordBuilder.entries.Stats

	var recent []*Group // Maryknoll's last headwords, for its sentences
	for _, record := range sources.Maryknoll {
		if IsSentence(record["PojUnicode"]) {
			wordBuilder.attachSentence(record, recent)
			continue
		}
		forms := ParseSynonyms(record["PojUnicode"], record["KipUnicode"])
		if len(forms) == 0 {
			stats.SkippedRows++
			continue
		}
		mandarin := wordBuilder.cleanText(record["HoaBun"])
		hanji := index.Pick(forms[0].TL, mandarin)
		group := wordBuilder.group(forms, hanji)
		group.addRelated(Related(record["KipUnicode"]))
		// The entry shows its synonyms, because a reader who looked one up would otherwise not see it.
		for _, form := range forms[1:] {
			group.addRelated([]string{form.TL})
		}
		sense := Sense{Source: "maryknoll", Chinese: mandarin}
		if english := wordBuilder.cleanText(record["EngBun"]); english != "" {
			sense.English = []Segment{{Text: english}}
		}
		group.Senses = append(group.Senses, sense)
		stats.Headwords++
		if hanji != "" {
			stats.HeadwordsHanji++
		}
		recent = append(recent, group)
		if len(recent) > 5 {
			recent = recent[1:]
		}
	}

	for _, record := range sources.Embree {
		forms := ParseForms(record["PojUnicode"], record["KipUnicode"])
		if len(forms) == 0 {
			stats.SkippedRows++
			continue
		}
		mandarin := wordBuilder.cleanText(record["HoaBun"])
		hanji := index.Pick(forms[0].TL, mandarin)
		group := wordBuilder.group(forms, hanji)
		group.addRelated(Related(record["KipUnicode"]))
		sense := Sense{
			Source:     "embree",
			Chinese:    mandarin,
			Tags:       tags.Resolve(record["Abbreviation"]),
			Classifier: romanizedList(record["NounClassifier"], poj),
			Synonym:    romanizedList(record["Synonym"], poj),
			Confer:     romanizedList(record["Confer"], poj),
		}
		if english := wordBuilder.cleanText(record["EngBun"]); english != "" {
			sense.English = embreeEnglish(english, numeric)
		}
		group.Senses = append(group.Senses, sense)
		stats.Headwords++
		if hanji != "" {
			stats.HeadwordsHanji++
		}
	}

	for _, record := range sources.ITaigi {
		forms := ParseForms(record["PojUnicode"], record["KipUnicode"])
		mandarin := wordBuilder.cleanText(record["HoaBun"])
		if len(forms) == 0 || mandarin == "" {
			stats.SkippedRows++
			continue
		}
		group := wordBuilder.group(forms, writtenForm(record["HanLoTaibunKip"]))
		group.Senses = append(group.Senses, Sense{Source: "itaigi", Chinese: mandarin})
	}
	literary := literaryWords(sources.Taijit)
	for _, group := range wordBuilder.entries.Groups {
		group.Common = index.Modern(group.TL(), group.Hanji)
		group.Literary = group.Hanji != "" && literary[Key(group.TL())+"|"+group.Hanji] && !group.hasTag("R", "Lit")
		group.Related = group.withoutLiterary(literary)
	}
	return wordBuilder.entries
}

// attachSentence puts a Maryknoll sentence under the longest recent headword it contains, or else under the headword just before it.
// This works because the file follows the book's order.
func (builder *builder) attachSentence(record Record, recent []*Group) {
	stats := &builder.entries.Stats
	tl, pojText := builder.cleanText(record["KipUnicode"]), builder.cleanText(record["PojUnicode"])
	if tl == "" || len(recent) == 0 {
		stats.SentencesDropped++
		return
	}
	example := Example{TL: tl, POJ: pojText, English: builder.cleanText(record["EngBun"]), Chinese: builder.cleanText(record["HoaBun"])}
	sentence := Key(tl)
	// The longest headword the sentence contains wins.
	// Between equals the latest wins, as a sentence follows its word (tshuā 娶 "take a wife", then tshuā 𤆬 "lead" and its sentence).
	var best *Group
	for _, group := range recent {
		key := Key(group.TL())
		if strings.Contains(sentence, key) && (best == nil || len(key) >= len(Key(best.TL()))) {
			best = group
		}
	}
	if best != nil {
		stats.SentencesMatched++
	} else {
		best = recent[len(recent)-1]
		stats.SentencesFollowed++
	}
	best.Examples = append(best.Examples, example)
}
