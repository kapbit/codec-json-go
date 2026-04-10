package codec

import (
	"encoding/json"
)

type JSONSerializer struct{}

func (s JSONSerializer) Marshal(v any) (bs []byte, err error) {
	return json.Marshal(v)
}

func (s JSONSerializer) Unmarshal(bs []byte, v any) (err error) {
	return json.Unmarshal(bs, v)
}
