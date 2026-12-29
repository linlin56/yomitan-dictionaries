package taigi

import (
	"fmt"
	"strings"

	"github.com/linlin56/yomitan-dictionaries/internal/yomitan"
)

type labels struct{ Classifier, Synonym, Confer string }

// Edition is one of the two dictionaries: definitions in English, or in Mandarin.
type Edition struct {
	ID       string // taigi-en, taigi-zh
	Title    string
	Lang     string // targetLanguage
	ScLang   string // lang of the definitions in the content
	Examples string // the folded examples' label
	Labels   labels
	Literary yomitan.Tag // the term tag of the words 台日大辭典 marks (文)
	english  bool
}

var (
	English = Edition{ID: "taigi-en", Title: "Taigi English", Lang: "en", ScLang: "en", Examples: "Examples",
		Labels:   labels{"classifier: ", "synonym: ", "see also: "},
		Literary: yomitan.Tag{Name: "literary", Category: "archaism", Notes: "literary reading, used in words of the written language"},
		english:  true}
	Mandarin = Edition{ID: "taigi-zh", Title: "Taigi 華語", Lang: "zh", ScLang: "zh-Hant-TW", Examples: "例句",
		Labels:   labels{"量詞：", "同義：", "參見："},
		Literary: yomitan.Tag{Name: "文", Category: "archaism", Notes: "文讀音"}}
)

// Editions are the dictionaries built for Taigi.
var Editions = []Edition{English, Mandarin}

func (edition Edition) has(sense Sense) bool {
	if edition.english {
		return len(sense.English) > 0
	}
	return sense.Chinese != ""
}

func (edition Edition) text(sense Sense) string {
	if !edition.english {
		return sense.Chinese
	}
	var builder strings.Builder
	for _, seg := range sense.English {
		builder.WriteString(seg.Text)
	}
	return builder.String()
}

// senses keeps the edition's definitions, each text once (Maryknoll and Embree often agree: eye / eye).
func (edition Edition) senses(group *Group) []Sense {
	var out []Sense
	index := map[string]int{}
	for _, sense := range group.Senses {
		if !edition.has(sense) {
			continue
		}
		key := strings.ToLower(strings.TrimRight(edition.text(sense), ".。 "))
		if position, ok := index[key]; ok {
			// the same text: keep the richer one (Embree's tags and classifier)
			if len(out[position].Tags) == 0 && len(sense.Tags) > 0 || out[position].Classifier == "" && sense.Classifier != "" {
				out[position] = sense
			}
			continue
		}
		index[key] = len(out)
		out = append(out, sense)
	}
	return out
}

func (edition Edition) senseNode(sense Sense) yomitan.Node {
	var content []any
	for _, tag := range sense.Tags {
		title := tag.English
		if !edition.english {
			title = tag.Chinese
		}
		content = append(content, yomitan.El("span", "tag", tag.Code).WithTitle(title))
	}
	if edition.english {
		for _, seg := range sense.English {
			if seg.Taigi {
				content = append(content, yomitan.El("span", "taigi", seg.Text).WithLang("nan-Latn"))
			} else {
				content = append(content, seg.Text)
			}
		}
	} else {
		content = append(content, sense.Chinese)
	}
	for _, note := range []struct{ label, value string }{
		{edition.Labels.Classifier, sense.Classifier}, {edition.Labels.Synonym, sense.Synonym}, {edition.Labels.Confer, sense.Confer},
	} {
		if note.value != "" {
			separator := "; "
			if !edition.english {
				separator = "；"
			}
			content = append(content, yomitan.El("span", "note", separator+note.label,
				yomitan.El("span", "taigi", note.value).WithLang("nan-Latn")))
		}
	}
	return yomitan.El("li", "sense", content...)
}

func (edition Edition) glossary(group *Group, senses []Sense) []yomitan.StructuredContent {
	forms := []any{}
	if group.Hanji != "" {
		forms = append(forms, yomitan.El("span", "hanji", group.Hanji).WithLang("nan-Hant"))
	}
	forms = append(forms, yomitan.El("span", "romanization", group.TL()).WithLang("nan-Latn"))
	if poj := group.POJ(); poj != "" && poj != group.TL() {
		forms = append(forms, yomitan.El("span", "poj", "POJ "+poj).WithLang("nan-Latn"))
	}
	if len(group.Related) > 0 {
		forms = append(forms, yomitan.El("span", "related", "("+strings.Join(group.Related, ", ")+")").WithLang("nan-Latn"))
	}
	items := make([]any, len(senses))
	for position, sense := range senses {
		items[position] = edition.senseNode(sense)
	}
	parts := []any{
		yomitan.El("div", "forms", forms...),
		yomitan.El("ol", "senses", items...).WithData("count", fmt.Sprint(len(senses))),
	}
	if len(group.Examples) > 0 {
		examples := []any{yomitan.El("summary", "", edition.Examples)}
		for _, example := range group.Examples {
			translation := example.English
			if !edition.english {
				translation = example.Chinese
			}
			lines := []any{yomitan.El("span", "", example.TL).WithLang("nan-Latn")}
			if translation != "" {
				lines = append(lines, yomitan.El("span", "example-translation", translation).WithLang(edition.ScLang))
			}
			examples = append(examples, yomitan.El("div", "example", lines...))
		}
		parts = append(parts, yomitan.El("details", "examples", examples...).Closed())
	}
	return []yomitan.StructuredContent{{
		Type:    "structured-content",
		Content: yomitan.El("div", "entry", parts...).WithLang(edition.ScLang),
	}}
}

// lookupKeys are the other spellings a word is found by: variants, POJ, and all of them without tones.
// Those without tones are also found with nn for ⁿ, and without hyphens.
func lookupKeys(group *Group) []string {
	seen := map[string]bool{group.TL(): true, group.Hanji: true}
	var keys []string
	add := func(key string) {
		if key != "" && !seen[key] {
			seen[key] = true
			keys = append(keys, key)
		}
	}
	for _, form := range group.Forms {
		add(form.TL)
		add(form.POJ)
	}
	for _, form := range group.Forms {
		for _, spelling := range []string{form.TL, form.POJ} {
			toneless := Toneless(spelling)
			add(toneless)
			add(PlainNasal(toneless))
			add(Joined(PlainNasal(toneless)))
		}
	}
	return keys
}

// Terms are the edition's rows: the Tâi-lô, the hanji (read in Tâi-lô), then the other spellings.
// They all share one sequence so that Yomitan shows them as one entry.
func (edition Edition) Terms(entries Entries) []yomitan.Term {
	var terms []yomitan.Term
	sequence := 0
	for _, group := range entries.Groups {
		senses := edition.senses(group)
		if len(senses) == 0 {
			continue
		}
		sequence++
		gloss := edition.glossary(group, senses)
		// Yomitan shows the higher scores first: 我 is guá before ngóo, suí 媠 before 水.
		term := func(expression, reading string) yomitan.Term {
			term := yomitan.Term{Expression: expression, Reading: reading, Glossary: gloss, Sequence: sequence, Score: group.Common}
			if group.Literary {
				term.TermTags = edition.Literary.Name
			}
			return term
		}
		terms = append(terms, term(group.TL(), ""))
		if group.Hanji != "" {
			terms = append(terms, term(group.Hanji, group.TL()))
		}
		for _, key := range lookupKeys(group) {
			terms = append(terms, term(key, ""))
		}
	}
	return terms
}
