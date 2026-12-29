package yomitan

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

func sample(terms int) Dictionary {
	dictionary := Dictionary{Index: Index{Title: "Test", Revision: Revision(time.Date(2026, 12, 17, 9, 5, 0, 0, time.UTC))}}
	for number := 0; number < terms; number++ {
		dictionary.Terms = append(dictionary.Terms, Term{
			Expression: fmt.Sprintf("word%d", number),
			Sequence:   number,
			Glossary:   []StructuredContent{{Type: "structured-content", Content: El("div", "entry", "text")}},
		})
	}
	return dictionary
}

func TestRevision(test *testing.T) {
	if got := sample(0).Index.Revision; got != "2026.12.17.0905" {
		test.Errorf("Revision = %q", got)
	}
}

func TestTermRow(test *testing.T) {
	data, err := json.Marshal(Term{Expression: "目睭", Reading: "ba̍k-tsiu", Sequence: 7, Glossary: []StructuredContent{}})
	if err != nil {
		test.Fatal(err)
	}
	var row []any
	if err := json.Unmarshal(data, &row); err != nil {
		test.Fatal(err)
	}
	if len(row) != 8 || row[0] != "目睭" || row[1] != "ba̍k-tsiu" || row[6] != float64(7) {
		test.Errorf("row = %s", data)
	}
}

func TestZipIsReproducible(test *testing.T) {
	dictionary := sample(BankSize + 1)
	first, err := dictionary.Zip()
	if err != nil {
		test.Fatal(err)
	}
	second, err := dictionary.Zip()
	if err != nil {
		test.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		test.Fatal("two builds of the same dictionary differ")
	}
	archive, err := zip.NewReader(bytes.NewReader(first), int64(len(first)))
	if err != nil {
		test.Fatal(err)
	}
	var names []string
	for _, file := range archive.File {
		names = append(names, file.Name)
	}
	want := "index.json styles.css term_bank_1.json term_bank_2.json"
	if got := strings.Join(names, " "); got != want {
		test.Errorf("files = %s, want %s", got, want)
	}
}

func TestTagBank(test *testing.T) {
	dictionary := sample(1)
	files, err := dictionary.Files()
	if err != nil {
		test.Fatal(err)
	}
	if _, ok := files["tag_bank_1.json"]; ok {
		test.Error("tag bank without tags")
	}
	dictionary.Tags = []Tag{{Name: "literary", Category: "archaism", Notes: "literary reading"}}
	files, err = dictionary.Files()
	if err != nil {
		test.Fatal(err)
	}
	if got := string(files["tag_bank_1.json"]); got != `[["literary","archaism",0,"literary reading",0]]` {
		test.Errorf("tag bank = %s", got)
	}
}

func TestIndexJSON(test *testing.T) {
	data, err := sample(1).IndexJSON()
	if err != nil {
		test.Fatal(err)
	}
	var index map[string]any
	if err := json.Unmarshal(data, &index); err != nil {
		test.Fatal(err)
	}
	if index["format"] != float64(3) || index["sequenced"] != true || index["isUpdatable"] != true {
		test.Errorf("index = %s", data)
	}
}

func TestValidate(test *testing.T) {
	if problems := Validate(sample(3)); len(problems) != 0 {
		test.Errorf("valid dictionary: %v", problems)
	}
	dictionary := sample(3)
	dictionary.Terms[0].Expression = "bé "
	dictionary.Terms[1].Expression = ""
	dictionary.Terms[2].Glossary = nil
	dictionary.Index.Revision = ""
	if problems := Validate(dictionary); len(problems) != 4 {
		test.Errorf("got %d problems: %v", len(problems), problems)
	}
	if problems := Validate(Dictionary{Index: sample(0).Index}); len(problems) != 1 {
		test.Errorf("empty dictionary: %v", problems)
	}
}

// A word whose rows span banks 9 and 10 must keep its first expression as label.
func TestReadBuiltOrdersBanks(test *testing.T) {
	dictionary := sample(9*BankSize + 1)
	last := len(dictionary.Terms) - 1
	dictionary.Terms[last].Sequence = dictionary.Terms[last-1].Sequence
	data, err := dictionary.Zip()
	if err != nil {
		test.Fatal(err)
	}
	built, err := ReadBuilt(data)
	if err != nil {
		test.Fatal(err)
	}
	if !built.Words[dictionary.Terms[last-1].Expression] || built.Words[dictionary.Terms[last].Expression] {
		test.Errorf("the word is not labelled %q", dictionary.Terms[last-1].Expression)
	}
}

func TestReadBuilt(test *testing.T) {
	dictionary := sample(0)
	gloss := []StructuredContent{{Type: "structured-content", Content: El("div", "entry", "eye")}}
	dictionary.Terms = []Term{
		{Expression: "ba̍k-tsiu", Sequence: 1, Glossary: gloss},
		{Expression: "目睭", Reading: "ba̍k-tsiu", Sequence: 1, Glossary: gloss},
		{Expression: "bak-tsiu", Sequence: 1, Glossary: gloss},
		{Expression: "gán", Sequence: 2, Glossary: gloss},
	}
	firstZip, err := dictionary.Zip()
	if err != nil {
		test.Fatal(err)
	}
	first, err := ReadBuilt(firstZip)
	if err != nil {
		test.Fatal(err)
	}
	if !first.Words["ba̍k-tsiu 目睭"] || !first.Words["gán"] || len(first.Words) != 2 {
		test.Errorf("words = %v", first.Words)
	}
	// Another revision of the same content must keep the same content hash.
	dictionary.Index.Revision = "2027.01.01.0000"
	secondZip, err := dictionary.Zip()
	if err != nil {
		test.Fatal(err)
	}
	second, err := ReadBuilt(secondZip)
	if err != nil {
		test.Fatal(err)
	}
	if second.Content != first.Content {
		test.Error("the revision changed the content hash")
	}
	dictionary.Terms = dictionary.Terms[:3]
	thirdZip, err := dictionary.Zip()
	if err != nil {
		test.Fatal(err)
	}
	third, err := ReadBuilt(thirdZip)
	if err != nil {
		test.Fatal(err)
	}
	if third.Content == first.Content {
		test.Error("a removed word left the content hash unchanged")
	}
	if got := Difference(first.Words, third.Words); len(got) != 1 || got[0] != "gán" {
		test.Errorf("Difference = %v", got)
	}
}
