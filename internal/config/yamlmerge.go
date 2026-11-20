package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// yamlIndent matches yaml.Marshal's default, so saved files keep the layout
// they had before comments were preserved.
const yamlIndent = 4

// marshalPreserving encodes cfg as YAML. When path already holds a YAML
// document, its comments, key order and scalar styles are kept for every
// value cfg still contains (see mergeYAML).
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
	doc := *existing
	doc.Content = []*yaml.Node{mergeYAML(existing.Content[0], &fresh)}
	return encodeYAML(&doc)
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
// old: mapping keys keep old's order (new keys go last, removed ones are
// dropped), unchanged scalars keep their style, and comments carry over.
// Neither input is modified.
func mergeYAML(old, fresh *yaml.Node) *yaml.Node {
	switch {
	case old.Kind == yaml.MappingNode && fresh.Kind == yaml.MappingNode:
		return mergeMapping(old, fresh)
	case old.Kind == yaml.SequenceNode && fresh.Kind == yaml.SequenceNode:
		return mergeSequence(old, fresh)
	case old.Kind == yaml.ScalarNode && fresh.Kind == yaml.ScalarNode &&
		old.Value == fresh.Value && old.ShortTag() == fresh.ShortTag():
		return old
	default:
		return withComments(fresh, old)
	}
}

func mergeMapping(old, fresh *yaml.Node) *yaml.Node {
	freshValues := make(map[string]*yaml.Node, len(fresh.Content)/2)
	for i := 0; i+1 < len(fresh.Content); i += 2 {
		freshValues[fresh.Content[i].Value] = fresh.Content[i+1]
	}

	content := make([]*yaml.Node, 0, len(fresh.Content))
	kept := make(map[string]bool, len(freshValues))
	for i := 0; i+1 < len(old.Content); i += 2 {
		key := old.Content[i]
		value, ok := freshValues[key.Value]
		if !ok {
			continue // removed from the config
		}
		content = append(content, key, mergeYAML(old.Content[i+1], value))
		kept[key.Value] = true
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
func mergeSequence(old, fresh *yaml.Node) *yaml.Node {
	content := make([]*yaml.Node, len(fresh.Content))
	for i, item := range fresh.Content {
		if i < len(old.Content) {
			content[i] = mergeYAML(old.Content[i], item)
		} else {
			content[i] = item
		}
	}
	merged := *old
	merged.Content = content
	return &merged
}

// withComments returns a copy of n carrying from's comments.
func withComments(n, from *yaml.Node) *yaml.Node {
	out := *n
	out.HeadComment = from.HeadComment
	out.LineComment = from.LineComment
	out.FootComment = from.FootComment
	return &out
}
