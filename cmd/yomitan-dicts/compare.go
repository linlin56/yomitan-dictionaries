package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/linlin56/yomitan-dictionaries/internal/fetch"
	"github.com/linlin56/yomitan-dictionaries/internal/yomitan"
)

// A dictionary may lose up to this share of its words between two releases; more means a source broke.
const maxDrop = 0.05

// Words listed by name in the notes, for each of added and removed.
const listedWords = 40

type droppedError struct{ problems []string }

func (dropped *droppedError) Error() string {
	return "too many words lost: " + strings.Join(dropped.problems, "; ")
}

func readBuilt(path string) (*yomitan.Built, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	built, err := yomitan.ReadBuilt(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return built, nil
}

func listWords(words []string) string {
	shown := words[:min(len(words), listedWords)]
	text := strings.Join(shown, ", ")
	if more := len(words) - len(shown); more > 0 {
		text += fmt.Sprintf(" and %d more", more)
	}
	return text
}

func runCompare(args []string) error {
	flags := flag.NewFlagSet("compare", flag.ExitOnError)
	oldDir := flags.String("old", "previous", "folder with the previous release's zips (may be empty or missing)")
	newDir := flags.String("new", "dist", "folder with the new zips")
	notesPath := flags.String("notes", filepath.Join("dist", "notes.md"), "release notes to write")
	lockPath := flags.String("lock", filepath.Join("input", "lock.json"), "commits of the sources")
	if err := flags.Parse(args); err != nil {
		return err
	}

	zips, err := filepath.Glob(filepath.Join(*newDir, "*.zip"))
	if err != nil {
		return err
	}
	if len(zips) == 0 {
		return fmt.Errorf("no zip in %s", *newDir)
	}
	sort.Strings(zips)

	var notes strings.Builder
	var dropped []string
	changed := false
	for _, path := range zips {
		name := filepath.Base(path)
		current, err := readBuilt(path)
		if err != nil {
			return err
		}
		fmt.Fprintf(&notes, "## %s (%s)\n\n", current.Index.Title, name)
		previous, err := readBuilt(filepath.Join(*oldDir, name))
		if os.IsNotExist(err) {
			changed = true
			fmt.Fprintf(&notes, "%d words. New dictionary.\n\n", len(current.Words))
			continue
		}
		if err != nil {
			return err
		}
		if previous.Content != current.Content {
			changed = true
		}
		added := yomitan.Difference(current.Words, previous.Words)
		removed := yomitan.Difference(previous.Words, current.Words)
		fmt.Fprintf(&notes, "%d words (%+d since %s): %d added, %d removed.\n\n",
			len(current.Words), len(current.Words)-len(previous.Words), previous.Index.Revision, len(added), len(removed))
		if len(added) > 0 {
			fmt.Fprintf(&notes, "Added: %s.\n\n", listWords(added))
		}
		if len(removed) > 0 {
			fmt.Fprintf(&notes, "Removed: %s.\n\n", listWords(removed))
		}
		if len(added) == 0 && len(removed) == 0 && previous.Content != current.Content {
			notes.WriteString("Same words, with changes in their content.\n\n")
		}
		if lost := len(previous.Words) - len(current.Words); float64(lost) > maxDrop*float64(len(previous.Words)) {
			dropped = append(dropped, fmt.Sprintf("%s: %d words, %d before", name, len(current.Words), len(previous.Words)))
		}
	}

	lock, err := fetch.ReadLock(*lockPath)
	if err != nil {
		return err
	}
	ids := make([]string, 0, len(lock))
	for id := range lock {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	notes.WriteString("## Sources\n\n")
	for _, id := range ids {
		pinned := lock[id]
		fmt.Fprintf(&notes, "- %s at [%.7s](%s/commit/%s)\n", strings.TrimPrefix(pinned.Repo, "https://github.com/"), pinned.Commit, pinned.Repo, pinned.Commit)
	}

	if err := os.WriteFile(*notesPath, []byte(notes.String()), 0o644); err != nil {
		return err
	}
	fmt.Print(notes.String())
	fmt.Printf("changed=%v\n", changed)
	if output := os.Getenv("GITHUB_OUTPUT"); output != "" {
		file, err := os.OpenFile(output, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o644)
		if err != nil {
			return err
		}
		_, writeErr := fmt.Fprintf(file, "changed=%v\n", changed)
		if err := errors.Join(writeErr, file.Close()); err != nil {
			return err
		}
	}
	if len(dropped) > 0 {
		return &droppedError{dropped}
	}
	return nil
}
