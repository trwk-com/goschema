package schema

import (
	"encoding/json"
	"slices"
	"strings"
)

type (
	SchemaMap map[string]Schema
)

// Implemented just for the sake of sorting keys
func (m SchemaMap) MarshalJSON() ([]byte, error) {
	buf := strings.Builder{}
	buf.WriteByte('{')

	names := make([]string, 0, len(m))

	for name := range m {
		names = append(names, name)
	}

	slices.Sort(names)

	for idx, name := range names {
		if idx > 0 {
			buf.WriteByte(',')
		}

		sch := m[name]

		nd, err := json.Marshal(name)
		if err != nil {
			return []byte(buf.String()), err
		}

		buf.Write(nd)

		buf.WriteByte(':')

		schd, err := json.Marshal(sch)
		if err != nil {
			return []byte(buf.String()), err
		}

		buf.Write(schd)
	}

	buf.WriteByte('}')
	return []byte(buf.String()), nil
}

var (
	_ json.Marshaler = SchemaMap{}
)
