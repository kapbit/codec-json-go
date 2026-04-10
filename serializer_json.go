package codec

import (
	"encoding/json"
)

// JSONSerializer is a wrapper around the standard encoding/json package,
// implementing the cdc.Serializer interface.
type JSONSerializer struct{}

func (s JSONSerializer) Marshal(v any) (bs []byte, err error) {
	return json.Marshal(v)
}

func (s JSONSerializer) Unmarshal(bs []byte, v any) (err error) {
	return json.Unmarshal(bs, v)
}
