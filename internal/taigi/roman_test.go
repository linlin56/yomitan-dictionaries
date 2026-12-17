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
