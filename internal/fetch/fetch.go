// Package fetch downloads the sources listed in sources.json and checks their licence files against the reviewed ones.
package fetch

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// Source is one entry of sources.json.
type Source struct {
	ID       string   `json:"id"`
	Repo     string   `json:"repo"`
	Ref      string   `json:"ref"`
	Paths    []string `json:"paths"`
	Licenses []string `json:"licenses"`
}

// Pinned is what one fetch of a source got, its commit and the SHA-256 of its licence files.
type Pinned struct {
	Repo     string            `json:"repo"`
	Commit   string            `json:"commit"`
	Licenses map[string]string `json:"licenses"`
}

// Lock maps a source id to what was fetched, as input/lock.json records it.
type Lock map[string]Pinned

// LicenseChangedError lists the licence files that differ from the reviewed ones.
type LicenseChangedError struct{ Files []string }

func (licenseError *LicenseChangedError) Error() string {
	return "these licence files changed since they were reviewed: " + strings.Join(licenseError.Files, ", ") +
		". Read them, then run `fetch -accept-licenses` if the dictionaries may still be published"
}

// LoadSources reads sources.json.
func LoadSources(root string) ([]Source, error) {
	data, err := os.ReadFile(filepath.Join(root, "sources.json"))
	if err != nil {
		return nil, err
	}
	var config struct {
		Sources []Source `json:"sources"`
	}
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("sources.json: %w", err)
	}
	return config.Sources, nil
}

func git(dir string, args ...string) (string, error) {
	command := exec.Command("git", args...)
	command.Dir = dir
	var stderr bytes.Buffer
	command.Stderr = &stderr
	output, err := command.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, stderr.String())
	}
	return strings.TrimSpace(string(output)), nil
}

func fileSHA256(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

// fetchSource makes a shallow, sparse clone of a source into input/<id>, then removes its .git folder.
func fetchSource(source Source, inputDir string) (Pinned, error) {
	target := filepath.Join(inputDir, source.ID)
	if err := os.RemoveAll(target); err != nil {
		return Pinned{}, err
	}
	if _, err := git("", "clone", "--quiet", "--depth", "1", "--filter=blob:none", "--sparse",
		"--branch", source.Ref, source.Repo, target); err != nil {
		return Pinned{}, err
	}
	// The non-cone mode accepts single files as well as folders.
	args := []string{"sparse-checkout", "set", "--no-cone"}
	for _, path := range append(append([]string{}, source.Paths...), source.Licenses...) {
		// Each path is anchored at the root, because a bare README.md would match every README.md.
		args = append(args, "/"+strings.Trim(path, "/"))
	}
	if _, err := git(target, args...); err != nil {
		return Pinned{}, err
	}
	commit, err := git(target, "rev-parse", "HEAD")
	if err != nil {
		return Pinned{}, err
	}
	if err := os.RemoveAll(filepath.Join(target, ".git")); err != nil {
		return Pinned{}, err
	}
	pinned := Pinned{Repo: source.Repo, Commit: commit, Licenses: map[string]string{}}
	for _, name := range source.Licenses {
		sum, err := fileSHA256(filepath.Join(target, name))
		if err != nil {
			return Pinned{}, fmt.Errorf("%s: licence file: %w", source.ID, err)
		}
		pinned.Licenses[name] = sum
	}
	return pinned, nil
}

// ChangedLicenses lists the licence files of a lock that differ from the reviewed ones.
func ChangedLicenses(lock Lock, reviewed map[string]map[string]string) []string {
	var changed []string
	for id, pinned := range lock {
		for name, sum := range pinned.Licenses {
			if reviewed[id][name] != sum {
				changed = append(changed, id+"/"+name)
			}
		}
	}
	sort.Strings(changed)
	return changed
}

func writeJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

// ReadLock reads input/lock.json.
func ReadLock(path string) (Lock, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var lock Lock
	return lock, json.Unmarshal(data, &lock)
}

// readReviewed reads licenses.lock.json, which is empty before the first review.
func readReviewed(path string) (map[string]map[string]string, error) {
	reviewed := map[string]map[string]string{}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return reviewed, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &reviewed); err != nil {
		return nil, fmt.Errorf("licenses.lock.json: %w", err)
	}
	return reviewed, nil
}

// All fetches every source into root/input and stops with a LicenseChangedError when a licence file changed.
// With acceptLicenses, the fetched licence files become the reviewed ones instead.
func All(root string, acceptLicenses bool) (Lock, error) {
	sources, err := LoadSources(root)
	if err != nil {
		return nil, err
	}
	inputDir := filepath.Join(root, "input")
	if err := os.MkdirAll(inputDir, 0o755); err != nil {
		return nil, err
	}
	lock := Lock{}
	for _, source := range sources {
		pinned, err := fetchSource(source, inputDir)
		if err != nil {
			return nil, err
		}
		lock[source.ID] = pinned
	}
	if err := writeJSON(filepath.Join(inputDir, "lock.json"), lock); err != nil {
		return nil, err
	}
	reviewedPath := filepath.Join(root, "licenses.lock.json")
	if acceptLicenses {
		reviewed := map[string]map[string]string{}
		for id, pinned := range lock {
			reviewed[id] = pinned.Licenses
		}
		return lock, writeJSON(reviewedPath, reviewed)
	}
	reviewed, err := readReviewed(reviewedPath)
	if err != nil {
		return nil, err
	}
	if changed := ChangedLicenses(lock, reviewed); len(changed) > 0 {
		return lock, &LicenseChangedError{Files: changed}
	}
	return lock, nil
}
