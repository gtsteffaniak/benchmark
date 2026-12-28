package config

import (
	"fmt"
	"reflect"
	"strings"

	"gopkg.in/yaml.v3"
)

// StrictUnmarshal decodes YAML into v and rejects keys not backed by struct fields.
func StrictUnmarshal(data []byte, v any) error {
	var node yaml.Node
	if err := yaml.Unmarshal(data, &node); err != nil {
		return err
	}
	if len(node.Content) == 0 {
		return fmt.Errorf("empty yaml document")
	}
	root := node.Content[0]
	if err := checkNodeKeys(root, reflect.TypeOf(v), nil); err != nil {
		return err
	}
	return yaml.Unmarshal(data, v)
}

func checkNodeKeys(n *yaml.Node, typ reflect.Type, inlineParent []string) error {
	if typ == nil {
		return nil
	}
	for typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	if n.Kind != yaml.MappingNode {
		return nil
	}

	if typ.Kind() == reflect.Slice {
		elem := typ.Elem()
		for _, child := range n.Content {
			if err := checkNodeKeys(child, elem, nil); err != nil {
				return err
			}
		}
		return nil
	}

	if typ.Kind() == reflect.Map && typ.Key().Kind() == reflect.String {
		elem := typ.Elem()
		for i := 0; i < len(n.Content); i += 2 {
			valNode := n.Content[i+1]
			if err := checkNodeKeys(valNode, elem, nil); err != nil {
				return err
			}
		}
		return nil
	}

	allowed := allowedYAMLKeys(typ, inlineParent)
	for i := 0; i < len(n.Content); i += 2 {
		keyNode := n.Content[i]
		valNode := n.Content[i+1]
		key := keyNode.Value
		field, ok := allowed[key]
		if !ok {
			return fmt.Errorf("unknown key %q", key)
		}
		childTyp := field.Type
		if field.Inline {
			if err := checkNodeKeys(valNode, childTyp, nil); err != nil {
				return err
			}
			continue
		}
		if err := checkNodeKeys(valNode, childTyp, nil); err != nil {
			return err
		}
	}
	return nil
}

type fieldInfo struct {
	Type   reflect.Type
	Inline bool
}

func allowedYAMLKeys(typ reflect.Type, inlineParent []string) map[string]fieldInfo {
	out := map[string]fieldInfo{}
	if typ.Kind() != reflect.Struct {
		return out
	}
	for i := 0; i < typ.NumField(); i++ {
		f := typ.Field(i)
		if !f.IsExported() {
			continue
		}
		tag := f.Tag.Get("yaml")
		if tag == "-" {
			continue
		}
		name, opts := splitYAMLTag(tag)
		if name == "" {
			name = strings.ToLower(f.Name)
		}
		inline := strings.Contains(opts, "inline") || f.Anonymous
		out[name] = fieldInfo{Type: f.Type, Inline: inline}
	}
	for _, k := range inlineParent {
		out[k] = fieldInfo{Type: typ, Inline: true}
	}
	return out
}

func splitYAMLTag(tag string) (name, opts string) {
	if tag == "" {
		return "", ""
	}
	parts := strings.Split(tag, ",")
	return parts[0], strings.Join(parts[1:], ",")
}