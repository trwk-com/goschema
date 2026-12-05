package schema

import (
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"reflect"
	"strings"
	"time"
	"uuid"

	"go.yaml.in/yaml/v4"
)

type (
	Schema struct {
		Schema               string        `json:"$schema,omitempty" yaml:"$schema,omitempty"`
		ID                   string        `json:"$id,omitempty" yaml:"$id,omitempty"`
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
		Format               Format        `json:"format,omitempty" yaml:"format,omitempty"`
		MinLength            uint32        `json:"minLength,omitempty" yaml:"minLength,omitempty"`
		MaxLength            uint32        `json:"maxLength,omitempty" yaml:"maxLength,omitempty"`
		Pattern              string        `json:"pattern,omitempty" yaml:"pattern,omitempty"`
		Required             []string      `json:"required,omitempty" yaml:"required,omitempty"`
		Properties           SchemaMap     `json:"properties,omitempty" yaml:"properties,omitempty"`
		AdditionalProperties *BoolOrSchema `json:"additionalProperties,omitempty" yaml:"additionalProperties,omitempty"`
		PatternProperties    SchemaMap     `json:"patternProperties,omitempty" yaml:"patternProperties,omitempty"`
		Definitions          SchemaMap     `json:"definitions,omitempty" yaml:"definitions,omitempty"`
	}

	Type   string
	Format string

	Schemas   []Schema

	BoolOrSchema struct {
		Bool   bool
		Schema *Schema
	}

	Schemater interface {
		Schema(repo *SchemaRepo) Schema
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

const (
	Date     Format = "date"
	DateTime Format = "date-time"
	Int32    Format = "int32"
	Int64    Format = "int64"
	Time     Format = "time"
	Uri      Format = "uri"
	UUID     Format = "uuid"
)

func SchemaFor[T any](repo *SchemaRepo, noRef bool) (Schema, error) {
	return SchemaOf(reflect.TypeFor[T](), repo, noRef)
}

func SchemaOf(t reflect.Type, repo *SchemaRepo, noRef bool) (Schema, error) {
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	if repo != nil && !noRef {
		if ref := repo.RefOf(t); ref != "" {
			return Schema{Ref: ref}, nil
		}
	}

	var inst = reflect.New(t).Elem()
	if sch, ok := inst.Interface().(Schemater); ok {
		return sch.Schema(repo), nil
	}

	switch t {
	case timeType:
		return Schema{
			Type:   String,
			Format: DateTime,
		}, nil
	case urlType:
		return Schema{
			Type:   String,
			Format: Uri,
		}, nil
	case uuidType:
		return Schema{
			Type:   String,
			Format: UUID,
		}, nil
	}

	switch t.Kind() {
	case reflect.Array:
		items, err := SchemaOf(t.Elem(), repo, false)
		if err != nil {
			return Schema{}, err
		}

		return Schema{
			Type:     Array,
			Items:    &items,
			MinItems: uint32(t.Len()),
			MaxItems: uint32(t.Len()),
		}, nil
	case reflect.Bool:
		return Schema{
			Type: Boolean,
		}, nil
	case reflect.Float32:
		return Schema{
			Type:    Number,
			Minimum: -math.MaxFloat32,
			Maximum: math.MaxFloat32,
		}, nil
	case reflect.Float64:
		return Schema{
			Type:    Number,
			Minimum: -math.MaxFloat64,
			Maximum: math.MaxFloat64,
		}, nil
	case reflect.Int16:
		return Schema{
			Type:    Integer,
			Minimum: math.MinInt16,
			Maximum: math.MaxInt16,
		}, nil
	case reflect.Int32:
		return Schema{
			Type:    Integer,
			Minimum: math.MinInt32,
			Maximum: math.MaxInt32,
		}, nil
	case reflect.Int64:
		return Schema{
			Type:    Integer,
			Minimum: math.MinInt64,
			Maximum: math.MaxInt64,
		}, nil
	case reflect.Int8:
		return Schema{
			Type:    Integer,
			Minimum: math.MinInt8,
			Maximum: math.MaxInt8,
		}, nil
	case reflect.Map:
		// force the actual schema for the key since reference does not matter; type and pattern do
		key, err := SchemaOf(t.Key(), repo, true)
		if err != nil {
			return Schema{}, err
		}

		item, err := SchemaOf(t.Elem(), repo, false)
		if err != nil {
			return Schema{}, err
		}

		if key.Type != String {
			return Schema{}, fmt.Errorf("map key type must be a string")
		}

		if key.Pattern != "" {
			return Schema{
				Type: Object,
				PatternProperties: SchemaMap{
					key.Pattern: item,
				},
			}, nil
		}

		return Schema{
			Type: Object,
			AdditionalProperties: &BoolOrSchema{
				Schema: &item,
			},
		}, nil
	case reflect.Slice:
		items, err := SchemaOf(t.Elem(), repo, false)
		if err != nil {
			return Schema{}, err
		}

		return Schema{
			Type:  Array,
			Items: &items,
		}, nil
	case reflect.String:
		return Schema{
			Type: String,
		}, nil
	case reflect.Struct:
		var bases []Schema

		res := Schema{
			Type:       Object,
			Properties: make(SchemaMap),
		}

		for fld := range t.Fields() {
			if fld.IsExported() {
				tag := fld.Tag.Get("json")
				tag, opt := strings.CutSuffix(tag, ",omitempty")

				if tag == "-" {
					continue
				}

				if tag == "" && fld.Anonymous {
					base, err := SchemaOf(fld.Type, repo, false)
					if err != nil {
						return Schema{}, err
					}

					bases = append(bases, base)
				} else {
					if tag == "" {
						tag = fld.Name
					}

					if !opt {
						res.Required = append(res.Required, tag)
					}

					ftyp, err := SchemaOf(fld.Type, repo, false)
					if err != nil {
						return Schema{}, fmt.Errorf("error reflecting schema of field '%s': %s", fld.Name, err.Error())
					}

					res.Properties[tag] = ftyp
				}
			}
		}

		if len(bases) > 0 {
			return Schema{
				AllOf: append(bases, res),
			}, nil
		}

		return res, nil
	case reflect.Uint16:
		return Schema{
			Type:    Integer,
			Minimum: 0,
			Maximum: math.MaxUint16,
		}, nil
	case reflect.Uint32:
		return Schema{
			Type:    Integer,
			Minimum: 0,
			Maximum: math.MaxUint32,
		}, nil
	case reflect.Uint8:
		return Schema{
			Type:    Integer,
			Minimum: 0,
			Maximum: math.MaxUint8,
		}, nil
	default:
		return Schema{}, fmt.Errorf("cannot map %s to a json schema", t.String())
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
	timeType reflect.Type = reflect.TypeFor[time.Time]()
	urlType  reflect.Type = reflect.TypeFor[url.URL]()
	uuidType reflect.Type = reflect.TypeFor[uuid.UUID]()
)

var (
	_ json.Marshaler   = BoolOrSchema{}
	_ json.Unmarshaler = (*BoolOrSchema)(nil)
	_ yaml.Marshaler   = BoolOrSchema{}
	_ yaml.Unmarshaler = (*BoolOrSchema)(nil)
)
