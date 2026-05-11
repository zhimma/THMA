package datatype

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

type JSONMap map[string]any

func (m JSONMap) Value() (driver.Value, error) {
	if m == nil {
		return []byte("{}"), nil
	}
	raw, err := json.Marshal(map[string]any(m))
	if err != nil {
		return nil, err
	}
	return raw, nil
}

func (m *JSONMap) Scan(value any) error {
	if m == nil {
		return fmt.Errorf("datatype.JSONMap: Scan on nil receiver")
	}
	if value == nil {
		*m = JSONMap{}
		return nil
	}

	var raw []byte
	switch v := value.(type) {
	case []byte:
		raw = v
	case string:
		raw = []byte(v)
	default:
		return fmt.Errorf("datatype.JSONMap: unsupported Scan type %T", value)
	}
	if len(raw) == 0 {
		*m = JSONMap{}
		return nil
	}

	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return err
	}
	*m = JSONMap(decoded)
	return nil
}

type JSONSlice []string

func (s JSONSlice) Value() (driver.Value, error) {
	if s == nil {
		return []byte("[]"), nil
	}
	raw, err := json.Marshal([]string(s))
	if err != nil {
		return nil, err
	}
	return raw, nil
}

func (s *JSONSlice) Scan(value any) error {
	if s == nil {
		return fmt.Errorf("datatype.JSONSlice: Scan on nil receiver")
	}
	if value == nil {
		*s = JSONSlice{}
		return nil
	}

	var raw []byte
	switch v := value.(type) {
	case []byte:
		raw = v
	case string:
		raw = []byte(v)
	default:
		return fmt.Errorf("datatype.JSONSlice: unsupported Scan type %T", value)
	}
	if len(raw) == 0 {
		*s = JSONSlice{}
		return nil
	}

	var decoded []string
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return err
	}
	*s = JSONSlice(decoded)
	return nil
}
