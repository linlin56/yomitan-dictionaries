package taigi

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

// These are the paths of the source files under input/.
const (
	chhoeTaigiDir = "chhoetaigi/ChhoeTaigiDatabase"
	maryknollCSV  = "ChhoeTaigi_MaryknollTaiengSutian.csv"
	embreeCSV     = "ChhoeTaigi_EmbreeTaiengSutian.csv"
	iTaigiCSV     = "ChhoeTaigi_iTaigiHoataiTuichiautian.csv"
	taijitCSV     = "ChhoeTaigi_TaijitToaSutian.csv"
	kamCSV        = "ChhoeTaigi_KamJitian.csv"
	keyboardDir   = "taigikeyboard"
)

// Only these official sources of taigikeyboard have a licence that may be mixed into a CC BY-NC-SA dictionary.
// The 教典 (kautian) and 學科術語辭典 (stti) are CC BY-ND, so they are never used.
var keyboardOfficial = map[string]bool{"taigitv": true, "kungge": true}

// Record is one CSV row by column name.
type Record map[string]string

func readCSV(path string) (records []Record, err error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	reader := csv.NewReader(bufio.NewReader(file))
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("%s: empty", path)
	}
	header := rows[0]
	header[0] = strings.TrimPrefix(header[0], "\ufeff")
	records = make([]Record, 0, len(rows)-1)
	for _, row := range rows[1:] {
		record := Record{}
		for column, name := range header {
			if column < len(row) {
				record[name] = row[column]
			}
		}
		records = append(records, record)
	}
	return records, nil
}

// requireColumns stops the build when a source changed its columns.
func requireColumns(name string, records []Record, columns ...string) error {
	if len(records) == 0 {
		return fmt.Errorf("%s: no rows", name)
	}
	for _, column := range columns {
		if _, ok := records[0][column]; !ok {
			return fmt.Errorf("%s: column %s is missing", name, column)
		}
	}
	return nil
}

// Sources are the rows read from input/.
type Sources struct {
	Maryknoll, Embree, ITaigi, Taijit, Kam []Record
	// Keyboard holds taigikeyboard's hanji and Tâi-lô pairs of compatible licence.
	Keyboard [][2]string
}

// ReadSources reads every source under input/.
func ReadSources(input string) (*Sources, error) {
	sources := &Sources{}
	csvs := []struct {
		file    string
		target  *[]Record
		columns []string
	}{
		{maryknollCSV, &sources.Maryknoll, []string{"PojUnicode", "KipUnicode", "HoaBun", "EngBun"}},
		{embreeCSV, &sources.Embree, []string{"PojUnicode", "KipUnicode", "PojInput", "Abbreviation", "NounClassifier",
			"HoaBun", "EngBun", "Synonym", "Confer"}},
		{iTaigiCSV, &sources.ITaigi, []string{"PojUnicode", "KipUnicode", "HanLoTaibunKip", "HoaBun"}},
		{taijitCSV, &sources.Taijit, []string{"KipUnicode", "HanLoTaibunKip", "KaisoehHanLoKip"}},
		{kamCSV, &sources.Kam, []string{"KipUnicode", "HanLoTaibunPoj"}},
	}
	for _, source := range csvs {
		records, err := readCSV(filepath.Join(input, chhoeTaigiDir, source.file))
		if err != nil {
			return nil, err
		}
		if err := requireColumns(source.file, records, source.columns...); err != nil {
			return nil, err
		}
		*source.target = records
	}
	keyboard, err := readKeyboard(filepath.Join(input, keyboardDir))
	if err != nil {
		return nil, err
	}
	sources.Keyboard = keyboard
	return sources, nil
}

func readKeyboard(dir string) ([][2]string, error) {
	var pairs [][2]string
	// The community entries are CC0, except the lists of 建中, which are CC BY 4.0 and credited.
	entries, err := filepath.Glob(filepath.Join(dir, "entries", "*", "*.json"))
	if err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("taigikeyboard: no entries in %s", dir)
	}
	for _, path := range entries {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		var entry struct{ TL, Hanji, Source string }
		if err := json.Unmarshal(data, &entry); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		// The single characters of khpoo list every character with a reading (鎶 for ko), not how a word is written.
		if entry.Source == "khpoo" && utf8.RuneCountInString(entry.Hanji) == 1 {
			continue
		}
		pairs = append(pairs, [2]string{entry.TL, entry.Hanji})
	}
	official, err := filepath.Glob(filepath.Join(dir, "official", "[0-9a-f][0-9a-f].jsonl"))
	if err != nil {
		return nil, err
	}
	for _, path := range official {
		filePairs, err := readOfficial(path)
		if err != nil {
			return nil, err
		}
		pairs = append(pairs, filePairs...)
	}
	return pairs, nil
}

// readOfficial reads one file of taigikeyboard's official words and keeps those of a compatible source.
func readOfficial(path string) (pairs [][2]string, err error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 1<<20), 1<<20)
	for scanner.Scan() {
		var entry struct {
			TL, Hanji string
			Sources   []struct{ Source string }
		}
		if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		for _, origin := range entry.Sources {
			if keyboardOfficial[origin.Source] {
				pairs = append(pairs, [2]string{entry.TL, entry.Hanji})
				break
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return pairs, nil
}
