package schema

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
)

type (
	SchemaDefs struct {
		path string
		typs map[reflect.Type]string
		nams map[string]Schema
	}
)

func NewSchemaDefs(path string) SchemaDefs {
	return SchemaDefs{
		path: path,
		typs: make(map[reflect.Type]string),
		nams: make(map[string]Schema),
	}
}

func (d SchemaDefs) Names() []string {
	res := make([]string, 0, len(d.nams))

	for name := range maps.Keys(d.nams) {
		res = append(res, name)
	}

	slices.Sort(res)
	return res
}

func (d SchemaDefs) Name(name string) (Schema, bool) {
	res, ok := d.nams[name]
	return res, ok
}

func (d SchemaDefs) Ref(ref string) (Schema, bool) {
	rest, ok := strings.CutPrefix(ref, d.path)
	if !ok {
		return Schema{}, false
	}

	rest, ok = strings.CutPrefix(rest, "/")
	if !ok {
		return Schema{}, false
	}

	res, fnd := d.nams[rest]
	return res, fnd
}

func (d SchemaDefs) RefOf(t reflect.Type) string {
	name, ok := d.typs[t]
	if !ok {
		return ""
	}

	return fmt.Sprintf("%s/%s", d.path, name)
}

func (d *SchemaDefs) Add(name string, t reflect.Type) error {
	// first, register the name to accomodate recursive schemas
	if name == "" {
		return fmt.Errorf("schema reference must not be empty")
	}

	if prev, fnd := d.typs[t]; fnd {
		return fmt.Errorf("type '%s' already declared as '%s'", t.String(), prev)
	}

	if _, fnd := d.nams[name]; fnd {
		return fmt.Errorf("schema '%s' already declared", name)
	}

	d.typs[t] = name

	sch, err := SchemaOf(t, d, true)
	if err != nil {
		return err
	}

	d.nams[name] = sch
	return nil
}
