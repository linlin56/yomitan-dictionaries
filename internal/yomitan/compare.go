package yomitan

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
)

// Built is what a release needs to know of a built dictionary zip.
type Built struct {
	Index Index
	// Content hashes every file but index.json, so two builds of the same data share it whatever their revision.
	Content string
	// Words holds one label per sequence, made of its first expression and the expressions read as it ("ba̍k-tsiu 目睭").
	Words map[string]bool
}

// readFiles gives the zip's files by name.
func readFiles(data []byte) (map[string][]byte, error) {
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	files := map[string][]byte{}
	for _, file := range archive.File {
		reader, err := file.Open()
		if err != nil {
			return nil, err
		}
		content, readErr := io.ReadAll(reader)
		if closeErr := reader.Close(); readErr == nil {
			readErr = closeErr
		}
		if readErr != nil {
			return nil, fmt.Errorf("%s: %w", file.Name, readErr)
		}
		files[file.Name] = content
	}
	return files, nil
}

// ReadBuilt reads a dictionary zip.
func ReadBuilt(data []byte) (*Built, error) {
	files, err := readFiles(data)
	if err != nil {
		return nil, err
	}
	built := &Built{Words: map[string]bool{}}
	if err := json.Unmarshal(files["index.json"], &built.Index); err != nil {
		return nil, fmt.Errorf("index.json: %w", err)
	}

	names := make([]string, 0, len(files))
	for name := range files {
		if name != "index.json" {
			names = append(names, name)
		}
	}
	// Shorter names come first so that term_bank_2 is read before term_bank_10, as a word's rows can span two banks.
	sort.Slice(names, func(first, second int) bool {
		if len(names[first]) != len(names[second]) {
			return len(names[first]) < len(names[second])
		}
		return names[first] < names[second]
	})
	hash := sha256.New()
	for _, name := range names {
		// Writing to a hash never fails.
		_, _ = fmt.Fprintf(hash, "%s\x00%d\x00", name, len(files[name]))
		hash.Write(files[name])
	}
	built.Content = hex.EncodeToString(hash.Sum(nil))

	type word struct {
		first   string
		written []string
	}
	words := map[float64]*word{}
	var order []float64
	for _, name := range names {
		if !strings.HasPrefix(name, "term_bank_") {
			continue
		}
		var rows [][]any
		if err := json.Unmarshal(files[name], &rows); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		for _, row := range rows {
			if len(row) < 7 {
				return nil, fmt.Errorf("%s: short row", name)
			}
			expression, _ := row[0].(string)
			reading, _ := row[1].(string)
			sequence, _ := row[6].(float64)
			current := words[sequence]
			if current == nil {
				current = &word{first: expression}
				words[sequence] = current
				order = append(order, sequence)
			} else if reading == current.first {
				current.written = append(current.written, expression)
			}
		}
	}
	for _, sequence := range order {
		current := words[sequence]
		built.Words[strings.Join(append([]string{current.first}, current.written...), " ")] = true
	}
	return built, nil
}

// Difference lists, sorted, the words of one build that the other lacks.
func Difference(from, other map[string]bool) []string {
	var missing []string
	for label := range from {
		if !other[label] {
			missing = append(missing, label)
		}
	}
	sort.Strings(missing)
	return missing
}
