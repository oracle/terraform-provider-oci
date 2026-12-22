package dif

import (
	"sort"
	"strings"

	oci_dif "github.com/oracle/oci-go-sdk/v65/dif"

	tf_export "github.com/oracle/terraform-provider-oci/internal/commonexport"
)

func init() {
	exportDifStackHints.FindResourcesOverrideFn = findDifStacks
	tf_export.RegisterCompartmentGraphs("dif", difResourceGraph)
}

// Custom overrides for generating composite IDs within the resource discovery framework

func findDifStacks(ctx *tf_export.ResourceDiscoveryContext, tfMeta *tf_export.TerraformResourceAssociation, parent *tf_export.OCIResource, resourceGraph *tf_export.TerraformResourceGraph) ([]*tf_export.OCIResource, error) {
	ctx.CtxLock.Lock()
	targeted := len(ctx.ExpectedResourceIds) > 0
	_, parentTargeted := ctx.ExpectedResourceIds[parent.Id]
	ids := []string{}
	for id := range ctx.ExpectedResourceIds {
		if strings.HasPrefix(id, "ocid1.difstack.") {
			ids = append(ids, id)
		}
	}
	ctx.CtxLock.Unlock()
	if !targeted || parentTargeted {
		return tf_export.FindResourcesGeneric(ctx, tfMeta, parent, resourceGraph)
	}

	sort.Strings(ids)
	resources := []*tf_export.OCIResource{}
	for _, id := range ids {
		association := *tfMeta
		association.DatasourceQueryParams = make(map[string]string, len(tfMeta.DatasourceQueryParams)+1)
		for name, value := range tfMeta.DatasourceQueryParams {
			association.DatasourceQueryParams[name] = value
		}
		// Apply explicit IDs before generic discovery refreshes unrelated list entries.
		association.DatasourceQueryParams["id"] = "'" + id + "'"
		found, err := tf_export.FindResourcesGeneric(ctx, &association, parent, resourceGraph)
		if err != nil {
			return nil, err
		}
		resources = append(resources, found...)
	}
	return resources, nil
}

// Hints for discovering and exporting this resource to configuration and state files
var exportDifStackHints = &tf_export.TerraformResourceHints{
	ResourceClass:          "oci_dif_stack",
	DatasourceClass:        "oci_dif_stacks",
	DatasourceItemsAttr:    "stack_collection",
	IsDatasourceCollection: true,
	ResourceAbbreviation:   "stack",
	RequireResourceRefresh: true,
	DiscoverableLifecycleStates: []string{
		string(oci_dif.StackLifecycleStateActive),
		string(oci_dif.StackLifecycleStateNeedsAttention),
	},
}

var difResourceGraph = tf_export.TerraformResourceGraph{
	"oci_identity_compartment": {
		{TerraformResourceHints: exportDifStackHints},
	},
}
