// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package dif

import (
	"context"
	"fmt"
	"reflect"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	oci_dif "github.com/oracle/oci-go-sdk/v65/dif"
)

func (s *DifStackResourceCrud) mapToKafkaBrokerShapeUpdate(fieldKeyFormat string) (oci_dif.KafkaBrokerShape, error) {
	result := oci_dif.KafkaBrokerShape{}
	// The API requires the mutable shape values together, like legacy ShapeConfigUpdate.
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "node_count")); ok {
		tmp := value.(int)
		result.NodeCount = &tmp
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "ocpu_count")); ok {
		tmp := value.(int)
		result.OcpuCount = &tmp
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "storage_size_in_gbs")); ok {
		tmp := value.(int)
		result.StorageSizeInGbs = &tmp
	}
	return result, nil
}

func terraformCollectionList(value interface{}) []interface{} {
	switch collection := value.(type) {
	case *schema.Set:
		return collection.List()
	case []interface{}:
		return collection
	default:
		return nil
	}
}

// Generated ForceNew flags describe existing instances, not adding a service
// to an existing DIF Stack. Keep those constraints in CustomizeDiff instead.
func allowDifServiceAdditions(resource *schema.Resource) {
	constraints := map[string][][]string{}
	var collect func(*schema.Schema, []string) [][]string
	collect = func(field *schema.Schema, path []string) [][]string {
		var paths [][]string
		if len(path) == 0 && field.ForceNew {
			field.ForceNew = false
			if nested, ok := field.Elem.(*schema.Resource); ok {
				for name, child := range nested.Schema {
					if name != "import_request" && name != "update_task_schedules" && name != "data_assets" {
						child.ForceNew = true
					}
				}
			}
		}
		if field.ForceNew {
			paths = append(paths, append([]string{}, path...))
			field.ForceNew = false
		}
		if nested, ok := field.Elem.(*schema.Resource); ok {
			for name, child := range nested.Schema {
				paths = append(paths, collect(child, append(append([]string{}, path...), name))...)
			}
		}
		return paths
	}
	for _, block := range []string{"cache", "dataintegration", "enterpriseai", "managedkafka", "opensearch"} {
		constraints[block] = collect(resource.Schema[block], nil)
	}
	// Only the newly introduced cluster-creation fields need this adaptation;
	// retain the existing OKE/OMK schema flags from the baseline.
	for _, block := range []string{"oke", "omk"} {
		field := "new_" + block + "_details"
		constraints[block] = collect(resource.Schema[block].Elem.(*schema.Resource).Schema[field], []string{field})
	}
	// Preserve the baseline ADB/ObjectStorage fields; adapt only the new immutable blocks.
	for _, block := range []string{"adb", "objectstorage"} {
		constraints[block] = collect(resource.Schema[block].Elem.(*schema.Resource).Schema["external_data_lake"], []string{"external_data_lake"})
	}
	previous := resource.CustomizeDiff
	resource.CustomizeDiff = func(ctx context.Context, diff *schema.ResourceDiff, meta interface{}) error {
		if previous != nil {
			if err := previous(ctx, diff, meta); err != nil {
				return err
			}
		}
		for block, paths := range constraints {
			if !diff.HasChange(block) {
				continue
			}
			oldRaw, newRaw := diff.GetChange(block)
			if block == "cache" {
				before, after := cacheIdentityBlocks(oldRaw), cacheIdentityBlocks(newRaw)
				for _, path := range paths {
					if len(path) == 0 {
						continue
					}
					for id, oldChild := range before {
						if !strings.HasPrefix(id, path[0]+"#") {
							continue
						}
						if newChild, exists := after[id]; exists && !reflect.DeepEqual(difFieldValues(oldChild, path[1:]), difFieldValues(newChild, path[1:])) {
							return fmt.Errorf("cache %s instance %s field %s cannot be changed", path[0], id, strings.Join(path[1:], "."))
						}
					}
				}
				continue
			}
			oldBlocks := blocksByInstanceID(terraformCollectionList(oldRaw))
			newBlocks := blocksByInstanceID(terraformCollectionList(newRaw))
			for id, before := range oldBlocks {
				after, exists := newBlocks[id]
				if !exists {
					continue
				}
				for _, path := range paths {
					known := true
					for i, raw := range terraformCollectionList(newRaw) {
						item, _ := raw.(map[string]interface{})
						if item["instance_id"] == id && len(path) > 0 {
							known = diff.NewValueKnown(fmt.Sprintf("%s.%d.%s", block, i, path[0]))
						}
					}
					if !known {
						continue
					}
					if !reflect.DeepEqual(difFieldValues(before, path), difFieldValues(after, path)) {
						return fmt.Errorf("%s instance %s field %s cannot be changed", block, id, strings.Join(path, "."))
					}
				}
			}
		}
		return nil
	}
}

func difInstanceHasMutableChange(d *schema.ResourceData, block string, index int, fields ...string) bool {
	oldRaw, newRaw := d.GetChange(block)
	before := blocksByInstanceID(terraformCollectionList(oldRaw))
	after := terraformCollectionList(newRaw)
	if index >= len(after) {
		return false
	}
	item, ok := after[index].(map[string]interface{})
	if !ok {
		return false
	}
	id, _ := item["instance_id"].(string)
	if _, exists := before[id]; !exists {
		return false
	}
	for _, field := range fields {
		if d.HasChange(fmt.Sprintf("%s.%d.%s", block, index, field)) {
			return true
		}
	}
	return false
}

func cacheIdentityBlocks(raw interface{}) map[string]map[string]interface{} {
	result := map[string]map[string]interface{}{}
	for _, wrapper := range terraformCollectionList(raw) {
		item, ok := wrapper.(map[string]interface{})
		if !ok {
			continue
		}
		for _, group := range []string{"clusters", "users"} {
			for id, child := range blocksByInstanceID(terraformCollectionList(item[group])) {
				result[group+"#"+id] = child
			}
		}
	}
	return result
}

func cacheChanges(oldRaw, newRaw interface{}) (additions, deletions, updates bool) {
	before, after := cacheIdentityBlocks(oldRaw), cacheIdentityBlocks(newRaw)
	for key, value := range after {
		if old, exists := before[key]; !exists {
			additions = true
		} else if !reflect.DeepEqual(old, value) {
			updates = true
		}
	}
	for key := range before {
		if _, exists := after[key]; !exists {
			deletions = true
		}
	}
	return
}

func existingCacheInstances(stack *oci_dif.Stack) map[string]bool {
	result := map[string]bool{}
	if stack == nil {
		return result
	}
	for _, detail := range stack.ServiceDetails {
		if detail.ServiceType != nil && detail.InstanceId != nil {
			switch *detail.ServiceType {
			case "CACHE":
				result["clusters#"+*detail.InstanceId] = true
			case "CACHEUSER":
				result["users#"+*detail.InstanceId] = true
			}
		}
		if detail.AdditionalDetails != nil {
			for _, user := range detail.AdditionalDetails.UsersAttached {
				if user.InstanceId != nil {
					result["users#"+*user.InstanceId] = true
				}
			}
		}
	}
	return result
}

func filterCacheConfiguration(raw interface{}, existing map[string]bool) []interface{} {
	var result []interface{}
	for _, wrapper := range terraformCollectionList(raw) {
		item, ok := wrapper.(map[string]interface{})
		if !ok {
			continue
		}
		filtered := map[string]interface{}{}
		count := 0
		for _, group := range []string{"clusters", "users"} {
			var children []interface{}
			for _, child := range terraformCollectionList(item[group]) {
				if fields, ok := child.(map[string]interface{}); ok {
					id, _ := fields["instance_id"].(string)
					if existing[group+"#"+id] {
						children = append(children, child)
					}
				}
			}
			filtered[group] = children
			count += len(children)
		}
		if count > 0 {
			result = append(result, filtered)
		}
	}
	return result
}

func difFieldValues(value interface{}, path []string) interface{} {
	if len(path) == 0 {
		return value
	}
	if block, ok := value.(map[string]interface{}); ok {
		return difFieldValues(block[path[0]], path[1:])
	}
	if blocks, ok := value.([]interface{}); ok {
		result := make([]interface{}, len(blocks))
		for i, block := range blocks {
			result[i] = difFieldValues(block, path)
		}
		return result
	}
	return nil
}

func shouldIncludeCacheShardCount(clusterMode string, shardCount int) bool {
	return strings.EqualFold(clusterMode, "SHARDED") && shardCount > 0
}

func validateDifStackDiff(_ context.Context, diff *schema.ResourceDiff, _ interface{}) error {
	for _, block := range []string{"cache", "dataintegration", "enterpriseai", "managedkafka", "opensearch", "postgresql"} {
		if !diff.HasChange(block) {
			continue
		}
		oldRaw, newRaw := diff.GetChange(block)
		oldBlocks, newBlocks := blocksByInstanceID(terraformCollectionList(oldRaw)), blocksByInstanceID(terraformCollectionList(newRaw))
		if block == "cache" {
			oldBlocks, newBlocks = cacheIdentityBlocks(oldRaw), cacheIdentityBlocks(newRaw)
		}
		for id := range oldBlocks {
			if _, exists := newBlocks[id]; !exists {
				return fmt.Errorf("%s instance %s cannot be removed or renamed", block, id)
			}
		}
	}
	for _, block := range []string{"oke", "omk"} {
		for _, raw := range terraformCollectionList(diff.Get(block)) {
			item, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			hasNew := len(terraformCollectionList(item["new_"+block+"_details"])) > 0
			if block == "oke" {
				action, _ := item["action"].(string)
				charts := terraformCollectionList(item["helm_chart_details"])
				if (action != "") != (len(charts) > 0) {
					return fmt.Errorf("oke action and helm_chart_details must be supplied together")
				}
				seen := map[string]bool{}
				for _, rawChart := range charts {
					chart, _ := rawChart.(map[string]interface{})
					name, _ := chart["release_name"].(string)
					if seen[name] {
						return fmt.Errorf("oke helm_chart_details release_name %s is duplicated", name)
					}
					seen[name] = true
					if action == "CREATE" && chart["image_url"] == "" {
						return fmt.Errorf("oke Helm CREATE requires image_url")
					}
				}
			}
			fields := []string{"cluster_id"}
			if block == "omk" {
				fields = append(fields, "cluster_namespace_id", "namespace_name")
			}
			for _, field := range fields {
				value, _ := item[field].(string)
				if hasNew && value != "" {
					return fmt.Errorf("%s.%s cannot be supplied with new_%s_details", block, field, block)
				}
				if !hasNew && value == "" {
					return fmt.Errorf("%s.%s is required when new_%s_details is absent", block, field, block)
				}
			}
		}
	}
	if diff.HasChange("enterpriseai") {
		oldRaw, newRaw := diff.GetChange("enterpriseai")
		before := blocksByInstanceID(terraformCollectionList(oldRaw))
		for _, raw := range terraformCollectionList(newRaw) {
			item, ok := raw.(map[string]interface{})
			if !ok {
				continue
			}
			id, _ := item["instance_id"].(string)
			oldEndpoint := firstBlock(before[id]["private_endpoint"])
			newEndpoint := firstBlock(item["private_endpoint"])
			if len(oldEndpoint) == 0 {
				continue
			}
			for _, field := range []string{"subnet_id", "resource_type"} {
				if !reflect.DeepEqual(oldEndpoint[field], newEndpoint[field]) {
					return fmt.Errorf("enterpriseai instance %s private_endpoint.%s cannot be changed", id, field)
				}
			}
		}
	}
	if !diff.HasChange("postgresql") {
		return nil
	}
	oldRaw, newRaw := diff.GetChange("postgresql")
	oldBlocks := blocksByInstanceID(oldRaw.([]interface{}))
	newBlocks := blocksByInstanceID(newRaw.([]interface{}))
	for instanceID, oldBlock := range oldBlocks {
		newBlock, exists := newBlocks[instanceID]
		if !exists {
			continue
		}
		// Terraform may not know computed values until apply; validate them once
		// resolved rather than comparing the unknown marker to saved state.
		knownBlock := map[string]interface{}{}
		for field, value := range newBlock {
			knownBlock[field] = value
		}
		for i, raw := range newRaw.([]interface{}) {
			item, _ := raw.(map[string]interface{})
			if item["instance_id"] != instanceID {
				continue
			}
			for _, field := range []string{"credentials", "db_version", "config_id", "node_count", "node_details", "network_details"} {
				if !diff.NewValueKnown(fmt.Sprintf("postgresql.%d.%s", i, field)) {
					knownBlock[field] = oldBlock[field]
				}
			}
		}
		if field := postgresqlImmutableChange(oldBlock, knownBlock); field != "" {
			return fmt.Errorf("postgresql instance %s field %s cannot be changed", instanceID, field)
		}
	}
	return nil
}

func blocksByInstanceID(blocks []interface{}) map[string]map[string]interface{} {
	result := make(map[string]map[string]interface{})
	for _, raw := range blocks {
		block, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		instanceID, _ := block["instance_id"].(string)
		if instanceID != "" {
			result[instanceID] = block
		}
	}
	return result
}

func postgresqlImmutableChange(oldBlock, newBlock map[string]interface{}) string {
	for _, field := range []string{"credentials", "db_version", "config_id", "node_count", "node_details"} {
		if !reflect.DeepEqual(oldBlock[field], newBlock[field]) {
			return field
		}
	}
	oldNetwork := firstBlock(oldBlock["network_details"])
	newNetwork := firstBlock(newBlock["network_details"])
	for _, field := range []string{"subnet_id", "primary_db_endpoint_private_ip"} {
		if !reflect.DeepEqual(oldNetwork[field], newNetwork[field]) {
			return "network_details." + field
		}
	}
	return ""
}

func firstBlock(raw interface{}) map[string]interface{} {
	blocks, ok := raw.([]interface{})
	if !ok || len(blocks) == 0 || blocks[0] == nil {
		return map[string]interface{}{}
	}
	block, ok := blocks[0].(map[string]interface{})
	if !ok {
		return map[string]interface{}{}
	}
	return block
}

func deduplicateServices(services []oci_dif.ServiceEnum) []oci_dif.ServiceEnum {
	seen := make(map[oci_dif.ServiceEnum]bool)
	var result []oci_dif.ServiceEnum
	for _, s := range services {
		if !seen[s] {
			seen[s] = true
			result = append(result, s)
		}
	}
	return result
}

func deduplicateTemplates(templates []oci_dif.StackTemplateEnum) []oci_dif.StackTemplateEnum {
	seen := make(map[oci_dif.StackTemplateEnum]bool)
	var result []oci_dif.StackTemplateEnum
	for _, t := range templates {
		if !seen[t] {
			seen[t] = true
			result = append(result, t)
		}
	}
	return result
}

func hasAdbArtifactDeployment(item map[string]interface{}) bool {
	if val, ok := item["artifact_object_storage_path"]; ok && val != nil {
		if s, ok := val.(string); ok && s != "" {
			return true
		}
	}
	if val, ok := item["db_credentials"]; ok && val != nil {
		if creds, ok := val.([]interface{}); ok && len(creds) > 0 {
			return true
		}
	}
	return false
}

func hasDataflowArtifactDeployment(item map[string]interface{}) bool {
	if val, ok := item["execute"]; ok && val != nil {
		if s, ok := val.(string); ok && s != "" {
			return true
		}
	}
	if val, ok := item["archive_uri"]; ok && val != nil {
		if _, ok := val.(string); ok {
			return true
		}
	}
	return false
}

func hasGgcsArtifactDeployment(item map[string]interface{}) bool {
	if val, ok := item["artifact_object_storage_path"]; ok && val != nil {
		if s, ok := val.(string); ok && s != "" {
			return true
		}
	}
	if val, ok := item["users"]; ok && val != nil {
		if l, ok := val.([]interface{}); ok && len(l) > 0 {
			return true
		}
	}
	if val, ok := item["sources"]; ok && val != nil {
		if l, ok := val.([]interface{}); ok && len(l) > 0 {
			return true
		}
	}
	if val, ok := item["targets"]; ok && val != nil {
		if l, ok := val.([]interface{}); ok && len(l) > 0 {
			return true
		}
	}
	return false
}

func hasOmkArtifactDeployment(item map[string]interface{}) bool {
	if val, ok := item["secrets"]; ok && val != nil {
		if l, ok := val.([]interface{}); ok && len(l) > 0 {
			return true
		}
	}
	if val, ok := item["manifest_object_storage_path"]; ok && val != nil {
		if s, ok := val.(string); ok && s != "" {
			return true
		}
	}
	if val, ok := item["component_value_overrides"]; ok && val != nil {
		if l, ok := val.([]interface{}); ok && len(l) > 0 {
			return true
		}
	}
	return false
}

func hasOkeArtifactDeployment(item map[string]interface{}) bool {
	// Same as OMK payload
	return hasOmkArtifactDeployment(item) || hasArtifactFields(item, "action", "helm_chart_details")
}

func hasPostgresqlArtifactDeployment(item map[string]interface{}) bool {
	if val, ok := item["artifact_object_storage_path"]; ok && val != nil {
		if s, ok := val.(string); ok && s != "" {
			return true
		}
	}
	if val, ok := item["db_credentials"]; ok && val != nil {
		if credentials, ok := val.([]interface{}); ok && len(credentials) > 0 {
			return true
		}
	}
	return false
}

func hasArtifactFields(item map[string]interface{}, fields ...string) bool {
	for _, field := range fields {
		switch value := item[field].(type) {
		case string:
			if value != "" {
				return true
			}
		case []interface{}:
			if len(value) > 0 {
				return true
			}
		}
	}
	return false
}

func hasAidpArtifactDeployment(item map[string]interface{}) bool {
	return hasArtifactFields(item, "manifest_object_storage_path", "workspaces", "catalogs")
}

func hasDataIntegrationArtifactDeployment(item map[string]interface{}) bool {
	return hasArtifactFields(item, "import_request", "update_task_schedules", "data_assets")
}

func hasEnterpriseAiArtifactDeployment(item map[string]interface{}) bool {
	return hasArtifactFields(item, "artifact_application")
}

func hasManagedKafkaArtifactDeployment(item map[string]interface{}) bool {
	return hasArtifactFields(item, "artifact_object_storage_path")
}

func postgresqlArtifactSubnetID(postgresql interface{}) *string {
	for _, raw := range terraformCollectionList(postgresql) {
		item, ok := raw.(map[string]interface{})
		if !ok || !hasPostgresqlArtifactDeployment(item) {
			continue
		}
		network := firstBlock(item["network_details"])
		subnetID, _ := network["subnet_id"].(string)
		if subnetID != "" {
			return &subnetID
		}
	}
	return nil
}
