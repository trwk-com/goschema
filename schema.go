package schema

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"

	"go.yaml.in/yaml/v4"
)

type (
	Schema struct {
		Ref                  string        `json:"$ref,omitempty" yaml:"$ref,omitempty"`
		Title                string        `json:"title,omitempty" yaml:"title,omitempty"`
		Description          string        `json:"description,omitempty" yaml:"description,omitempty"`
		AllOf                Schemas       `json:"allOf,omitempty" yaml:"allOf,omitempty"`
		OneOf                Schemas       `json:"oneOf,omitempty" yaml:"oneOf,omitempty"`
		Enum                 []any         `json:"enum,omitempty" yaml:"enum,omitempty"`
		Const                any           `json:"const,omitempty" yaml:"const,omitempty"`
		Type                 Type          `json:"type,omitempty" yaml:"type,omitempty"`
		Minimum              any           `json:"minimum,omitempty" yaml:"minimum,omitempty"`
		ExclMinimum          bool          `json:"exclusiveMinimum,omitempty" yaml:"exclusiveMinimum,omitempty"`
		Maximum              any           `json:"maximum,omitempty" yaml:"maximum,omitempty"`
		ExclMaximum          bool          `json:"exclusiveMaximum,omitempty" yaml:"exclusiveMaximum,omitempty"`
		MultipleOf           any           `json:"multipleOf,omitempty" yaml:"multipleOf,omitempty"`
		Items                *Schema       `json:"items,omitempty" yaml:"items,omitempty"`
		MinItems             uint32        `json:"minItems,omitempty" yaml:"minItems,omitempty"`
		MaxItems             uint32        `json:"maxItems,omitempty" yaml:"maxItems,omitempty"`
		UniqueItems          bool          `json:"uniqueItems,omitempty" yaml:"uniqueItems,omitempty"`
		MinLength            uint32        `json:"minLength,omitempty" yaml:"minLength,omitempty"`
		MaxLength            uint32        `json:"maxLength,omitempty" yaml:"maxLength,omitempty"`
		Pattern              string        `json:"pattern,omitempty" yaml:"pattern,omitempty"`
		Required             []string      `json:"required,omitempty" yaml:"required,omitempty"`
		Properties           SchemaMap     `json:"properties,omitempty" yaml:"properties,omitempty"`
		AdditionalProperties *BoolOrSchema `json:"additionalProperties,omitempty" yaml:"additionalProperties,omitempty"`
		PatternProperties    SchemaMap     `json:"patternProperties,omitempty" yaml:"patternProperties,omitempty"`
	}

	Type   string
	Format string

	Schemas   []Schema
	SchemaMap map[string]Schema

	BoolOrSchema struct {
		Bool   bool
		Schema *Schema
	}

	Schemater interface {
		Schema() Schema
	}
)

const (
	Array   Type = "array"
	Boolean Type = "boolean"
	Integer Type = "integer"
	Null    Type = "null"
	Number  Type = "number"
	Object  Type = "object"
	String  Type = "string"
)

func SchemaFor[T any]() Schema {
	return SchemaOf(reflect.TypeFor[T]())
}

func SchemaOf(t reflect.Type) Schema {
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	var inst = reflect.New(t).Elem()
	if sch, ok := inst.Interface().(Schemater); ok {
		return sch.Schema()
	}

	switch t.Kind() {
	case reflect.Array:
		items := SchemaOf(t.Elem())

		return Schema{
			Type:     Array,
			Items:    &items,
			MinItems: uint32(t.Len()),
			MaxItems: uint32(t.Len()),
		}
	case reflect.Bool:
		return Schema{
			Type: Boolean,
		}
	case reflect.Float32:
		return Schema{
			Type:    Number,
			Minimum: -math.MaxFloat32,
			Maximum: math.MaxFloat32,
		}
	case reflect.Float64:
		return Schema{
			Type:    Number,
			Minimum: -math.MaxFloat64,
			Maximum: math.MaxFloat64,
		}
	case reflect.Slice:
		items := SchemaOf(t.Elem())

		return Schema{
			Type:  Array,
			Items: &items,
		}
	default:
		panic(fmt.Errorf("cannot represent a %s as a json schema", t.String()))
	}
}

func (v BoolOrSchema) MarshalJSON() ([]byte, error) {
	if v.Schema != nil {
		return json.Marshal(v.Schema)
	}

	return json.Marshal(v.Bool)
}

func (v *BoolOrSchema) UnmarshalJSON(data []byte) error {
	var schema Schema

	if json.Unmarshal(data, &schema) == nil {
		v.Schema = &schema
		return nil
	}

	return json.Unmarshal(data, &v.Bool)
}

func (v BoolOrSchema) MarshalYAML() (any, error) {
	var (
		node yaml.Node
		err  error
	)

	if v.Schema != nil {
		err = node.Encode(v.Schema)
	} else {
		err = node.Encode(v.Bool)
	}

	return node, err
}

func (v *BoolOrSchema) UnmarshalYAML(node *yaml.Node) error {
	var schema Schema

	if node.Decode(&schema) == nil {
		v.Schema = &schema
		return nil
	}

	return node.Decode(&v.Bool)
}

var (
	_ json.Marshaler   = BoolOrSchema{}
	_ json.Unmarshaler = (*BoolOrSchema)(nil)
	_ yaml.Marshaler   = BoolOrSchema{}
	_ yaml.Unmarshaler = (*BoolOrSchema)(nil)
)
