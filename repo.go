package schema

import (
	"fmt"
	"reflect"
	"strings"
)

type (
	SchemaRepo struct {
		paths map[string]*SchemaDefs
	}
)

func NewSchemaRepo() SchemaRepo {
	return SchemaRepo{
		paths: make(map[string]*SchemaDefs),
	}
}

func (r *SchemaRepo) Path(path string) *SchemaDefs {
	return r.paths[path]
}

func (r *SchemaRepo) Ref(ref string) (Schema, bool) {
	for path, defs := range r.paths {
		if name, ok := strings.CutPrefix(ref, path); ok {
			return defs.Name(name)
		}
	}

	return Schema{}, false
}

func (r *SchemaRepo) RefOf(t reflect.Type) string {
	for path, defs := range r.paths {
		if name := defs.NameOf(t); name != "" {
			return fmt.Sprintf("%s/%s", path, name)
		}
	}

	return ""
}

func (r *SchemaRepo) Add(path string, defs *SchemaDefs) error {
	if _, fnd := r.paths[path]; fnd {
		return fmt.Errorf("schema definitions for path '%s' already declared in this context", path)
	}

	r.paths[path] = defs
	return nil
}
