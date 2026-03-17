package executor

import (
	"fmt"
	"strings"

	"github.com/compile-kit/compile-kit/internal/config"
)

// TopoSort returns projects in topological order based on dependsOn.
// Each inner slice represents one execution wave — all projects in the same wave can run in parallel.
// Returns error if there are circular dependencies or if dependsOn references unknown project names.
func TopoSort(projects []config.ProjectConfig) ([][]string, error) {
	if len(projects) == 0 {
		return [][]string{{}}, nil
	}

	// Build a name → exists lookup set for validation
	nameSet := make(map[string]bool, len(projects))
	for _, p := range projects {
		nameSet[p.Name] = true
	}

	// Validate all dependsOn references point to known projects
	for _, p := range projects {
		for _, dep := range p.DependsOn {
			if !nameSet[dep] {
				return nil, fmt.Errorf("project %q has unknown dependency %q", p.Name, dep)
			}
		}
	}

	// Build adjacency map: name → list of names that depend on it (i.e., successors)
	// and in-degree map: name → how many dependencies it has
	inDegree := make(map[string]int, len(projects))
	successors := make(map[string][]string, len(projects))

	for _, p := range projects {
		if _, ok := inDegree[p.Name]; !ok {
			inDegree[p.Name] = 0
		}
		for _, dep := range p.DependsOn {
			successors[dep] = append(successors[dep], p.Name)
			inDegree[p.Name]++
		}
	}

	// Kahn's BFS: collect all nodes with in-degree 0 as the first wave
	var result [][]string
	processed := 0

	// Seed the initial queue with zero-degree nodes
	var current []string
	for _, p := range projects {
		if inDegree[p.Name] == 0 {
			current = append(current, p.Name)
		}
	}

	for len(current) > 0 {
		result = append(result, current)
		processed += len(current)

		var next []string
		for _, name := range current {
			for _, successor := range successors[name] {
				inDegree[successor]--
				if inDegree[successor] == 0 {
					next = append(next, successor)
				}
			}
		}
		current = next
	}

	// If we haven't processed all nodes, there's a cycle
	if processed < len(projects) {
		// Collect cycle node names (those still with in-degree > 0)
		var cycleNodes []string
		for name, deg := range inDegree {
			if deg > 0 {
				cycleNodes = append(cycleNodes, name)
			}
		}
		return nil, fmt.Errorf("circular dependency detected among projects: %s", strings.Join(cycleNodes, ", "))
	}

	return result, nil
}
