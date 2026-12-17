package taigi

import "testing"

func TestLiteraryWords(test *testing.T) {
	words := literaryWords([]Record{
		{"KipUnicode": "ngóo", "HanLoTaibunKip": "我", "KaisoehHanLoKip": "(文)"},
		{"KipUnicode": "ai-thòng/ai-thong", "HanLoTaibunKip": "哀痛", "KaisoehHanLoKip": "(文) 悲傷。"},
		{"KipUnicode": "ai", "HanLoTaibunKip": "哀", "KaisoehHanLoKip": "(1)姓。\n(2)(文)\n(3)悲憫哀哭。"},
		{"KipUnicode": "guá", "HanLoTaibunKip": "我", "KaisoehHanLoKip": "第一人稱。"},
	})
	for key, want := range map[string]bool{
		"ngóo|我": true, "ai-thòng|哀痛": false, "ai-thong|哀痛": false, "ai|哀": false, "guá|我": false,
	} {
		if words[key] != want {
			test.Errorf("%s: got %v, want %v", key, words[key], want)
		}
	}
}

func TestHasTag(test *testing.T) {
	group := &Group{Senses: []Sense{{}, {Tags: []Tag{{Code: "R"}}}}}
	if !group.hasTag("R", "Lit") || group.hasTag("Lit") {
		test.Error("hasTag")
	}
}

func TestWithoutLiterary(test *testing.T) {
	literary := map[string]bool{"ngóo|我": true}
	group := &Group{Hanji: "我", Related: []string{"ngóo", "gún"}}
	if got := group.withoutLiterary(literary); len(got) != 1 || got[0] != "gún" {
		test.Errorf("got %v", got)
	}
	group = &Group{Related: []string{"ngóo"}}
	if got := group.withoutLiterary(literary); len(got) != 1 {
		test.Errorf("without hanji: got %v", got)
	}
}
