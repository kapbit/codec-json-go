# codec-json-go: Kapbit JSON Codec

JSON-based implementation of the [Kapbit](https://github.com/kapbit/kapbit-go) 
codec interface.

## Usage

```go
import (
	"reflect"
	cdcjson "github.com/kapbit/codec-json-go"
)

// Define your workflow payload types.
var (
  inputs = []reflect.Type{
		reflect.TypeFor[WorkflowInput](),
	}
  outcomes = []reflect.Type{
		reflect.TypeFor[Step1Outcome](), reflect.TypeFor[Step2Outcome](),
	}
  results = []reflect.Type{
		reflect.TypeFor[WorkflowResult](),
	}
)

// Create the JSON codec.
codec := cdcjson.NewCodec(inputs, outcomes, results)
```
