package taigi

import (
	"reflect"
	"testing"

	"github.com/linlin56/yomitan-dictionaries/internal/yomitan"
)

func TestLookupKeys(test *testing.T) {
	group := &Group{Forms: []Form{{TL: "thih-tshiûnn", POJ: "thih-chhiûⁿ"}}, Hanji: "鐵牆"}
	want := []string{"thih-chhiûⁿ", "thih-tshiunn", "thihtshiunn", "thih-chhiuⁿ", "thih-chhiunn", "thihchhiunn"}
	if got := lookupKeys(group); !reflect.DeepEqual(got, want) {
		test.Errorf("got %v, want %v", got, want)
	}
	// A word of one syllable without tone mark needs no other key.
	if got := lookupKeys(&Group{Forms: []Form{{TL: "in", POJ: "in"}}}); len(got) != 0 {
		test.Errorf("one syllable: got %v", got)
	}
}

// The definitions keep POJ's own ⁿ, as nn is only for the lookup.
func TestGlossaryKeepsNasal(test *testing.T) {
	group := &Group{Forms: []Form{{TL: "thinn", POJ: "thiⁿ"}}}
	want := yomitan.El("span", "poj", "POJ thiⁿ").WithLang("nan-Latn")
	forms := English.glossary(group, nil)[0].Content.Content.([]any)[0].(yomitan.Node).Content.([]any)
	if got := forms[len(forms)-1]; !reflect.DeepEqual(got, want) {
		test.Errorf("got %v, want %v", got, want)
	}
}
