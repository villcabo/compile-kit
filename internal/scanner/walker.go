package scanner

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// SkipDirs is the set of directory names to skip during walk.
var SkipDirs = map[string]bool{
	"node_modules": true,
	".git":         true,
	"dist":         true,
	"build":        true,
	"out":          true,
	".gradle":      true,
	".angular":     true,
	"vendor":       true,
	".idea":        true,
	".vscode":      true,
}

// WalkOptions configures the directory scan.
type WalkOptions struct {
	Root     string
	MaxDepth int      // default 5
	Exclude  []string // additional directory names to skip
}

// Walk scans the directory tree and returns all detected projects.
// Uses filepath.WalkDir with SkipDir for excluded dirs.
// Stops recursing into a directory once a project is detected (avoids sub-project false positives).
func Walk(opts WalkOptions) ([]DetectedProject, error) {
	if opts.MaxDepth <= 0 {
		opts.MaxDepth = 5
	}

	// Build a combined skip set (built-in + user-supplied)
	skip := make(map[string]bool, len(SkipDirs)+len(opts.Exclude))
	for k, v := range SkipDirs {
		skip[k] = v
	}
	for _, e := range opts.Exclude {
		skip[e] = true
	}

	absRoot, err := filepath.Abs(opts.Root)
	if err != nil {
		return nil, err
	}

	var results []DetectedProject

	err = filepath.WalkDir(absRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			// Skip dirs we can't read
			if os.IsPermission(err) {
				return filepath.SkipDir
			}
			return err
		}

		if !d.IsDir() {
			return nil
		}

		// Compute depth from root
		rel, relErr := filepath.Rel(absRoot, path)
		if relErr != nil {
			return relErr
		}

		// Root itself has depth 0 — do not skip root but check it
		if rel != "." {
			depth := strings.Count(rel, string(os.PathSeparator)) + 1
			if depth > opts.MaxDepth {
				return filepath.SkipDir
			}

			// Skip directories in the skip set
			if skip[d.Name()] {
				return filepath.SkipDir
			}
		}

		// Try to detect a project in this directory
		project, ok := Detect(path)
		if ok {
			// Store relative path from the root
			project.Path = rel
			if project.Path == "." {
				project.Path = ""
			}
			results = append(results, project)
			// Don't recurse into sub-directories of a detected project
			return filepath.SkipDir
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return results, nil
}
