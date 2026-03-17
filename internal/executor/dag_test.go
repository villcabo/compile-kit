package executor

import (
	"sort"
	"strings"
	"testing"

	"github.com/compile-kit/compile-kit/internal/config"
)

// makeProjects is a helper to build a []config.ProjectConfig from a map of name→dependencies.
func makeProjects(deps map[string][]string) []config.ProjectConfig {
	// Keep deterministic order for predictable test output
	names := make([]string, 0, len(deps))
	for name := range deps {
		names = append(names, name)
	}
	sort.Strings(names)

	projects := make([]config.ProjectConfig, 0, len(deps))
	for _, name := range names {
		projects = append(projects, config.ProjectConfig{
			Name:      name,
			Type:      "go",
			Path:      ".",
			DependsOn: deps[name],
		})
	}
	return projects
}

// levelNames extracts just the names from a level and sorts them for stable comparison.
func levelNames(level []string) []string {
	out := make([]string, len(level))
	copy(out, level)
	sort.Strings(out)
	return out
}

func TestTopoSort_LinearChain(t *testing.T) {
	// A → B → C  (A must run before B, B before C)
	projects := makeProjects(map[string][]string{
		"A": {},
		"B": {"A"},
		"C": {"B"},
	})

	levels, err := TopoSort(projects)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(levels) != 3 {
		t.Fatalf("expected 3 levels, got %d: %v", len(levels), levels)
	}

	want := [][]string{{"A"}, {"B"}, {"C"}}
	for i, want := range want {
		got := levelNames(levels[i])
		if !slicesEqual(got, want) {
			t.Errorf("level[%d]: got %v, want %v", i, got, want)
		}
	}
}

func TestTopoSort_ParallelProjects_NoDepsSingleLevel(t *testing.T) {
	// A, B, C — no dependencies — all should be in a single level
	projects := makeProjects(map[string][]string{
		"A": {},
		"B": {},
		"C": {},
	})

	levels, err := TopoSort(projects)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(levels) != 1 {
		t.Fatalf("expected 1 level, got %d: %v", len(levels), levels)
	}

	got := levelNames(levels[0])
	want := []string{"A", "B", "C"}
	if !slicesEqual(got, want) {
		t.Errorf("level[0]: got %v, want %v", got, want)
	}
}

func TestTopoSort_Diamond(t *testing.T) {
	// Diamond: A → {B, C} → D
	// Level 0: [A]
	// Level 1: [B, C]
	// Level 2: [D]
	projects := makeProjects(map[string][]string{
		"A": {},
		"B": {"A"},
		"C": {"A"},
		"D": {"B", "C"},
	})

	levels, err := TopoSort(projects)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(levels) != 3 {
		t.Fatalf("expected 3 levels, got %d: %v", len(levels), levels)
	}

	// Level 0 = [A]
	if got := levelNames(levels[0]); !slicesEqual(got, []string{"A"}) {
		t.Errorf("level[0]: got %v, want [A]", got)
	}
	// Level 1 = [B, C]
	if got := levelNames(levels[1]); !slicesEqual(got, []string{"B", "C"}) {
		t.Errorf("level[1]: got %v, want [B, C]", got)
	}
	// Level 2 = [D]
	if got := levelNames(levels[2]); !slicesEqual(got, []string{"D"}) {
		t.Errorf("level[2]: got %v, want [D]", got)
	}
}

func TestTopoSort_CircularDependency_ReturnsError(t *testing.T) {
	// A → B → C → A (cycle)
	projects := makeProjects(map[string][]string{
		"A": {"C"},
		"B": {"A"},
		"C": {"B"},
	})

	_, err := TopoSort(projects)
	if err == nil {
		t.Fatal("expected error for circular dependency, got nil")
	}

	// Error message should mention the cycle nodes
	for _, name := range []string{"A", "B", "C"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("error message should mention cycle node %q, got: %v", name, err)
		}
	}
}

func TestTopoSort_UnknownDependencyReference_ReturnsError(t *testing.T) {
	projects := makeProjects(map[string][]string{
		"A": {"nonexistent"},
	})

	_, err := TopoSort(projects)
	if err == nil {
		t.Fatal("expected error for unknown dependency reference, got nil")
	}

	if !strings.Contains(err.Error(), "nonexistent") {
		t.Errorf("error should mention unknown dep name, got: %v", err)
	}
}

func TestTopoSort_EmptyProjects(t *testing.T) {
	levels, err := TopoSort([]config.ProjectConfig{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(levels) != 1 {
		t.Fatalf("expected 1 level (containing empty slice), got %d", len(levels))
	}

	if len(levels[0]) != 0 {
		t.Errorf("expected empty inner slice, got %v", levels[0])
	}
}

// slicesEqual compares two sorted string slices for equality.
func slicesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
