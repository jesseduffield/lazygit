// Copyright 2013 Dario Castañé. All rights reserved.
// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Based on src/pkg/reflect/deepequal.go from official
// golang's stdlib.

package mergo

import (
	"errors"
	"reflect"
)

// Errors reported by Mergo when it finds invalid arguments.
var (
	ErrNilArguments                = errors.New("src and dst must not be nil")
	ErrDifferentArgumentsTypes     = errors.New("src and dst must be of same type")
	ErrNotSupported                = errors.New("only structs, maps, and slices are supported")
	ErrExpectedMapAsDestination    = errors.New("dst was expected to be a map")
	ErrExpectedStructAsDestination = errors.New("dst was expected to be a struct")
	ErrNonPointerArgument          = errors.New("dst must be a pointer")
)

// From src/pkg/encoding/json/encode.go.
func isEmptyValue(v reflect.Value, shouldDereference bool) bool {
	type pointerIdentity struct {
		typ  reflect.Type
		addr uintptr
	}
	var seen map[pointerIdentity]struct{}
	var passedPointer bool
	for v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
		if v.IsNil() {
			return true
		}
		if !shouldDereference {
			return false
		}
		// A dereference cycle must revisit a pointer: an interface cannot
		// directly contain another interface. Treat a cycle as non-empty.
		if v.Kind() == reflect.Pointer && !passedPointer {
			// Skip tracking the first pointer. Any cycle will revisit a
			// pointer again, and a single indirection needs no map.
			passedPointer = true
		} else if v.Kind() == reflect.Pointer {
			if seen == nil {
				seen = make(map[pointerIdentity]struct{})
			}
			id := pointerIdentity{v.Type(), v.Pointer()}
			if _, ok := seen[id]; ok {
				return false
			}
			seen[id] = struct{}{}
		}
		v = v.Elem()
	}

	switch v.Kind() {
	case reflect.Array, reflect.Map, reflect.Slice, reflect.String:
		return v.Len() == 0
	case reflect.Bool:
		return !v.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return v.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return v.Float() == 0
	case reflect.Func:
		return v.IsNil()
	case reflect.Invalid:
		return true
	}
	return false
}

func resolveValues(dst, src interface{}) (vDst, vSrc reflect.Value, err error) {
	if dst == nil || src == nil {
		err = ErrNilArguments
		return
	}
	dstValue := reflect.ValueOf(dst)
	if dstValue.Kind() == reflect.Pointer && dstValue.IsNil() {
		err = ErrNilArguments
		return
	}
	vDst = dstValue.Elem()
	if vDst.Kind() != reflect.Struct && vDst.Kind() != reflect.Map && vDst.Kind() != reflect.Slice {
		err = ErrNotSupported
		return
	}
	vSrc = reflect.ValueOf(src)
	// We check if vSrc is a pointer to dereference it.
	if vSrc.Kind() == reflect.Pointer {
		if vSrc.IsNil() {
			err = ErrNilArguments
			return
		}
		vSrc = vSrc.Elem()
	}
	return
}
