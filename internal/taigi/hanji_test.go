package taigi

import "testing"

// readingsOf teaches the index that a character is read so in many modern words.
func readingsOf(index *HanjiIndex, tl, hanji string, times int) {
	for time := 0; time < times; time++ {
		index.Add(Modern, tl, hanji)
	}
}

func TestChooseSingleCandidate(test *testing.T) {
	index := NewHanjiIndex()
	index.Add(Old, "ba̍k-tsiu", "目睭")
	if hanji, ok := index.Choose("Ba̍k-tsiu", "眼睛"); !ok || hanji != "目睭" {
		test.Errorf("got %q %v", hanji, ok)
	}
	if _, ok := index.Choose("gán", "眼"); ok {
		test.Error("unknown word got a hanji")
	}
}

func TestAddSkipsBadPairs(test *testing.T) {
	index := NewHanjiIndex()
	index.Add(Modern, "kù", "大數據")  // one syllable, three characters
	index.Add(Modern, "tsuí", "水a") // not only Han
	index.Add(Modern, "ê", "")
	if len(index.byKey) != 0 {
		test.Errorf("bad pairs recorded: %v", index.byKey)
	}
}

func TestChooseMeaningFromMandarin(test *testing.T) {
	index := NewHanjiIndex()
	index.Add(Old, "tshuā", "娶")
	index.Add(Modern, "tshuā", "𤆬")
	if hanji, _ := index.Choose("tshuā", "娶"); hanji != "娶" {
		test.Errorf("take a wife: got %q", hanji)
	}
	if hanji, _ := index.Choose("tshuā", "帶，領"); hanji != "𤆬" {
		test.Errorf("lead: got %q", hanji)
	}
}

func TestChooseRulesOutBorrowedMandarinCharacter(test *testing.T) {
	index := NewHanjiIndex()
	readingsOf(index, "bí-kok", "美國", 20)
	index.Add(Modern, "suí", "媠")
	index.Add(Old, "suí", "美")
	index.Add(Old, "suí", "水")
	// 美 shares the translation but is always bí in modern words; the modern sources settle 媠 against 水.
	if hanji, ok := index.Choose("suí", "美"); !ok || hanji != "媠" {
		test.Errorf("got %q %v", hanji, ok)
	}
}

func TestChooseKeepsRuledOutCandidatesAsRivals(test *testing.T) {
	index := NewHanjiIndex()
	readingsOf(index, "lú", "乳", 20)
	readingsOf(index, "lîng", "鈴", 20)
	index.Add(Old, "lin", "乳")
	index.Add(Old, "lin", "鈴")
	index.Add(Old, "lin", "鼟")
	if hanji, ok := index.Choose("lin", "奶"); ok {
		test.Errorf("got %q from a three-way tie", hanji)
	}
}

func TestChooseNeedsAClearWinner(test *testing.T) {
	index := NewHanjiIndex()
	index.Add(Old, "phuì", "唾")
	index.Add(Old, "phuì", "屁")
	if hanji, ok := index.Choose("phuì", "吐"); ok {
		test.Errorf("tie gave %q", hanji)
	}
	index.Add(Old, "phuì", "屁")
	index.Add(Old, "phuì", "屁")
	if hanji, _ := index.Choose("phuì", "吐"); hanji != "屁" {
		test.Errorf("3 to 1 gave %q", hanji)
	}
}

func TestLiteraryReadingsStayPossible(test *testing.T) {
	index := NewHanjiIndex()
	readingsOf(index, "kîng", "窮", 20)
	index.Add(Old, "bû-kiông bû-tsīn", "無窮無盡")
	if hanji, _ := index.Choose("bû-kiông bû-tsīn", ""); hanji != "無窮無盡" {
		test.Errorf("got %q", hanji)
	}
}

func TestCompose(test *testing.T) {
	index := NewHanjiIndex()
	index.Add(Modern, "tē-hā", "地下")
	index.Add(Modern, "thih-lōo", "鐵路")
	if hanji := index.Pick("tē-hā thih-lōo", ""); hanji != "地下鐵路" {
		test.Errorf("got %q", hanji)
	}
	index.Add(Old, "thih-lōo", "鉄路")
	if hanji, ok := index.Compose("tē-hā thih-lōo"); ok {
		test.Errorf("ambiguous word composed into %q", hanji)
	}
	if _, ok := index.Compose("tē-hā, thih-lōo"); ok {
		test.Error("list composed")
	}
}

func TestModern(test *testing.T) {
	index := NewHanjiIndex()
	index.Add(Modern, "guá", "我")
	index.Add(Modern, "guá", "我")
	index.Add(Old, "ngóo", "我")
	index.Add(Modern, "guá-ê", "我的")
	index.Add(Modern, "tsū-ngóo", "自我")
	// guá: 2 words + read guá in 3 words (我 twice, 我的); ngóo: read so in 自我 only
	if got := index.Modern("guá", "我"); got != 5 {
		test.Errorf("guá 我 = %d", got)
	}
	if got := index.Modern("ngóo", "我"); got != 1 {
		test.Errorf("ngóo 我 = %d", got)
	}
	if got := index.Modern("guá-ê", "我的"); got != 1 {
		test.Errorf("guá-ê 我的 = %d", got)
	}
}

func TestPickLeavesOutWrongHanji(test *testing.T) {
	index := NewHanjiIndex()
	index.Add(Old, "huán-sí", "反死")
	index.Add(Old, "huán-siông", "反常")
	if got := index.Pick("Huán-sí", "變相"); got != "" {
		test.Errorf("huán-sí: got %q, want no hanji", got)
	}
	// Another word with a single candidate keeps its hanji.
	if got := index.Pick("huán-siông", "變相"); got != "反常" {
		test.Errorf("huán-siông: got %q, want 反常", got)
	}
}
