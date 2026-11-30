package provider

import (
	"context"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	tfTypes "github.com/opalsecurity/terraform-provider-opal/v3/internal/provider/types"
)

// TestListResultTypesMatchSchema catches the EPRD-5842 class of failure:
// Speakeasy leaves configuration_template_id (or any other field) on the
// opal_group_list / opal_resources_list results schema but drops it from
// types.Group / types.Resource, so plan fails with a Value Conversion Error.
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
	listAttr, ok := results.(schema.ListNestedAttribute)
	if !ok {
		// Speakeasy may emit SetNestedAttribute for some lists.
		setAttr, setOK := results.(schema.SetNestedAttribute)
		if !setOK {
			t.Fatalf(
				"%q is %T, want ListNestedAttribute or SetNestedAttribute",
				resultsAttr,
				results,
			)
		}
		assertObjectAttrsCoveredByStruct(t, setAttr.NestedObject.Attributes, sample)
		return
	}
	assertObjectAttrsCoveredByStruct(t, listAttr.NestedObject.Attributes, sample)
}

func assertObjectAttrsCoveredByStruct(
	t *testing.T,
	attrs map[string]schema.Attribute,
	sample any,
) {
	t.Helper()

	structTags := tfsdkTags(reflect.TypeOf(sample))
	var missing []string
	for name := range attrs {
		if _, ok := structTags[name]; !ok {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		t.Fatalf(
			"schema defines fields not present on %T (tfsdk tags): %v\nstruct has: %v",
			sample,
			missing,
			structTags,
		)
	}
}

func tfsdkTags(t reflect.Type) map[string]struct{} {
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	out := make(map[string]struct{}, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		tag := t.Field(i).Tag.Get("tfsdk")
		if tag == "" || tag == "-" {
			continue
		}
		out[tag] = struct{}{}
	}
	return out
}
