package taigi

import (
	"fmt"
	"strings"

	"github.com/linlin56/yomitan-dictionaries/internal/fetch"
	"github.com/linlin56/yomitan-dictionaries/internal/yomitan"
)

// Repository is where the dictionaries are published.
const Repository = "https://github.com/linlin56/yomitan-dictionaries"

// FileName is the edition's file name without extension, prefixed with the author so that a downloaded file leads back to the repository.
func (edition Edition) FileName() string { return "linlin56-" + edition.ID }

func commit(lock fetch.Lock, id string) string {
	if commitHash := lock[id].Commit; len(commitHash) >= 7 {
		return commitHash[:7]
	}
	return "unknown"
}

// Index is the edition's index.json.
func (edition Edition) Index(revision string, entries Entries, words int, lock fetch.Lock) yomitan.Index {
	definitions := "Maryknoll Taiwanese-English Dictionary (1976) and Embree, A Dictionary of Southern Min (1973)"
	if !edition.english {
		definitions = "the Mandarin columns of the Maryknoll (1976) and Embree (1973) dictionaries, and iTaigi 華台對照典"
	}
	description := fmt.Sprintf("%d Taiwanese (Taigi) words with definitions from %s. Found by Tâi-lô, POJ, "+
		"without tones, and by hanji when one is known.", words, definitions)

	var attribution strings.Builder
	attribution.WriteString("Licence of this dictionary: CC BY-NC-SA 3.0 TW (non-commercial).\n")
	attribution.WriteString("Definitions:\n")
	attribution.WriteString("- The Maryknoll Taiwanese-English Dictionary, Maryknoll Language Service Center, CC BY-NC-SA 3.0 TW.\n")
	attribution.WriteString("- A Dictionary of Southern Min, Bernard L. M. Embree (1973), CC BY-NC-SA 3.0 TW.\n")
	if !edition.english {
		attribution.WriteString("- iTaigi 華台對照典, iTaigi contributors, CC0.\n")
	}
	attribution.WriteString("Hanji (for words the dictionaries above have in romanization only):\n")
	attribution.WriteString("- iTaigi 華台對照典, CC0; 台日大辭典 (台譯版, 林俊育) and 甘字典, CC BY-NC-SA 3.0 TW.\n")
	attribution.WriteString("- taigikeyboard community dictionary: community entries CC0; 建中's 輸入法詞庫增補 lists CC BY 4.0; " +
		"公視台語台 台語新詞辭庫 CC BY 4.0; 國立臺灣工藝研究發展中心 臺灣台語工藝詞庫 CC BY-NC 4.0.\n")
	fmt.Fprintf(&attribution, "Data from ChhoeTaigiDatabase (ChhoeTaigi, commit %s) and taigikeyboard/community-dictionary (commit %s).\n",
		commit(lock, "chhoetaigi"), commit(lock, "taigikeyboard"))

	return yomitan.Index{
		Title:          edition.Title,
		Revision:       revision,
		SourceLanguage: "nan",
		TargetLanguage: edition.Lang,
		Author:         "Maryknoll Language Service Center; Bernard L. M. Embree; iTaigi; compiled by yomitan-dictionaries",
		Description:    description,
		Attribution:    attribution.String(),
		URL:            Repository,
		IndexURL:       Repository + "/releases/latest/download/" + edition.FileName() + ".index.json",
		DownloadURL:    Repository + "/releases/latest/download/" + edition.FileName() + ".zip",
	}
}

// Dictionary is the edition, ready to zip.
func (edition Edition) Dictionary(revision string, entries Entries, lock fetch.Lock) yomitan.Dictionary {
	terms := edition.Terms(entries)
	words := 0
	if count := len(terms); count > 0 {
		words = terms[count-1].Sequence
	}
	return yomitan.Dictionary{Index: edition.Index(revision, entries, words, lock), Terms: terms, Tags: []yomitan.Tag{edition.Literary}}
}
