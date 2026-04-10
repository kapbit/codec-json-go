// Package codec provides a JSON-based implementation of the Kapbit codec
// interface.
//
// It enables the encoding and decoding of workflow primitives (Inputs, Outcomes,
// and Results) using JSON.
package codec

import (
	"reflect"

	cdc "github.com/kapbit/codec-go"
)

// NewCodec creates a new Codec instance that utilizes JSON for serialization.
//
// It accepts slices of reflect.Type representing the expected Input, Outcome,
// and Result types, enabling the codec to properly marshal and unmarshal
// typed workflow data.
func NewCodec(input []reflect.Type, outcome []reflect.Type,
	result []reflect.Type,
) cdc.Codec {
	ser := NewPayloadSerializer(input, outcome, result, JSONSerializer{})
	return cdc.NewCodec(ser)
}
