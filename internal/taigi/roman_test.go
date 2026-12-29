package taigi

import (
	"reflect"
	"testing"
)

func TestKey(test *testing.T) {
	cases := map[string]string{
		"Ba̍k-Tsiu":       "ba̍k-tsiu",
		"tē-hā  thih-lōo": "tē-hā-thih-lōo",
		" -a-bú- ":        "a-bú",
		"phuì tshuì-nuā":  "phuì-tshuì-nuā",
	}
	for in, want := range cases {
		if got := Key(in); got != want {
			test.Errorf("Key(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestToneless(test *testing.T) {
	cases := map[string]string{"ba̍k-tsiu": "bak-tsiu", "o͘": "o", "suí": "sui", "pháinn": "phainn", "m̄": "m"}
	for in, want := range cases {
		if got := Toneless(in); got != want {
			test.Errorf("Toneless(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPlainNasal(test *testing.T) {
	cases := map[string]string{"thih-chhiuⁿ": "thih-chhiunn", "tng-khi": "tng-khi"}
	for in, want := range cases {
		if got := PlainNasal(in); got != want {
			test.Errorf("PlainNasal(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestJoined(test *testing.T) {
	cases := map[string]string{"tng-khi": "tngkhi", "te-ha thih-loo": "tehathihloo", "tsiah-pa--bue": "tsiahpabue", "sui": "sui"}
	for in, want := range cases {
		if got := Joined(in); got != want {
			test.Errorf("Joined(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParseFormsCompletesVariants(test *testing.T) {
	cases := []struct {
		name, poj, tl string
		want          []Form
	}{
		{"last syllable", "hū-lú-cheh/choeh", "hū-lú-tseh/tsueh",
			[]Form{{TL: "hū-lú-tseh", POJ: "hū-lú-cheh"}, {TL: "hū-lú-tsueh", POJ: "hū-lú-choeh"}}},
		{"several variants", "lê-lê-háu/kiò/tân", "lê-lê-háu/kiò/tân",
			[]Form{{TL: "lê-lê-háu", POJ: "lê-lê-háu"}, {TL: "lê-lê-kiò", POJ: "lê-lê-kiò"}, {TL: "lê-lê-tân", POJ: "lê-lê-tân"}}},
		{"neutral tone", "", "tsia̍h-pá--buē/bē", []Form{{TL: "tsia̍h-pá--buē"}, {TL: "tsia̍h-pá--bē"}}},
		{"trailing hyphen", "", "tiān-la̍t-/li̍k", []Form{{TL: "tiān-la̍t-"}, {TL: "tiān-li̍k"}}},
		{"longer variant", "", "ām/ām-á-kún", []Form{{TL: "ām"}, {TL: "ām-á-kún"}}},
		{"spaces", "", "tāi sòo-kì/kù", []Form{{TL: "tāi sòo-kì"}, {TL: "kù"}}},
	}
	for _, testCase := range cases {
		if got := ParseForms(testCase.poj, testCase.tl); !reflect.DeepEqual(got, testCase.want) {
			test.Errorf("%s: got %v, want %v", testCase.name, got, testCase.want)
		}
	}
}

func TestParseForms(test *testing.T) {
	got := ParseForms("a-bú/a-bó", "a-bú/a-bó")
	want := []Form{{TL: "a-bú", POJ: "a-bú"}, {TL: "a-bó", POJ: "a-bó"}}
	if !reflect.DeepEqual(got, want) {
		test.Errorf("variants: got %v, want %v", got, want)
	}
	// Parenthesized words are related words, never forms.
	got = ParseForms("gán (ba̍k-chiu)", "gán (ba̍k-tsiu)")
	want = []Form{{TL: "gán", POJ: "gán"}}
	if !reflect.DeepEqual(got, want) {
		test.Errorf("parentheses: got %v, want %v", got, want)
	}
	// Pattern entries give no form.
	for _, pattern := range []string{"tû + N + í-gōa", "bô...bô...", "bô…bô…"} {
		if got := ParseForms(pattern, pattern); len(got) != 0 {
			test.Errorf("pattern %q gave %v", pattern, got)
		}
	}
	// A POJ column that can't be read is dropped, the Tâi-lô form stays.
	got = ParseForms("chhiu+", "tshiu")
	want = []Form{{TL: "tshiu"}}
	if !reflect.DeepEqual(got, want) {
		test.Errorf("bad POJ: got %v, want %v", got, want)
	}
}

func TestParseSynonyms(test *testing.T) {
	cases := []struct {
		name, poj, tl string
		want          []Form
	}{
		{"synonyms", "bó-kok, chó͘-kok", "bó-kok, tsóo-kok", []Form{{TL: "bó-kok", POJ: "bó-kok"}, {TL: "tsóo-kok", POJ: "chó͘-kok"}}},
		{"a shorter synonym is a whole word", "chhin-chhiú-pit, chhin-pit", "tshin-tshiú-pit, tshin-pit",
			[]Form{{TL: "tshin-tshiú-pit", POJ: "chhin-chhiú-pit"}, {TL: "tshin-pit", POJ: "chhin-pit"}}},
		{"parenthesized comma", "kà, kè (mere commonly, ká)", "kà, kè (mere commonly, ká)",
			[]Form{{TL: "kà", POJ: "kà"}, {TL: "kè", POJ: "kè"}}},
		{"no comma", "gô", "gô", []Form{{TL: "gô", POJ: "gô"}}},
		{"proverb", "chhùi pá, ba̍k m̄ pá", "tshuì pá, ba̍k m̄ pá", nil},
		{"list", "chhâ, bí, iû, iâm", "tshâ, bí, iû, iâm", nil},
	}
	for _, testCase := range cases {
		if got := ParseSynonyms(testCase.poj, testCase.tl); !reflect.DeepEqual(got, testCase.want) {
			test.Errorf("%s: got %v, want %v", testCase.name, got, testCase.want)
		}
	}
}

func TestRelated(test *testing.T) {
	if got := Related("gán (ba̍k-tsiu)"); !reflect.DeepEqual(got, []string{"ba̍k-tsiu"}) {
		test.Errorf("Related = %v", got)
	}
	if got := Related("gán"); len(got) != 0 {
		test.Errorf("Related without parentheses = %v", got)
	}
}

func TestIsSentence(test *testing.T) {
	cases := map[string]bool{"Lí hó.": true, "Lí hó bô?": true, "lí hó": false, "Āi-iō!": true}
	for in, want := range cases {
		if got := IsSentence(in); got != want {
			test.Errorf("IsSentence(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestSyllableMap(test *testing.T) {
	syllableMap := NewSyllableMap()
	syllableMap.Learn("ji7-a2-sann", "jī-á-sann")
	syllableMap.Learn("ji7", "jī")
	syllableMap.Learn("ji7", "lī") // outvoted
	syllableMap.Learn("a2 b", "á") // different syllable counts: ignored
	cases := map[string]string{
		"ji7-a2":        "jī-á",
		"Ji7 a2-sann":   "Jī á-sann",
		"ji7-xyz":       "jī-xyz",
		"[ji7-a2-sann]": "[jī-á-sann]",
	}
	for in, want := range cases {
		if got := syllableMap.Convert(in); got != want {
			test.Errorf("Convert(%q) = %q, want %q", in, got, want)
		}
	}
}
