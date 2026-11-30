package provider

import (
	"context"
	"reflect"
	"sort"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	tfTypes "github.com/opalsecurity/terraform-provider-opal/v3/internal/provider/types"
)

// TestListResultTypesMatchSchema catches the EPRD-5842 class of failure:
// Speakeasy leaves a field on the opal_group_list / opal_resources_list
// results schema but drops it from types.Group / types.Resource (or the
// reverse), so plan fails with a Value Conversion Error. Checks both
// directions and recurses into nested objects.
func TestListResultTypesMatchSchema(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("group_list", func(t *testing.T) {
		t.Parallel()
		assertResultAttrsMatchStruct(t, ctx, NewGroupListDataSource(), "results", tfTypes.Group{})
	})
	t.Run("resources_list", func(t *testing.T) {
		t.Parallel()
		assertResultAttrsMatchStruct(
			t,
			ctx,
			NewResourcesListDataSource(),
			"results",
			tfTypes.Resource{},
		)
	})
}

func assertResultAttrsMatchStruct(
	t *testing.T,
	ctx context.Context,
	ds datasource.DataSource,
	resultsAttr string,
	sample any,
) {
	t.Helper()

	resp := &datasource.SchemaResponse{}
	ds.Schema(ctx, datasource.SchemaRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("schema diagnostics: %v", resp.Diagnostics)
	}

	results, ok := resp.Schema.Attributes[resultsAttr]
	if !ok {
		t.Fatalf("schema missing %q attribute", resultsAttr)
	}
	assertSchemaAndStructMatch(
		t,
		resultsAttr,
		nestedObjectAttrs(t, resultsAttr, results),
		reflect.TypeOf(sample),
	)
}

func nestedObjectAttrs(
	t *testing.T,
	name string,
	attr schema.Attribute,
) map[string]schema.Attribute {
	t.Helper()
	switch a := attr.(type) {
	case schema.ListNestedAttribute:
		return a.NestedObject.Attributes
	case schema.SetNestedAttribute:
		return a.NestedObject.Attributes
	case schema.SingleNestedAttribute:
		return a.Attributes
	default:
		t.Fatalf("%q is %T, want nested attribute", name, attr)
		return nil
	}
}

func assertSchemaAndStructMatch(
	t *testing.T,
	path string,
	attrs map[string]schema.Attribute,
	typ reflect.Type,
) {
	t.Helper()

	typ = derefType(typ)
	if typ.Kind() != reflect.Struct {
		t.Fatalf("%s: expected struct type, got %s", path, typ)
	}

	fields := tfsdkFields(typ)
	schemaNames := sortedKeys(attrs)
	structNames := sortedKeys(fields)

	var schemaOnly, structOnly []string
	for _, name := range schemaNames {
		if _, ok := fields[name]; !ok {
			schemaOnly = append(schemaOnly, name)
		}
	}
	for _, name := range structNames {
		if _, ok := attrs[name]; !ok {
			structOnly = append(structOnly, name)
		}
	}
	if len(schemaOnly) > 0 || len(structOnly) > 0 {
		t.Fatalf(
			"%s: schema↔struct mismatch\n  schema-only: %v\n  struct-only: %v\n  schema: %v\n  struct: %v",
			path,
			schemaOnly,
			structOnly,
			schemaNames,
			structNames,
		)
	}

	for name, attr := range attrs {
		fieldTyp, ok := fields[name]
		if !ok {
			continue
		}
		nestedAttrs, isNested := nestedAttrsIfAny(attr)
		if !isNested {
			continue
		}
		elemTyp, ok := nestedElemType(fieldTyp)
		if !ok {
			t.Fatalf(
				"%s.%s: schema is nested but struct field type %s has no nested struct element",
				path,
				name,
				fieldTyp,
			)
		}
		assertSchemaAndStructMatch(t, path+"."+name, nestedAttrs, elemTyp)
	}
}

func nestedAttrsIfAny(attr schema.Attribute) (map[string]schema.Attribute, bool) {
	switch a := attr.(type) {
	case schema.ListNestedAttribute:
		return a.NestedObject.Attributes, true
	case schema.SetNestedAttribute:
		return a.NestedObject.Attributes, true
	case schema.SingleNestedAttribute:
		return a.Attributes, true
	case schema.MapNestedAttribute:
		return a.NestedObject.Attributes, true
	default:
		return nil, false
	}
}

func nestedElemType(t reflect.Type) (reflect.Type, bool) {
	t = derefType(t)
	switch t.Kind() {
	case reflect.Struct:
		return t, true
	case reflect.Slice, reflect.Array, reflect.Map:
		return nestedElemType(t.Elem())
	default:
		return nil, false
	}
}

func tfsdkFields(t reflect.Type) map[string]reflect.Type {
	t = derefType(t)
	out := make(map[string]reflect.Type, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		tag := f.Tag.Get("tfsdk")
		if tag == "" || tag == "-" {
			continue
		}
		out[tag] = f.Type
	}
	return out
}

func derefType(t reflect.Type) reflect.Type {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return t
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
