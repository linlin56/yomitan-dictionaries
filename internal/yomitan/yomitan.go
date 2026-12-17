// Package yomitan writes Yomitan dictionaries in format 3, with structured content, term banks and a reproducible zip.
package yomitan

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

// The styles are packed in every zip, as in caocaochan's dictionaries, which follow username-011's format.
//
//go:embed styles.css
var styles []byte

// BankSize is the number of rows in each term_bank_N.json.
const BankSize = 10_000

// Node is a structured-content element, and its Data["content"] is the `data-content` name that styles.css uses.
type Node struct {
	Tag     string            `json:"tag"`
	Content any               `json:"content,omitempty"`
	Data    map[string]string `json:"data,omitempty"`
	Lang    string            `json:"lang,omitempty"`
	Title   string            `json:"title,omitempty"`
	Open    *bool             `json:"open,omitempty"`
}

// El builds an element whose kind becomes its data-content.
func El(tag, kind string, content ...any) Node {
	node := Node{Tag: tag}
	if kind != "" {
		node.Data = map[string]string{"content": kind}
	}
	switch len(content) {
	case 0:
	case 1:
		node.Content = content[0]
	default:
		node.Content = content
	}
	return node
}

// WithLang sets the element's language.
func (node Node) WithLang(lang string) Node { node.Lang = lang; return node }

// WithTitle sets the text shown on hover.
func (node Node) WithTitle(title string) Node { node.Title = title; return node }

// WithData adds a data value, which Yomitan renders as data-sc-<key>.
func (node Node) WithData(key, value string) Node {
	data := map[string]string{}
	for name, existing := range node.Data {
		data[name] = existing
	}
	data[key] = value
	node.Data = data
	return node
}

// Closed makes a details element start folded.
func (node Node) Closed() Node { open := false; node.Open = &open; return node }

// StructuredContent is one glossary item.
type StructuredContent struct {
	Type    string `json:"type"`
	Content Node   `json:"content"`
}

// Term is a term bank row, written as [expression, reading, definition tags, rules, score, glossary, sequence, term tags].
type Term struct {
	Expression string
	Reading    string
	Glossary   []StructuredContent
	Sequence   int
	Score      int
	DefTags    string
	TermTags   string
}

func (term Term) MarshalJSON() ([]byte, error) {
	return json.Marshal([]any{term.Expression, term.Reading, term.DefTags, "", term.Score, term.Glossary, term.Sequence, term.TermTags})
}

// Tag is a tag bank row, written as [name, category, order, notes, score], that term tags refer to by name.
type Tag struct {
	Name     string
	Category string
	Order    int
	Notes    string
	Score    int
}

func (tag Tag) MarshalJSON() ([]byte, error) {
	return json.Marshal([]any{tag.Name, tag.Category, tag.Order, tag.Notes, tag.Score})
}

// Index is the content of index.json.
type Index struct {
	Title          string `json:"title"`
	Revision       string `json:"revision"`
	Format         int    `json:"format"`
	Sequenced      bool   `json:"sequenced"`
	SourceLanguage string `json:"sourceLanguage"`
	TargetLanguage string `json:"targetLanguage"`
	Author         string `json:"author"`
	Description    string `json:"description"`
	Attribution    string `json:"attribution"`
	URL            string `json:"url"`
	IsUpdatable    bool   `json:"isUpdatable"`
	IndexURL       string `json:"indexUrl"`
	DownloadURL    string `json:"downloadUrl"`
}

// Revision writes a build time that Yomitan's updater sorts correctly, both as text and as dotted numbers.
func Revision(moment time.Time) string {
	return moment.UTC().Format("2006.01.02.1504")
}

// Dictionary is everything that goes in one zip.
type Dictionary struct {
	Index Index
	Terms []Term
	Tags  []Tag
}

func compact(value any) ([]byte, error) {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buffer.Bytes(), "\n"), nil
}

// IndexJSON is index.json as written in the zip and next to it, where Yomitan's updater reads it.
func (dictionary Dictionary) IndexJSON() ([]byte, error) {
	dictionary.Index.Format = 3
	dictionary.Index.Sequenced = true
	dictionary.Index.IsUpdatable = true
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(dictionary.Index); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

// Files gives the zip's files by name.
func (dictionary Dictionary) Files() (map[string][]byte, error) {
	files := map[string][]byte{"styles.css": styles}
	index, err := dictionary.IndexJSON()
	if err != nil {
		return nil, err
	}
	files["index.json"] = index
	if len(dictionary.Tags) > 0 {
		bank, err := compact(dictionary.Tags)
		if err != nil {
			return nil, err
		}
		files["tag_bank_1.json"] = bank
	}
	for number, start := 1, 0; start < len(dictionary.Terms); number, start = number+1, start+BankSize {
		end := min(start+BankSize, len(dictionary.Terms))
		bank, err := compact(dictionary.Terms[start:end])
		if err != nil {
			return nil, err
		}
		files[fmt.Sprintf("term_bank_%d.json", number)] = bank
	}
	return files, nil
}

// Zip gives the same bytes for the same dictionary, thanks to fixed timestamps and sorted names.
func (dictionary Dictionary) Zip() ([]byte, error) {
	files, err := dictionary.Files()
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	var buffer bytes.Buffer
	archive := zip.NewWriter(&buffer)
	for _, name := range names {
		header := &zip.FileHeader{Name: name, Method: zip.Deflate, Modified: time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)}
		header.SetMode(0o644)
		writer, err := archive.CreateHeader(header)
		if err != nil {
			return nil, err
		}
		if _, err := writer.Write(files[name]); err != nil {
			return nil, err
		}
	}
	if err := archive.Close(); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

// Validate lists the structural problems found before publishing.
func Validate(dictionary Dictionary) []string {
	var problems []string
	if len(dictionary.Terms) == 0 {
		problems = append(problems, "no terms")
	}
	for _, term := range dictionary.Terms {
		switch {
		case strings.TrimSpace(term.Expression) == "":
			problems = append(problems, fmt.Sprintf("empty expression (sequence %d)", term.Sequence))
		case term.Expression != strings.TrimSpace(term.Expression):
			problems = append(problems, fmt.Sprintf("expression with outer spaces: %q (reading %q)", term.Expression, term.Reading))
		case len(term.Glossary) == 0:
			problems = append(problems, fmt.Sprintf("empty glossary: %s", term.Expression))
		}
	}
	if dictionary.Index.Title == "" || dictionary.Index.Revision == "" {
		problems = append(problems, "index without title or revision")
	}
	return problems
}
