package compiler

import "sort"

// compilerRegistry maps type name → Compiler instance.
var compilerRegistry = map[string]Compiler{}

// Register adds a compiler to the global registry.
// Intended to be called from adapter init() functions.
func Register(c Compiler) {
	compilerRegistry[c.Name()] = c
}

// Get returns the Compiler for the given type name, or (nil, false) if not found.
func Get(typeName string) (Compiler, bool) {
	c, ok := compilerRegistry[typeName]
	return c, ok
}

// All returns all registered compiler names in sorted order.
func All() []string {
	names := make([]string, 0, len(compilerRegistry))
	for k := range compilerRegistry {
		names = append(names, k)
	}
	sort.Strings(names)
	return names
}
