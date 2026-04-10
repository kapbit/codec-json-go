package codec

import (
	"reflect"

	cdc "github.com/kapbit/codec-go"
	wfl "github.com/kapbit/kapbit-go/workflow"
)

// PayloadSerializer handles the serialization and deserialization of workflow
// payloads (Input, Outcome, and Result) using typed serializers.
type PayloadSerializer struct {
	inputSer   cdc.TypedSerializer
	outcomeSer cdc.TypedSerializer
	resultSer  cdc.TypedSerializer
}

// NewPayloadSerializer creates a new PayloadSerializer with typed serializers
// for each workflow component.
func NewPayloadSerializer(input []reflect.Type, outcome []reflect.Type,
	result []reflect.Type, ser cdc.Serializer,
) PayloadSerializer {
	return PayloadSerializer{
		inputSer:   cdc.NewTypedSerializer(input, ser),
		outcomeSer: cdc.NewTypedSerializer(outcome, ser),
		resultSer:  cdc.NewTypedSerializer(result, ser),
	}
}

func (s PayloadSerializer) MarshalInput(input wfl.Input) ([]byte, error) {
	return s.inputSer.Marshal(input)
}

func (s PayloadSerializer) UnmarshalInput(bs []byte) (wfl.Input, error) {
	return s.inputSer.Unmarshal(bs)
}

func (s PayloadSerializer) MarshalOutcome(outcome wfl.Outcome) ([]byte, error) {
	return s.outcomeSer.Marshal(outcome)
}

func (s PayloadSerializer) UnmarshalOutcome(bs []byte) (wfl.Outcome, error) {
	outcome, err := s.outcomeSer.Unmarshal(bs)
	if outcome == nil {
		return nil, err
	}
	return outcome.(wfl.Outcome), err
}

func (s PayloadSerializer) MarshalResult(result wfl.Result) ([]byte, error) {
	return s.resultSer.Marshal(result)
}

func (s PayloadSerializer) UnmarshalResult(bs []byte) (wfl.Result, error) {
	return s.resultSer.Unmarshal(bs)
}
