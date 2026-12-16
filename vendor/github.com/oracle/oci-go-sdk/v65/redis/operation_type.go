// Copyright (c) 2016, 2018, 2026, Oracle and/or its affiliates.  All rights reserved.
// This software is dual-licensed to you under the Universal Permissive License (UPL) 1.0 as shown at https://oss.oracle.com/licenses/upl or Apache License 2.0 as shown at http://www.apache.org/licenses/LICENSE-2.0. You may choose either license.
// Code generated. DO NOT EDIT.

// OCI Cache API
//
// Use the OCI Cache API to create and manage clusters. A cluster is a memory-based storage solution. For more information, see OCI Cache (https://docs.oracle.com/iaas/Content/ocicache/home.htm). The OCI Cache API provides both IPv4-only and dual-stack (IPv4 and IPv6) endpoints. By default, OCI-published SDKs and the CLIs use IPv4-only endpoints. Use a dual-stack endpoint to connect over IPv4 or IPv6 while remaining compatible with IPv4-only endpoints. Dual-stack endpoints use the following format: `https://{service}.{region}.ds.oci.{secondLevelDomain}`.
//

package redis

import (
	"strings"
)

// OperationTypeEnum Enum with underlying type: string
type OperationTypeEnum string

// Set of constants representing the allowable values for OperationTypeEnum
const (
	OperationTypeCreateRedisCluster                 OperationTypeEnum = "CREATE_REDIS_CLUSTER"
	OperationTypeUpdateRedisCluster                 OperationTypeEnum = "UPDATE_REDIS_CLUSTER"
	OperationTypeDeleteRedisCluster                 OperationTypeEnum = "DELETE_REDIS_CLUSTER"
	OperationTypeMoveRedisCluster                   OperationTypeEnum = "MOVE_REDIS_CLUSTER"
	OperationTypeFailoverRedisCluster               OperationTypeEnum = "FAILOVER_REDIS_CLUSTER"
	OperationTypeCreateRedisConfigSet               OperationTypeEnum = "CREATE_REDIS_CONFIG_SET"
	OperationTypeUpdateRedisConfigSet               OperationTypeEnum = "UPDATE_REDIS_CONFIG_SET"
	OperationTypeDeleteRedisConfigSet               OperationTypeEnum = "DELETE_REDIS_CONFIG_SET"
	OperationTypeMoveRedisConfigSet                 OperationTypeEnum = "MOVE_REDIS_CONFIG_SET"
	OperationTypeMigrateCluster                     OperationTypeEnum = "MIGRATE_CLUSTER"
	OperationTypeClusterRollback                    OperationTypeEnum = "CLUSTER_ROLLBACK"
	OperationTypeAttachOciCacheUsers                OperationTypeEnum = "ATTACH_OCI_CACHE_USERS"
	OperationTypeDetachOciCacheUsers                OperationTypeEnum = "DETACH_OCI_CACHE_USERS"
	OperationTypeCreateOciCacheUser                 OperationTypeEnum = "CREATE_OCI_CACHE_USER"
	OperationTypeUpdateOciCacheUser                 OperationTypeEnum = "UPDATE_OCI_CACHE_USER"
	OperationTypeDeleteOciCacheUser                 OperationTypeEnum = "DELETE_OCI_CACHE_USER"
	OperationTypeCreateOciCacheConfigSet            OperationTypeEnum = "CREATE_OCI_CACHE_CONFIG_SET"
	OperationTypeUpdateOciCacheConfigSet            OperationTypeEnum = "UPDATE_OCI_CACHE_CONFIG_SET"
	OperationTypeDeleteOciCacheConfigSet            OperationTypeEnum = "DELETE_OCI_CACHE_CONFIG_SET"
	OperationTypeChangeOciCacheConfigSetCompartment OperationTypeEnum = "CHANGE_OCI_CACHE_CONFIG_SET_COMPARTMENT"
	OperationTypeChangeOciCacheUserCompartment      OperationTypeEnum = "CHANGE_OCI_CACHE_USER_COMPARTMENT"
	OperationTypeCreateOciCacheBackup               OperationTypeEnum = "CREATE_OCI_CACHE_BACKUP"
	OperationTypeUpdateOciCacheBackup               OperationTypeEnum = "UPDATE_OCI_CACHE_BACKUP"
	OperationTypeDeleteOciCacheBackup               OperationTypeEnum = "DELETE_OCI_CACHE_BACKUP"
	OperationTypeMoveOciCacheBackup                 OperationTypeEnum = "MOVE_OCI_CACHE_BACKUP"
	OperationTypeExportOciCacheBackupToOs           OperationTypeEnum = "EXPORT_OCI_CACHE_BACKUP_TO_OS"
	OperationTypePatchOciCacheCluster               OperationTypeEnum = "PATCH_OCI_CACHE_CLUSTER"
	OperationTypeReplaceOciCacheNode                OperationTypeEnum = "REPLACE_OCI_CACHE_NODE"
	OperationTypeConvertToSecondaryCluster          OperationTypeEnum = "CONVERT_TO_SECONDARY_CLUSTER"
	OperationTypeConvertToStandaloneCluster         OperationTypeEnum = "CONVERT_TO_STANDALONE_CLUSTER"
	OperationTypeRollbackCrrSetup                   OperationTypeEnum = "ROLLBACK_CRR_SETUP"
	OperationTypeSwitchover                         OperationTypeEnum = "SWITCHOVER"
	OperationTypeSetupCrr                           OperationTypeEnum = "SETUP_CRR"
	OperationTypeChangeRoleToSecondary              OperationTypeEnum = "CHANGE_ROLE_TO_SECONDARY"
)

var mappingOperationTypeEnum = map[string]OperationTypeEnum{
	"CREATE_REDIS_CLUSTER":                    OperationTypeCreateRedisCluster,
	"UPDATE_REDIS_CLUSTER":                    OperationTypeUpdateRedisCluster,
	"DELETE_REDIS_CLUSTER":                    OperationTypeDeleteRedisCluster,
	"MOVE_REDIS_CLUSTER":                      OperationTypeMoveRedisCluster,
	"FAILOVER_REDIS_CLUSTER":                  OperationTypeFailoverRedisCluster,
	"CREATE_REDIS_CONFIG_SET":                 OperationTypeCreateRedisConfigSet,
	"UPDATE_REDIS_CONFIG_SET":                 OperationTypeUpdateRedisConfigSet,
	"DELETE_REDIS_CONFIG_SET":                 OperationTypeDeleteRedisConfigSet,
	"MOVE_REDIS_CONFIG_SET":                   OperationTypeMoveRedisConfigSet,
	"MIGRATE_CLUSTER":                         OperationTypeMigrateCluster,
	"CLUSTER_ROLLBACK":                        OperationTypeClusterRollback,
	"ATTACH_OCI_CACHE_USERS":                  OperationTypeAttachOciCacheUsers,
	"DETACH_OCI_CACHE_USERS":                  OperationTypeDetachOciCacheUsers,
	"CREATE_OCI_CACHE_USER":                   OperationTypeCreateOciCacheUser,
	"UPDATE_OCI_CACHE_USER":                   OperationTypeUpdateOciCacheUser,
	"DELETE_OCI_CACHE_USER":                   OperationTypeDeleteOciCacheUser,
	"CREATE_OCI_CACHE_CONFIG_SET":             OperationTypeCreateOciCacheConfigSet,
	"UPDATE_OCI_CACHE_CONFIG_SET":             OperationTypeUpdateOciCacheConfigSet,
	"DELETE_OCI_CACHE_CONFIG_SET":             OperationTypeDeleteOciCacheConfigSet,
	"CHANGE_OCI_CACHE_CONFIG_SET_COMPARTMENT": OperationTypeChangeOciCacheConfigSetCompartment,
	"CHANGE_OCI_CACHE_USER_COMPARTMENT":       OperationTypeChangeOciCacheUserCompartment,
	"CREATE_OCI_CACHE_BACKUP":                 OperationTypeCreateOciCacheBackup,
	"UPDATE_OCI_CACHE_BACKUP":                 OperationTypeUpdateOciCacheBackup,
	"DELETE_OCI_CACHE_BACKUP":                 OperationTypeDeleteOciCacheBackup,
	"MOVE_OCI_CACHE_BACKUP":                   OperationTypeMoveOciCacheBackup,
	"EXPORT_OCI_CACHE_BACKUP_TO_OS":           OperationTypeExportOciCacheBackupToOs,
	"PATCH_OCI_CACHE_CLUSTER":                 OperationTypePatchOciCacheCluster,
	"REPLACE_OCI_CACHE_NODE":                  OperationTypeReplaceOciCacheNode,
	"CONVERT_TO_SECONDARY_CLUSTER":            OperationTypeConvertToSecondaryCluster,
	"CONVERT_TO_STANDALONE_CLUSTER":           OperationTypeConvertToStandaloneCluster,
	"ROLLBACK_CRR_SETUP":                      OperationTypeRollbackCrrSetup,
	"SWITCHOVER":                              OperationTypeSwitchover,
	"SETUP_CRR":                               OperationTypeSetupCrr,
	"CHANGE_ROLE_TO_SECONDARY":                OperationTypeChangeRoleToSecondary,
}

var mappingOperationTypeEnumLowerCase = map[string]OperationTypeEnum{
	"create_redis_cluster":                    OperationTypeCreateRedisCluster,
	"update_redis_cluster":                    OperationTypeUpdateRedisCluster,
	"delete_redis_cluster":                    OperationTypeDeleteRedisCluster,
	"move_redis_cluster":                      OperationTypeMoveRedisCluster,
	"failover_redis_cluster":                  OperationTypeFailoverRedisCluster,
	"create_redis_config_set":                 OperationTypeCreateRedisConfigSet,
	"update_redis_config_set":                 OperationTypeUpdateRedisConfigSet,
	"delete_redis_config_set":                 OperationTypeDeleteRedisConfigSet,
	"move_redis_config_set":                   OperationTypeMoveRedisConfigSet,
	"migrate_cluster":                         OperationTypeMigrateCluster,
	"cluster_rollback":                        OperationTypeClusterRollback,
	"attach_oci_cache_users":                  OperationTypeAttachOciCacheUsers,
	"detach_oci_cache_users":                  OperationTypeDetachOciCacheUsers,
	"create_oci_cache_user":                   OperationTypeCreateOciCacheUser,
	"update_oci_cache_user":                   OperationTypeUpdateOciCacheUser,
	"delete_oci_cache_user":                   OperationTypeDeleteOciCacheUser,
	"create_oci_cache_config_set":             OperationTypeCreateOciCacheConfigSet,
	"update_oci_cache_config_set":             OperationTypeUpdateOciCacheConfigSet,
	"delete_oci_cache_config_set":             OperationTypeDeleteOciCacheConfigSet,
	"change_oci_cache_config_set_compartment": OperationTypeChangeOciCacheConfigSetCompartment,
	"change_oci_cache_user_compartment":       OperationTypeChangeOciCacheUserCompartment,
	"create_oci_cache_backup":                 OperationTypeCreateOciCacheBackup,
	"update_oci_cache_backup":                 OperationTypeUpdateOciCacheBackup,
	"delete_oci_cache_backup":                 OperationTypeDeleteOciCacheBackup,
	"move_oci_cache_backup":                   OperationTypeMoveOciCacheBackup,
	"export_oci_cache_backup_to_os":           OperationTypeExportOciCacheBackupToOs,
	"patch_oci_cache_cluster":                 OperationTypePatchOciCacheCluster,
	"replace_oci_cache_node":                  OperationTypeReplaceOciCacheNode,
	"convert_to_secondary_cluster":            OperationTypeConvertToSecondaryCluster,
	"convert_to_standalone_cluster":           OperationTypeConvertToStandaloneCluster,
	"rollback_crr_setup":                      OperationTypeRollbackCrrSetup,
	"switchover":                              OperationTypeSwitchover,
	"setup_crr":                               OperationTypeSetupCrr,
	"change_role_to_secondary":                OperationTypeChangeRoleToSecondary,
}

// GetOperationTypeEnumValues Enumerates the set of values for OperationTypeEnum
func GetOperationTypeEnumValues() []OperationTypeEnum {
	values := make([]OperationTypeEnum, 0)
	for _, v := range mappingOperationTypeEnum {
		values = append(values, v)
	}
	return values
}

// GetOperationTypeEnumStringValues Enumerates the set of values in String for OperationTypeEnum
func GetOperationTypeEnumStringValues() []string {
	return []string{
		"CREATE_REDIS_CLUSTER",
		"UPDATE_REDIS_CLUSTER",
		"DELETE_REDIS_CLUSTER",
		"MOVE_REDIS_CLUSTER",
		"FAILOVER_REDIS_CLUSTER",
		"CREATE_REDIS_CONFIG_SET",
		"UPDATE_REDIS_CONFIG_SET",
		"DELETE_REDIS_CONFIG_SET",
		"MOVE_REDIS_CONFIG_SET",
		"MIGRATE_CLUSTER",
		"CLUSTER_ROLLBACK",
		"ATTACH_OCI_CACHE_USERS",
		"DETACH_OCI_CACHE_USERS",
		"CREATE_OCI_CACHE_USER",
		"UPDATE_OCI_CACHE_USER",
		"DELETE_OCI_CACHE_USER",
		"CREATE_OCI_CACHE_CONFIG_SET",
		"UPDATE_OCI_CACHE_CONFIG_SET",
		"DELETE_OCI_CACHE_CONFIG_SET",
		"CHANGE_OCI_CACHE_CONFIG_SET_COMPARTMENT",
		"CHANGE_OCI_CACHE_USER_COMPARTMENT",
		"CREATE_OCI_CACHE_BACKUP",
		"UPDATE_OCI_CACHE_BACKUP",
		"DELETE_OCI_CACHE_BACKUP",
		"MOVE_OCI_CACHE_BACKUP",
		"EXPORT_OCI_CACHE_BACKUP_TO_OS",
		"PATCH_OCI_CACHE_CLUSTER",
		"REPLACE_OCI_CACHE_NODE",
		"CONVERT_TO_SECONDARY_CLUSTER",
		"CONVERT_TO_STANDALONE_CLUSTER",
		"ROLLBACK_CRR_SETUP",
		"SWITCHOVER",
		"SETUP_CRR",
		"CHANGE_ROLE_TO_SECONDARY",
	}
}

// GetMappingOperationTypeEnum performs case Insensitive comparison on enum value and return the desired enum
func GetMappingOperationTypeEnum(val string) (OperationTypeEnum, bool) {
	enum, ok := mappingOperationTypeEnumLowerCase[strings.ToLower(val)]
	return enum, ok
}
