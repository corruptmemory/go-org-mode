package org

import "reflect"

// Walk visits root and every node beneath it, calling fn for each.
// Returning false from fn skips that node's children.
//
// Visit order is UNSPECIFIED. Sort by SpanOf if you need document order.
func Walk(root Node, fn func(n Node) bool) {
	if root == nil {
		return
	}
	walkValue(reflect.ValueOf(root), fn)
}

var nodeInterface = reflect.TypeOf((*Node)(nil)).Elem()

// walkValue descends v reflectively — pointers, interfaces, struct fields,
// slices — calling fn on every value that implements Node. Reflection rather
// than a per-type switch means a node type added to ast.go is reached without
// anyone remembering to update this file; TestWalkExhaustive holds that
// property against the corpus.
//
// The embedded Span and Affiliated structs do not implement Node, so they are
// descended through (Affiliated.Caption holds real inline objects) but never
// themselves visited.
func walkValue(v reflect.Value, fn func(n Node) bool) {
	switch v.Kind() {
	case reflect.Interface, reflect.Pointer:
		if v.IsNil() {
			return
		}
	}
	// All node types implement Node on the pointer receiver, and interface
	// values are unwrapped below before this check, so each node is visited
	// exactly once — at its concrete *T.
	if v.Kind() != reflect.Interface && v.Type().Implements(nodeInterface) {
		if !fn(v.Interface().(Node)) {
			return
		}
	}
	switch v.Kind() {
	case reflect.Interface, reflect.Pointer:
		walkValue(v.Elem(), fn)
	case reflect.Struct:
		t := v.Type()
		for i := 0; i < v.NumField(); i++ {
			// Unexported fields cannot be read via Interface(); skip them
			// rather than panic. (None exist in ast.go today.)
			if !t.Field(i).IsExported() {
				continue
			}
			walkValue(v.Field(i), fn)
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			walkValue(v.Index(i), fn)
		}
	}
}
