package request

import (
	"bytes"
	"encoding/json"
)

// Optional distinguishes between an omitted JSON field (Set == false),
// an explicit JSON null (Set == true, Value == nil), and a present value
// (Set == true, Value != nil).
type Optional[T any] struct {
	Set   bool
	Value *T
}

func (o *Optional[T]) UnmarshalJSON(data []byte) error {
	o.Set = true
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		o.Value = nil
		return nil
	}

	var v T
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	o.Value = &v
	return nil
}
