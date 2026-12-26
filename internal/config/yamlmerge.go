package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"slices"

	"gopkg.in/yaml.v3"
)

// yamlIndent matches yaml.Marshal's default, so saved files keep the layout
// they had before comments were preserved.
const yamlIndent = 4

// mergeTag is the tag of a merge key (<<).
const mergeTag = "!!merge"

// marshalPreserving encodes cfg as YAML. When path already holds a YAML
// document, what cfg does not change in it is kept as written: comments, key
// order, scalar styles, and keys projector does not know (see mergeYAML).
func marshalPreserving(path string, cfg *Config) ([]byte, error) {
	var fresh yaml.Node
	if err := fresh.Encode(cfg); err != nil {
		return nil, fmt.Errorf("marshal config: %w", err)
	}

	existing, err := readYAMLDocument(path)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return encodeYAML(&fresh)
	}

	// base is the existing document as projector understands it. Comparing it
	// with fresh tells what cfg changed.
	var before Config
	if err := existing.Decode(&before); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}
	var base yaml.Node
	if err := base.Encode(&before); err != nil {
		return nil, fmt.Errorf("marshal config: %w", err)
	}

	doc := *existing
	doc.Content = []*yaml.Node{mergeYAML(existing.Content[0], &base, &fresh)}
	data, err := encodeYAML(&doc)
	if err != nil {
		return nil, err
	}
	// A kept unknown key may refer to an anchor that is gone: never write a
	// file that cannot be read back.
	if err := yaml.Unmarshal(data, new(Config)); err != nil {
		return nil, fmt.Errorf("update config %s (edit it by hand instead): %w", path, err)
	}
	return data, nil
}

// readYAMLDocument parses the document at path. It returns nil, without an
// error, when the file is missing or holds no mapping, since then there is
// nothing to preserve.
func readYAMLDocument(path string) (*yaml.Node, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, nil
	}
	return &doc, nil
}

func encodeYAML(n *yaml.Node) ([]byte, error) {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(yamlIndent)
	if err := enc.Encode(n); err != nil {
		return nil, fmt.Errorf("marshal config: %w", err)
	}
	if err := enc.Close(); err != nil {
		return nil, fmt.Errorf("marshal config: %w", err)
	}
	return buf.Bytes(), nil
}

// mergeYAML returns a node with the content of fresh and the presentation of
// old. base is old as projector understands it, or nil when unknown: where
// fresh equals base nothing changed and old is kept as is. Elsewhere mapping
// keys keep old's order (new keys go last, removed ones are dropped, unknown
// ones stay) and comments carry over. No input is modified.
func mergeYAML(old, base, fresh *yaml.Node) *yaml.Node {
	switch {
	case base != nil && sameYAML(base, fresh) && !hasReference(old):
		return old
	case old.Kind == yaml.MappingNode && fresh.Kind == yaml.MappingNode:
		return mergeMapping(old, base, fresh)
	case old.Kind == yaml.SequenceNode && fresh.Kind == yaml.SequenceNode:
		return mergeSequence(old, base, fresh)
	case old.Kind == yaml.ScalarNode && fresh.Kind == yaml.ScalarNode &&
		old.Value == fresh.Value && old.ShortTag() == fresh.ShortTag():
		return old
	default:
		return withComments(fresh, old)
	}
}

func mergeMapping(old, base, fresh *yaml.Node) *yaml.Node {
	freshValues, baseValues := mappingValues(fresh), mappingValues(base)

	content := make([]*yaml.Node, 0, len(fresh.Content))
	kept := make(map[string]bool, len(freshValues))
	for i := 0; i+1 < len(old.Content); i += 2 {
		key, oldValue := old.Content[i], old.Content[i+1]
		if value, ok := freshValues[key.Value]; ok {
			content = append(content, key, mergeYAML(oldValue, baseValues[key.Value], value))
			kept[key.Value] = true
			continue
		}
		// Absent from fresh: either removed from the config, or a key
		// projector does not know. Merge keys (<<) are neither: fresh already
		// holds the values they bring in.
		if base != nil && baseValues[key.Value] == nil && key.ShortTag() != mergeTag {
			content = append(content, key, oldValue)
		}
	}
	for i := 0; i+1 < len(fresh.Content); i += 2 {
		if !kept[fresh.Content[i].Value] {
			content = append(content, fresh.Content[i], fresh.Content[i+1])
		}
	}

	merged := *old
	merged.Content = content
	return &merged
}

// mergeSequence pairs items by position: lists in a config are short and
// usually edited in place.
func mergeSequence(old, base, fresh *yaml.Node) *yaml.Node {
	content := make([]*yaml.Node, len(fresh.Content))
	for i, item := range fresh.Content {
		if i >= len(old.Content) {
			content[i] = item
			continue
		}
		var baseItem *yaml.Node
		if base != nil && base.Kind == yaml.SequenceNode && i < len(base.Content) {
			baseItem = base.Content[i]
		}
		content[i] = mergeYAML(old.Content[i], baseItem, item)
	}
	merged := *old
	merged.Content = content
	return &merged
}

// mappingValues indexes a mapping's values by key; other nodes yield none.
func mappingValues(n *yaml.Node) map[string]*yaml.Node {
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	values := make(map[string]*yaml.Node, len(n.Content)/2)
	for i := 0; i+1 < len(n.Content); i += 2 {
		values[n.Content[i].Value] = n.Content[i+1]
	}
	return values
}

// sameYAML reports whether two nodes hold the same data, in the same order.
func sameYAML(a, b *yaml.Node) bool {
	return a.Kind == b.Kind && a.Value == b.Value && a.ShortTag() == b.ShortTag() &&
		slices.EqualFunc(a.Content, b.Content, sameYAML)
}

// hasReference reports whether n uses an anchor (*name). Its target may have
// changed, so such nodes are written out instead of kept.
func hasReference(n *yaml.Node) bool {
	return n.Kind == yaml.AliasNode || slices.ContainsFunc(n.Content, hasReference)
}

// withComments returns a copy of n carrying from's comments.
func withComments(n, from *yaml.Node) *yaml.Node {
	out := *n
	out.HeadComment = from.HeadComment
	out.LineComment = from.LineComment
	out.FootComment = from.FootComment
	return &out
}
