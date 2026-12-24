package main

import (
	"fmt"
	"testing"
)

// Q-019.AC-03 (Q-019 F-09): each required flag and each validation of
// docs/sweep.md is enough, next to a type or a label, to make a group of
// values a field definition, under a name hint of each kind.
func TestAnonymizeReadsAFieldDefinitionByEachRequiredFlagAndValidation(t *testing.T) {
	def := func(first, second string) tree {
		return tree{{first, "Kcnry first 5550100"}, {second, "1"}, {"position", "110200"}, {"default", "Scnry 5550101"}}
	}
	firsts := []string{"type", "label"}
	seconds := []string{"required", "is_required", "isRequired", "validate", "validation", "validation_rules"}
	option := func(first, second string, i int) string { return fmt.Sprintf("def_%s_%s_%d", first, second, i) }
	var trees []optionTree
	for _, first := range firsts {
		for _, second := range seconds {
			for i, h := range hintNames {
				trees = append(trees, optionTree{option(first, second, i), tree{{h[1], def(first, second)}}})
			}
		}
	}
	_, get := anonymizeTrees(t, "", trees)
	for _, f := range treeForms {
		for _, first := range firsts {
			for _, second := range seconds {
				for i, h := range hintNames {
					checkDefinition(t, f.name+" "+first+" and "+second, h[0], h[1], def(first, second),
						[]string{first, second, "position"}, get(f, option(first, second, i)))
				}
			}
		}
	}
}
