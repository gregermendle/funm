package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const ageThresholdDays = 30

var targetDirs = map[string]bool{
	"node_modules":  true,
	"target":        true,
	"dist":          true,
	"build":         true,
	"Caches":        true,
	"DerivedData":   true,
	".cache":        true,
	".gradle":       true,
	".npm":          true,
	".yarn":         true,
	"Pods":          true,
	".next":         true,
	".nuxt":         true,
	".parcel-cache": true,
	".turbo":        true,
	"__MACOSX":      true,
	".Spotlight-V100": true,
	".fseventsd":    true,
	".TemporaryItems": true,
	".Trashes":      true,
	".cargo":        true,
}

var targetFiles = map[string]bool{
	".DS_Store":      true,
	".eslintcache":   true,
	".stylelintcache": true,
}

type match struct {
	path    string
	name    string
	modTime time.Time
}

func main() {
	deleteAll := flag.Bool("all", false, "delete all matches")
	deleteOld := flag.Bool("old", false, "delete matches older than 30 days")
	flag.Parse()

	args := flag.Args()
	root := "."
	if len(args) > 0 {
		root = args[0]
	}
	root, err := filepath.Abs(root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid path: %v\n", err)
		os.Exit(1)
	}

	info, err := os.Stat(root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "cannot access %s: %v\n", root, err)
		os.Exit(1)
	}
	if !info.IsDir() {
		fmt.Fprintf(os.Stderr, "%s is not a directory\n", root)
		os.Exit(1)
	}

	var found []match
	err = filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		name := d.Name()
		info, _ := d.Info()
		modTime := time.Time{}
		if info != nil {
			modTime = info.ModTime()
		}
		if d.IsDir() {
			if targetDirs[name] {
				found = append(found, match{path, name, modTime})
				return filepath.SkipDir
			}
			return nil
		}
		if targetFiles[name] {
			found = append(found, match{path, name, modTime})
		}
		return nil
	})

	if err != nil {
		fmt.Fprintf(os.Stderr, "walk error: %v\n", err)
		os.Exit(1)
	}

	cutoff := time.Now().AddDate(0, 0, -ageThresholdDays)
	var recent, old []match
	for _, m := range found {
		if m.modTime.After(cutoff) {
			recent = append(recent, m)
		} else {
			old = append(old, m)
		}
	}

	var total int64
	sizes := make(map[string]int64)
	for _, m := range found {
		sizes[m.path] = pathSize(m.path)
		total += sizes[m.path]
	}

	fmt.Println("\033[1m" + root + "\033[0m")
	fmt.Println()
	if len(found) == 0 {
		fmt.Println("  \033[2mno matches\033[0m")
		return
	}

	printSection(root, sizes, "Recent (last 30 days)", recent)
	printSection(root, sizes, "Older than 30 days", old)

	fmt.Printf("  \033[1m%d\033[0m matches  \033[33m%s\033[0m total\n", len(found), formatSize(total))

	var toDelete []match
	if *deleteAll {
		toDelete = found
	} else if *deleteOld {
		for _, m := range found {
			if m.modTime.Before(cutoff) {
				toDelete = append(toDelete, m)
			}
		}
	}
	if len(toDelete) == 0 {
		return
	}
	fmt.Printf("\n  \033[1m%d\033[0m to delete  \033[33m%s\033[0m\n", len(toDelete), formatSize(deleteTotal(toDelete, sizes)))
	fmt.Print("\nPress Enter to delete... ")
	bufio.NewReader(os.Stdin).ReadBytes('\n')
	for _, m := range toDelete {
		if err := os.RemoveAll(m.path); err != nil {
			fmt.Fprintf(os.Stderr, "\033[31mremove %s: %v\033[0m\n", m.path, err)
		} else {
			rel, _ := filepath.Rel(root, m.path)
			if rel == "." {
				rel = m.name
			}
			fmt.Printf("  \033[32mdeleted\033[0m %s\n", rel)
		}
	}
}

func printSection(root string, sizes map[string]int64, title string, matches []match) {
	if len(matches) == 0 {
		return
	}
	fmt.Printf("  \033[1m%s\033[0m\n", title)
	for i, m := range matches {
		rel, _ := filepath.Rel(root, m.path)
		if rel == "." {
			rel = m.name
		}
		prefix := "  ├── "
		if i == len(matches)-1 {
			prefix = "  └── "
		}
		fmt.Printf("%s\033[36m%s\033[0m  \033[2m%s\033[0m  \033[33m%10s\033[0m\n", prefix, rel, m.name, formatSize(sizes[m.path]))
	}
	fmt.Println()
}

func deleteTotal(toDelete []match, sizes map[string]int64) int64 {
	var total int64
	for _, m := range toDelete {
		total += sizes[m.path]
	}
	return total
}

func pathSize(path string) int64 {
	info, err := os.Stat(path)
	if err != nil {
		return 0
	}
	if !info.IsDir() {
		return info.Size()
	}
	var size int64
	filepath.WalkDir(path, func(_ string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !d.IsDir() {
			info, err := d.Info()
			if err != nil {
				return nil
			}
			size += info.Size()
		}
		return nil
	})
	return size
}

func formatSize(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}
