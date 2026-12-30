// Copyright 2014 Dario Castañé. All rights reserved.
// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Based on src/pkg/reflect/deepequal.go from official
// golang's stdlib.

package mergo

import (
	"fmt"
	"reflect"
	"unicode"
	"unicode/utf8"
)

func changeInitialCase(s string, mapper func(rune) rune) string {
	if s == "" {
		return s
	}
	r, n := utf8.DecodeRuneInString(s)
	return string(mapper(r)) + s[n:]
}

func isExported(field reflect.StructField) bool {
	r, _ := utf8.DecodeRuneInString(field.Name)
	return r >= 'A' && r <= 'Z'
}

// Traverses recursively both values, assigning src's fields values to dst.
// The map argument tracks comparisons that have already been seen, which allows
// short circuiting on recursive types.
func deepMap(dst, src reflect.Value, visited *mergeVisits, depth int, config *Config) (err error) {
	overwrite := config.Overwrite
	if dst.CanAddr() && visited.seenAddress(dst) {
		return nil
	}
	zeroValue := reflect.Value{}
	switch dst.Kind() {
	case reflect.Map:
		dstMap, ok := dst.Interface().(map[string]interface{})
		if !ok {
			return ErrExpectedMapAsDestination
		}
		for i, n := 0, src.NumField(); i < n; i++ {
			srcType := src.Type()
			field := srcType.Field(i)
			if !isExported(field) {
				continue
			}
			fieldName := field.Name
			fieldName = changeInitialCase(fieldName, unicode.ToLower)
			if _, ok := dstMap[fieldName]; !ok || (!isEmptyValue(reflect.ValueOf(src.Field(i).Interface()), !config.ShouldNotDereference) && overwrite) || config.overwriteWithEmptyValue {
				if dstMap == nil {
					dstMap = make(map[string]interface{})
					dst.Set(reflect.ValueOf(dstMap))
				}
				dstMap[fieldName] = src.Field(i).Interface()
			}
		}
	case reflect.Pointer, reflect.Struct:
		srcMap, ok := src.Interface().(map[string]interface{})
		if !ok {
			return ErrNotSupported
		}
		if dst.Kind() == reflect.Pointer {
			if dst.Type().Elem().Kind() != reflect.Struct {
				return ErrExpectedStructAsDestination
			}
			if dst.IsNil() {
				dst.Set(reflect.New(dst.Type().Elem()))
			}
			dst = dst.Elem()
		}
		for key := range srcMap {
			config.overwriteWithEmptyValue = true
			srcValue := srcMap[key]
			fieldName := changeInitialCase(key, unicode.ToUpper)
			dstElement := dst.FieldByName(fieldName)
			if dstElement == zeroValue {
				// We discard it because the field doesn't exist.
				continue
			}
			srcElement := reflect.ValueOf(srcValue)
			dstKind := dstElement.Kind()
			srcKind := srcElement.Kind()
			if srcKind == reflect.Pointer && dstKind != reflect.Pointer {
				srcElement = srcElement.Elem()
				// A nil pointer has no element. A pointer to a nil interface
				// has an element but no dynamic type.
				if !srcElement.IsValid() || (srcElement.Kind() == reflect.Interface && srcElement.IsNil()) {
					continue
				}
				srcKind = reflect.TypeOf(srcElement.Interface()).Kind()
			}

			if !srcElement.IsValid() {
				continue
			}
			if srcKind == dstKind {
				if err = deepMergeValue(dstElement, srcElement, visited, depth+1, config, fieldName); err != nil {
					return
				}
			} else if dstKind == reflect.Interface && dstElement.Kind() == reflect.Interface {
				if err = deepMerge(dstElement, srcElement, visited, depth+1, config); err != nil {
					return
				}
			} else if srcKind == reflect.Map && (dstKind == reflect.Struct || dstKind == reflect.Pointer) {
				if err = deepMap(dstElement, srcElement, visited, depth+1, config); err != nil {
					return
				}
			} else {
				return fmt.Errorf("type mismatch on %s field: found %v, expected %v", fieldName, srcKind, dstKind)
			}
		}
	}
	return
}

// Build the whole slice before deepMerge can change the destination.
func mapSliceElements(t reflect.Type, src reflect.Value) (reflect.Value, error) {
	if src.IsNil() {
		return reflect.Zero(t), nil
	}
	out := reflect.MakeSlice(t, src.Len(), src.Len())
	elem := t.Elem()
	for i := 0; i < src.Len(); i++ {
		v := src.Index(i).Elem()
		if !v.IsValid() {
			switch elem.Kind() {
			case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice, reflect.UnsafePointer:
				continue
			}
			return reflect.Value{}, fmt.Errorf("element %d: nil is not assignable to %v", i, elem)
		}
		if !v.Type().AssignableTo(elem) {
			return reflect.Value{}, fmt.Errorf("element %d: %v is not assignable to %v", i, v.Type(), elem)
		}
		out.Index(i).Set(v)
	}
	return out, nil
}

// Map sets fields' values in dst from src.
// src can be a map with string keys or a struct. dst must be the opposite:
// if src is a map, dst must be a valid pointer to struct. If src is a struct,
// dst must be map[string]interface{}.
// It won't merge unexported (private) fields and will do recursively
// any exported field.
// If dst is a map, keys will be src fields' names in lower camel case.
// Missing key in src that doesn't match a field in dst will be skipped. This
// doesn't apply if dst is a map.
// For replacement and append, Map accepts []any when each element is
// assignable to the destination element type. A nil element requires a
// type that admits nil. An incompatible element leaves that slice unchanged.
// Matching transformers receive the original source. WithSliceDeepCopy
// on its own visits only overlapping indices without this conversion.
// When mapping a map into a struct, v1 enables empty-value handling for
// matched fields. Even without WithOverride, this can clear a pointer from
// a typed nil or delete destination-only keys in a map field. Use
// WithPreserveMissingMapKeys to prevent that key deletion.
// This is separated method from Merge because it is cleaner and it keeps sane
// semantics: merging equal types, mapping different (restricted) types.
func Map(dst, src interface{}, opts ...func(*Config)) error {
	return _map(dst, src, opts...)
}

// MapWithOverwrite will do the same as Map except that non-empty dst attributes will be overridden by
// non-empty src attribute values.
// Deprecated: Use Map(…) with WithOverride
func MapWithOverwrite(dst, src interface{}, opts ...func(*Config)) error {
	return _map(dst, src, append(opts, WithOverride)...)
}

func _map(dst, src interface{}, opts ...func(*Config)) error {
	if dst != nil && reflect.ValueOf(dst).Kind() != reflect.Pointer {
		return ErrNonPointerArgument
	}
	var (
		vDst, vSrc reflect.Value
		err        error
	)
	config := &Config{}

	for _, opt := range opts {
		opt(config)
	}

	if vDst, vSrc, err = resolveValues(dst, src); err != nil {
		return err
	}
	// To be friction-less, we redirect equal-type arguments
	// to deepMerge. Only because arguments can be anything.
	if vSrc.Kind() == vDst.Kind() {
		if vSrc.Kind() == reflect.Map && !vSrc.Type().Key().AssignableTo(vDst.Type().Key()) {
			return ErrDifferentArgumentsTypes
		}
		return deepMerge(vDst, vSrc, &mergeVisits{}, 0, config)
	}
	switch vSrc.Kind() {
	case reflect.Struct:
		if vDst.Kind() != reflect.Map {
			return ErrExpectedMapAsDestination
		}
	case reflect.Map:
		if vDst.Kind() != reflect.Struct {
			return ErrExpectedStructAsDestination
		}
	default:
		return ErrNotSupported
	}
	return deepMap(vDst, vSrc, &mergeVisits{}, 0, config)
}
