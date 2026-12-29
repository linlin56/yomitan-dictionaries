package text

import "testing"

func TestClean(test *testing.T) {
	cases := map[string]string{
		"a\u3000\u3000b":        "a b",
		"\uff21\uff22\uff11":    "AB1",
		"\u201chi\u201d":        "\"hi\"",
		"it\u2019s":             "it's",
		"a\u2014b":              "a-b",
		"wait\u2026":            "wait...",
		"\ufeffzero\u200bwidth": "zerowidth",
		"  spaced   out ":       "spaced out",
		"你好\uff0c世界。":           "你好\uff0c世界。",
		"a\u0301":               "\u00e1",
		"無\ue35c款":              "無𫝛款",
		"癩\uf5e7":               "癩𰣻",
		"癩\U000ff5e7":           "癩𰣻",
		"\ue703":                "𫞼",
		"\uf5ea芳水":              "𫝺芳水",
		"\uf5ef球":               "𫟂球",
		"\uec72":                "\uec72",
	}
	for input, want := range cases {
		if got := Clean(input); got != want {
			test.Errorf("Clean(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestIsHan(test *testing.T) {
	cases := map[string]bool{"目睭": true, "𤆬": true, "a目": false, "〇": false, "人々": false, "": false}
	for input, want := range cases {
		if got := IsHan(input); got != want {
			test.Errorf("IsHan(%q) = %v, want %v", input, got, want)
		}
	}
}

func TestHasUnknown(test *testing.T) {
	cases := map[string]bool{"ok": false, "a\ufffdb": true, "\u25a1": true, "\ue000": true, "目": false}
	for input, want := range cases {
		if got := HasUnknown(input); got != want {
			test.Errorf("HasUnknown(%q) = %v, want %v", input, got, want)
		}
	}
}
