// Command yomitan-dicts downloads the sources and builds the dictionaries.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/linlin56/yomitan-dictionaries/internal/fetch"
	"github.com/linlin56/yomitan-dictionaries/internal/taigi"
	"github.com/linlin56/yomitan-dictionaries/internal/yomitan"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: yomitan-dicts fetch|build|compare [flags]")
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "fetch":
		err = runFetch(os.Args[2:])
	case "build":
		err = runBuild(os.Args[2:])
	case "compare":
		err = runCompare(os.Args[2:])
	default:
		err = fmt.Errorf("unknown command %q", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		var changed *fetch.LicenseChangedError
		if errors.As(err, &changed) {
			os.Exit(3)
		}
		// A dictionary that lost more than 5% of its words means a source broke, so nothing must be published.
		var dropped *droppedError
		if errors.As(err, &dropped) {
			os.Exit(4)
		}
		os.Exit(1)
	}
}

func runFetch(args []string) error {
	flags := flag.NewFlagSet("fetch", flag.ExitOnError)
	accept := flags.Bool("accept-licenses", false, "record the fetched licence files as reviewed")
	if err := flags.Parse(args); err != nil {
		return err
	}
	lock, err := fetch.All(".", *accept)
	for id, pinned := range lock {
		fmt.Printf("%s: %s\n", id, pinned.Commit)
	}
	return err
}

func runBuild(args []string) error {
	flags := flag.NewFlagSet("build", flag.ExitOnError)
	out := flags.String("out", "dist", "output folder")
	revision := flags.String("revision", yomitan.Revision(time.Now()), "index revision")
	if err := flags.Parse(args); err != nil {
		return err
	}

	lock, err := fetch.ReadLock(filepath.Join("input", "lock.json"))
	if err != nil {
		return fmt.Errorf("run fetch first: %w", err)
	}
	sources, err := taigi.ReadSources("input")
	if err != nil {
		return err
	}
	tags, err := taigi.LoadTags(filepath.Join("data", "embree_abbreviations.tsv"))
	if err != nil {
		return err
	}
	entries := taigi.Build(sources, tags)
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return err
	}

	var report strings.Builder
	stats := entries.Stats
	fmt.Fprintf(&report, "Taigi, revision %s\n", *revision)
	fmt.Fprintf(&report, "Words: %d; Maryknoll and Embree headword rows: %d, with a hanji: %d (%.0f%%)\n",
		len(entries.Groups), stats.Headwords, stats.HeadwordsHanji, 100*float64(stats.HeadwordsHanji)/float64(max(stats.Headwords, 1)))
	fmt.Fprintf(&report, "Maryknoll sentences: %d under a word they contain, %d under the word before them, %d dropped\n",
		stats.SentencesMatched, stats.SentencesFollowed, stats.SentencesDropped)
	fmt.Fprintf(&report, "Rows without a usable form: %d; definitions with unknown characters: %d\n",
		stats.SkippedRows, stats.DroppedTexts)

	for _, edition := range taigi.Editions {
		dictionary := edition.Dictionary(*revision, entries, lock)
		if problems := yomitan.Validate(dictionary); len(problems) > 0 {
			return fmt.Errorf("%s: %d problems: %s", edition.ID, len(problems), strings.Join(problems[:min(len(problems), 10)], "; "))
		}
		data, err := dictionary.Zip()
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(*out, edition.FileName()+".zip"), data, 0o644); err != nil {
			return err
		}
		index, err := dictionary.IndexJSON()
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(*out, edition.FileName()+".index.json"), index, 0o644); err != nil {
			return err
		}
		words := dictionary.Terms[len(dictionary.Terms)-1].Sequence
		fmt.Fprintf(&report, "%s.zip: %d words, %d lookup rows, %.1f MB\n",
			edition.FileName(), words, len(dictionary.Terms), float64(len(data))/1e6)
	}
	fmt.Print(report.String())
	return os.WriteFile(filepath.Join(*out, "report.txt"), []byte(report.String()), 0o644)
}
