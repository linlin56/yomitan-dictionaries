package taigi

import (
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// Tag is one of Embree's grammar or domain labels (N, SV, Med…), with its meaning for the hover text.
type Tag struct {
	Code    string
	English string
	Chinese string
}

// Tags resolves Embree's abbreviations from data/embree_abbreviations.tsv.
type Tags struct {
	exact map[string]Tag
	lower map[string]Tag
}

// Compound codes Embree builds from a known one: Vph (verb phrase), Nsf (noun suffix), Npf (noun prefix).
var compoundSuffixes = []struct{ suffix, english, chinese string }{
	{"ph", "phrase", "詞組"},
	{"sf", "suffix", "後綴"},
	{"pf", "prefix", "前綴"},
}

var codeSeparators = regexp.MustCompile(`[/\s]+`)

// LoadTags reads Embree's abbreviations.
func LoadTags(path string) (tags *Tags, err error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	loaded := &Tags{exact: map[string]Tag{}, lower: map[string]Tag{}}
	for _, row := range rows[1:] {
		if len(row) < 4 {
			continue
		}
		english := strings.TrimSpace(row[1])
		if note := strings.TrimSpace(row[2]); note != "" {
			english += " (" + note + ")"
		}
		tag := Tag{Code: row[0], English: english, Chinese: strings.TrimSpace(row[3])}
		loaded.exact[row[0]] = tag
		if _, ok := loaded.lower[strings.ToLower(row[0])]; !ok {
			loaded.lower[strings.ToLower(row[0])] = tag
		}
	}
	return loaded, nil
}

func (tags *Tags) resolveOne(code string) (Tag, bool) {
	if tag, ok := tags.exact[code]; ok {
		return tag, true
	}
	if tag, ok := tags.lower[strings.ToLower(code)]; ok {
		return Tag{Code: tag.Code, English: tag.English, Chinese: tag.Chinese}, true
	}
	for _, suffix := range compoundSuffixes {
		if base, ok := strings.CutSuffix(code, suffix.suffix); ok && base != "" {
			if tag, ok := tags.resolveOne(base); ok {
				return Tag{Code: code, English: tag.English + " " + suffix.english, Chinese: tag.Chinese + suffix.chinese}, true
			}
		}
	}
	return Tag{}, false
}

// Resolve reads an Abbreviation cell ("N/Med", "Smod/Pmod", "Nu+M"); codes it can't explain are left out.
func (tags *Tags) Resolve(cell string) []Tag {
	var result []Tag
	seen := map[string]bool{}
	for _, code := range codeSeparators.Split(strings.TrimSpace(cell), -1) {
		if code == "" {
			continue
		}
		var tag Tag
		ok := true
		if strings.Contains(code, "+") {
			var english, chinese []string
			for _, part := range strings.Split(code, "+") {
				resolved, found := tags.resolveOne(part)
				if !found {
					ok = false
					break
				}
				english = append(english, resolved.English)
				chinese = append(chinese, resolved.Chinese)
			}
			tag = Tag{Code: code, English: strings.Join(english, " + "), Chinese: strings.Join(chinese, "+")}
		} else {
			tag, ok = tags.resolveOne(code)
		}
		if ok && !seen[tag.Code] {
			seen[tag.Code] = true
			result = append(result, tag)
		}
	}
	return result
}
