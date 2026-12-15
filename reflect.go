package jsonrpc2

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"reflect"
)

var (
	contextType = reflect.TypeOf((*context.Context)(nil)).Elem()
	errorType   = reflect.TypeOf((*error)(nil)).Elem()
)

func makeReflectHandler(fn any) (Handler, error) {
	if fn == nil { return nil, fmt.Errorf("function cannot be nil") }
	function := reflect.ValueOf(fn)
	typeOfFunction := function.Type()
	if typeOfFunction.Kind() != reflect.Func { return nil, fmt.Errorf("expected a function, got %s", typeOfFunction.Kind()) }
	if function.IsNil() { return nil, fmt.Errorf("function cannot be a typed nil") }
	if typeOfFunction.IsVariadic() { return nil, fmt.Errorf("variadic functions are not supported") }
	firstParam := 0
	hasContext := typeOfFunction.NumIn() > 0 && typeOfFunction.In(0) == contextType
	if hasContext { firstParam = 1 }
	if typeOfFunction.NumOut() > 2 { return nil, fmt.Errorf("function may return at most two values") }
	if typeOfFunction.NumOut() == 2 && typeOfFunction.Out(1) != errorType {
		return nil, fmt.Errorf("second return value must be error")
	}
	paramTypes := make([]reflect.Type, 0, typeOfFunction.NumIn()-firstParam)
	for i := firstParam; i < typeOfFunction.NumIn(); i++ { paramTypes = append(paramTypes, typeOfFunction.In(i)) }
	return func(ctx context.Context, raw json.RawMessage) (any, error) {
		args, err := decodeArguments(raw, paramTypes)
		if err != nil { return nil, invalidParamsError(err.Error()) }
		if hasContext { args = append([]reflect.Value{reflect.ValueOf(ctx)}, args...) }
		outputs := function.Call(args)
		switch len(outputs) {
		case 0: return nil, nil
		case 1:
			if typeOfFunction.Out(0) == errorType {
				if outputs[0].IsNil() { return nil, nil }
				return nil, outputs[0].Interface().(error)
			}
			return outputs[0].Interface(), nil
		case 2:
			if !outputs[1].IsNil() { return nil, outputs[1].Interface().(error) }
			return outputs[0].Interface(), nil
		default: return nil, fmt.Errorf("unsupported function return signature")
		}
	}, nil
}

func decodeArguments(raw json.RawMessage, paramTypes []reflect.Type) ([]reflect.Value, error) {
	if len(paramTypes) == 0 {
		if len(raw) == 0 { return nil, nil }
		trimmed := bytes.TrimSpace(raw)
		if string(trimmed) == "[]" || string(trimmed) == "{}" { return nil, nil }
		return nil, fmt.Errorf("method takes no parameters")
	}
	if len(raw) == 0 { return nil, fmt.Errorf("missing params") }
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 { return nil, fmt.Errorf("missing params") }
	if trimmed[0] == '[' {
		var values []json.RawMessage
		if err := json.Unmarshal(trimmed, &values); err != nil { return nil, fmt.Errorf("params must be a valid array: %w", err) }
		if len(values) != len(paramTypes) { return nil, fmt.Errorf("expected %d positional parameter(s), got %d", len(paramTypes), len(values)) }
		args := make([]reflect.Value, len(paramTypes))
		for i := range paramTypes {
			value, err := decodeValue(values[i], paramTypes[i])
			if err != nil { return nil, fmt.Errorf("parameter %d: %w", i, err) }
			args[i] = value
		}
		return args, nil
	}
	if len(paramTypes) != 1 {
		return nil, fmt.Errorf("named params require a method with one struct parameter; use a positional array for multiple parameters")
	}
	value, err := decodeValue(trimmed, paramTypes[0])
	if err != nil { return nil, err }
	return []reflect.Value{value}, nil
}

func decodeValue(raw json.RawMessage, target reflect.Type) (reflect.Value, error) {
	value := reflect.New(target)
	if err := json.Unmarshal(raw, value.Interface()); err != nil { return reflect.Value{}, err }
	return value.Elem(), nil
}
