package packs

import (
	"errors"
	"fmt"
	"strings"

	"go.yaml.in/yaml/v4"
)

// secretsAnchor is the anchor of core.yaml's list of WordPress secrets:
// the options rules anchor it, and the sitemeta rules merge it (Q-004).
const secretsAnchor = "secrets"

// secrets are the WordPress secrets of core.yaml, read from the list
// that it anchors as &secrets, so that the list has one source: the
// suffixes of the pack tables whose key rules merge it, and its key
// names. With --prefix, a table of another prefix that is such a table
// without the prefix loses the rows of those keys (Q-004 D-01).
type secrets struct {
	suffixes map[string]bool // in lower case
	exact    map[string]bool // the names without *, in ASCII lower case
	globs    []string        // the names with *, in ASCII lower case
}

// secretsOf reads the list of WordPress secrets of core.yaml's data:
// the mapping anchored as &secrets in the key rules of a table, merged
// there or by an alias into the key rules of other tables. Each of its
// rules must be remove; core.yaml without the list is an error.
func secretsOf(data []byte) (*secrets, error) {
	var root yaml.Node
	if err := yaml.Load(data, &root); err != nil {
		return nil, yamlError(err)
	}
	if root.Kind != yaml.DocumentNode || len(root.Content) == 0 {
		return nil, errors.New("no document")
	}
	value := func(n *yaml.Node, key string) *yaml.Node {
		if n == nil || n.Kind != yaml.MappingNode {
			return nil
		}
		for i := 0; i+1 < len(n.Content); i += 2 {
			if n.Content[i].Value == key {
				return n.Content[i+1]
			}
		}
		return nil
	}
	s := &secrets{suffixes: map[string]bool{}, exact: map[string]bool{}}
	var list *yaml.Node
	tables := value(root.Content[0], "tables")
	if tables == nil || tables.Kind != yaml.SequenceNode {
		return nil, errors.New("no tables")
	}
	for _, t := range tables.Content {
		rules := value(value(t, "keys"), "rules")
		suffix := value(t, "suffix")
		if rules == nil || suffix == nil {
			continue
		}
		for i := 0; i+1 < len(rules.Content); i += 2 {
			if rules.Content[i].Value != "<<" {
				continue
			}
			m := rules.Content[i+1]
			if m.Kind == yaml.AliasNode && m.Alias != nil {
				m = m.Alias
			}
			if m.Anchor == secretsAnchor && m.Kind == yaml.MappingNode {
				s.suffixes[strings.ToLower(suffix.Value)] = true
				list = m
			}
		}
	}
	if list == nil {
		return nil, fmt.Errorf("no list of secrets (&%s) in the key rules", secretsAnchor)
	}
	for i := 0; i+1 < len(list.Content); i += 2 {
		name, rule := LowerASCII(list.Content[i].Value), list.Content[i+1]
		if rule.Kind != yaml.ScalarNode || Rule(rule.Value) != Remove {
			return nil, fmt.Errorf("secret %s: not remove", name)
		}
		if strings.Contains(name, "*") {
			s.globs = append(s.globs, name)
		} else {
			s.exact[name] = true
		}
	}
	return s, nil
}

// withSecrets sets the list of WordPress secrets of p from core.yaml's
// data, which a built-in pack loads first.
func (p *Pack) withSecrets(core []byte) error {
	s, err := secretsOf(core)
	if err != nil {
		return fmt.Errorf("pack %s: %w", coreFile, err)
	}
	p.secrets = s
	return nil
}

// SecretKeyColumn returns the key column, in lower case, of a dump table
// that, read without a prefix, is a table of the pack whose key rules
// merge core.yaml's list of WordPress secrets (options, sitemeta), from
// its name and its column names as Match takes them; "" for any other
// table, and for every table of a pack that holds no such list (one of
// Load). With --prefix, such a table of another prefix is a table
// without a rule whose rows of a secret key leave the output (Q-004
// D-01).
func (p *Pack) SecretKeyColumn(name string, columns []string) string {
	if p.secrets == nil {
		return ""
	}
	t, m := p.Match(name, "", columns)
	if m != Matched || t.keys == nil || !p.secrets.suffixes[t.suffix] {
		return ""
	}
	return t.keys.Key()
}

// Secret reports whether a key, compared in ASCII without case, is one
// of core.yaml's list of WordPress secrets; false for every key of a
// pack that holds no such list.
func (p *Pack) Secret(key string) bool {
	if p.secrets == nil {
		return false
	}
	key = LowerASCII(key)
	if p.secrets.exact[key] {
		return true
	}
	for _, g := range p.secrets.globs {
		if globMatch(g, key) {
			return true
		}
	}
	return false
}
