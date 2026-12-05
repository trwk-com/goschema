package schema

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
)

type (
	SchemaDefs struct {
		typs map[reflect.Type]string
		nams map[string]Schema
	}
)

func NewSchemaDefs() SchemaDefs {
	return SchemaDefs{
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

func (d SchemaDefs) NameOf(t reflect.Type) string {
	return d.typs[t]
}

func (d SchemaDefs) Map() SchemaMap {
	res := make(SchemaMap, len(d.nams))

	for name, sch := range d.nams {
		res[name] = sch
	}

	return res
}

func (d *SchemaDefs) Add(name string, t reflect.Type, repo *SchemaRepo) error {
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

	sch, err := SchemaOf(t, repo, true)
	if err != nil {
		return err
	}

	d.nams[name] = sch
	return nil
}
