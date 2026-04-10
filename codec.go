// Package codec implements a JSON codec.
package codec

import (
	"reflect"

	cdc "github.com/kapbit/codec-go"
)

// NewCodec creates a new JSON codec.
//
// Accepts all workflow related types, such as Input, Outcome, Result.
func NewCodec(input []reflect.Type, outcome []reflect.Type,
	result []reflect.Type,
) cdc.Codec {
	ser := NewPayloadSerializer(input, outcome, result, JSONSerializer{})
	return cdc.NewCodec(ser)
}
