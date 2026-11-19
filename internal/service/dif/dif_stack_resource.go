// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package dif

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	oci_common "github.com/oracle/oci-go-sdk/v65/common"
	oci_dif "github.com/oracle/oci-go-sdk/v65/dif"

	"github.com/oracle/terraform-provider-oci/internal/client"
	"github.com/oracle/terraform-provider-oci/internal/tfresource"
)

var (
	difServiceToTemplate = map[string]string{
		"OBJECTSTORAGE":   "DATALAKE",
		"ADB":             "DATALAKE",
		"CACHE":           "DATALAKE",
		"DATAINTEGRATION": "DATATRANSFORMATION",
		"ENTERPRISEAI":    "AISERVICES",
		"MANAGEDKAFKA":    "DATAPIPELINE",
		"OPENSEARCH":      "DATAPIPELINE",
		"POSTGRESQL":      "DATALAKE",
		"DATAFLOW":        "DATATRANSFORMATION",
		"GGCS":            "DATAPIPELINE",
		"GENAI":           "AISERVICES",
		"AIDATAPLATFORM":  "AISERVICES",
		"OMK":             "DEVOPSTOOLKIT",
		"OKE":             "DEVOPSTOOLKIT",
	}
	difBlockToService = map[string]string{
		"adb":             "ADB",
		"cache":           "CACHE",
		"dataflow":        "DATAFLOW",
		"dataintegration": "DATAINTEGRATION",
		"enterpriseai":    "ENTERPRISEAI",
		"genai":           "GENAI",
		"ggcs":            "GGCS",
		"managedkafka":    "MANAGEDKAFKA",
		"objectstorage":   "OBJECTSTORAGE",
		"aidataplatform":  "AIDATAPLATFORM",
		"omk":             "OMK",
		"oke":             "OKE",
		"opensearch":      "OPENSEARCH",
		"postgresql":      "POSTGRESQL",
	}
)

func DifStackResource() *schema.Resource {
	resource := &schema.Resource{
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: tfresource.GetTimeoutDuration("12h"),
			Update: tfresource.GetTimeoutDuration("12h"),
			Delete: tfresource.GetTimeoutDuration("12h"),
		},
		CreateContext: createDifStackWithContext,
		ReadContext:   readDifStackWithContext,
		UpdateContext: updateDifStackWithContext,
		DeleteContext: deleteDifStackWithContext,
		CustomizeDiff: validateDifStackDiff,
		Schema: map[string]*schema.Schema{
			// Required
			"compartment_id": {
				Type:     schema.TypeString,
				Required: true,
			},
			"display_name": {
				Type:     schema.TypeString,
				Required: true,
			},
			"services": {
				Type:     schema.TypeSet,
				Required: true,
				Set:      tfresource.LiteralTypeHashCodeForSets,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"stack_templates": {
				Type:     schema.TypeSet,
				Required: true,
				Set:      tfresource.LiteralTypeHashCodeForSets,
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},

			// Optional
			"adb": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{

						"admin_password_id": {
							Type:      schema.TypeString,
							Required:  true,
							Sensitive: true,
						},
						"data_storage_size_in_tbs": {
							Type:     schema.TypeInt,
							Required: true,
						},
						"db_version": {
							Type:     schema.TypeString,
							Required: true,
						},
						"db_workload": {
							Type:     schema.TypeString,
							Required: true,
						},
						"ecpu": {
							Type:     schema.TypeInt,
							Required: true,
						},
						"instance_id": {
							Type:     schema.TypeString,
							Required: true,
						},
						"external_data_lake": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							ForceNew: true,
							MaxItems: 1,
							MinItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"adb_id": {
										Type:     schema.TypeString,
										Required: true,
										ForceNew: true,
									},
								},
							},
						},

						"is_mtls_connection_required": {
							Type:     schema.TypeBool,
							Optional: true,
							Computed: true,
						},
						"is_public": {
							Type:     schema.TypeBool,
							Optional: true,
							Computed: true,
						},
						"subnet_id": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"tools_public_access": {
							Type:     schema.TypeString,
							Optional: true,
						},
						// Artifact deployment fields
						"artifact_object_storage_path": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"db_credentials": {
							Type:     schema.TypeList,
							Optional: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"user_name": {
										Type:     schema.TypeString,
										Required: true,
									},
									"secret_id": {
										Type:      schema.TypeString,
										Required:  true,
										Sensitive: true,
									},
									"user_type": {
										Type:     schema.TypeString,
										Required: true,
									},
								},
							},
						},

						// Computed
					},
				},
			},
			"aidataplatform": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{

						"default_workspace_name": {
							Type:     schema.TypeString,
							Required: true,
							ForceNew: true,
						},
						"instance_id": {
							Type:     schema.TypeString,
							Required: true,
							ForceNew: true,
						},
						"alh_configuration": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							ForceNew: true,
							MaxItems: 1,
							MinItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"admin_password_id": {
										Type:      schema.TypeString,
										Required:  true,
										ForceNew:  true,
										Sensitive: true,
									},
									"dif_dependency": {
										Type:     schema.TypeList,
										Optional: true,
										Computed: true,
										ForceNew: true,
										MaxItems: 1,
										MinItems: 1,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"service_instance_id": {
													Type:     schema.TypeString,
													Required: true,
													ForceNew: true,
												},
												"service_type": {
													Type:     schema.TypeString,
													Required: true,
													ForceNew: true,
												},
											},
										},
									},
								},
							},
						},

						// Optional

						// Computed
					},
				},
			},
			"cache": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"clusters": {
							Type:     schema.TypeList,
							Required: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"cluster_mode": {
										Type:     schema.TypeString,
										Required: true,
										ForceNew: true,
									},
									"instance_id": {
										Type:     schema.TypeString,
										Required: true,
									},
									"node_count": {
										Type:     schema.TypeInt,
										Required: true,
									},
									"node_memory_in_gbs": {
										Type:     schema.TypeFloat,
										Required: true,
									},
									"software_version": {
										Type:     schema.TypeString,
										Required: true,
									},
									"subnet_id": {
										Type:     schema.TypeString,
										Required: true,
										ForceNew: true,
									},
									"config_set_detail": {
										Type:     schema.TypeList,
										Optional: true,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"config_key": {
													Type:     schema.TypeString,
													Required: true,
												},
												"config_value": {
													Type:     schema.TypeString,
													Required: true,
												},
											},
										},
									},
									"config_set_id": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
									},
									"dif_dependencies": {
										Type:     schema.TypeList,
										Optional: true,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"service_instance_id": {
													Type:     schema.TypeString,
													Required: true,
												},
												"service_type": {
													Type:     schema.TypeString,
													Required: true,
												},
											},
										},
									},
									"nsg_ids": {
										Type:     schema.TypeSet,
										Optional: true,
										Computed: true,
										Set:      tfresource.LiteralTypeHashCodeForSets,
										Elem: &schema.Schema{
											Type: schema.TypeString,
										},
									},
									"shard_count": {
										Type:     schema.TypeInt,
										Optional: true,
										Computed: true,
									},
								},
							},
						},
						"users": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"acl_string": {
										Type:     schema.TypeString,
										Required: true,
									},
									"authentication_mode": {
										Type:     schema.TypeList,
										Required: true,
										MaxItems: 1,
										MinItems: 1,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"type": {
													Type:     schema.TypeString,
													Required: true,
												},
												"secret_id": {
													Type:     schema.TypeString,
													Optional: true,
													Computed: true,
												},
											},
										},
									},
									"instance_id": {
										Type:     schema.TypeString,
										Required: true,
									},
									"status": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
									},
								},
							},
						},
					},
				},
			},
			"dataflow": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						// Required
						"driver_shape": {
							Type:     schema.TypeString,
							Required: true,
						},
						"executor_shape": {
							Type:     schema.TypeString,
							Required: true,
						},
						"instance_id": {
							Type:     schema.TypeString,
							Required: true,
						},
						"log_bucket_instance_id": {
							Type:     schema.TypeString,
							Required: true,
						},
						"num_executors": {
							Type:     schema.TypeInt,
							Required: true,
						},
						"spark_version": {
							Type:     schema.TypeString,
							Required: true,
						},

						// Optional
						"connections": {
							Type:     schema.TypeList,
							Optional: true,
							MaxItems: 1,
							MinItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									// Required
									"connection_details": {
										Type:     schema.TypeList,
										Required: true,
										MaxItems: 1,
										MinItems: 1,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												// Required

												// Optional
												"dif_dependencies": {
													Type:     schema.TypeList,
													Optional: true,
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															// Required
															"service_instance_id": {
																Type:     schema.TypeString,
																Required: true,
															},
															"service_type": {
																Type:     schema.TypeString,
																Required: true,
															},

															// Optional

															// Computed
														},
													},
												},
												"domain_names": {
													Type:     schema.TypeSet,
													Optional: true,
													Elem: &schema.Schema{
														Type: schema.TypeString,
													},
												},

												// Computed
											},
										},
									},
									"subnet_id": {
										Type:     schema.TypeString,
										Required: true,
									},

									// Optional

									// Computed
								},
							},
						},
						"driver_shape_config": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							MaxItems: 1,
							MinItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									// Required
									"memory_in_gbs": {
										Type:     schema.TypeInt,
										Required: true,
									},
									"ocpus": {
										Type:     schema.TypeInt,
										Required: true,
									},

									// Optional

									// Computed
								},
							},
						},
						"executor_shape_config": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							MaxItems: 1,
							MinItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									// Required
									"memory_in_gbs": {
										Type:     schema.TypeInt,
										Required: true,
									},
									"ocpus": {
										Type:     schema.TypeInt,
										Required: true,
									},

									// Optional

									// Computed
								},
							},
						},
						"private_endpoint_id": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"warehouse_bucket_instance_id": {
							Type:     schema.TypeString,
							Optional: true,
						},
						// Artifact deployment fields
						"execute": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"archive_uri": {
							Type:     schema.TypeString,
							Optional: true,
						},

						// Computed
					},
				},
			},
			"dataintegration": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				ForceNew: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"instance_id": {
							Type:     schema.TypeString,
							Required: true,
						},
						"is_private_network_enabled": {
							Type:     schema.TypeBool,
							Required: true,
						},
						"subnet_id": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},

						// Computed
					},
				},
			},
			"defined_tags": {
				Type:             schema.TypeMap,
				Optional:         true,
				Computed:         true,
				DiffSuppressFunc: tfresource.DefinedTagsDiffSuppressFunction,
				Elem:             schema.TypeString,
			},
			"enterpriseai": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						// Required
						"instance_id": {
							Type:     schema.TypeString,
							Required: true,
						},
						"application": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							MaxItems: 1,
							MinItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"inbound_auth_config": {
										Type:     schema.TypeList,
										Required: true,
										MaxItems: 1,
										MinItems: 1,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"domain_url": {
													Type:     schema.TypeString,
													Required: true,
												},
												"scope": {
													Type:     schema.TypeString,
													Required: true,
												},
												"audience": {
													Type:     schema.TypeString,
													Optional: true,
													Computed: true,
												},
											},
										},
									},
									"inbound_networking_config": {
										Type:     schema.TypeList,
										Required: true,
										MaxItems: 1,
										MinItems: 1,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"endpoint_mode": {
													Type:     schema.TypeString,
													Required: true,
												},
												"private_endpoint_id": {
													Type:     schema.TypeString,
													Optional: true,
													Computed: true,
												},
											},
										},
									},
									"outbound_networking_config": {
										Type:     schema.TypeList,
										Required: true,
										MaxItems: 1,
										MinItems: 1,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"network_mode": {
													Type:     schema.TypeString,
													Required: true,
												},
												"custom_subnet_id": {
													Type:     schema.TypeString,
													Optional: true,
													Computed: true,
												},
												"nsg_ids": {
													Type:     schema.TypeSet,
													Optional: true,
													Computed: true,
													Set:      tfresource.LiteralTypeHashCodeForSets,
													Elem: &schema.Schema{
														Type: schema.TypeString,
													},
												},
											},
										},
									},
									"environment_variables": {
										Type:     schema.TypeList,
										Optional: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"name": {
													Type:     schema.TypeString,
													Required: true,
												},
												"type": {
													Type:     schema.TypeString,
													Required: true,
												},
												"value": {
													Type:     schema.TypeString,
													Required: true,
												},
											},
										},
									},
									"scaling_config": {
										Type:     schema.TypeList,
										Optional: true,
										Computed: true,
										MaxItems: 1,
										MinItems: 1,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"max_replica": {
													Type:     schema.TypeInt,
													Optional: true,
													Computed: true,
												},
												"min_replica": {
													Type:     schema.TypeInt,
													Optional: true,
													Computed: true,
												},
												"scaling_type": {
													Type:     schema.TypeString,
													Optional: true,
													Computed: true,
												},
												"target_concurrency_threshold": {
													Type:     schema.TypeInt,
													Optional: true,
													Computed: true,
												},
												"target_cpu_threshold": {
													Type:     schema.TypeInt,
													Optional: true,
													Computed: true,
												},
												"target_memory_threshold": {
													Type:     schema.TypeInt,
													Optional: true,
													Computed: true,
												},
												"target_rps_threshold": {
													Type:     schema.TypeInt,
													Optional: true,
													Computed: true,
												},
											},
										},
									},
									"storage_configs": {
										Type:     schema.TypeList,
										Optional: true,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"environment_variable_key": {
													Type:     schema.TypeString,
													Required: true,
												},
												"storage_id": {
													Type:     schema.TypeString,
													Required: true,
												},
											},
										},
									},
								},
							},
						},
						"private_endpoint": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							MaxItems: 1,
							MinItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"dns_prefix": {
										Type:     schema.TypeString,
										Required: true,
									},
									"subnet_id": {
										Type:     schema.TypeString,
										Required: true,
									},
									"is_allow_on_demand": {
										Type:     schema.TypeBool,
										Optional: true,
										Computed: true,
									},
									"nsg_ids": {
										Type:     schema.TypeSet,
										Optional: true,
										Computed: true,
										Set:      tfresource.LiteralTypeHashCodeForSets,
										Elem: &schema.Schema{
											Type: schema.TypeString,
										},
									},
									"resource_type": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
									},
								},
							},
						},
						"project": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							MaxItems: 1,
							MinItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"conversation_config": {
										Type:     schema.TypeList,
										Optional: true,
										Computed: true,
										MaxItems: 1,
										MinItems: 1,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"conversations_retention_in_hours": {
													Type:     schema.TypeInt,
													Optional: true,
													Computed: true,
												},
												"responses_retention_in_hours": {
													Type:     schema.TypeInt,
													Optional: true,
													Computed: true,
												},
											},
										},
									},
									"long_term_memory_config": {
										Type:     schema.TypeList,
										Optional: true,
										Computed: true,
										MaxItems: 1,
										MinItems: 1,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"embedding_model_id": {
													Type:     schema.TypeString,
													Required: true,
												},
												"extraction_model_id": {
													Type:     schema.TypeString,
													Required: true,
												},
											},
										},
									},
									"short_term_memory_optimization_config": {
										Type:     schema.TypeList,
										Optional: true,
										Computed: true,
										MaxItems: 1,
										MinItems: 1,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"condenser_config_model_id": {
													Type:     schema.TypeString,
													Required: true,
												},
											},
										},
									},
								},
							},
						},
						"vector_store": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							MaxItems: 1,
							MinItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"data_source_type": {
										Type:     schema.TypeString,
										Required: true,
									},
									"enrichment_connection_id": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
									},
									"querying_connection_id": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
									},
									"refresh_schedule": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
									},
									"schemas": {
										Type:     schema.TypeList,
										Optional: true,
										Computed: true,
										Elem: &schema.Schema{
											Type: schema.TypeString,
										},
									},
								},
							},
						},
					},
				},
			},
			"freeform_tags": {
				Type:     schema.TypeMap,
				Optional: true,
				Computed: true,
				Elem:     schema.TypeString,
			},
			"genai": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						// Required
						"base_model": {
							Type:     schema.TypeString,
							Required: true,
						},
						"cluster_type": {
							Type:     schema.TypeString,
							Required: true,
						},
						"instance_id": {
							Type:     schema.TypeString,
							Required: true,
						},
						"oci_region": {
							Type:     schema.TypeString,
							Required: true,
						},
						"unit_count": {
							Type:     schema.TypeInt,
							Required: true,
						},

						// Optional
						"endpoints": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									// Required
									"endpoint_name": {
										Type:     schema.TypeString,
										Required: true,
									},
									"is_content_moderation_enabled": {
										Type:     schema.TypeBool,
										Required: true,
									},

									// Optional

									// Computed
								},
							},
						},

						// Computed
					},
				},
			},
			"ggcs": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{

						"instance_id": {
							Type:     schema.TypeString,
							Required: true,
						},
						"ocpu": {
							Type:     schema.TypeInt,
							Required: true,
						},
						"password_secret_id": {
							Type:      schema.TypeString,
							Required:  true,
							Sensitive: true,
						},
						"subnet_id": {
							Type:     schema.TypeString,
							Required: true,
						},

						"connections": {
							Type:     schema.TypeList,
							Optional: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									// Required
									"connection_name": {
										Type:     schema.TypeString,
										Required: true,
									},

									// Optional
									"connection_id": {
										Type:     schema.TypeString,
										Optional: true,
									},
									"dif_dependencies": {
										Type:     schema.TypeList,
										Optional: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												// Required
												"service_instance_id": {
													Type:     schema.TypeString,
													Required: true,
												},
												"service_type": {
													Type:     schema.TypeString,
													Required: true,
												},
											},
										},
									},
									"gg_admin_secret_id": {
										Type:      schema.TypeString,
										Optional:  true,
										Sensitive: true,
									},
								},
							},
						},
						"deployment_type": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"ogg_version": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"public_subnet_id": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						// Artifact deployment fields
						"artifact_object_storage_path": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"users": {
							Type:     schema.TypeList,
							Optional: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"user_name": {
										Type:     schema.TypeString,
										Required: true,
									},
									"secret_id": {
										Type:      schema.TypeString,
										Required:  true,
										Sensitive: true,
									},
									"user_type": {
										Type:     schema.TypeString,
										Required: true,
									},
									"action": {
										Type:     schema.TypeString,
										Required: true,
									},
								},
							},
						},
						"sources": {
							Type:     schema.TypeList,
							Optional: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"source_id": {
										Type:     schema.TypeString,
										Required: true,
									},
									"action": {
										Type:     schema.TypeString,
										Required: true,
									},
									"should_start_source_operations": {
										Type:     schema.TypeBool,
										Required: true,
									},
									"target_uri": {
										Type:     schema.TypeString,
										Optional: true,
									},
									"target_connection_name": {
										Type:     schema.TypeString,
										Optional: true,
									},
								},
							},
						},
						"targets": {
							Type:     schema.TypeList,
							Optional: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"target_id": {
										Type:     schema.TypeString,
										Required: true,
									},
									"action": {
										Type:     schema.TypeString,
										Required: true,
									},
									"should_start_target_operations": {
										Type:     schema.TypeBool,
										Required: true,
									},
									"source_uri": {
										Type:     schema.TypeString,
										Optional: true,
									},
									"source_connection_name": {
										Type:     schema.TypeString,
										Optional: true,
									},
								},
							},
						},

						// Computed
					},
				},
			},
			"managedkafka": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"access_subnets": {
							Type:     schema.TypeList,
							Required: true,
							Elem: &schema.Schema{
								Type: schema.TypeString,
							},
						},
						"broker_shape": {
							Type:     schema.TypeList,
							Required: true,
							MaxItems: 1,
							MinItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"node_count": {
										Type:     schema.TypeInt,
										Required: true,
									},
									"ocpu_count": {
										Type:     schema.TypeInt,
										Required: true,
									},
									"node_shape": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
									},
									"storage_size_in_gbs": {
										Type:     schema.TypeInt,
										Optional: true,
										Computed: true,
									},
								},
							},
						},
						"coordination_type": {
							Type:     schema.TypeString,
							Required: true,
						},
						"instance_id": {
							Type:     schema.TypeString,
							Required: true,
						},
						"kafka_version": {
							Type:     schema.TypeString,
							Required: true,
							ForceNew: true,
						},
						"super_user_secret_id": {
							Type:     schema.TypeString,
							Required: true,
						},
					},
				},
			},
			"notification_email": {
				Type:     schema.TypeString,
				Optional: true,
			},
			"objectstorage": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{

						"instance_id": {
							Type:     schema.TypeString,
							Required: true,
						},
						"object_versioning": {
							Type:     schema.TypeString,
							Required: true,
						},
						"storage_tier": {
							Type:     schema.TypeString,
							Required: true,
						},

						"auto_tiering": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"external_data_lake": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							ForceNew: true,
							MaxItems: 1,
							MinItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"bucket": {
										Type:     schema.TypeString,
										Required: true,
										ForceNew: true,
									},
									"bucket_id": {
										Type:     schema.TypeString,
										Required: true,
										ForceNew: true,
									},
								},
							},
						},

						// Computed
					},
				},
			},
			"oke": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"instance_id": {
							Type:     schema.TypeString,
							Required: true,
						},
						"namespace_name": {
							Type:     schema.TypeString,
							Required: true,
						},
						"cluster_id": {
							Type:     schema.TypeString,
							Required: true,
						},

						"new_oke_details": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							MaxItems: 1,
							MinItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"kubernetes_version": {
										Type:     schema.TypeString,
										Required: true,
									},
									"vcn_id": {
										Type:     schema.TypeString,
										Required: true,
										ForceNew: true,
									},
									"cni_type": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"endpoint_nsg_ids": {
										Type:     schema.TypeList,
										Optional: true,
										Computed: true,
										Elem: &schema.Schema{
											Type: schema.TypeString,
										},
									},
									"endpoint_subnet_id": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"ip_families": {
										Type:     schema.TypeList,
										Optional: true,
										Computed: true,
										ForceNew: true,
										Elem: &schema.Schema{
											Type: schema.TypeString,
										},
									},
									"is_endpoint_public_ip_enabled": {
										Type:     schema.TypeBool,
										Optional: true,
										Computed: true,
									},
									"node_pools": {
										Type:     schema.TypeList,
										Optional: true,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"is_virtual_node": {
													Type:     schema.TypeBool,
													Required: true,
												},
												"node_pool_name": {
													Type:     schema.TypeString,
													Required: true,
												},
												"placement_configs": {
													Type:     schema.TypeList,
													Required: true,
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"availability_domain": {
																Type:             schema.TypeString,
																Required:         true,
																DiffSuppressFunc: tfresource.EqualIgnoreCaseSuppressDiff,
															},
															"subnet_id": {
																Type:     schema.TypeString,
																Required: true,
															},
															"fault_domains": {
																Type:     schema.TypeList,
																Optional: true,
																Computed: true,
																Elem: &schema.Schema{
																	Type: schema.TypeString,
																},
															},
														},
													},
												},
												"size": {
													Type:     schema.TypeInt,
													Required: true,
												},
												"boot_volume_size_in_gbs": {
													Type:             schema.TypeString,
													Optional:         true,
													Computed:         true,
													ValidateFunc:     tfresource.ValidateInt64TypeString,
													DiffSuppressFunc: tfresource.Int64StringDiffSuppressFunction,
												},
												"image_id": {
													Type:     schema.TypeString,
													Optional: true,
													Computed: true,
												},
												"initial_virtual_node_labels": {
													Type:     schema.TypeList,
													Optional: true,
													Computed: true,
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"key": {
																Type:     schema.TypeString,
																Optional: true,
																Computed: true,
															},
															"value": {
																Type:     schema.TypeString,
																Optional: true,
																Computed: true,
															},
														},
													},
												},
												"kubernetes_version": {
													Type:     schema.TypeString,
													Optional: true,
													Computed: true,
												},
												"max_pods_per_node": {
													Type:     schema.TypeInt,
													Optional: true,
													Computed: true,
												},
												"memory_in_gbs": {
													Type:     schema.TypeFloat,
													Optional: true,
													Computed: true,
												},
												"node_metadata": {
													Type:     schema.TypeMap,
													Optional: true,
													Computed: true,
													Elem:     schema.TypeString,
												},
												"node_nsg_ids": {
													Type:     schema.TypeList,
													Optional: true,
													Computed: true,
													Elem: &schema.Schema{
														Type: schema.TypeString,
													},
												},
												"node_shape": {
													Type:     schema.TypeString,
													Optional: true,
													Computed: true,
												},
												"ocpus": {
													Type:     schema.TypeFloat,
													Optional: true,
													Computed: true,
												},
												"pod_nsg_ids": {
													Type:     schema.TypeList,
													Optional: true,
													Computed: true,
													Elem: &schema.Schema{
														Type: schema.TypeString,
													},
												},
												"pod_shape": {
													Type:     schema.TypeString,
													Optional: true,
													Computed: true,
												},
												"pod_subnet_ids": {
													Type:     schema.TypeList,
													Optional: true,
													Computed: true,
													Elem: &schema.Schema{
														Type: schema.TypeString,
													},
												},
												"taints": {
													Type:     schema.TypeList,
													Optional: true,
													Computed: true,
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"effect": {
																Type:     schema.TypeString,
																Optional: true,
																Computed: true,
															},
															"key": {
																Type:     schema.TypeString,
																Optional: true,
																Computed: true,
															},
															"value": {
																Type:     schema.TypeString,
																Optional: true,
																Computed: true,
															},
														},
													},
												},
											},
										},
									},
									"pods_cidr": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"service_lb_subnet_ids": {
										Type:     schema.TypeList,
										Optional: true,
										Computed: true,
										ForceNew: true,
										Elem: &schema.Schema{
											Type: schema.TypeString,
										},
									},
									"services_cidr": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
									"type": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										ForceNew: true,
									},
								},
							},
						},
						"secrets": {
							Type:     schema.TypeList,
							Optional: true,
							Elem: &schema.Resource{Schema: map[string]*schema.Schema{
								"secret_name": {
									Type:     schema.TypeString,
									Required: true,
								},
								"template_object_storage_path": {
									Type:     schema.TypeString,
									Optional: true,
								},
								"secret_data": {
									Type:     schema.TypeList,
									Required: true,
									Elem: &schema.Resource{
										Schema: map[string]*schema.Schema{
											"key": {
												Type:     schema.TypeString,
												Required: true,
											},
											"secret_id": {
												Type:     schema.TypeString,
												Required: true,
											},
										},
									},
								},
							}},
						},
						"manifest_object_storage_path": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"component_value_overrides": {
							Type:     schema.TypeList,
							Optional: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"component_name": {
										Type:     schema.TypeString,
										Required: true,
									},
									"value_overrides": {
										Type:     schema.TypeMap,
										Required: true,
										Elem:     &schema.Schema{Type: schema.TypeString},
									},
								},
							},
						},
					},
				},
			},
			"omk": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"instance_id": {
							Type:     schema.TypeString,
							Required: true,
						},
						"cluster_id": {
							Type:     schema.TypeString,
							Required: true,
						},
						"cluster_namespace_id": {
							Type:     schema.TypeString,
							Required: true,
						},

						"namespace_name": {
							Type:     schema.TypeString,
							Required: true,
						},
						"new_omk_details": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							MaxItems: 1,
							MinItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"cluster_namespace_profile_version_id": {
										Type:     schema.TypeString,
										Required: true,
									},
									"namespace_annotations": {
										Type:     schema.TypeList,
										Required: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"key": {
													Type:     schema.TypeString,
													Required: true,
												},
												"value": {
													Type:     schema.TypeString,
													Required: true,
												},
											},
										},
									},
									"namespace_labels": {
										Type:     schema.TypeList,
										Optional: true,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"key": {
													Type:     schema.TypeString,
													Required: true,
												},
												"value": {
													Type:     schema.TypeString,
													Required: true,
												},
											},
										},
									},
								},
							},
						},
						"secrets": {
							Type:     schema.TypeList,
							Optional: true,
							Elem: &schema.Resource{Schema: map[string]*schema.Schema{
								"secret_name": {
									Type:     schema.TypeString,
									Required: true,
								},
								"template_object_storage_path": {
									Type:     schema.TypeString,
									Optional: true,
								},
								"secret_data": {
									Type:     schema.TypeList,
									Required: true,
									Elem: &schema.Resource{
										Schema: map[string]*schema.Schema{
											"key": {
												Type:     schema.TypeString,
												Required: true,
											},
											"secret_id": {
												Type:     schema.TypeString,
												Required: true,
											},
										},
									},
								},
							}},
						},
						"manifest_object_storage_path": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"component_value_overrides": {
							Type:     schema.TypeList,
							Optional: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"component_name": {
										Type:     schema.TypeString,
										Required: true,
									},
									"value_overrides": {
										Type:     schema.TypeMap,
										Required: true,
										Elem:     &schema.Schema{Type: schema.TypeString},
									},
								},
							},
						},
					},
				},
			},
			"opensearch": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"dashboard_node": {
							Type:     schema.TypeList,
							Required: true,
							MaxItems: 1,
							MinItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"opendashboard_node_count": {
										Type:     schema.TypeInt,
										Required: true,
									},
									"opendashboard_node_host_memory_gb": {
										Type:     schema.TypeInt,
										Required: true,
									},
									"opendashboard_node_host_ocpu_count": {
										Type:     schema.TypeInt,
										Required: true,
									},
								},
							},
						},
						"data_node": {
							Type:     schema.TypeList,
							Required: true,
							MaxItems: 1,
							MinItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"data_node_count": {
										Type:     schema.TypeInt,
										Required: true,
									},
									"data_node_host_memory_gb": {
										Type:     schema.TypeInt,
										Required: true,
									},
									"data_node_host_ocpu_count": {
										Type:     schema.TypeInt,
										Required: true,
									},
									"data_node_storage_gb": {
										Type:     schema.TypeInt,
										Required: true,
									},
								},
							},
						},
						"instance_id": {
							Type:     schema.TypeString,
							Required: true,
						},
						"master_node": {
							Type:     schema.TypeList,
							Required: true,
							MaxItems: 1,
							MinItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"master_node_count": {
										Type:     schema.TypeInt,
										Required: true,
									},
									"master_node_host_memory_gb": {
										Type:     schema.TypeInt,
										Required: true,
									},
									"master_node_host_ocpu_count": {
										Type:     schema.TypeInt,
										Required: true,
									},
								},
							},
						},
						"master_secret_id": {
							Type:     schema.TypeString,
							Required: true,
						},
						"subnet_id": {
							Type:     schema.TypeString,
							Required: true,
							ForceNew: true,
						},
						"version": {
							Type:     schema.TypeString,
							Required: true,
						},
					},
				},
			},
			"postgresql": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"credentials": {
							Type:     schema.TypeList,
							Required: true,
							MaxItems: 1,
							MinItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"secret_id": {
										Type:     schema.TypeString,
										Required: true,
									},
									"username": {
										Type:     schema.TypeString,
										Required: true,
									},
									"secret_version": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
									},
								},
							},
						},
						"db_version": {
							Type:     schema.TypeString,
							Required: true,
						},
						"instance_id": {
							Type:     schema.TypeString,
							Required: true,
						},
						"iops": {
							Type:             schema.TypeString,
							Required:         true,
							ValidateFunc:     tfresource.ValidateInt64TypeString,
							DiffSuppressFunc: tfresource.Int64StringDiffSuppressFunction,
						},
						"network_details": {
							Type:     schema.TypeList,
							Required: true,
							MaxItems: 1,
							MinItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"subnet_id": {
										Type:     schema.TypeString,
										Required: true,
									},
									"is_reader_endpoint_enabled": {
										Type:     schema.TypeBool,
										Optional: true,
										Computed: true,
									},
									"nsg_ids": {
										Type:     schema.TypeSet,
										Optional: true,
										Computed: true,
										Set:      tfresource.LiteralTypeHashCodeForSets,
										Elem: &schema.Schema{
											Type: schema.TypeString,
										},
									},
									"primary_db_endpoint_private_ip": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
									},
								},
							},
						},
						"shape": {
							Type:     schema.TypeString,
							Required: true,
						},
						"config_id": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"instance_memory_size_in_gbs": {
							Type:     schema.TypeInt,
							Optional: true,
							Computed: true,
						},
						"instance_ocpu_count": {
							Type:     schema.TypeInt,
							Optional: true,
							Computed: true,
						},
						"node_count": {
							Type:     schema.TypeInt,
							Optional: true,
							Computed: true,
						},
						"node_details": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"display_name": {
										Type:     schema.TypeString,
										Required: true,
									},
									"private_ip": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
									},
								},
							},
						},
						"artifact_object_storage_path": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"db_credentials": {
							Type:     schema.TypeList,
							Optional: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"user_name": {
										Type:     schema.TypeString,
										Required: true,
									},
									"secret_id": {
										Type:      schema.TypeString,
										Required:  true,
										Sensitive: true,
									},
									"user_type": {
										Type:     schema.TypeString,
										Required: true,
									},
								},
							},
						},
					},
				},
			},
			"add_service_trigger": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"deploy_artifacts_trigger": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			"retry_trigger": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			// Computed
			"lifecycle_details": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"service_details": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"additional_details": {
							Type:     schema.TypeList,
							Computed: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"assigned_connections": {
										Type:     schema.TypeList,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"connection_id": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"connection_name": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"requested_by": {
													Type:     schema.TypeString,
													Computed: true,
												},
											},
										},
									},
									"cluster_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"config_set": {
										Type:     schema.TypeList,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"managed_by": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"oci_cache_config_set_id": {
													Type:     schema.TypeString,
													Computed: true,
												},
											},
										},
									},
									"endpoint_details": {
										Type:     schema.TypeList,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"endpoint_id": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"endpoint_name": {
													Type:     schema.TypeString,
													Computed: true,
												},
											},
										},
									},
									"enterprise_ai_private_endpoint_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"helm_releases": {
										Type:     schema.TypeList,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"helm_chart_version": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"release_name": {
													Type:     schema.TypeString,
													Computed: true,
												},
											},
										},
									},
									"kafka_cluster_config_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"managed_by": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"model_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"model_version": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"namespace": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"node_pools": {
										Type:     schema.TypeList,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"node_pool_id": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"node_pool_name": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"type": {
													Type:     schema.TypeString,
													Computed: true,
												},
											},
										},
									},
									"oci_region": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"private_endpoint_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"project_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
									"users_attached": {
										Type:     schema.TypeList,
										Computed: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"instance_id": {
													Type:     schema.TypeString,
													Computed: true,
												},
												"oci_cache_user_id": {
													Type:     schema.TypeString,
													Computed: true,
												},
											},
										},
									},
									"vector_store_id": {
										Type:     schema.TypeString,
										Computed: true,
									},
								},
							},
						},
						"current_artifact_path": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"display_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"instance_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"service_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"service_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"service_url": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"status": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
			"subnet_id": {
				Type:     schema.TypeString,
				Optional: true,
			},

			"state": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"system_tags": {
				Type:     schema.TypeMap,
				Computed: true,
				Elem:     schema.TypeString,
			},
			"time_created": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"time_updated": {
				Type:     schema.TypeString,
				Computed: true,
			},
		},
	}
	for _, block := range []string{"oke", "omk"} {
		fields := resource.Schema[block].Elem.(*schema.Resource).Schema
		for _, field := range []string{"cluster_id", "cluster_namespace_id", "namespace_name"} {
			if block == "oke" && field != "cluster_id" {
				continue
			}
			if definition := fields[field]; definition != nil {
				definition.Required = false
				definition.Optional = true
			}
		}
	}
	resource.Schema["archive_bucket_instance_id"] = &schema.Schema{Type: schema.TypeString, Optional: true}
	okeFields := resource.Schema["oke"].Elem.(*schema.Resource).Schema
	okeFields["action"] = &schema.Schema{Type: schema.TypeString, Optional: true}
	okeFields["helm_chart_details"] = &schema.Schema{Type: schema.TypeList, Optional: true, Elem: &schema.Resource{Schema: map[string]*schema.Schema{
		"release_name": {Type: schema.TypeString, Required: true},
		"image_url":    {Type: schema.TypeString, Optional: true},
	}}}
	addDifArtifactSchemas(resource)
	allowDifServiceAdditions(resource)
	return resource
}

func createDifStackWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &DifStackResourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).StackClient()

	if e := tfresource.CreateResourceWithContext(ctx, d, sync); e != nil {
		return tfresource.HandleDiagError(m, e)
	}

	if _, ok := sync.D.GetOkExists("deploy_artifacts_trigger"); ok {
		err := sync.DeployArtifactsWithContext(ctx)
		if err != nil {
			return tfresource.HandleDiagError(m, err)
		}
	}
	return nil

}

func readDifStackWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &DifStackResourceCrud{InRefresh: true}
	sync.D = d
	sync.Client = m.(*client.OracleClients).StackClient()

	return tfresource.HandleDiagError(m, tfresource.ReadResourceWithContext(ctx, sync))
}

func updateDifStackWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &DifStackResourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).StackClient()

	if _, ok := sync.D.GetOkExists("add_service_trigger"); ok && sync.D.HasChange("add_service_trigger") {
		oldRaw, newRaw := sync.D.GetChange("add_service_trigger")
		if oldRaw.(int) < newRaw.(int) {
			sync.SkipSetData = true
			if err := sync.AddServiceWithContext(ctx); err != nil {
				// Preserve both action diffs when AddService fails.
				sync.D.Set("add_service_trigger", oldRaw)
				if sync.D.HasChange("deploy_artifacts_trigger") {
					if deployOld, _ := sync.D.GetChange("deploy_artifacts_trigger"); deployOld != nil {
						sync.D.Set("deploy_artifacts_trigger", deployOld)
					}
				}
				return tfresource.HandleDiagError(m, err)
			}
			sync.SkipSetData = false
		} else {
			sync.D.Set("add_service_trigger", oldRaw)
			return tfresource.HandleDiagError(m, fmt.Errorf("new value of trigger should be greater than the old value"))
		}
	}

	if _, ok := sync.D.GetOkExists("deploy_artifacts_trigger"); ok && sync.D.HasChange("deploy_artifacts_trigger") {
		oldRaw, newRaw := sync.D.GetChange("deploy_artifacts_trigger")
		if oldRaw.(int) < newRaw.(int) {
			sync.SkipSetData = true
			if err := sync.DeployArtifactsWithContext(ctx); err != nil {
				sync.D.Set("deploy_artifacts_trigger", oldRaw)
				return tfresource.HandleDiagError(m, err)
			}
			sync.SkipSetData = false
		} else {
			sync.D.Set("deploy_artifacts_trigger", oldRaw)
			return tfresource.HandleDiagError(m, fmt.Errorf("new value of trigger should be greater than the old value"))
		}
	}

	if _, ok := sync.D.GetOkExists("retry_trigger"); ok && sync.D.HasChange("retry_trigger") {
		oldRaw, newRaw := sync.D.GetChange("retry_trigger")
		if oldRaw.(int) < newRaw.(int) {
			sync.SkipSetData = true
			if err := sync.RetryStack(ctx); err != nil {
				sync.D.Set("retry_trigger", oldRaw)
				return tfresource.HandleDiagError(m, err)
			}
			sync.SkipSetData = false
		} else {
			sync.D.Set("retry_trigger", oldRaw)
			return tfresource.HandleDiagError(m, fmt.Errorf("new value of trigger should be greater than the old value"))
		}
	}

	if err := tfresource.UpdateResourceWithContext(ctx, d, sync); err != nil {
		return tfresource.HandleDiagError(m, err)
	}

	return nil
}

func deleteDifStackWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &DifStackResourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).StackClient()
	sync.DisableNotFoundRetries = true

	return tfresource.HandleDiagError(m, tfresource.DeleteResourceWithContext(ctx, d, sync))
}

type DifStackResourceCrud struct {
	tfresource.BaseCrud
	Client                 *oci_dif.StackClient
	Res                    *oci_dif.Stack
	DisableNotFoundRetries bool
	SkipSetData            bool
	InRefresh              bool
}

func (s *DifStackResourceCrud) ID() string {
	return *s.Res.Id
}

func (s *DifStackResourceCrud) CreatedPending() []string {
	return []string{
		string(oci_dif.StackLifecycleStateCreating),
	}
}

func (s *DifStackResourceCrud) CreatedTarget() []string {
	return []string{
		string(oci_dif.StackLifecycleStateActive),
		string(oci_dif.StackLifecycleStateNeedsAttention),
	}
}

func (s *DifStackResourceCrud) DeletedPending() []string {
	return []string{
		string(oci_dif.StackLifecycleStateDeleting),
	}
}

func (s *DifStackResourceCrud) DeletedTarget() []string {
	return []string{
		string(oci_dif.StackLifecycleStateDeleted),
	}
}

func (s *DifStackResourceCrud) CreateWithContext(ctx context.Context) error {
	request := oci_dif.CreateStackRequest{}

	if adb, ok := s.D.GetOkExists("adb"); ok {
		interfaces := adb.([]interface{})
		tmp := make([]oci_dif.AdbDetail, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "adb", stateDataIndex)
			converted, err := s.mapToAdbDetail(fieldKeyFormat)
			if err != nil {
				return err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange("adb") {
			request.Adb = tmp
		}
	}

	if aidataplatform, ok := s.D.GetOkExists("aidataplatform"); ok {
		interfaces := aidataplatform.([]interface{})
		tmp := make([]oci_dif.AiDataPlatformDetail, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "aidataplatform", stateDataIndex)
			converted, err := s.mapToAiDataPlatformDetail(fieldKeyFormat)
			if err != nil {
				return err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange("aidataplatform") {
			request.Aidataplatform = tmp
		}
	}

	if cache, ok := s.D.GetOkExists("cache"); ok {
		interfaces := cache.([]interface{})
		tmp := make([]oci_dif.CacheServiceDetail, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "cache", stateDataIndex)
			converted, err := s.mapToCacheServiceDetail(fieldKeyFormat)
			if err != nil {
				return err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange("cache") {
			request.Cache = tmp
		}
	}

	if compartmentId, ok := s.D.GetOkExists("compartment_id"); ok {
		tmp := compartmentId.(string)
		request.CompartmentId = &tmp
	}

	if dataflow, ok := s.D.GetOkExists("dataflow"); ok {
		interfaces := dataflow.([]interface{})
		tmp := make([]oci_dif.DataflowDetail, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "dataflow", stateDataIndex)
			converted, err := s.mapToDataflowDetail(fieldKeyFormat)
			if err != nil {
				return err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange("dataflow") {
			request.Dataflow = tmp
		}
	}

	if dataintegration, ok := s.D.GetOkExists("dataintegration"); ok {
		interfaces := dataintegration.([]interface{})
		tmp := make([]oci_dif.DataIntegrationDetail, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "dataintegration", stateDataIndex)
			converted, err := s.mapToDataIntegrationDetail(fieldKeyFormat)
			if err != nil {
				return err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange("dataintegration") {
			request.Dataintegration = tmp
		}
	}

	if definedTags, ok := s.D.GetOkExists("defined_tags"); ok {
		convertedDefinedTags, err := tfresource.MapToDefinedTags(definedTags.(map[string]interface{}))
		if err != nil {
			return err
		}
		request.DefinedTags = convertedDefinedTags
	}

	if displayName, ok := s.D.GetOkExists("display_name"); ok {
		tmp := displayName.(string)
		request.DisplayName = &tmp
	}

	if enterpriseai, ok := s.D.GetOkExists("enterpriseai"); ok {
		interfaces := enterpriseai.([]interface{})
		tmp := make([]oci_dif.EnterpriseAiDetail, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "enterpriseai", stateDataIndex)
			converted, err := s.mapToEnterpriseAiDetail(fieldKeyFormat)
			if err != nil {
				return err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange("enterpriseai") {
			request.Enterpriseai = tmp
		}
	}

	if freeformTags, ok := s.D.GetOkExists("freeform_tags"); ok {
		request.FreeformTags = tfresource.ObjectMapToStringMap(freeformTags.(map[string]interface{}))
	}

	if genai, ok := s.D.GetOkExists("genai"); ok {
		interfaces := genai.([]interface{})
		tmp := make([]oci_dif.GenAiDetail, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "genai", stateDataIndex)
			converted, err := s.mapToGenAiDetail(fieldKeyFormat)
			if err != nil {
				return err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange("genai") {
			request.Genai = tmp
		}
	}

	if ggcs, ok := s.D.GetOkExists("ggcs"); ok {
		interfaces := ggcs.([]interface{})
		tmp := make([]oci_dif.GgcsDetail, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "ggcs", stateDataIndex)
			converted, err := s.mapToGgcsDetail(fieldKeyFormat)
			if err != nil {
				return err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange("ggcs") {
			request.Ggcs = tmp
		}
	}

	if managedkafka, ok := s.D.GetOkExists("managedkafka"); ok {
		interfaces := managedkafka.([]interface{})
		tmp := make([]oci_dif.ManagedKafkaDetail, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "managedkafka", stateDataIndex)
			converted, err := s.mapToManagedKafkaDetail(fieldKeyFormat)
			if err != nil {
				return err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange("managedkafka") {
			request.Managedkafka = tmp
		}
	}

	if notificationEmail, ok := s.D.GetOkExists("notification_email"); ok {
		tmp := notificationEmail.(string)
		request.NotificationEmail = &tmp
	}

	if objectstorage, ok := s.D.GetOkExists("objectstorage"); ok {
		interfaces := objectstorage.([]interface{})
		tmp := make([]oci_dif.ObjectStorageDetail, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "objectstorage", stateDataIndex)
			converted, err := s.mapToObjectStorageDetail(fieldKeyFormat)
			if err != nil {
				return err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange("objectstorage") {
			request.Objectstorage = tmp
		}
	}

	if oke, ok := s.D.GetOkExists("oke"); ok {
		interfaces := oke.([]interface{})
		tmp := make([]oci_dif.OkeDetail, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "oke", stateDataIndex)
			converted, err := s.mapToOkeDetail(fieldKeyFormat)
			if err != nil {
				return err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange("oke") {
			request.Oke = tmp
		}
	}

	if omk, ok := s.D.GetOkExists("omk"); ok {
		interfaces := omk.([]interface{})
		tmp := make([]oci_dif.OmkDetail, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "omk", stateDataIndex)
			converted, err := s.mapToOmkDetail(fieldKeyFormat)
			if err != nil {
				return err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange("omk") {
			request.Omk = tmp
		}
	}

	if opensearch, ok := s.D.GetOkExists("opensearch"); ok {
		interfaces := opensearch.([]interface{})
		tmp := make([]oci_dif.OpenSearchDetail, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "opensearch", stateDataIndex)
			converted, err := s.mapToOpenSearchDetail(fieldKeyFormat)
			if err != nil {
				return err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange("opensearch") {
			request.Opensearch = tmp
		}
	}

	if postgresql, ok := s.D.GetOkExists("postgresql"); ok {
		interfaces := postgresql.([]interface{})
		tmp := make([]oci_dif.PostgreSqlDbSystemDetail, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "postgresql", stateDataIndex)
			converted, err := s.mapToPostgreSqlDbSystemDetail(fieldKeyFormat)
			if err != nil {
				return err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange("postgresql") {
			request.Postgresql = tmp
		}
	}

	if services, ok := s.D.GetOkExists("services"); ok {
		set := services.(*schema.Set)
		list := set.List()
		tmp := make([]oci_dif.ServiceEnum, len(list))
		for i := range list {
			if list[i] != nil {
				tmp[i] = oci_dif.ServiceEnum(list[i].(string))
			}
		}
		if len(tmp) != 0 || s.D.HasChange("services") {
			request.Services = tmp
		}
	}

	if stackTemplates, ok := s.D.GetOkExists("stack_templates"); ok {
		set := stackTemplates.(*schema.Set)
		list := set.List()
		tmp := make([]oci_dif.StackTemplateEnum, len(list))
		for i := range list {
			if list[i] != nil {
				tmp[i] = oci_dif.StackTemplateEnum(list[i].(string))
			}
		}
		if len(tmp) != 0 || s.D.HasChange("stack_templates") {
			request.StackTemplates = tmp
		}
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "dif")

	response, err := s.Client.CreateStack(ctx, request)
	if err != nil {
		return err
	}

	workId := response.OpcWorkRequestId
	var identifier *string
	identifier = response.Id
	if identifier != nil {
		s.D.SetId(*identifier)
	}
	return s.getStackFromWorkRequest(ctx, workId, tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "dif"), "dataintelligenceentity", oci_dif.ActionTypeCreated, s.D.Timeout(schema.TimeoutCreate))
}

func (s *DifStackResourceCrud) getStackFromWorkRequest(ctx context.Context, workId *string, retryPolicy *oci_common.RetryPolicy,
	entityType string, actionTypeEnum oci_dif.ActionTypeEnum, timeout time.Duration) error {

	// Wait until it finishes
	stackId, err := stackWaitForWorkRequest(ctx, workId, entityType,
		actionTypeEnum, timeout, s.DisableNotFoundRetries, s.Client)

	if err != nil {
		var _wrId, _sid string
		if workId != nil {
			_wrId = *workId
		}
		if stackId != nil {
			_sid = *stackId
		}
		log.Printf("[ERROR] work request failed: workRequestId=%s stackId=%s entity=%s action=%s error=%v", _wrId, _sid, entityType, actionTypeEnum, err)
		return err
	}
	var _wrSuc, _sidSuc string
	if workId != nil {
		_wrSuc = *workId
	}
	if stackId != nil {
		_sidSuc = *stackId
	}
	log.Printf("[INFO] work request succeeded: workRequestId=%s stackId=%s entity=%s action=%s", _wrSuc, _sidSuc, entityType, actionTypeEnum)
	s.D.SetId(*stackId)

	return s.GetWithContext(ctx)
}

func stackWorkRequestShouldRetryFunc(timeout time.Duration) func(response oci_common.OCIOperationResponse) bool {
	startTime := time.Now()
	stopTime := startTime.Add(timeout)
	return func(response oci_common.OCIOperationResponse) bool {

		// Stop after timeout has elapsed
		if time.Now().After(stopTime) {
			return false
		}

		// Make sure we stop on default rules
		if tfresource.ShouldRetry(response, false, "dif", startTime) {
			return true
		}

		// Only stop if the time Finished is set
		if workRequestResponse, ok := response.Response.(oci_dif.GetWorkRequestResponse); ok {
			return workRequestResponse.TimeFinished == nil
		}
		return false
	}
}

func stackWaitForWorkRequest(ctx context.Context, wId *string, entityType string, action oci_dif.ActionTypeEnum,
	timeout time.Duration, disableFoundRetries bool, client *oci_dif.StackClient) (*string, error) {
	retryPolicy := tfresource.GetRetryPolicy(disableFoundRetries, "dif")
	retryPolicy.ShouldRetryOperation = stackWorkRequestShouldRetryFunc(timeout)

	response := oci_dif.GetWorkRequestResponse{}
	stateConf := &retry.StateChangeConf{
		Pending: []string{
			string(oci_dif.OperationStatusInProgress),
			string(oci_dif.OperationStatusAccepted),
			string(oci_dif.OperationStatusCancelling),
			string(oci_dif.OperationStatusWaiting),
			string(oci_dif.OperationStatusNeedsAttention),
		},
		Target: []string{
			string(oci_dif.OperationStatusSucceeded),
			string(oci_dif.OperationStatusFailed),
			string(oci_dif.OperationStatusCancelled),
		},
		Refresh: func() (interface{}, string, error) {
			var err error
			response, err = client.GetWorkRequest(ctx,
				oci_dif.GetWorkRequestRequest{
					WorkRequestId: wId,
					RequestMetadata: oci_common.RequestMetadata{
						RetryPolicy: retryPolicy,
					},
				})
			if err != nil {
				var _wr string
				if wId != nil {
					_wr = *wId
				}
				log.Printf("[ERROR] GetWorkRequest failed: workRequestId=%s error=%v", _wr, err)
			}
			wr := &response.WorkRequest
			return wr, string(wr.Status), err
		},
		Timeout: timeout,
	}
	if _, e := stateConf.WaitForState(); e != nil {
		return nil, e
	}

	var identifier *string
	for _, res := range response.Resources {
		if res.EntityType != nil && strings.Contains(strings.ToLower(*res.EntityType), entityType) {
			if res.ActionType == action {
				identifier = res.Identifier
				break
			}
		}
	}
	// if a single resource is returned, use its identifier
	if identifier == nil && len(response.Resources) == 1 {
		identifier = response.Resources[0].Identifier
	}

	if identifier == nil || response.Status == oci_dif.OperationStatusFailed || response.Status == oci_dif.OperationStatusCancelled {
		return nil, getErrorFromDifStackWorkRequest(ctx, client, wId, retryPolicy, entityType, action)
	}

	return identifier, nil
}

func getErrorFromDifStackWorkRequest(ctx context.Context, client *oci_dif.StackClient, workId *string, retryPolicy *oci_common.RetryPolicy, entityType string, action oci_dif.ActionTypeEnum) error {
	response, err := client.ListWorkRequestErrors(ctx,
		oci_dif.ListWorkRequestErrorsRequest{
			WorkRequestId: workId,
			RequestMetadata: oci_common.RequestMetadata{
				RetryPolicy: retryPolicy,
			},
		})
	if err != nil {
		return err
	}

	allErrs := make([]string, 0)
	for _, wrkErr := range response.Items {
		allErrs = append(allErrs, *wrkErr.Message)
	}
	errorMessage := strings.Join(allErrs, "\n")

	var _wr string
	if workId != nil {
		_wr = *workId
	}
	workRequestErr := fmt.Errorf("work request did not succeed, workId: %s, entity: %s, action: %s. Message: %s", _wr, entityType, action, errorMessage)

	return workRequestErr
}

func (s *DifStackResourceCrud) GetWithContext(ctx context.Context) error {
	request := oci_dif.GetStackRequest{}

	tmp := s.D.Id()
	request.StackId = &tmp

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "dif")

	response, err := s.Client.GetStack(ctx, request)
	if err != nil {
		return err
	}

	s.Res = &response.Stack
	return nil
}

func (s *DifStackResourceCrud) UpdateWithContext(ctx context.Context) error {
	if compartment, ok := s.D.GetOkExists("compartment_id"); ok && s.D.HasChange("compartment_id") {
		oldRaw, newRaw := s.D.GetChange("compartment_id")
		if newRaw != "" && oldRaw != "" {
			s.SkipSetData = true
			err := s.updateCompartment(ctx, compartment)
			if err != nil {
				// leave SkipSetData true on error
				s.D.Set("compartment_id", oldRaw)
				return err
			}
			s.SkipSetData = false
		}
	}

	hasAdditions, hasDeletions, hasUpdates := scanStackChanges(s.D)

	triggerChanged := s.D.HasChange("add_service_trigger")

	if hasDeletions {
		return fmt.Errorf("Deletions are not permitted for services, stack templates, or service blocks")
	}
	if hasAdditions && !triggerChanged {
		return fmt.Errorf("Additions require increasing add_service_trigger; increment this value to proceed")
	}
	if !hasUpdates {
		return nil
	}

	// Build UpdateStack request only with changed fields
	request := oci_dif.UpdateStackRequest{}
	var changedServices []string

	if adb, ok := s.D.GetOkExists("adb"); ok && s.D.HasChange("adb") {
		interfaces := adb.([]interface{})
		tmp := make([]oci_dif.AdbUpdateDetail, 0, len(interfaces))
		for i := range interfaces {
			if s.D.HasChange(fmt.Sprintf("adb.%d.data_storage_size_in_tbs", i)) ||
				s.D.HasChange(fmt.Sprintf("adb.%d.ecpu", i)) ||
				s.D.HasChange(fmt.Sprintf("adb.%d.is_mtls_connection_required", i)) {
				fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "adb", i)
				converted, err := s.mapToAdbUpdateDetail(fieldKeyFormat)
				if err != nil {
					return err
				}
				tmp = append(tmp, converted)
			}
		}
		if len(tmp) > 0 {
			request.Adb = tmp
			changedServices = append(changedServices, "ADB")
		}
	}

	if dataflow, ok := s.D.GetOkExists("dataflow"); ok && s.D.HasChange("dataflow") {
		interfaces := dataflow.([]interface{})
		tmp := make([]oci_dif.DataflowUpdateDetail, 0, len(interfaces))
		for i := range interfaces {
			if s.D.HasChange(fmt.Sprintf("dataflow.%d.num_executors", i)) ||
				s.D.HasChange(fmt.Sprintf("dataflow.%d.driver_shape", i)) ||
				s.D.HasChange(fmt.Sprintf("dataflow.%d.executor_shape", i)) ||
				s.D.HasChange(fmt.Sprintf("dataflow.%d.spark_version", i)) ||
				s.D.HasChange(fmt.Sprintf("dataflow.%d.driver_shape_config", i)) ||
				s.D.HasChange(fmt.Sprintf("dataflow.%d.executor_shape_config", i)) ||
				s.D.HasChange(fmt.Sprintf("dataflow.%d.private_endpoint_id", i)) ||
				s.D.HasChange(fmt.Sprintf("dataflow.%d.connections", i)) ||
				s.D.HasChange(fmt.Sprintf("dataflow.%d.log_bucket_instance_id", i)) ||
				s.D.HasChange(fmt.Sprintf("dataflow.%d.warehouse_bucket_instance_id", i)) {
				fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "dataflow", i)
				converted, err := s.mapToDataflowUpdateDetail(fieldKeyFormat)
				if err != nil {
					return err
				}
				tmp = append(tmp, converted)
			}
		}
		if len(tmp) > 0 {
			request.Dataflow = tmp
			changedServices = append(changedServices, "DATAFLOW")
		}
	}

	// Tags
	if definedTags, ok := s.D.GetOkExists("defined_tags"); ok && s.D.HasChange("defined_tags") {
		convertedDefinedTags, err := tfresource.MapToDefinedTags(definedTags.(map[string]interface{}))
		if err != nil {
			return err
		}
		request.DefinedTags = convertedDefinedTags
	}
	if freeformTags, ok := s.D.GetOkExists("freeform_tags"); ok && s.D.HasChange("freeform_tags") {
		request.FreeformTags = tfresource.ObjectMapToStringMap(freeformTags.(map[string]interface{}))
	}

	if genai, ok := s.D.GetOkExists("genai"); ok && s.D.HasChange("genai") {
		interfaces := genai.([]interface{})
		tmp := make([]oci_dif.GenAiUpdateDetail, 0, len(interfaces))
		for i := range interfaces {
			if s.D.HasChange(fmt.Sprintf("genai.%d.unit_count", i)) ||
				s.D.HasChange(fmt.Sprintf("genai.%d.endpoints", i)) {
				fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "genai", i)
				converted, err := s.mapToGenAiUpdateDetail(fieldKeyFormat)
				if err != nil {
					return err
				}
				tmp = append(tmp, converted)
			}
		}
		if len(tmp) > 0 {
			request.Genai = tmp
			changedServices = append(changedServices, "GENAI")
		}
	}

	if ggcs, ok := s.D.GetOkExists("ggcs"); ok && s.D.HasChange("ggcs") {
		interfaces := ggcs.([]interface{})
		tmp := make([]oci_dif.GgcsUpdateDetail, 0, len(interfaces))
		for i := range interfaces {
			if s.D.HasChange(fmt.Sprintf("ggcs.%d.ocpu", i)) ||
				s.D.HasChange(fmt.Sprintf("ggcs.%d.connections", i)) ||
				s.D.HasChange(fmt.Sprintf("ggcs.%d.public_subnet_id", i)) {
				fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "ggcs", i)
				converted, err := s.mapToGgcsUpdateDetail(fieldKeyFormat)
				if err != nil {
					return err
				}
				tmp = append(tmp, converted)
			}
		}
		if len(tmp) > 0 {
			request.Ggcs = tmp
			changedServices = append(changedServices, "GGCS")
		}
	}

	if notificationEmail, ok := s.D.GetOkExists("notification_email"); ok && s.D.HasChange("notification_email") {
		tmp := notificationEmail.(string)
		request.NotificationEmail = &tmp
	}

	if objectstorage, ok := s.D.GetOkExists("objectstorage"); ok && s.D.HasChange("objectstorage") {
		interfaces := objectstorage.([]interface{})
		tmp := make([]oci_dif.ObjectStorageUpdateDetail, 0, len(interfaces))
		for i := range interfaces {
			if s.D.HasChange(fmt.Sprintf("objectstorage.%d.auto_tiering", i)) ||
				s.D.HasChange(fmt.Sprintf("objectstorage.%d.object_versioning", i)) {
				fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "objectstorage", i)
				converted, err := s.mapToObjectStorageUpdateDetail(fieldKeyFormat)
				if err != nil {
					return err
				}
				tmp = append(tmp, converted)
			}
		}
		if len(tmp) > 0 {
			request.Objectstorage = tmp
			changedServices = append(changedServices, "OBJECTSTORAGE")
		}
	}

	if value, ok := s.D.GetOkExists("cache"); ok && s.D.HasChange("cache") {
		interfaces := value.([]interface{})
		tmp := make([]oci_dif.CacheServiceUpdateDetail, 0, len(interfaces))
		for i := range interfaces {
			if s.D.HasChange(fmt.Sprintf("cache.%d.clusters", i)) ||
				s.D.HasChange(fmt.Sprintf("cache.%d.users", i)) {
				converted, err := s.mapToCacheServiceUpdateDetail(fmt.Sprintf("cache.%d.%%s", i))
				if err != nil {
					return err
				}
				tmp = append(tmp, converted)
			}
		}
		if len(tmp) > 0 {
			request.Cache = tmp
			changedServices = append(changedServices, "CACHE")
		}
	}

	if value, ok := s.D.GetOkExists("enterpriseai"); ok && s.D.HasChange("enterpriseai") {
		interfaces := value.([]interface{})
		tmp := make([]oci_dif.EnterpriseAiUpdateDetail, 0, len(interfaces))
		for i := range interfaces {
			if difInstanceHasMutableChange(s.D, "enterpriseai", i, "application", "project", "private_endpoint", "vector_store") {
				converted, err := s.mapToEnterpriseAiUpdateDetail(fmt.Sprintf("enterpriseai.%d.%%s", i))
				if err != nil {
					return err
				}
				tmp = append(tmp, converted)
			}
		}
		if len(tmp) > 0 {
			request.Enterpriseai = tmp
			changedServices = append(changedServices, "ENTERPRISEAI")
		}
	}

	if value, ok := s.D.GetOkExists("managedkafka"); ok && s.D.HasChange("managedkafka") {
		interfaces := value.([]interface{})
		tmp := make([]oci_dif.ManagedKafkaUpdateDetail, 0, len(interfaces))
		for i := range interfaces {
			if difInstanceHasMutableChange(s.D, "managedkafka", i, "access_subnets", "broker_shape", "coordination_type", "super_user_secret_id") {
				converted, err := s.mapToManagedKafkaUpdateDetail(fmt.Sprintf("managedkafka.%d.%%s", i))
				if err != nil {
					return err
				}
				tmp = append(tmp, converted)
			}
		}
		if len(tmp) > 0 {
			request.Managedkafka = tmp
			changedServices = append(changedServices, "MANAGEDKAFKA")
		}
	}

	if value, ok := s.D.GetOkExists("opensearch"); ok && s.D.HasChange("opensearch") {
		interfaces := value.([]interface{})
		tmp := make([]oci_dif.OpenSearchUpdateDetail, 0, len(interfaces))
		for i := range interfaces {
			if difInstanceHasMutableChange(s.D, "opensearch", i, "data_node", "master_node", "dashboard_node", "master_secret_id", "version") {
				converted, err := s.mapToOpenSearchUpdateDetail(fmt.Sprintf("opensearch.%d.%%s", i))
				if err != nil {
					return err
				}
				tmp = append(tmp, converted)
			}
		}
		if len(tmp) > 0 {
			request.Opensearch = tmp
			changedServices = append(changedServices, "OPENSEARCH")
		}
	}

	if value, ok := s.D.GetOkExists("postgresql"); ok && s.D.HasChange("postgresql") {
		interfaces := value.([]interface{})
		tmp := make([]oci_dif.PostgreSqlDbSystemUpdateDetail, 0, len(interfaces))
		for i := range interfaces {
			if difInstanceHasMutableChange(s.D, "postgresql", i, "shape", "instance_ocpu_count", "instance_memory_size_in_gbs", "iops", "network_details") {
				converted, err := s.mapToPostgreSqlDbSystemUpdateDetail(fmt.Sprintf("postgresql.%d.%%s", i))
				if err != nil {
					return err
				}
				tmp = append(tmp, converted)
			}
		}
		if len(tmp) > 0 {
			request.Postgresql = tmp
			changedServices = append(changedServices, "POSTGRESQL")
		}
	}

	if value, ok := s.D.GetOkExists("oke"); ok && s.D.HasChange("oke") {
		interfaces := value.([]interface{})
		tmp := make([]oci_dif.OkeUpdateDetail, 0, len(interfaces))
		for i := range interfaces {
			if difInstanceHasMutableChange(s.D, "oke", i, "new_oke_details") {
				converted, err := s.mapToOkeUpdateDetail(fmt.Sprintf("oke.%d.%%s", i))
				if err != nil {
					return err
				}
				tmp = append(tmp, converted)
			}
		}
		if len(tmp) > 0 {
			request.Oke = tmp
			changedServices = append(changedServices, "OKE")
		}
	}

	if value, ok := s.D.GetOkExists("omk"); ok && s.D.HasChange("omk") {
		interfaces := value.([]interface{})
		tmp := make([]oci_dif.OmkUpdateDetail, 0, len(interfaces))
		for i := range interfaces {
			if difInstanceHasMutableChange(s.D, "omk", i, "new_omk_details") {
				converted, err := s.mapToOmkUpdateDetail(fmt.Sprintf("omk.%d.%%s", i))
				if err != nil {
					return err
				}
				tmp = append(tmp, converted)
			}
		}
		if len(tmp) > 0 {
			request.Omk = tmp
			changedServices = append(changedServices, "OMK")
		}
	}

	// Derive services and templates from changed blocks
	if len(changedServices) > 0 {
		var svc []oci_dif.ServiceEnum
		var tmpl []oci_dif.StackTemplateEnum
		for _, sName := range changedServices {
			svc = append(svc, oci_dif.ServiceEnum(sName))
			if tStr, ok := difServiceToTemplate[sName]; ok {
				tmpl = append(tmpl, oci_dif.StackTemplateEnum(tStr))
			}
		}
		if len(svc) > 0 {
			request.Services = deduplicateServices(svc)
		}
		if len(tmpl) > 0 {
			request.StackTemplates = deduplicateTemplates(tmpl)
		}
	}

	// Set stack id and call API
	stackId := s.D.Id()
	request.StackId = &stackId
	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "dif")

	// Skip if no actual updates
	if len(changedServices) == 0 &&
		request.DefinedTags == nil &&
		request.FreeformTags == nil &&
		request.NotificationEmail == nil {
		log.Printf("[DEBUG] No updates to apply for stack %s, skipping UpdateStack", stackId)
	} else {
		// prevent state overwrite until the work-request finishes successfully
		s.SkipSetData = true
		response, err := s.Client.UpdateStack(ctx, request)
		if err != nil {
			log.Printf("[ERROR] UpdateStack failed: stackId=%s error=%v", stackId, err)
			return err
		}
		var _updWrId, _updOpc string
		if response.OpcWorkRequestId != nil {
			_updWrId = *response.OpcWorkRequestId
		}
		if response.OpcRequestId != nil {
			_updOpc = *response.OpcRequestId
		}
		log.Printf("[INFO] UpdateStack initiated: stackId=%s workRequestId=%s opcRequestId=%s", stackId, _updWrId, _updOpc)

		workId := response.OpcWorkRequestId
		err = s.getStackFromWorkRequest(ctx, workId, tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "dif"),
			"dataintelligenceentity", oci_dif.ActionTypeUpdated, s.D.Timeout(schema.TimeoutUpdate))
		if err != nil {
			return err
		}
		s.SkipSetData = false
		return nil
	}
	return nil
}

func (s *DifStackResourceCrud) DeleteWithContext(ctx context.Context) error {
	request := oci_dif.DeleteStackRequest{}

	tmp := s.D.Id()
	request.StackId = &tmp

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "dif")

	response, err := s.Client.DeleteStack(ctx, request)
	if err != nil {
		log.Printf("[ERROR] DeleteStack failed: stackId=%s error=%v", *request.StackId, err)
		return err
	}
	var _delWrId, _delOpc string
	if response.OpcWorkRequestId != nil {
		_delWrId = *response.OpcWorkRequestId
	}
	if response.OpcRequestId != nil {
		_delOpc = *response.OpcRequestId
	}
	log.Printf("[INFO] DeleteStack initiated: stackId=%s workRequestId=%s opcRequestId=%s", *request.StackId, _delWrId, _delOpc)

	workId := response.OpcWorkRequestId
	// Wait until it finishes
	_, delWorkRequestErr := stackWaitForWorkRequest(ctx, workId, "dataintelligenceentity",
		oci_dif.ActionTypeDeleted, s.D.Timeout(schema.TimeoutDelete), s.DisableNotFoundRetries, s.Client)
	return delWorkRequestErr
}

func (s *DifStackResourceCrud) SetData() error {
	if s.SkipSetData {
		return nil // error path – keep diff
	}

	// When called from Read (pre-plan refresh) we must keep only already-existing
	// service instances; dropping not-yet-created ones preserves the diff after a
	// failed AddService / UpdateStack.
	if s.InRefresh {
		existing := map[string]bool{}
		if s.Res != nil && s.Res.ServiceDetails != nil {
			for _, sd := range s.Res.ServiceDetails {
				if sd.ServiceType != nil && sd.InstanceId != nil && *sd.InstanceId != "" {
					key := fmt.Sprintf("%s#%s", *sd.ServiceType, *sd.InstanceId)
					existing[key] = true
				}
			}
		}
		filter := func(block, svc string) {
			if cfg, ok := s.D.GetOk(block); ok {
				kept := make([]interface{}, 0)
				for _, raw := range cfg.([]interface{}) {
					if raw == nil {
						continue
					}
					if m, ok := raw.(map[string]interface{}); ok {
						if idRaw, ok := m["instance_id"]; ok && idRaw.(string) != "" {
							if existing[fmt.Sprintf("%s#%s", svc, idRaw.(string))] {
								kept = append(kept, raw)
							}
						}
					}
				}
				if len(kept) > 0 {
					s.D.Set(block, kept)
				} else {
					s.D.Set(block, nil)
				}
			} else {
				s.D.Set(block, nil)
			}
		}
		for blk, svc := range difBlockToService {
			if blk == "cache" {
				s.D.Set("cache", filterCacheConfiguration(s.D.Get("cache"), existingCacheInstances(s.Res)))
				continue
			}
			filter(blk, svc)
		}
		// fall through to copy remote attributes below (tags, state, etc.)
	}

	if s.Res == nil {
		return nil
	}

	adb := []interface{}{}
	if s.Res.Adb != nil {
		for _, item := range s.Res.Adb {
			if item.InstanceId != nil && *item.InstanceId != "" {
				adb = append(adb, AdbDetailToMap(item))
			}
		}
	}
	if configAdb, ok := s.D.GetOk("adb"); ok {
		s.D.Set("adb", configAdb) // Preserve user's configuration
	} else {
		s.D.Set("adb", adb) // Use API data only when no user config
	}

	aidataplatform := []interface{}{}
	if s.Res.Aidataplatform != nil {
		for _, item := range s.Res.Aidataplatform {
			aidataplatform = append(aidataplatform, AiDataPlatformDetailToMap(item))
		}
	}
	if cfg, ok := s.D.GetOk("aidataplatform"); ok {
		s.D.Set("aidataplatform", cfg)
	} else {
		s.D.Set("aidataplatform", aidataplatform)
	}

	if s.Res.CompartmentId != nil {
		s.D.Set("compartment_id", *s.Res.CompartmentId)
	}

	dataflow := []interface{}{}
	if s.Res.Dataflow != nil {
		for _, item := range s.Res.Dataflow {
			if item.InstanceId != nil && *item.InstanceId != "" {
				dataflow = append(dataflow, DataflowDetailToMap(item))
			}
		}
	}
	if cfg, ok := s.D.GetOk("dataflow"); ok {
		s.D.Set("dataflow", cfg)
	} else {
		s.D.Set("dataflow", dataflow)
	}

	if s.Res.DefinedTags != nil {
		s.D.Set("defined_tags", tfresource.DefinedTagsToMap(s.Res.DefinedTags))
	}

	if s.Res.DisplayName != nil {
		s.D.Set("display_name", *s.Res.DisplayName)
	}

	s.D.Set("freeform_tags", s.Res.FreeformTags)

	if cfg, ok := s.D.GetOk("genai"); ok {
		s.D.Set("genai", cfg)
	} else {
		genai := []interface{}{}
		if s.Res.Genai != nil {
			for _, item := range s.Res.Genai {
				genai = append(genai, GenAiDetailToMap(item))
			}
		}
		s.D.Set("genai", genai)
	}

	if cfg, ok := s.D.GetOk("ggcs"); ok {
		s.D.Set("ggcs", cfg)
	} else {
		ggcs := []interface{}{}
		if s.Res.Ggcs != nil {
			for _, item := range s.Res.Ggcs {
				ggcs = append(ggcs, GgcsDetailToMap(item))
			}
		}
		s.D.Set("ggcs", ggcs)
	}

	if s.Res.LifecycleDetails != nil {
		s.D.Set("lifecycle_details", *s.Res.LifecycleDetails)
	}

	if s.Res.NotificationEmail != nil {
		s.D.Set("notification_email", *s.Res.NotificationEmail)
	}

	if cfg, ok := s.D.GetOk("objectstorage"); ok {
		s.D.Set("objectstorage", cfg)
	} else {
		objectstorage := []interface{}{}
		if s.Res.Objectstorage != nil {
			for _, item := range s.Res.Objectstorage {
				objectstorage = append(objectstorage, ObjectStorageDetailToMap(item))
			}
		}
		s.D.Set("objectstorage", objectstorage)
	}

	oke := []interface{}{}
	if s.Res.Oke != nil {
		for _, item := range s.Res.Oke {
			oke = append(oke, OkeDetailToMap(item))
		}
	}
	if cfg, ok := s.D.GetOk("oke"); ok {
		s.D.Set("oke", cfg)
	} else {
		s.D.Set("oke", oke)
	}

	omk := []interface{}{}
	if s.Res.Omk != nil {
		for _, item := range s.Res.Omk {
			omk = append(omk, OmkDetailToMap(item))
		}
	}
	if cfg, ok := s.D.GetOk("omk"); ok {
		s.D.Set("omk", cfg)
	} else {
		s.D.Set("omk", omk)
	}

	cache := []interface{}{}
	for _, item := range s.Res.Cache {
		cache = append(cache, CacheServiceDetailToMap(item, false))
	}
	if cfg, ok := s.D.GetOk("cache"); ok {
		s.D.Set("cache", cfg)
	} else {
		s.D.Set("cache", cache)
	}

	dataintegration := []interface{}{}
	for _, item := range s.Res.Dataintegration {
		dataintegration = append(dataintegration, DataIntegrationDetailToMap(item))
	}
	if cfg, ok := s.D.GetOk("dataintegration"); ok {
		s.D.Set("dataintegration", cfg)
	} else {
		s.D.Set("dataintegration", dataintegration)
	}

	enterpriseai := []interface{}{}
	for _, item := range s.Res.Enterpriseai {
		enterpriseai = append(enterpriseai, EnterpriseAiDetailToMap(item))
	}
	if cfg, ok := s.D.GetOk("enterpriseai"); ok {
		s.D.Set("enterpriseai", cfg)
	} else {
		s.D.Set("enterpriseai", enterpriseai)
	}

	managedkafka := []interface{}{}
	for _, item := range s.Res.Managedkafka {
		managedkafka = append(managedkafka, ManagedKafkaDetailToMap(item))
	}
	if cfg, ok := s.D.GetOk("managedkafka"); ok {
		s.D.Set("managedkafka", cfg)
	} else {
		s.D.Set("managedkafka", managedkafka)
	}

	opensearch := []interface{}{}
	for _, item := range s.Res.Opensearch {
		opensearch = append(opensearch, OpenSearchDetailToMap(item))
	}
	if cfg, ok := s.D.GetOk("opensearch"); ok {
		s.D.Set("opensearch", cfg)
	} else {
		s.D.Set("opensearch", opensearch)
	}

	postgresql := []interface{}{}
	for _, item := range s.Res.Postgresql {
		postgresql = append(postgresql, PostgreSqlDbSystemDetailToMap(item))
	}
	if cfg, ok := s.D.GetOk("postgresql"); ok {
		s.D.Set("postgresql", cfg)
	} else {
		s.D.Set("postgresql", postgresql)
	}

	serviceDetails := []interface{}{}
	if s.Res.ServiceDetails != nil {
		for _, item := range s.Res.ServiceDetails {
			serviceDetails = append(serviceDetails, ServiceDetailResponseToMap(item))
		}
	}
	s.D.Set("service_details", serviceDetails)

	if s.Res.Services != nil {
		vals := make([]interface{}, 0, len(s.Res.Services))
		for _, v := range s.Res.Services {
			vals = append(vals, string(v))
		}
		s.D.Set("services", schema.NewSet(tfresource.LiteralTypeHashCodeForSets, vals))
	}
	if s.Res.StackTemplates != nil {
		vals := make([]interface{}, 0, len(s.Res.StackTemplates))
		for _, v := range s.Res.StackTemplates {
			vals = append(vals, string(v))
		}
		s.D.Set("stack_templates", schema.NewSet(tfresource.LiteralTypeHashCodeForSets, vals))
	}

	s.D.Set("state", s.Res.LifecycleState)

	if s.Res.SystemTags != nil {
		s.D.Set("system_tags", tfresource.SystemTagsToMap(s.Res.SystemTags))
	}
	if s.Res.TimeCreated != nil {
		s.D.Set("time_created", s.Res.TimeCreated.String())
	}
	if s.Res.TimeUpdated != nil {
		s.D.Set("time_updated", s.Res.TimeUpdated.String())
	}
	return nil
}

func (s *DifStackResourceCrud) RetryStack(ctx context.Context) error {
	request := oci_dif.RetryStackRequest{}

	idTmp := s.D.Id()
	request.StackId = &idTmp

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "dif")

	response, err := s.Client.RetryStack(ctx, request)
	if err != nil {
		return err
	}
	var workRequestId *string
	if response.RawResponse != nil {
		if wr := response.RawResponse.Header.Get("opc-work-request-id"); wr != "" {
			workRequestId = &wr
		}
	}
	if workRequestId != nil {
		_, err = stackWaitForWorkRequest(ctx, workRequestId, "dataintelligenceentity", oci_dif.ActionTypeUpdated, s.D.Timeout(schema.TimeoutUpdate), s.DisableNotFoundRetries, s.Client)
		if err != nil {
			return err
		}
	}

	if waitErr := tfresource.WaitForUpdatedStateWithContext(ctx, s.D, s); waitErr != nil {
		return waitErr
	}

	val := s.D.Get("retry_trigger")
	s.D.Set("retry_trigger", val)

	return nil
}

func (s *DifStackResourceCrud) mapToAdbDetail(fieldKeyFormat string) (oci_dif.AdbDetail, error) {
	result := oci_dif.AdbDetail{}

	if adminPasswordId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "admin_password_id")); ok {
		tmp := adminPasswordId.(string)
		result.AdminPasswordId = &tmp
	}

	if dataStorageSizeInTBs, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "data_storage_size_in_tbs")); ok {
		tmp := dataStorageSizeInTBs.(int)
		result.DataStorageSizeInTBs = &tmp
	}

	if dbVersion, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "db_version")); ok {
		tmp := dbVersion.(string)
		result.DbVersion = &tmp
	}

	if dbWorkload, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "db_workload")); ok {
		result.DbWorkload = oci_dif.DbWorkloadEnum(dbWorkload.(string))
	}

	if ecpu, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "ecpu")); ok {
		tmp := ecpu.(int)
		result.Ecpu = &tmp
	}

	if externalDataLake, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "external_data_lake")); ok {
		if tmpList := externalDataLake.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "external_data_lake"), 0)
			tmp, err := s.mapToAdbReference(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert external_data_lake, encountered error: %v", err)
			}
			result.ExternalDataLake = &tmp
		}
	}

	if instanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		tmp := instanceId.(string)
		result.InstanceId = &tmp
	}

	if isMtlsConnectionRequired, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "is_mtls_connection_required")); ok {
		tmp := isMtlsConnectionRequired.(bool)
		result.IsMtlsConnectionRequired = &tmp
	}

	if isPublic, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "is_public")); ok {
		tmp := isPublic.(bool)
		result.IsPublic = &tmp
	}

	if subnetId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "subnet_id")); ok {
		tmp := subnetId.(string)
		result.SubnetId = &tmp
	}

	if toolsPublicAccess, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "tools_public_access")); ok {
		tmp := toolsPublicAccess.(string)
		result.ToolsPublicAccess = &tmp
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToAdbUpdateDetail(fieldKeyFormat string) (oci_dif.AdbUpdateDetail, error) {
	result := oci_dif.AdbUpdateDetail{}

	if instanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		tmp := instanceId.(string)
		result.InstanceId = &tmp
	}

	// Only set fields that changed
	if s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "data_storage_size_in_tbs")) {
		if dataStorageSizeInTBs, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "data_storage_size_in_tbs")); ok {
			tmp := dataStorageSizeInTBs.(int)
			result.DataStorageSizeInTBs = &tmp
		}
	}
	if s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "ecpu")) {
		if ecpu, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "ecpu")); ok {
			tmp := ecpu.(int)
			result.Ecpu = &tmp
		}
	}
	if s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "is_mtls_connection_required")) {
		if isMtlsConnectionRequired, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "is_mtls_connection_required")); ok {
			tmp := isMtlsConnectionRequired.(bool)
			result.IsMtlsConnectionRequired = &tmp
		}
	}

	return result, nil
}

func AdbDetailToMap(obj oci_dif.AdbDetail) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.AdminPasswordId != nil {
		result["admin_password_id"] = string(*obj.AdminPasswordId)
	}

	if obj.DataStorageSizeInTBs != nil {
		result["data_storage_size_in_tbs"] = int(*obj.DataStorageSizeInTBs)
	}

	if obj.DbVersion != nil {
		result["db_version"] = string(*obj.DbVersion)
	}

	result["db_workload"] = string(obj.DbWorkload)

	if obj.Ecpu != nil {
		result["ecpu"] = int(*obj.Ecpu)
	}

	if obj.ExternalDataLake != nil {
		result["external_data_lake"] = []interface{}{AdbReferenceToMap(obj.ExternalDataLake)}
	}

	if obj.InstanceId != nil {
		result["instance_id"] = string(*obj.InstanceId)
	}

	if obj.IsMtlsConnectionRequired != nil {
		result["is_mtls_connection_required"] = bool(*obj.IsMtlsConnectionRequired)
	}

	if obj.IsPublic != nil {
		result["is_public"] = bool(*obj.IsPublic)
	}

	if obj.SubnetId != nil {
		result["subnet_id"] = string(*obj.SubnetId)
	}

	if obj.ToolsPublicAccess != nil {
		result["tools_public_access"] = string(*obj.ToolsPublicAccess)
	}

	return result
}

func (s *DifStackResourceCrud) mapToAdbReference(fieldKeyFormat string) (oci_dif.AdbReference, error) {
	result := oci_dif.AdbReference{}

	if adbId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "adb_id")); ok {
		tmp := adbId.(string)
		result.AdbId = &tmp
	}

	return result, nil
}

func AdbReferenceToMap(obj *oci_dif.AdbReference) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.AdbId != nil {
		result["adb_id"] = string(*obj.AdbId)
	}

	return result
}

func AdditionalDetailsToMap(obj *oci_dif.AdditionalDetails) map[string]interface{} {
	result := map[string]interface{}{}

	assignedConnections := []interface{}{}
	for _, item := range obj.AssignedConnections {
		assignedConnections = append(assignedConnections, AssignedConnectionDetailsToMap(item))
	}
	result["assigned_connections"] = assignedConnections

	if obj.ClusterId != nil {
		result["cluster_id"] = string(*obj.ClusterId)
	}

	if obj.ConfigSet != nil {
		result["config_set"] = []interface{}{CacheConfigSetAdditionalDetailsToMap(obj.ConfigSet)}
	}

	endpointDetails := []interface{}{}
	for _, item := range obj.EndpointDetails {
		endpointDetails = append(endpointDetails, EndpointAdditionalToMap(item))
	}
	result["endpoint_details"] = endpointDetails

	if obj.EnterpriseAiPrivateEndpointId != nil {
		result["enterprise_ai_private_endpoint_id"] = string(*obj.EnterpriseAiPrivateEndpointId)
	}

	helmReleases := []interface{}{}
	for _, item := range obj.HelmReleases {
		helmReleases = append(helmReleases, HelmReleaseDetailsToMap(item))
	}
	result["helm_releases"] = helmReleases

	if obj.KafkaClusterConfigId != nil {
		result["kafka_cluster_config_id"] = string(*obj.KafkaClusterConfigId)
	}

	if obj.ManagedBy != nil {
		result["managed_by"] = string(*obj.ManagedBy)
	}

	if obj.ModelId != nil {
		result["model_id"] = string(*obj.ModelId)
	}

	if obj.ModelVersion != nil {
		result["model_version"] = string(*obj.ModelVersion)
	}

	if obj.NamespaceName != nil {
		result["namespace"] = string(*obj.NamespaceName)
	}

	nodePools := []interface{}{}
	for _, item := range obj.NodePools {
		nodePools = append(nodePools, OkeNodePoolAdditionalDetailsToMap(item))
	}
	result["node_pools"] = nodePools

	if obj.OciRegion != nil {
		result["oci_region"] = string(*obj.OciRegion)
	}

	if obj.PrivateEndpointId != nil {
		result["private_endpoint_id"] = string(*obj.PrivateEndpointId)
	}

	if obj.ProjectId != nil {
		result["project_id"] = string(*obj.ProjectId)
	}

	usersAttached := []interface{}{}
	for _, item := range obj.UsersAttached {
		usersAttached = append(usersAttached, CacheUserAttachmentDetailsToMap(item))
	}
	result["users_attached"] = usersAttached

	if obj.VectorStoreId != nil {
		result["vector_store_id"] = string(*obj.VectorStoreId)
	}

	return result
}

func (s *DifStackResourceCrud) mapToAiDataPlatformDetail(fieldKeyFormat string) (oci_dif.AiDataPlatformDetail, error) {
	result := oci_dif.AiDataPlatformDetail{}

	if alhConfiguration, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "alh_configuration")); ok {
		if tmpList := alhConfiguration.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "alh_configuration"), 0)
			tmp, err := s.mapToAidpAlhConfigurationDetails(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert alh_configuration, encountered error: %v", err)
			}
			result.AlhConfiguration = &tmp
		}
	}

	if defaultWorkspaceName, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "default_workspace_name")); ok {
		tmp := defaultWorkspaceName.(string)
		result.DefaultWorkspaceName = &tmp
	}

	if instanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		tmp := instanceId.(string)
		result.InstanceId = &tmp
	}

	return result, nil
}

func AiDataPlatformDetailToMap(obj oci_dif.AiDataPlatformDetail) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.AlhConfiguration != nil {
		result["alh_configuration"] = []interface{}{AidpAlhConfigurationDetailsToMap(obj.AlhConfiguration)}
	}

	if obj.DefaultWorkspaceName != nil {
		result["default_workspace_name"] = string(*obj.DefaultWorkspaceName)
	}

	if obj.InstanceId != nil {
		result["instance_id"] = string(*obj.InstanceId)
	}

	return result
}

func (s *DifStackResourceCrud) mapToAidpAlhConfigurationDetails(fieldKeyFormat string) (oci_dif.AidpAlhConfigurationDetails, error) {
	result := oci_dif.AidpAlhConfigurationDetails{}

	if adminPasswordId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "admin_password_id")); ok {
		tmp := adminPasswordId.(string)
		result.AdminPasswordId = &tmp
	}

	if difDependency, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "dif_dependency")); ok {
		if tmpList := difDependency.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "dif_dependency"), 0)
			tmp, err := s.mapToDifDependencyDetails(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert dif_dependency, encountered error: %v", err)
			}
			result.DifDependency = &tmp
		}
	}

	return result, nil
}

func AidpAlhConfigurationDetailsToMap(obj *oci_dif.AidpAlhConfigurationDetails) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.AdminPasswordId != nil {
		result["admin_password_id"] = string(*obj.AdminPasswordId)
	}

	if obj.DifDependency != nil {
		result["dif_dependency"] = []interface{}{DifDependencyDetailsToMap(*obj.DifDependency)}
	}

	return result
}

func AssignedConnectionDetailsToMap(obj oci_dif.AssignedConnectionDetails) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.ConnectionId != nil {
		result["connection_id"] = string(*obj.ConnectionId)
	}

	if obj.ConnectionName != nil {
		result["connection_name"] = string(*obj.ConnectionName)
	}

	if obj.RequestedBy != nil {
		result["requested_by"] = string(*obj.RequestedBy)
	}

	return result
}

func (s *DifStackResourceCrud) mapToBucketReference(fieldKeyFormat string) (oci_dif.BucketReference, error) {
	result := oci_dif.BucketReference{}

	if bucket, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "bucket")); ok {
		tmp := bucket.(string)
		result.BucketName = &tmp
	}

	if bucketId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "bucket_id")); ok {
		tmp := bucketId.(string)
		result.BucketId = &tmp
	}

	return result, nil
}

func BucketReferenceToMap(obj *oci_dif.BucketReference) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.BucketName != nil {
		result["bucket"] = string(*obj.BucketName)
	}

	if obj.BucketId != nil {
		result["bucket_id"] = string(*obj.BucketId)
	}

	return result
}

func (s *DifStackResourceCrud) mapToCacheClusterDetail(fieldKeyFormat string) (oci_dif.CacheClusterDetail, error) {
	result := oci_dif.CacheClusterDetail{}

	if clusterMode, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "cluster_mode")); ok {
		result.ClusterMode = oci_dif.CacheClusterModeEnum(clusterMode.(string))
	}

	if configSetDetail, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "config_set_detail")); ok {
		interfaces := configSetDetail.([]interface{})
		tmp := make([]oci_dif.CacheConfigSetDetail, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "config_set_detail"), stateDataIndex)
			converted, err := s.mapToCacheConfigSetDetail(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "config_set_detail")) {
			result.ConfigSetDetail = tmp
		}
	}

	if configSetId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "config_set_id")); ok {
		tmp := configSetId.(string)
		result.ConfigSetId = &tmp
	}

	if difDependencies, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "dif_dependencies")); ok {
		interfaces := difDependencies.([]interface{})
		tmp := make([]oci_dif.DifDependencyDetails, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "dif_dependencies"), stateDataIndex)
			converted, err := s.mapToDifDependencyDetails(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "dif_dependencies")) {
			result.DifDependencies = tmp
		}
	}

	if instanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		tmp := instanceId.(string)
		result.InstanceId = &tmp
	}

	if nodeCount, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "node_count")); ok {
		tmp := nodeCount.(int)
		result.NodeCount = &tmp
	}

	if nodeMemoryInGBs, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "node_memory_in_gbs")); ok {
		tmp := float32(nodeMemoryInGBs.(float64))
		result.NodeMemoryInGBs = &tmp
	}

	if nsgIds, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "nsg_ids")); ok {
		set := nsgIds.(*schema.Set)
		interfaces := set.List()
		tmp := make([]string, len(interfaces))
		for i := range interfaces {
			if interfaces[i] != nil {
				tmp[i] = interfaces[i].(string)
			}
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "nsg_ids")) {
			result.NsgIds = tmp
		}
	}

	if shardCount, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "shard_count")); ok {
		clusterMode, _ := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "cluster_mode"))
		if mode, valid := clusterMode.(string); valid && shouldIncludeCacheShardCount(mode, shardCount.(int)) {
			tmp := shardCount.(int)
			result.ShardCount = &tmp
		}
	}

	if softwareVersion, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "software_version")); ok {
		tmp := softwareVersion.(string)
		result.SoftwareVersion = &tmp
	}

	if subnetId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "subnet_id")); ok {
		tmp := subnetId.(string)
		result.SubnetId = &tmp
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToCacheClusterUpdateDetail(fieldKeyFormat string) (oci_dif.CacheClusterUpdateDetail, error) {
	result := oci_dif.CacheClusterUpdateDetail{}

	if configSetDetail, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "config_set_detail")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "config_set_detail")) {
		interfaces := configSetDetail.([]interface{})
		tmp := make([]oci_dif.CacheConfigSetDetail, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "config_set_detail"), stateDataIndex)
			converted, err := s.mapToCacheConfigSetDetail(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "config_set_detail")) {
			result.ConfigSetDetail = tmp
		}
	}

	if configSetId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "config_set_id")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "config_set_id")) {
		tmp := configSetId.(string)
		result.ConfigSetId = &tmp
	}

	if difDependencies, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "dif_dependencies")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "dif_dependencies")) {
		interfaces := difDependencies.([]interface{})
		tmp := make([]oci_dif.DifDependencyDetails, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "dif_dependencies"), stateDataIndex)
			converted, err := s.mapToDifDependencyDetails(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "dif_dependencies")) {
			result.DifDependencies = tmp
		}
	}

	if instanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		tmp := instanceId.(string)
		result.InstanceId = &tmp
	}

	if nodeCount, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "node_count")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "node_count")) {
		tmp := nodeCount.(int)
		result.NodeCount = &tmp
	}

	if nodeMemoryInGBs, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "node_memory_in_gbs")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "node_memory_in_gbs")) {
		tmp := float32(nodeMemoryInGBs.(float64))
		result.NodeMemoryInGBs = &tmp
	}

	if nsgIds, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "nsg_ids")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "nsg_ids")) {
		set := nsgIds.(*schema.Set)
		interfaces := set.List()
		tmp := make([]string, len(interfaces))
		for i := range interfaces {
			if interfaces[i] != nil {
				tmp[i] = interfaces[i].(string)
			}
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "nsg_ids")) {
			result.NsgIds = tmp
		}
	}

	if shardCount, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "shard_count")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "shard_count")) {
		clusterMode, _ := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "cluster_mode"))
		if mode, valid := clusterMode.(string); valid && shouldIncludeCacheShardCount(mode, shardCount.(int)) {
			tmp := shardCount.(int)
			result.ShardCount = &tmp
		}
	}

	if softwareVersion, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "software_version")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "software_version")) {
		tmp := softwareVersion.(string)
		result.SoftwareVersion = &tmp
	}

	return result, nil
}

func CacheClusterDetailToMap(obj oci_dif.CacheClusterDetail, datasource bool) map[string]interface{} {
	result := map[string]interface{}{}

	result["cluster_mode"] = string(obj.ClusterMode)

	configSetDetail := []interface{}{}
	for _, item := range obj.ConfigSetDetail {
		configSetDetail = append(configSetDetail, CacheConfigSetDetailToMap(item))
	}
	result["config_set_detail"] = configSetDetail

	if obj.ConfigSetId != nil {
		result["config_set_id"] = string(*obj.ConfigSetId)
	}

	difDependencies := []interface{}{}
	for _, item := range obj.DifDependencies {
		difDependencies = append(difDependencies, DifDependencyDetailsToMap(item))
	}
	result["dif_dependencies"] = difDependencies

	if obj.InstanceId != nil {
		result["instance_id"] = string(*obj.InstanceId)
	}

	if obj.NodeCount != nil {
		result["node_count"] = int(*obj.NodeCount)
	}

	if obj.NodeMemoryInGBs != nil {
		result["node_memory_in_gbs"] = float32(*obj.NodeMemoryInGBs)
	}

	nsgIds := []interface{}{}
	for _, item := range obj.NsgIds {
		nsgIds = append(nsgIds, item)
	}
	if datasource {
		result["nsg_ids"] = nsgIds
	} else {
		result["nsg_ids"] = schema.NewSet(tfresource.LiteralTypeHashCodeForSets, nsgIds)
	}

	if obj.ShardCount != nil {
		result["shard_count"] = int(*obj.ShardCount)
	}

	if obj.SoftwareVersion != nil {
		result["software_version"] = string(*obj.SoftwareVersion)
	}

	if obj.SubnetId != nil {
		result["subnet_id"] = string(*obj.SubnetId)
	}

	return result
}

func CacheConfigSetAdditionalDetailsToMap(obj *oci_dif.CacheConfigSetAdditionalDetails) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.ManagedBy != nil {
		result["managed_by"] = string(*obj.ManagedBy)
	}

	if obj.OciCacheConfigSetId != nil {
		result["oci_cache_config_set_id"] = string(*obj.OciCacheConfigSetId)
	}

	return result
}

func (s *DifStackResourceCrud) mapToCacheConfigSetDetail(fieldKeyFormat string) (oci_dif.CacheConfigSetDetail, error) {
	result := oci_dif.CacheConfigSetDetail{}

	if configKey, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "config_key")); ok {
		tmp := configKey.(string)
		result.ConfigKey = &tmp
	}

	if configValue, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "config_value")); ok {
		tmp := configValue.(string)
		result.ConfigValue = &tmp
	}

	return result, nil
}

func CacheConfigSetDetailToMap(obj oci_dif.CacheConfigSetDetail) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.ConfigKey != nil {
		result["config_key"] = string(*obj.ConfigKey)
	}

	if obj.ConfigValue != nil {
		result["config_value"] = string(*obj.ConfigValue)
	}

	return result
}

func (s *DifStackResourceCrud) mapToCacheServiceDetail(fieldKeyFormat string) (oci_dif.CacheServiceDetail, error) {
	result := oci_dif.CacheServiceDetail{}

	if clusters, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "clusters")); ok {
		interfaces := clusters.([]interface{})
		tmp := make([]oci_dif.CacheClusterDetail, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "clusters"), stateDataIndex)
			converted, err := s.mapToCacheClusterDetail(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "clusters")) {
			result.Clusters = tmp
		}
	}

	if users, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "users")); ok {
		interfaces := users.([]interface{})
		tmp := make([]oci_dif.CacheUserDetail, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "users"), stateDataIndex)
			converted, err := s.mapToCacheUserDetail(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "users")) {
			result.Users = tmp
		}
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToCacheServiceUpdateDetail(fieldKeyFormat string) (oci_dif.CacheServiceUpdateDetail, error) {
	result := oci_dif.CacheServiceUpdateDetail{}

	if clusters, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "clusters")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "clusters")) {
		interfaces := clusters.([]interface{})
		tmp := make([]oci_dif.CacheClusterUpdateDetail, 0, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			oldRaw, _ := s.D.GetChange(fmt.Sprintf(fieldKeyFormat, "clusters"))
			oldChildren := blocksByInstanceID(terraformCollectionList(oldRaw))
			item, _ := interfaces[i].(map[string]interface{})
			id, _ := item["instance_id"].(string)
			if _, exists := oldChildren[id]; !exists || !s.D.HasChange(fmt.Sprintf("%s.%d", fmt.Sprintf(fieldKeyFormat, "clusters"), i)) {
				continue
			}
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "clusters"), stateDataIndex)
			converted, err := s.mapToCacheClusterUpdateDetail(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			tmp = append(tmp, converted)
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "clusters")) {
			result.Clusters = tmp
		}
	}

	if users, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "users")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "users")) {
		interfaces := users.([]interface{})
		tmp := make([]oci_dif.CacheUserUpdateDetail, 0, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			oldRaw, _ := s.D.GetChange(fmt.Sprintf(fieldKeyFormat, "users"))
			oldChildren := blocksByInstanceID(terraformCollectionList(oldRaw))
			item, _ := interfaces[i].(map[string]interface{})
			id, _ := item["instance_id"].(string)
			if _, exists := oldChildren[id]; !exists || !s.D.HasChange(fmt.Sprintf("%s.%d", fmt.Sprintf(fieldKeyFormat, "users"), i)) {
				continue
			}
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "users"), stateDataIndex)
			converted, err := s.mapToCacheUserUpdateDetail(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			tmp = append(tmp, converted)
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "users")) {
			result.Users = tmp
		}
	}

	return result, nil
}

func CacheServiceDetailToMap(obj oci_dif.CacheServiceDetail, datasource bool) map[string]interface{} {
	result := map[string]interface{}{}

	clusters := []interface{}{}
	for _, item := range obj.Clusters {
		clusters = append(clusters, CacheClusterDetailToMap(item, datasource))
	}
	result["clusters"] = clusters

	users := []interface{}{}
	for _, item := range obj.Users {
		users = append(users, CacheUserDetailToMap(item))
	}
	result["users"] = users

	return result
}

func CacheUserAttachmentDetailsToMap(obj oci_dif.CacheUserAttachmentDetails) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.InstanceId != nil {
		result["instance_id"] = string(*obj.InstanceId)
	}

	if obj.OciCacheUserId != nil {
		result["oci_cache_user_id"] = string(*obj.OciCacheUserId)
	}

	return result
}

func (s *DifStackResourceCrud) mapToCacheUserAuthenticationMode(fieldKeyFormat string) (oci_dif.CacheUserAuthenticationMode, error) {
	result := oci_dif.CacheUserAuthenticationMode{}

	if secretId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "secret_id")); ok {
		tmp := secretId.(string)
		result.SecretId = &tmp
	}

	if type_, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "type")); ok {
		result.Type = oci_dif.CacheUserAuthenticationTypeEnum(type_.(string))
	}

	return result, nil
}

func CacheUserAuthenticationModeToMap(obj *oci_dif.CacheUserAuthenticationMode) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.SecretId != nil {
		result["secret_id"] = string(*obj.SecretId)
	}

	result["type"] = string(obj.Type)

	return result
}

func (s *DifStackResourceCrud) mapToCacheUserDetail(fieldKeyFormat string) (oci_dif.CacheUserDetail, error) {
	result := oci_dif.CacheUserDetail{}

	if aclString, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "acl_string")); ok {
		tmp := aclString.(string)
		result.AclString = &tmp
	}

	if authenticationMode, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "authentication_mode")); ok {
		if tmpList := authenticationMode.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "authentication_mode"), 0)
			tmp, err := s.mapToCacheUserAuthenticationMode(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert authentication_mode, encountered error: %v", err)
			}
			result.AuthenticationMode = &tmp
		}
	}

	if instanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		tmp := instanceId.(string)
		result.InstanceId = &tmp
	}

	if status, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "status")); ok {
		result.Status = oci_dif.CacheUserStatusEnum(status.(string))
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToCacheUserUpdateDetail(fieldKeyFormat string) (oci_dif.CacheUserUpdateDetail, error) {
	result := oci_dif.CacheUserUpdateDetail{}

	if aclString, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "acl_string")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "acl_string")) {
		tmp := aclString.(string)
		result.AclString = &tmp
	}

	if authenticationMode, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "authentication_mode")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "authentication_mode")) {
		if tmpList := authenticationMode.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "authentication_mode"), 0)
			tmp, err := s.mapToCacheUserAuthenticationMode(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert authentication_mode, encountered error: %v", err)
			}
			result.AuthenticationMode = &tmp
		}
	}

	if instanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		tmp := instanceId.(string)
		result.InstanceId = &tmp
	}

	if status, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "status")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "status")) {
		result.Status = oci_dif.CacheUserStatusEnum(status.(string))
	}

	return result, nil
}

func CacheUserDetailToMap(obj oci_dif.CacheUserDetail) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.AclString != nil {
		result["acl_string"] = string(*obj.AclString)
	}

	if obj.AuthenticationMode != nil {
		result["authentication_mode"] = []interface{}{CacheUserAuthenticationModeToMap(obj.AuthenticationMode)}
	}

	if obj.InstanceId != nil {
		result["instance_id"] = string(*obj.InstanceId)
	}

	result["status"] = string(obj.Status)

	return result
}

func (s *DifStackResourceCrud) mapToDataIntegrationDetail(fieldKeyFormat string) (oci_dif.DataIntegrationDetail, error) {
	result := oci_dif.DataIntegrationDetail{}

	if instanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		tmp := instanceId.(string)
		result.InstanceId = &tmp
	}

	if isPrivateNetworkEnabled, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "is_private_network_enabled")); ok {
		tmp := isPrivateNetworkEnabled.(bool)
		result.IsPrivateNetworkEnabled = &tmp
	}

	if subnetId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "subnet_id")); ok {
		tmp := subnetId.(string)
		result.SubnetId = &tmp
	}

	return result, nil
}

func DataIntegrationDetailToMap(obj oci_dif.DataIntegrationDetail) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.InstanceId != nil {
		result["instance_id"] = string(*obj.InstanceId)
	}

	if obj.IsPrivateNetworkEnabled != nil {
		result["is_private_network_enabled"] = bool(*obj.IsPrivateNetworkEnabled)
	}

	if obj.SubnetId != nil {
		result["subnet_id"] = string(*obj.SubnetId)
	}

	return result
}

func (s *DifStackResourceCrud) mapToDataflowConnectionDetails(fieldKeyFormat string) (oci_dif.DataflowConnectionDetails, error) {
	result := oci_dif.DataflowConnectionDetails{}

	if difDependencies, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "dif_dependencies")); ok {
		interfaces := difDependencies.([]interface{})
		tmp := make([]oci_dif.DifDependencyDetails, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "dif_dependencies"), stateDataIndex)
			converted, err := s.mapToDifDependencyDetails(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "dif_dependencies")) {
			result.DifDependencies = tmp
		}
	}

	if domainNames, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "domain_names")); ok {
		set := domainNames.(*schema.Set)
		interfaces := set.List()
		tmp := make([]string, len(interfaces))
		for i := range interfaces {
			if interfaces[i] != nil {
				tmp[i] = interfaces[i].(string)
			}
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "domain_names")) {
			result.DomainNames = tmp
		}
	}

	return result, nil
}

func DataflowConnectionDetailsToMap(obj *oci_dif.DataflowConnectionDetails) map[string]interface{} {
	result := map[string]interface{}{}

	difDependencies := []interface{}{}
	for _, item := range obj.DifDependencies {
		difDependencies = append(difDependencies, DifDependencyDetailsToMap(item))
	}
	result["dif_dependencies"] = difDependencies

	result["domain_names"] = obj.DomainNames

	return result
}

func (s *DifStackResourceCrud) mapToDataflowConnections(fieldKeyFormat string) (oci_dif.DataflowConnections, error) {
	result := oci_dif.DataflowConnections{}

	if connectionDetails, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "connection_details")); ok {
		if tmpList := connectionDetails.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "connection_details"), 0)
			tmp, err := s.mapToDataflowConnectionDetails(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert connection_details, encountered error: %v", err)
			}
			result.ConnectionDetails = &tmp
		}
	}

	if subnetId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "subnet_id")); ok {
		tmp := subnetId.(string)
		result.SubnetId = &tmp
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToUpdateDataflowConnections(fieldKeyFormat string) (oci_dif.UpdateDataflowConnections, error) {
	result := oci_dif.UpdateDataflowConnections{}

	if connectionDetails, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "connection_details")); ok {
		if tmpList := connectionDetails.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "connection_details"), 0)
			tmp, err := s.mapToDataflowConnectionDetails(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert connection_details, encountered error: %v", err)
			}
			result.ConnectionDetails = &tmp
		}
	}

	return result, nil
}

func DataflowConnectionsToMap(obj *oci_dif.DataflowConnections) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.ConnectionDetails != nil {
		result["connection_details"] = []interface{}{DataflowConnectionDetailsToMap(obj.ConnectionDetails)}
	}

	if obj.SubnetId != nil {
		result["subnet_id"] = string(*obj.SubnetId)
	}

	return result
}

func (s *DifStackResourceCrud) mapToDataflowDetail(fieldKeyFormat string) (oci_dif.DataflowDetail, error) {
	result := oci_dif.DataflowDetail{}

	if connections, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "connections")); ok {
		if tmpList := connections.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "connections"), 0)
			tmp, err := s.mapToDataflowConnections(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert connections, encountered error: %v", err)
			}
			result.Connections = &tmp
		}
	}

	if driverShape, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "driver_shape")); ok {
		tmp := driverShape.(string)
		result.DriverShape = &tmp
	}

	if driverShapeConfig, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "driver_shape_config")); ok {
		if tmpList := driverShapeConfig.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "driver_shape_config"), 0)
			tmp, err := s.mapToShapeConfig(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert driver_shape_config, encountered error: %v", err)
			}
			result.DriverShapeConfig = &tmp
		}
	}

	if executorShape, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "executor_shape")); ok {
		tmp := executorShape.(string)
		result.ExecutorShape = &tmp
	}

	if executorShapeConfig, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "executor_shape_config")); ok {
		if tmpList := executorShapeConfig.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "executor_shape_config"), 0)
			tmp, err := s.mapToShapeConfig(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert executor_shape_config, encountered error: %v", err)
			}
			result.ExecutorShapeConfig = &tmp
		}
	}

	if instanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		tmp := instanceId.(string)
		result.InstanceId = &tmp
	}

	if logBucketInstanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "log_bucket_instance_id")); ok {
		tmp := logBucketInstanceId.(string)
		result.LogBucketInstanceId = &tmp
	}

	if numExecutors, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "num_executors")); ok {
		tmp := numExecutors.(int)
		result.NumExecutors = &tmp
	}

	if privateEndpointId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "private_endpoint_id")); ok {
		tmp := privateEndpointId.(string)
		result.PrivateEndpointId = &tmp
	}

	if sparkVersion, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "spark_version")); ok {
		tmp := sparkVersion.(string)
		result.SparkVersion = &tmp
	}

	if warehouseBucketInstanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "warehouse_bucket_instance_id")); ok {
		tmp := warehouseBucketInstanceId.(string)
		result.WarehouseBucketInstanceId = &tmp
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToDataflowUpdateDetail(fieldKeyFormat string) (oci_dif.DataflowUpdateDetail, error) {
	result := oci_dif.DataflowUpdateDetail{}

	if instanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		tmp := instanceId.(string)
		result.InstanceId = &tmp
	}

	// Only set changed fields
	if s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "connections")) {
		if connections, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "connections")); ok {
			if tmpList := connections.([]interface{}); len(tmpList) > 0 {
				fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "connections"), 0)
				tmp, err := s.mapToUpdateDataflowConnections(fieldKeyFormatNextLevel)
				if err != nil {
					return result, fmt.Errorf("unable to convert connections, encountered error: %v", err)
				}
				result.Connections = &tmp
			}
		}
	}
	if s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "driver_shape")) {
		if driverShape, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "driver_shape")); ok {
			tmp := driverShape.(string)
			result.DriverShape = &tmp
		}
	}
	if s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "driver_shape_config")) {
		if driverShapeConfig, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "driver_shape_config")); ok {
			if tmpList := driverShapeConfig.([]interface{}); len(tmpList) > 0 {
				fieldKeyFormatNext := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "driver_shape_config"), 0)
				tmp, err := s.mapToShapeConfigUpdate(fieldKeyFormatNext)
				if err != nil {
					return result, fmt.Errorf("unable to convert driver_shape_config, encountered error: %v", err)
				}
				result.DriverShapeConfig = &tmp
			}
		}
	}
	if s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "executor_shape")) {
		if executorShape, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "executor_shape")); ok {
			tmp := executorShape.(string)
			result.ExecutorShape = &tmp
		}
	}
	if s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "executor_shape_config")) {
		if executorShapeConfig, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "executor_shape_config")); ok {
			if tmpList := executorShapeConfig.([]interface{}); len(tmpList) > 0 {
				fieldKeyFormatNext := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "executor_shape_config"), 0)
				tmp, err := s.mapToShapeConfigUpdate(fieldKeyFormatNext)
				if err != nil {
					return result, fmt.Errorf("unable to convert executor_shape_config, encountered error: %v", err)
				}
				result.ExecutorShapeConfig = &tmp
			}
		}
	}
	if s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "log_bucket_instance_id")) {
		if logBucketInstanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "log_bucket_instance_id")); ok {
			tmp := logBucketInstanceId.(string)
			result.LogBucketInstanceId = &tmp
		}
	}
	if s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "num_executors")) {
		if numExecutors, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "num_executors")); ok {
			tmp := numExecutors.(int)
			result.NumExecutors = &tmp
		}
	}
	if s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "private_endpoint_id")) {
		if privateEndpointId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "private_endpoint_id")); ok {
			tmp := privateEndpointId.(string)
			result.PrivateEndpointId = &tmp
		}
	}
	if s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "spark_version")) {
		if sparkVersion, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "spark_version")); ok {
			tmp := sparkVersion.(string)
			result.SparkVersion = &tmp
		}
	}
	if s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "warehouse_bucket_instance_id")) {
		if warehouseBucketInstanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "warehouse_bucket_instance_id")); ok {
			tmp := warehouseBucketInstanceId.(string)
			result.WarehouseBucketInstanceId = &tmp
		}
	}
	return result, nil
}

func DataflowDetailToMap(obj oci_dif.DataflowDetail) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.Connections != nil {
		result["connections"] = []interface{}{DataflowConnectionsToMap(obj.Connections)}
	}

	if obj.DriverShape != nil {
		result["driver_shape"] = string(*obj.DriverShape)
	}

	if obj.DriverShapeConfig != nil {
		result["driver_shape_config"] = []interface{}{ShapeConfigToMap(obj.DriverShapeConfig)}
	}

	if obj.ExecutorShape != nil {
		result["executor_shape"] = string(*obj.ExecutorShape)
	}

	if obj.ExecutorShapeConfig != nil {
		result["executor_shape_config"] = []interface{}{ShapeConfigToMap(obj.ExecutorShapeConfig)}
	}

	if obj.InstanceId != nil {
		result["instance_id"] = string(*obj.InstanceId)
	}

	if obj.LogBucketInstanceId != nil {
		result["log_bucket_instance_id"] = string(*obj.LogBucketInstanceId)
	}

	if obj.NumExecutors != nil {
		result["num_executors"] = int(*obj.NumExecutors)
	}

	if obj.PrivateEndpointId != nil {
		result["private_endpoint_id"] = string(*obj.PrivateEndpointId)
	}

	if obj.SparkVersion != nil {
		result["spark_version"] = string(*obj.SparkVersion)
	}

	if obj.WarehouseBucketInstanceId != nil {
		result["warehouse_bucket_instance_id"] = string(*obj.WarehouseBucketInstanceId)
	}

	return result
}

func (s *DifStackResourceCrud) mapToDifDependencyDetails(fieldKeyFormat string) (oci_dif.DifDependencyDetails, error) {
	result := oci_dif.DifDependencyDetails{}

	if serviceInstanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "service_instance_id")); ok {
		tmp := serviceInstanceId.(string)
		result.ServiceInstanceId = &tmp
	}

	if serviceType, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "service_type")); ok {
		tmp := serviceType.(string)
		result.ServiceType = &tmp
	}

	return result, nil
}

func DifDependencyDetailsToMap(obj oci_dif.DifDependencyDetails) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.ServiceInstanceId != nil {
		result["service_instance_id"] = string(*obj.ServiceInstanceId)
	}

	if obj.ServiceType != nil {
		result["service_type"] = string(*obj.ServiceType)
	}

	return result
}

func EndpointAdditionalToMap(obj oci_dif.EndpointAdditional) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.EndpointId != nil {
		result["endpoint_id"] = string(*obj.EndpointId)
	}

	if obj.EndpointName != nil {
		result["endpoint_name"] = string(*obj.EndpointName)
	}

	return result
}

func (s *DifStackResourceCrud) mapToEndpointDetails(fieldKeyFormat string) (oci_dif.EndpointDetails, error) {
	result := oci_dif.EndpointDetails{}

	if endpointName, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "endpoint_name")); ok {
		tmp := endpointName.(string)
		result.EndpointName = &tmp
	}

	if isContentModerationEnabled, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "is_content_moderation_enabled")); ok {
		tmp := isContentModerationEnabled.(bool)
		result.IsContentModerationEnabled = &tmp
	}

	return result, nil
}

func EndpointDetailsToMap(obj oci_dif.EndpointDetails) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.EndpointName != nil {
		result["endpoint_name"] = string(*obj.EndpointName)
	}

	if obj.IsContentModerationEnabled != nil {
		result["is_content_moderation_enabled"] = bool(*obj.IsContentModerationEnabled)
	}

	return result
}

func (s *DifStackResourceCrud) mapToEnterpriseAiApplication(fieldKeyFormat string) (oci_dif.EnterpriseAiApplication, error) {
	result := oci_dif.EnterpriseAiApplication{}

	if environmentVariables, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "environment_variables")); ok {
		interfaces := environmentVariables.([]interface{})
		tmp := make([]oci_dif.EnterpriseAiEnvVar, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "environment_variables"), stateDataIndex)
			converted, err := s.mapToEnterpriseAiEnvVar(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "environment_variables")) {
			result.EnvironmentVariables = tmp
		}
	}

	if inboundAuthConfig, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "inbound_auth_config")); ok {
		if tmpList := inboundAuthConfig.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "inbound_auth_config"), 0)
			tmp, err := s.mapToEnterpriseAiInboundAuthConfig(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert inbound_auth_config, encountered error: %v", err)
			}
			result.InboundAuthConfig = &tmp
		}
	}

	if inboundNetworkingConfig, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "inbound_networking_config")); ok {
		if tmpList := inboundNetworkingConfig.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "inbound_networking_config"), 0)
			tmp, err := s.mapToEnterpriseAiInboundNetworkingConfig(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert inbound_networking_config, encountered error: %v", err)
			}
			result.InboundNetworkingConfig = &tmp
		}
	}

	if outboundNetworkingConfig, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "outbound_networking_config")); ok {
		if tmpList := outboundNetworkingConfig.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "outbound_networking_config"), 0)
			tmp, err := s.mapToEnterpriseAiOutboundNetworkingConfig(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert outbound_networking_config, encountered error: %v", err)
			}
			result.OutboundNetworkingConfig = &tmp
		}
	}

	if scalingConfig, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "scaling_config")); ok {
		if tmpList := scalingConfig.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "scaling_config"), 0)
			tmp, err := s.mapToEnterpriseAiScalingConfig(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert scaling_config, encountered error: %v", err)
			}
			result.ScalingConfig = &tmp
		}
	}

	if storageConfigs, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "storage_configs")); ok {
		interfaces := storageConfigs.([]interface{})
		tmp := make([]oci_dif.EnterpriseAiStorageConfig, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "storage_configs"), stateDataIndex)
			converted, err := s.mapToEnterpriseAiStorageConfig(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "storage_configs")) {
			result.StorageConfigs = tmp
		}
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToEnterpriseAiApplicationUpdateDetail(fieldKeyFormat string) (oci_dif.EnterpriseAiApplicationUpdateDetail, error) {
	result := oci_dif.EnterpriseAiApplicationUpdateDetail{}

	if environmentVariables, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "environment_variables")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "environment_variables")) {
		interfaces := environmentVariables.([]interface{})
		tmp := make([]oci_dif.EnterpriseAiEnvVarUpdateDetail, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "environment_variables"), stateDataIndex)
			converted, err := s.mapToEnterpriseAiEnvVarUpdateDetail(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "environment_variables")) {
			result.EnvironmentVariables = tmp
		}
	}

	if inboundAuthConfig, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "inbound_auth_config")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "inbound_auth_config")) {
		if tmpList := inboundAuthConfig.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "inbound_auth_config"), 0)
			tmp, err := s.mapToEnterpriseAiInboundAuthConfigUpdateDetail(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert inbound_auth_config, encountered error: %v", err)
			}
			result.InboundAuthConfig = &tmp
		}
	}

	if inboundNetworkingConfig, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "inbound_networking_config")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "inbound_networking_config")) {
		if tmpList := inboundNetworkingConfig.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "inbound_networking_config"), 0)
			tmp, err := s.mapToEnterpriseAiInboundNetworkingConfigUpdateDetail(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert inbound_networking_config, encountered error: %v", err)
			}
			result.InboundNetworkingConfig = &tmp
		}
	}

	if outboundNetworkingConfig, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "outbound_networking_config")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "outbound_networking_config")) {
		if tmpList := outboundNetworkingConfig.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "outbound_networking_config"), 0)
			tmp, err := s.mapToEnterpriseAiOutboundNetworkingConfigUpdateDetail(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert outbound_networking_config, encountered error: %v", err)
			}
			result.OutboundNetworkingConfig = &tmp
		}
	}

	if scalingConfig, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "scaling_config")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "scaling_config")) {
		if tmpList := scalingConfig.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "scaling_config"), 0)
			tmp, err := s.mapToEnterpriseAiScalingConfig(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert scaling_config, encountered error: %v", err)
			}
			result.ScalingConfig = &tmp
		}
	}

	if storageConfigs, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "storage_configs")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "storage_configs")) {
		interfaces := storageConfigs.([]interface{})
		tmp := make([]oci_dif.EnterpriseAiStorageConfigUpdateDetail, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "storage_configs"), stateDataIndex)
			converted, err := s.mapToEnterpriseAiStorageConfigUpdateDetail(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "storage_configs")) {
			result.StorageConfigs = tmp
		}
	}

	return result, nil
}

func EnterpriseAiApplicationToMap(obj *oci_dif.EnterpriseAiApplication) map[string]interface{} {
	result := map[string]interface{}{}

	environmentVariables := []interface{}{}
	for _, item := range obj.EnvironmentVariables {
		environmentVariables = append(environmentVariables, EnterpriseAiEnvVarToMap(item))
	}
	result["environment_variables"] = environmentVariables

	if obj.InboundAuthConfig != nil {
		result["inbound_auth_config"] = []interface{}{EnterpriseAiInboundAuthConfigToMap(obj.InboundAuthConfig)}
	}

	if obj.InboundNetworkingConfig != nil {
		result["inbound_networking_config"] = []interface{}{EnterpriseAiInboundNetworkingConfigToMap(obj.InboundNetworkingConfig)}
	}

	if obj.OutboundNetworkingConfig != nil {
		result["outbound_networking_config"] = []interface{}{EnterpriseAiOutboundNetworkingConfigToMap(obj.OutboundNetworkingConfig, false)}
	}

	if obj.ScalingConfig != nil {
		result["scaling_config"] = []interface{}{EnterpriseAiScalingConfigToMap(obj.ScalingConfig)}
	}

	storageConfigs := []interface{}{}
	for _, item := range obj.StorageConfigs {
		storageConfigs = append(storageConfigs, EnterpriseAiStorageConfigToMap(item))
	}
	result["storage_configs"] = storageConfigs

	return result
}

func (s *DifStackResourceCrud) mapToEnterpriseAiConversationConfig(fieldKeyFormat string) (oci_dif.EnterpriseAiConversationConfig, error) {
	result := oci_dif.EnterpriseAiConversationConfig{}

	if conversationsRetentionInHours, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "conversations_retention_in_hours")); ok {
		tmp := conversationsRetentionInHours.(int)
		result.ConversationsRetentionInHours = &tmp
	}

	if responsesRetentionInHours, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "responses_retention_in_hours")); ok {
		tmp := responsesRetentionInHours.(int)
		result.ResponsesRetentionInHours = &tmp
	}

	return result, nil
}

func EnterpriseAiConversationConfigToMap(obj *oci_dif.EnterpriseAiConversationConfig) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.ConversationsRetentionInHours != nil {
		result["conversations_retention_in_hours"] = int(*obj.ConversationsRetentionInHours)
	}

	if obj.ResponsesRetentionInHours != nil {
		result["responses_retention_in_hours"] = int(*obj.ResponsesRetentionInHours)
	}

	return result
}

func (s *DifStackResourceCrud) mapToEnterpriseAiDetail(fieldKeyFormat string) (oci_dif.EnterpriseAiDetail, error) {
	result := oci_dif.EnterpriseAiDetail{}

	if application, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "application")); ok {
		if tmpList := application.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "application"), 0)
			tmp, err := s.mapToEnterpriseAiApplication(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert application, encountered error: %v", err)
			}
			result.Application = &tmp
		}
	}

	if instanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		tmp := instanceId.(string)
		result.InstanceId = &tmp
	}

	if privateEndpoint, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "private_endpoint")); ok {
		if tmpList := privateEndpoint.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "private_endpoint"), 0)
			tmp, err := s.mapToEnterpriseAiPrivateEndpoint(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert private_endpoint, encountered error: %v", err)
			}
			result.PrivateEndpoint = &tmp
		}
	}

	if project, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "project")); ok {
		if tmpList := project.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "project"), 0)
			tmp, err := s.mapToEnterpriseAiProject(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert project, encountered error: %v", err)
			}
			result.Project = &tmp
		}
	}

	if vectorStore, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "vector_store")); ok {
		if tmpList := vectorStore.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "vector_store"), 0)
			tmp, err := s.mapToEnterpriseAiVectorStore(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert vector_store, encountered error: %v", err)
			}
			result.VectorStore = &tmp
		}
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToEnterpriseAiUpdateDetail(fieldKeyFormat string) (oci_dif.EnterpriseAiUpdateDetail, error) {
	result := oci_dif.EnterpriseAiUpdateDetail{}

	if application, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "application")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "application")) {
		if tmpList := application.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "application"), 0)
			tmp, err := s.mapToEnterpriseAiApplicationUpdateDetail(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert application, encountered error: %v", err)
			}
			result.Application = &tmp
		}
	}

	if instanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		tmp := instanceId.(string)
		result.InstanceId = &tmp
	}

	if privateEndpoint, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "private_endpoint")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "private_endpoint")) {
		if tmpList := privateEndpoint.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "private_endpoint"), 0)
			tmp, err := s.mapToEnterpriseAiPrivateEndpointUpdateDetail(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert private_endpoint, encountered error: %v", err)
			}
			result.PrivateEndpoint = &tmp
		}
	}

	if project, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "project")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "project")) {
		if tmpList := project.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "project"), 0)
			tmp, err := s.mapToEnterpriseAiProjectUpdateDetail(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert project, encountered error: %v", err)
			}
			result.Project = &tmp
		}
	}

	if vectorStore, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "vector_store")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "vector_store")) {
		if tmpList := vectorStore.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "vector_store"), 0)
			tmp, err := s.mapToEnterpriseAiVectorStoreUpdateDetail(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert vector_store, encountered error: %v", err)
			}
			result.VectorStore = &tmp
		}
	}

	return result, nil
}

func EnterpriseAiDetailToMap(obj oci_dif.EnterpriseAiDetail) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.Application != nil {
		result["application"] = []interface{}{EnterpriseAiApplicationToMap(obj.Application)}
	}

	if obj.InstanceId != nil {
		result["instance_id"] = string(*obj.InstanceId)
	}

	if obj.PrivateEndpoint != nil {
		result["private_endpoint"] = []interface{}{EnterpriseAiPrivateEndpointToMap(obj.PrivateEndpoint, false)}
	}

	if obj.Project != nil {
		result["project"] = []interface{}{EnterpriseAiProjectToMap(obj.Project)}
	}

	if obj.VectorStore != nil {
		result["vector_store"] = []interface{}{EnterpriseAiVectorStoreToMap(obj.VectorStore)}
	}

	return result
}

func (s *DifStackResourceCrud) mapToEnterpriseAiEnvVar(fieldKeyFormat string) (oci_dif.EnterpriseAiEnvVar, error) {
	result := oci_dif.EnterpriseAiEnvVar{}

	if name, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "name")); ok {
		tmp := name.(string)
		result.Name = &tmp
	}

	if type_, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "type")); ok {
		result.Type = oci_dif.EnvironmentVariableTypeEnum(type_.(string))
	}

	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "value")); ok {
		tmp := value.(string)
		result.Value = &tmp
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToEnterpriseAiEnvVarUpdateDetail(fieldKeyFormat string) (oci_dif.EnterpriseAiEnvVarUpdateDetail, error) {
	result := oci_dif.EnterpriseAiEnvVarUpdateDetail{}

	if name, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "name")); ok {
		tmp := name.(string)
		result.Name = &tmp
	}

	if type_, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "type")); ok {
		result.Type = oci_dif.EnvironmentVariableTypeEnum(type_.(string))
	}

	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "value")); ok {
		tmp := value.(string)
		result.Value = &tmp
	}

	return result, nil
}

func EnterpriseAiEnvVarToMap(obj oci_dif.EnterpriseAiEnvVar) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.Name != nil {
		result["name"] = string(*obj.Name)
	}

	result["type"] = string(obj.Type)

	if obj.Value != nil {
		result["value"] = string(*obj.Value)
	}

	return result
}

func (s *DifStackResourceCrud) mapToEnterpriseAiInboundAuthConfig(fieldKeyFormat string) (oci_dif.EnterpriseAiInboundAuthConfig, error) {
	result := oci_dif.EnterpriseAiInboundAuthConfig{}

	if audience, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "audience")); ok {
		tmp := audience.(string)
		result.Audience = &tmp
	}

	if domainUrl, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "domain_url")); ok {
		tmp := domainUrl.(string)
		result.DomainUrl = &tmp
	}

	if scope, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "scope")); ok {
		tmp := scope.(string)
		result.Scope = &tmp
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToEnterpriseAiInboundAuthConfigUpdateDetail(fieldKeyFormat string) (oci_dif.EnterpriseAiInboundAuthConfigUpdateDetail, error) {
	result := oci_dif.EnterpriseAiInboundAuthConfigUpdateDetail{}

	if audience, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "audience")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "audience")) {
		tmp := audience.(string)
		result.Audience = &tmp
	}

	if domainUrl, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "domain_url")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "domain_url")) {
		tmp := domainUrl.(string)
		result.DomainUrl = &tmp
	}

	if scope, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "scope")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "scope")) {
		tmp := scope.(string)
		result.Scope = &tmp
	}

	return result, nil
}

func EnterpriseAiInboundAuthConfigToMap(obj *oci_dif.EnterpriseAiInboundAuthConfig) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.Audience != nil {
		result["audience"] = string(*obj.Audience)
	}

	if obj.DomainUrl != nil {
		result["domain_url"] = string(*obj.DomainUrl)
	}

	if obj.Scope != nil {
		result["scope"] = string(*obj.Scope)
	}

	return result
}

func (s *DifStackResourceCrud) mapToEnterpriseAiInboundNetworkingConfig(fieldKeyFormat string) (oci_dif.EnterpriseAiInboundNetworkingConfig, error) {
	result := oci_dif.EnterpriseAiInboundNetworkingConfig{}

	if endpointMode, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "endpoint_mode")); ok {
		result.EndpointMode = oci_dif.EndpointModeEnum(endpointMode.(string))
	}

	if privateEndpointId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "private_endpoint_id")); ok {
		tmp := privateEndpointId.(string)
		result.PrivateEndpointId = &tmp
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToEnterpriseAiInboundNetworkingConfigUpdateDetail(fieldKeyFormat string) (oci_dif.EnterpriseAiInboundNetworkingConfigUpdateDetail, error) {
	result := oci_dif.EnterpriseAiInboundNetworkingConfigUpdateDetail{}

	if endpointMode, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "endpoint_mode")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "endpoint_mode")) {
		result.EndpointMode = oci_dif.EndpointModeEnum(endpointMode.(string))
	}

	if privateEndpointId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "private_endpoint_id")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "private_endpoint_id")) {
		tmp := privateEndpointId.(string)
		result.PrivateEndpointId = &tmp
	}

	return result, nil
}

func EnterpriseAiInboundNetworkingConfigToMap(obj *oci_dif.EnterpriseAiInboundNetworkingConfig) map[string]interface{} {
	result := map[string]interface{}{}

	result["endpoint_mode"] = string(obj.EndpointMode)

	if obj.PrivateEndpointId != nil {
		result["private_endpoint_id"] = string(*obj.PrivateEndpointId)
	}

	return result
}

func (s *DifStackResourceCrud) mapToEnterpriseAiLongTermMemoryConfig(fieldKeyFormat string) (oci_dif.EnterpriseAiLongTermMemoryConfig, error) {
	result := oci_dif.EnterpriseAiLongTermMemoryConfig{}

	if embeddingModelId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "embedding_model_id")); ok {
		tmp := embeddingModelId.(string)
		result.EmbeddingModelId = &tmp
	}

	if extractionModelId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "extraction_model_id")); ok {
		tmp := extractionModelId.(string)
		result.ExtractionModelId = &tmp
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToEnterpriseAiLongTermMemoryConfigUpdateDetail(fieldKeyFormat string) (oci_dif.EnterpriseAiLongTermMemoryConfigUpdateDetail, error) {
	result := oci_dif.EnterpriseAiLongTermMemoryConfigUpdateDetail{}

	if embeddingModelId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "embedding_model_id")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "embedding_model_id")) {
		tmp := embeddingModelId.(string)
		result.EmbeddingModelId = &tmp
	}

	if extractionModelId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "extraction_model_id")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "extraction_model_id")) {
		tmp := extractionModelId.(string)
		result.ExtractionModelId = &tmp
	}

	return result, nil
}

func EnterpriseAiLongTermMemoryConfigToMap(obj *oci_dif.EnterpriseAiLongTermMemoryConfig) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.EmbeddingModelId != nil {
		result["embedding_model_id"] = string(*obj.EmbeddingModelId)
	}

	if obj.ExtractionModelId != nil {
		result["extraction_model_id"] = string(*obj.ExtractionModelId)
	}

	return result
}

func (s *DifStackResourceCrud) mapToEnterpriseAiOutboundNetworkingConfig(fieldKeyFormat string) (oci_dif.EnterpriseAiOutboundNetworkingConfig, error) {
	result := oci_dif.EnterpriseAiOutboundNetworkingConfig{}

	if customSubnetId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "custom_subnet_id")); ok {
		tmp := customSubnetId.(string)
		result.CustomSubnetId = &tmp
	}

	if networkMode, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "network_mode")); ok {
		result.NetworkMode = oci_dif.NetworkModeEnum(networkMode.(string))
	}

	if nsgIds, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "nsg_ids")); ok {
		set := nsgIds.(*schema.Set)
		interfaces := set.List()
		tmp := make([]string, len(interfaces))
		for i := range interfaces {
			if interfaces[i] != nil {
				tmp[i] = interfaces[i].(string)
			}
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "nsg_ids")) {
			result.NsgIds = tmp
		}
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToEnterpriseAiOutboundNetworkingConfigUpdateDetail(fieldKeyFormat string) (oci_dif.EnterpriseAiOutboundNetworkingConfigUpdateDetail, error) {
	result := oci_dif.EnterpriseAiOutboundNetworkingConfigUpdateDetail{}

	if customSubnetId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "custom_subnet_id")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "custom_subnet_id")) {
		tmp := customSubnetId.(string)
		result.CustomSubnetId = &tmp
	}

	if networkMode, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "network_mode")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "network_mode")) {
		result.NetworkMode = oci_dif.NetworkModeEnum(networkMode.(string))
	}

	if nsgIds, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "nsg_ids")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "nsg_ids")) {
		set := nsgIds.(*schema.Set)
		interfaces := set.List()
		tmp := make([]string, len(interfaces))
		for i := range interfaces {
			if interfaces[i] != nil {
				tmp[i] = interfaces[i].(string)
			}
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "nsg_ids")) {
			result.NsgIds = tmp
		}
	}

	return result, nil
}

func EnterpriseAiOutboundNetworkingConfigToMap(obj *oci_dif.EnterpriseAiOutboundNetworkingConfig, datasource bool) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.CustomSubnetId != nil {
		result["custom_subnet_id"] = string(*obj.CustomSubnetId)
	}

	result["network_mode"] = string(obj.NetworkMode)

	nsgIds := []interface{}{}
	for _, item := range obj.NsgIds {
		nsgIds = append(nsgIds, item)
	}
	if datasource {
		result["nsg_ids"] = nsgIds
	} else {
		result["nsg_ids"] = schema.NewSet(tfresource.LiteralTypeHashCodeForSets, nsgIds)
	}

	return result
}

func (s *DifStackResourceCrud) mapToEnterpriseAiPrivateEndpoint(fieldKeyFormat string) (oci_dif.EnterpriseAiPrivateEndpoint, error) {
	result := oci_dif.EnterpriseAiPrivateEndpoint{}

	if dnsPrefix, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "dns_prefix")); ok {
		tmp := dnsPrefix.(string)
		result.DnsPrefix = &tmp
	}

	if isAllowOnDemand, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "is_allow_on_demand")); ok {
		tmp := isAllowOnDemand.(bool)
		result.IsAllowOnDemand = &tmp
	}

	if nsgIds, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "nsg_ids")); ok {
		set := nsgIds.(*schema.Set)
		interfaces := set.List()
		tmp := make([]string, len(interfaces))
		for i := range interfaces {
			if interfaces[i] != nil {
				tmp[i] = interfaces[i].(string)
			}
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "nsg_ids")) {
			result.NsgIds = tmp
		}
	}

	if resourceType, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "resource_type")); ok {
		result.ResourceType = oci_dif.ResourceTypeEnum(resourceType.(string))
	}

	if subnetId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "subnet_id")); ok {
		tmp := subnetId.(string)
		result.SubnetId = &tmp
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToEnterpriseAiPrivateEndpointUpdateDetail(fieldKeyFormat string) (oci_dif.EnterpriseAiPrivateEndpointUpdateDetail, error) {
	result := oci_dif.EnterpriseAiPrivateEndpointUpdateDetail{}

	if dnsPrefix, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "dns_prefix")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "dns_prefix")) {
		tmp := dnsPrefix.(string)
		result.DnsPrefix = &tmp
	}

	if isAllowOnDemand, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "is_allow_on_demand")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "is_allow_on_demand")) {
		tmp := isAllowOnDemand.(bool)
		result.IsAllowOnDemand = &tmp
	}

	if nsgIds, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "nsg_ids")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "nsg_ids")) {
		set := nsgIds.(*schema.Set)
		interfaces := set.List()
		tmp := make([]string, len(interfaces))
		for i := range interfaces {
			if interfaces[i] != nil {
				tmp[i] = interfaces[i].(string)
			}
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "nsg_ids")) {
			result.NsgIds = tmp
		}
	}

	if resourceType, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "resource_type")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "resource_type")) {
		result.ResourceType = oci_dif.ResourceTypeEnum(resourceType.(string))
	}

	if subnetId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "subnet_id")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "subnet_id")) {
		tmp := subnetId.(string)
		result.SubnetId = &tmp
	}

	return result, nil
}

func EnterpriseAiPrivateEndpointToMap(obj *oci_dif.EnterpriseAiPrivateEndpoint, datasource bool) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.DnsPrefix != nil {
		result["dns_prefix"] = string(*obj.DnsPrefix)
	}

	if obj.IsAllowOnDemand != nil {
		result["is_allow_on_demand"] = bool(*obj.IsAllowOnDemand)
	}

	nsgIds := []interface{}{}
	for _, item := range obj.NsgIds {
		nsgIds = append(nsgIds, item)
	}
	if datasource {
		result["nsg_ids"] = nsgIds
	} else {
		result["nsg_ids"] = schema.NewSet(tfresource.LiteralTypeHashCodeForSets, nsgIds)
	}

	result["resource_type"] = string(obj.ResourceType)

	if obj.SubnetId != nil {
		result["subnet_id"] = string(*obj.SubnetId)
	}

	return result
}

func (s *DifStackResourceCrud) mapToEnterpriseAiProject(fieldKeyFormat string) (oci_dif.EnterpriseAiProject, error) {
	result := oci_dif.EnterpriseAiProject{}

	if conversationConfig, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "conversation_config")); ok {
		if tmpList := conversationConfig.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "conversation_config"), 0)
			tmp, err := s.mapToEnterpriseAiConversationConfig(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert conversation_config, encountered error: %v", err)
			}
			result.ConversationConfig = &tmp
		}
	}

	if longTermMemoryConfig, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "long_term_memory_config")); ok {
		if tmpList := longTermMemoryConfig.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "long_term_memory_config"), 0)
			tmp, err := s.mapToEnterpriseAiLongTermMemoryConfig(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert long_term_memory_config, encountered error: %v", err)
			}
			result.LongTermMemoryConfig = &tmp
		}
	}

	if shortTermMemoryOptimizationConfig, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "short_term_memory_optimization_config")); ok {
		if tmpList := shortTermMemoryOptimizationConfig.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "short_term_memory_optimization_config"), 0)
			tmp, err := s.mapToEnterpriseAiShortTermMemoryOptimizationConfig(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert short_term_memory_optimization_config, encountered error: %v", err)
			}
			result.ShortTermMemoryOptimizationConfig = &tmp
		}
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToEnterpriseAiProjectUpdateDetail(fieldKeyFormat string) (oci_dif.EnterpriseAiProjectUpdateDetail, error) {
	result := oci_dif.EnterpriseAiProjectUpdateDetail{}

	if conversationConfig, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "conversation_config")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "conversation_config")) {
		if tmpList := conversationConfig.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "conversation_config"), 0)
			tmp, err := s.mapToEnterpriseAiConversationConfig(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert conversation_config, encountered error: %v", err)
			}
			result.ConversationConfig = &tmp
		}
	}

	if longTermMemoryConfig, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "long_term_memory_config")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "long_term_memory_config")) {
		if tmpList := longTermMemoryConfig.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "long_term_memory_config"), 0)
			tmp, err := s.mapToEnterpriseAiLongTermMemoryConfigUpdateDetail(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert long_term_memory_config, encountered error: %v", err)
			}
			result.LongTermMemoryConfig = &tmp
		}
	}

	if shortTermMemoryOptimizationConfig, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "short_term_memory_optimization_config")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "short_term_memory_optimization_config")) {
		if tmpList := shortTermMemoryOptimizationConfig.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "short_term_memory_optimization_config"), 0)
			tmp, err := s.mapToEnterpriseAiShortTermMemoryOptimizationConfigUpdateDetail(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert short_term_memory_optimization_config, encountered error: %v", err)
			}
			result.ShortTermMemoryOptimizationConfig = &tmp
		}
	}

	return result, nil
}

func EnterpriseAiProjectToMap(obj *oci_dif.EnterpriseAiProject) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.ConversationConfig != nil {
		result["conversation_config"] = []interface{}{EnterpriseAiConversationConfigToMap(obj.ConversationConfig)}
	}

	if obj.LongTermMemoryConfig != nil {
		result["long_term_memory_config"] = []interface{}{EnterpriseAiLongTermMemoryConfigToMap(obj.LongTermMemoryConfig)}
	}

	if obj.ShortTermMemoryOptimizationConfig != nil {
		result["short_term_memory_optimization_config"] = []interface{}{EnterpriseAiShortTermMemoryOptimizationConfigToMap(obj.ShortTermMemoryOptimizationConfig)}
	}

	return result
}

func (s *DifStackResourceCrud) mapToEnterpriseAiScalingConfig(fieldKeyFormat string) (oci_dif.EnterpriseAiScalingConfig, error) {
	result := oci_dif.EnterpriseAiScalingConfig{}

	if maxReplica, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "max_replica")); ok {
		tmp := maxReplica.(int)
		result.MaxReplica = &tmp
	}

	if minReplica, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "min_replica")); ok {
		tmp := minReplica.(int)
		result.MinReplica = &tmp
	}

	if scalingType, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "scaling_type")); ok {
		result.ScalingType = oci_dif.ScalingTypeEnum(scalingType.(string))
	}

	if targetConcurrencyThreshold, ok := s.D.GetOk(fmt.Sprintf(fieldKeyFormat, "target_concurrency_threshold")); ok {
		tmp := targetConcurrencyThreshold.(int)
		result.TargetConcurrencyThreshold = &tmp
	}

	if targetCpuThreshold, ok := s.D.GetOk(fmt.Sprintf(fieldKeyFormat, "target_cpu_threshold")); ok {
		tmp := targetCpuThreshold.(int)
		result.TargetCpuThreshold = &tmp
	}

	if targetMemoryThreshold, ok := s.D.GetOk(fmt.Sprintf(fieldKeyFormat, "target_memory_threshold")); ok {
		tmp := targetMemoryThreshold.(int)
		result.TargetMemoryThreshold = &tmp
	}

	if targetRpsThreshold, ok := s.D.GetOk(fmt.Sprintf(fieldKeyFormat, "target_rps_threshold")); ok {
		tmp := targetRpsThreshold.(int)
		result.TargetRpsThreshold = &tmp
	}

	return result, nil
}

func EnterpriseAiScalingConfigToMap(obj *oci_dif.EnterpriseAiScalingConfig) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.MaxReplica != nil {
		result["max_replica"] = int(*obj.MaxReplica)
	}

	if obj.MinReplica != nil {
		result["min_replica"] = int(*obj.MinReplica)
	}

	result["scaling_type"] = string(obj.ScalingType)

	if obj.TargetConcurrencyThreshold != nil {
		result["target_concurrency_threshold"] = int(*obj.TargetConcurrencyThreshold)
	}

	if obj.TargetCpuThreshold != nil {
		result["target_cpu_threshold"] = int(*obj.TargetCpuThreshold)
	}

	if obj.TargetMemoryThreshold != nil {
		result["target_memory_threshold"] = int(*obj.TargetMemoryThreshold)
	}

	if obj.TargetRpsThreshold != nil {
		result["target_rps_threshold"] = int(*obj.TargetRpsThreshold)
	}

	return result
}

func (s *DifStackResourceCrud) mapToEnterpriseAiShortTermMemoryOptimizationConfig(fieldKeyFormat string) (oci_dif.EnterpriseAiShortTermMemoryOptimizationConfig, error) {
	result := oci_dif.EnterpriseAiShortTermMemoryOptimizationConfig{}

	if condenserConfigModelId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "condenser_config_model_id")); ok {
		tmp := condenserConfigModelId.(string)
		result.CondenserConfigModelId = &tmp
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToEnterpriseAiShortTermMemoryOptimizationConfigUpdateDetail(fieldKeyFormat string) (oci_dif.EnterpriseAiShortTermMemoryOptimizationConfigUpdateDetail, error) {
	result := oci_dif.EnterpriseAiShortTermMemoryOptimizationConfigUpdateDetail{}

	if condenserConfigModelId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "condenser_config_model_id")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "condenser_config_model_id")) {
		tmp := condenserConfigModelId.(string)
		result.CondenserConfigModelId = &tmp
	}

	return result, nil
}

func EnterpriseAiShortTermMemoryOptimizationConfigToMap(obj *oci_dif.EnterpriseAiShortTermMemoryOptimizationConfig) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.CondenserConfigModelId != nil {
		result["condenser_config_model_id"] = string(*obj.CondenserConfigModelId)
	}

	return result
}

func (s *DifStackResourceCrud) mapToEnterpriseAiStorageConfig(fieldKeyFormat string) (oci_dif.EnterpriseAiStorageConfig, error) {
	result := oci_dif.EnterpriseAiStorageConfig{}

	if environmentVariableKey, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "environment_variable_key")); ok {
		tmp := environmentVariableKey.(string)
		result.EnvironmentVariableKey = &tmp
	}

	if storageId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "storage_id")); ok {
		tmp := storageId.(string)
		result.StorageId = &tmp
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToEnterpriseAiStorageConfigUpdateDetail(fieldKeyFormat string) (oci_dif.EnterpriseAiStorageConfigUpdateDetail, error) {
	result := oci_dif.EnterpriseAiStorageConfigUpdateDetail{}

	if environmentVariableKey, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "environment_variable_key")); ok {
		tmp := environmentVariableKey.(string)
		result.EnvironmentVariableKey = &tmp
	}

	if storageId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "storage_id")); ok {
		tmp := storageId.(string)
		result.StorageId = &tmp
	}

	return result, nil
}

func EnterpriseAiStorageConfigToMap(obj oci_dif.EnterpriseAiStorageConfig) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.EnvironmentVariableKey != nil {
		result["environment_variable_key"] = string(*obj.EnvironmentVariableKey)
	}

	if obj.StorageId != nil {
		result["storage_id"] = string(*obj.StorageId)
	}

	return result
}

func (s *DifStackResourceCrud) mapToEnterpriseAiVectorStore(fieldKeyFormat string) (oci_dif.EnterpriseAiVectorStore, error) {
	result := oci_dif.EnterpriseAiVectorStore{}

	if dataSourceType, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "data_source_type")); ok {
		result.DataSourceType = oci_dif.DataSourceTypeEnum(dataSourceType.(string))
	}

	if enrichmentConnectionId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "enrichment_connection_id")); ok {
		tmp := enrichmentConnectionId.(string)
		result.EnrichmentConnectionId = &tmp
	}

	if queryingConnectionId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "querying_connection_id")); ok {
		tmp := queryingConnectionId.(string)
		result.QueryingConnectionId = &tmp
	}

	if refreshSchedule, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "refresh_schedule")); ok {
		tmp := refreshSchedule.(string)
		result.RefreshSchedule = &tmp
	}

	if schemas, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "schemas")); ok {
		interfaces := schemas.([]interface{})
		tmp := make([]string, len(interfaces))
		for i := range interfaces {
			if interfaces[i] != nil {
				tmp[i] = interfaces[i].(string)
			}
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "schemas")) {
			result.Schemas = tmp
		}
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToEnterpriseAiVectorStoreUpdateDetail(fieldKeyFormat string) (oci_dif.EnterpriseAiVectorStoreUpdateDetail, error) {
	result := oci_dif.EnterpriseAiVectorStoreUpdateDetail{}

	if dataSourceType, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "data_source_type")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "data_source_type")) {
		result.DataSourceType = oci_dif.DataSourceTypeEnum(dataSourceType.(string))
	}

	if enrichmentConnectionId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "enrichment_connection_id")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "enrichment_connection_id")) {
		tmp := enrichmentConnectionId.(string)
		result.EnrichmentConnectionId = &tmp
	}

	if queryingConnectionId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "querying_connection_id")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "querying_connection_id")) {
		tmp := queryingConnectionId.(string)
		result.QueryingConnectionId = &tmp
	}

	if refreshSchedule, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "refresh_schedule")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "refresh_schedule")) {
		tmp := refreshSchedule.(string)
		result.RefreshSchedule = &tmp
	}

	if schemas, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "schemas")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "schemas")) {
		interfaces := schemas.([]interface{})
		tmp := make([]string, len(interfaces))
		for i := range interfaces {
			if interfaces[i] != nil {
				tmp[i] = interfaces[i].(string)
			}
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "schemas")) {
			result.Schemas = tmp
		}
	}

	return result, nil
}

func EnterpriseAiVectorStoreToMap(obj *oci_dif.EnterpriseAiVectorStore) map[string]interface{} {
	result := map[string]interface{}{}

	result["data_source_type"] = string(obj.DataSourceType)

	if obj.EnrichmentConnectionId != nil {
		result["enrichment_connection_id"] = string(*obj.EnrichmentConnectionId)
	}

	if obj.QueryingConnectionId != nil {
		result["querying_connection_id"] = string(*obj.QueryingConnectionId)
	}

	if obj.RefreshSchedule != nil {
		result["refresh_schedule"] = string(*obj.RefreshSchedule)
	}

	result["schemas"] = obj.Schemas

	return result
}

func (s *DifStackResourceCrud) mapToGenAiDetail(fieldKeyFormat string) (oci_dif.GenAiDetail, error) {
	result := oci_dif.GenAiDetail{}

	if baseModel, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "base_model")); ok {
		tmp := baseModel.(string)
		result.BaseModel = &tmp
	}

	if clusterType, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "cluster_type")); ok {
		result.ClusterType = oci_dif.ClusterTypeEnum(clusterType.(string))
	}

	if endpoints, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "endpoints")); ok {
		interfaces := endpoints.([]interface{})
		tmp := make([]oci_dif.EndpointDetails, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "endpoints"), stateDataIndex)
			converted, err := s.mapToEndpointDetails(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "endpoints")) {
			result.Endpoints = tmp
		}
	}

	if instanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		tmp := instanceId.(string)
		result.InstanceId = &tmp
	}

	if ociRegion, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "oci_region")); ok {
		tmp := ociRegion.(string)
		result.OciRegion = &tmp
	}

	if unitCount, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "unit_count")); ok {
		tmp := unitCount.(int)
		result.UnitCount = &tmp
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToGenAiUpdateDetail(fieldKeyFormat string) (oci_dif.GenAiUpdateDetail, error) {
	result := oci_dif.GenAiUpdateDetail{}

	if instanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		tmp := instanceId.(string)
		result.InstanceId = &tmp
	}

	// Only set changed fields
	if s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "unit_count")) {
		if unitCount, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "unit_count")); ok {
			tmp := unitCount.(int)
			result.UnitCount = &tmp
		}
	}

	if s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "endpoints")) {
		if endpoints, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "endpoints")); ok {
			interfaces := endpoints.([]interface{})
			tmp := make([]oci_dif.EndpointDetails, len(interfaces))
			for i := range interfaces {
				stateDataIndex := i
				fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "endpoints"), stateDataIndex)
				converted, err := s.mapToEndpointDetails(fieldKeyFormatNextLevel)
				if err != nil {
					return result, err
				}
				tmp[i] = converted
			}
			if len(tmp) != 0 {
				result.Endpoints = tmp
			}
		}
	}

	return result, nil
}

func GenAiDetailToMap(obj oci_dif.GenAiDetail) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.BaseModel != nil {
		result["base_model"] = string(*obj.BaseModel)
	}

	result["cluster_type"] = string(obj.ClusterType)

	endpoints := []interface{}{}
	for _, item := range obj.Endpoints {
		endpoints = append(endpoints, EndpointDetailsToMap(item))
	}
	result["endpoints"] = endpoints

	if obj.InstanceId != nil {
		result["instance_id"] = string(*obj.InstanceId)
	}

	if obj.OciRegion != nil {
		result["oci_region"] = string(*obj.OciRegion)
	}

	if obj.UnitCount != nil {
		result["unit_count"] = int(*obj.UnitCount)
	}

	return result
}

func (s *DifStackResourceCrud) mapToGgcsConnectionDetails(fieldKeyFormat string) (oci_dif.GgcsConnectionDetails, error) {
	result := oci_dif.GgcsConnectionDetails{}

	if connectionId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "connection_id")); ok {
		tmp := connectionId.(string)
		result.ConnectionId = &tmp
	}

	if connectionName, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "connection_name")); ok {
		tmp := connectionName.(string)
		result.ConnectionName = &tmp
	}

	if difDependencies, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "dif_dependencies")); ok {
		interfaces := difDependencies.([]interface{})
		tmp := make([]oci_dif.DifDependencyDetails, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "dif_dependencies"), stateDataIndex)
			converted, err := s.mapToDifDependencyDetails(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "dif_dependencies")) {
			result.DifDependencies = tmp
		}
	}

	if ggAdminSecretId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "gg_admin_secret_id")); ok {
		tmp := ggAdminSecretId.(string)
		result.GgAdminSecretId = &tmp
	}

	return result, nil
}

func GgcsConnectionDetailsToMap(obj oci_dif.GgcsConnectionDetails) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.ConnectionId != nil {
		result["connection_id"] = string(*obj.ConnectionId)
	}

	if obj.ConnectionName != nil {
		result["connection_name"] = string(*obj.ConnectionName)
	}

	difDependencies := []interface{}{}
	for _, item := range obj.DifDependencies {
		difDependencies = append(difDependencies, DifDependencyDetailsToMap(item))
	}
	result["dif_dependencies"] = difDependencies

	if obj.GgAdminSecretId != nil {
		result["gg_admin_secret_id"] = string(*obj.GgAdminSecretId)
	}

	return result
}

func (s *DifStackResourceCrud) mapToGgcsDetail(fieldKeyFormat string) (oci_dif.GgcsDetail, error) {
	result := oci_dif.GgcsDetail{}

	if connections, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "connections")); ok {
		interfaces := connections.([]interface{})
		tmp := make([]oci_dif.GgcsConnectionDetails, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "connections"), stateDataIndex)
			converted, err := s.mapToGgcsConnectionDetails(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "connections")) {
			result.Connections = tmp
		}
	}

	if deploymentType, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "deployment_type")); ok {
		result.DeploymentType = oci_dif.DeploymentTypeEnum(deploymentType.(string))
	}

	if instanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		tmp := instanceId.(string)
		result.InstanceId = &tmp
	}

	if ocpu, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "ocpu")); ok {
		tmp := ocpu.(int)
		result.Ocpu = &tmp
	}

	if oggVersion, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "ogg_version")); ok {
		tmp := oggVersion.(string)
		result.OggVersion = &tmp
	}

	if passwordSecretId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "password_secret_id")); ok {
		tmp := passwordSecretId.(string)
		result.PasswordSecretId = &tmp
	}

	if publicSubnetId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "public_subnet_id")); ok {
		tmp := publicSubnetId.(string)
		result.PublicSubnetId = &tmp
	}
	if subnetId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "subnet_id")); ok {
		tmp := subnetId.(string)
		result.SubnetId = &tmp
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToGgcsUpdateDetail(fieldKeyFormat string) (oci_dif.GgcsUpdateDetail, error) {
	result := oci_dif.GgcsUpdateDetail{}

	if instanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		tmp := instanceId.(string)
		result.InstanceId = &tmp
	}

	// Only changed fields
	if s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "connections")) {
		if connections, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "connections")); ok {
			interfaces := connections.([]interface{})
			tmp := make([]oci_dif.GgcsConnectionDetails, len(interfaces))
			for i := range interfaces {
				fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "connections"), i)
				converted, err := s.mapToGgcsConnectionDetails(fieldKeyFormatNextLevel)
				if err != nil {
					return result, err
				}
				tmp[i] = converted
			}
			if len(tmp) != 0 {
				result.Connections = tmp
			}
		}
	}
	if s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "ocpu")) {
		if ocpu, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "ocpu")); ok {
			tmp := ocpu.(int)
			result.Ocpu = &tmp
		}
	}
	if s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "public_subnet_id")) {
		if publicSubnetId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "public_subnet_id")); ok {
			tmp := publicSubnetId.(string)
			result.PublicSubnetId = &tmp
		}
	}

	return result, nil
}

func GgcsDetailToMap(obj oci_dif.GgcsDetail) map[string]interface{} {
	result := map[string]interface{}{}

	connections := []interface{}{}
	for _, item := range obj.Connections {
		connections = append(connections, GgcsConnectionDetailsToMap(item))
	}
	result["connections"] = connections

	result["deployment_type"] = string(obj.DeploymentType)

	if obj.InstanceId != nil {
		result["instance_id"] = string(*obj.InstanceId)
	}

	if obj.Ocpu != nil {
		result["ocpu"] = int(*obj.Ocpu)
	}

	if obj.OggVersion != nil {
		result["ogg_version"] = string(*obj.OggVersion)
	}

	if obj.PasswordSecretId != nil {
		result["password_secret_id"] = string(*obj.PasswordSecretId)
	}

	if obj.PublicSubnetId != nil {
		result["public_subnet_id"] = string(*obj.PublicSubnetId)
	}
	if obj.SubnetId != nil {
		result["subnet_id"] = string(*obj.SubnetId)
	}

	return result
}

func HelmReleaseDetailsToMap(obj oci_dif.HelmReleaseDetails) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.HelmChartVersion != nil {
		result["helm_chart_version"] = string(*obj.HelmChartVersion)
	}

	if obj.ReleaseName != nil {
		result["release_name"] = string(*obj.ReleaseName)
	}

	return result
}

func (s *DifStackResourceCrud) mapToInitialVirtualNodeLabels(fieldKeyFormat string) (oci_dif.InitialVirtualNodeLabels, error) {
	result := oci_dif.InitialVirtualNodeLabels{}

	if key, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "key")); ok {
		tmp := key.(string)
		result.Key = &tmp
	}

	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "value")); ok {
		tmp := value.(string)
		result.Value = &tmp
	}

	return result, nil
}

func InitialVirtualNodeLabelsToMap(obj oci_dif.InitialVirtualNodeLabels) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.Key != nil {
		result["key"] = string(*obj.Key)
	}

	if obj.Value != nil {
		result["value"] = string(*obj.Value)
	}

	return result
}

func (s *DifStackResourceCrud) mapToKafkaBrokerShape(fieldKeyFormat string) (oci_dif.KafkaBrokerShape, error) {
	result := oci_dif.KafkaBrokerShape{}

	if nodeCount, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "node_count")); ok {
		tmp := nodeCount.(int)
		result.NodeCount = &tmp
	}

	if nodeShape, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "node_shape")); ok {
		tmp := nodeShape.(string)
		result.NodeShape = &tmp
	}

	if ocpuCount, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "ocpu_count")); ok {
		tmp := ocpuCount.(int)
		result.OcpuCount = &tmp
	}

	if storageSizeInGbs, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "storage_size_in_gbs")); ok {
		tmp := storageSizeInGbs.(int)
		result.StorageSizeInGbs = &tmp
	}

	return result, nil
}

func KafkaBrokerShapeToMap(obj *oci_dif.KafkaBrokerShape) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.NodeCount != nil {
		result["node_count"] = int(*obj.NodeCount)
	}

	if obj.NodeShape != nil {
		result["node_shape"] = string(*obj.NodeShape)
	}

	if obj.OcpuCount != nil {
		result["ocpu_count"] = int(*obj.OcpuCount)
	}

	if obj.StorageSizeInGbs != nil {
		result["storage_size_in_gbs"] = int(*obj.StorageSizeInGbs)
	}

	return result
}

func (s *DifStackResourceCrud) mapToManagedKafkaDetail(fieldKeyFormat string) (oci_dif.ManagedKafkaDetail, error) {
	result := oci_dif.ManagedKafkaDetail{}

	if accessSubnets, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "access_subnets")); ok {
		interfaces := terraformCollectionList(accessSubnets)
		tmp := make([]string, len(interfaces))
		for i := range interfaces {
			if interfaces[i] != nil {
				tmp[i] = interfaces[i].(string)
			}
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "access_subnets")) {
			result.AccessSubnets = tmp
		}
	}

	if brokerShape, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "broker_shape")); ok {
		if tmpList := brokerShape.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "broker_shape"), 0)
			tmp, err := s.mapToKafkaBrokerShape(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert broker_shape, encountered error: %v", err)
			}
			result.BrokerShape = &tmp
		}
	}

	if coordinationType, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "coordination_type")); ok {
		tmp := coordinationType.(string)
		result.CoordinationType = &tmp
	}

	if instanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		tmp := instanceId.(string)
		result.InstanceId = &tmp
	}

	if kafkaVersion, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "kafka_version")); ok {
		tmp := kafkaVersion.(string)
		result.KafkaVersion = &tmp
	}

	if superUserSecretId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "super_user_secret_id")); ok {
		tmp := superUserSecretId.(string)
		result.SuperUserSecretId = &tmp
	}
	return result, nil
}

func (s *DifStackResourceCrud) mapToManagedKafkaUpdateDetail(fieldKeyFormat string) (oci_dif.ManagedKafkaUpdateDetail, error) {
	result := oci_dif.ManagedKafkaUpdateDetail{}

	if accessSubnets, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "access_subnets")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "access_subnets")) {
		interfaces := terraformCollectionList(accessSubnets)
		tmp := make([]string, len(interfaces))
		for i := range interfaces {
			if interfaces[i] != nil {
				tmp[i] = interfaces[i].(string)
			}
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "access_subnets")) {
			result.AccessSubnets = tmp
		}
	}

	if brokerShape, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "broker_shape")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "broker_shape")) {
		if tmpList := brokerShape.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "broker_shape"), 0)
			tmp, err := s.mapToKafkaBrokerShapeUpdate(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert broker_shape, encountered error: %v", err)
			}
			result.BrokerShape = &tmp
		}
	}

	if coordinationType, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "coordination_type")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "coordination_type")) {
		tmp := coordinationType.(string)
		result.CoordinationType = &tmp
	}

	if instanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		tmp := instanceId.(string)
		result.InstanceId = &tmp
	}

	if superUserSecretId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "super_user_secret_id")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "super_user_secret_id")) {
		tmp := superUserSecretId.(string)
		result.SuperUserSecretId = &tmp
	}

	return result, nil
}

func ManagedKafkaDetailToMap(obj oci_dif.ManagedKafkaDetail) map[string]interface{} {
	result := map[string]interface{}{}

	result["access_subnets"] = obj.AccessSubnets

	if obj.BrokerShape != nil {
		result["broker_shape"] = []interface{}{KafkaBrokerShapeToMap(obj.BrokerShape)}
	}

	if obj.CoordinationType != nil {
		result["coordination_type"] = string(*obj.CoordinationType)
	}

	if obj.InstanceId != nil {
		result["instance_id"] = string(*obj.InstanceId)
	}

	if obj.KafkaVersion != nil {
		result["kafka_version"] = string(*obj.KafkaVersion)
	}

	if obj.SuperUserSecretId != nil {
		result["super_user_secret_id"] = string(*obj.SuperUserSecretId)
	}

	return result
}

func (s *DifStackResourceCrud) mapToNewOkeDetails(fieldKeyFormat string) (oci_dif.NewOkeDetails, error) {
	result := oci_dif.NewOkeDetails{}

	if cniType, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "cni_type")); ok {
		result.CniType = oci_dif.OkeCniTypeEnum(cniType.(string))
	}

	if endpointNsgIds, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "endpoint_nsg_ids")); ok {
		interfaces := endpointNsgIds.([]interface{})
		tmp := make([]string, len(interfaces))
		for i := range interfaces {
			if interfaces[i] != nil {
				tmp[i] = interfaces[i].(string)
			}
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "endpoint_nsg_ids")) {
			result.EndpointNsgIds = tmp
		}
	}

	if endpointSubnetId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "endpoint_subnet_id")); ok {
		tmp := endpointSubnetId.(string)
		result.EndpointSubnetId = &tmp
	}

	if ipFamilies, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "ip_families")); ok {
		interfaces := ipFamilies.([]interface{})
		tmp := make([]oci_dif.OkeIpFamilyEnum, len(interfaces))
		for i := range interfaces {
			if interfaces[i] != nil {
				tmp[i] = oci_dif.OkeIpFamilyEnum(interfaces[i].(string))
			}
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "ip_families")) {
			result.IpFamilies = tmp
		}
	}

	if isEndpointPublicIpEnabled, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "is_endpoint_public_ip_enabled")); ok {
		tmp := isEndpointPublicIpEnabled.(bool)
		result.IsEndpointPublicIpEnabled = &tmp
	}

	if kubernetesVersion, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "kubernetes_version")); ok {
		tmp := kubernetesVersion.(string)
		result.KubernetesVersion = &tmp
	}

	if nodePools, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "node_pools")); ok {
		interfaces := nodePools.([]interface{})
		tmp := make([]oci_dif.OkeNodePoolDetails, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "node_pools"), stateDataIndex)
			converted, err := s.mapToOkeNodePoolDetails(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "node_pools")) {
			result.NodePools = tmp
		}
	}

	if podsCidr, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "pods_cidr")); ok {
		tmp := podsCidr.(string)
		result.PodsCidr = &tmp
	}

	if serviceLbSubnetIds, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "service_lb_subnet_ids")); ok {
		interfaces := terraformCollectionList(serviceLbSubnetIds)
		tmp := make([]string, len(interfaces))
		for i := range interfaces {
			if interfaces[i] != nil {
				tmp[i] = interfaces[i].(string)
			}
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "service_lb_subnet_ids")) {
			result.ServiceLbSubnetIds = tmp
		}
	}

	if servicesCidr, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "services_cidr")); ok {
		tmp := servicesCidr.(string)
		result.ServicesCidr = &tmp
	}

	if type_, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "type")); ok {
		result.Type = oci_dif.OkeClusterTypeEnum(type_.(string))
	}

	if vcnId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "vcn_id")); ok {
		tmp := vcnId.(string)
		result.VcnId = &tmp
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToUpdateOkeDetails(fieldKeyFormat string) (oci_dif.UpdateOkeDetails, error) {
	result := oci_dif.UpdateOkeDetails{}

	if endpointNsgIds, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "endpoint_nsg_ids")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "endpoint_nsg_ids")) {
		interfaces := endpointNsgIds.([]interface{})
		tmp := make([]string, len(interfaces))
		for i := range interfaces {
			if interfaces[i] != nil {
				tmp[i] = interfaces[i].(string)
			}
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "endpoint_nsg_ids")) {
			result.EndpointNsgIds = tmp
		}
	}

	if isEndpointPublicIpEnabled, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "is_endpoint_public_ip_enabled")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "is_endpoint_public_ip_enabled")) {
		tmp := isEndpointPublicIpEnabled.(bool)
		result.IsEndpointPublicIpEnabled = &tmp
	}

	if kubernetesVersion, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "kubernetes_version")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "kubernetes_version")) {
		tmp := kubernetesVersion.(string)
		result.KubernetesVersion = &tmp
	}

	if nodePools, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "node_pools")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "node_pools")) {
		interfaces := nodePools.([]interface{})
		tmp := make([]oci_dif.OkeNodePoolUpdateDetails, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "node_pools"), stateDataIndex)
			converted, err := s.mapToOkeNodePoolUpdateDetails(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "node_pools")) {
			result.NodePools = tmp
		}
	}

	return result, nil
}

func NewOkeDetailsToMap(obj *oci_dif.NewOkeDetails) map[string]interface{} {
	result := map[string]interface{}{}

	result["cni_type"] = string(obj.CniType)

	result["endpoint_nsg_ids"] = obj.EndpointNsgIds

	if obj.EndpointSubnetId != nil {
		result["endpoint_subnet_id"] = string(*obj.EndpointSubnetId)
	}

	result["ip_families"] = obj.IpFamilies

	if obj.IsEndpointPublicIpEnabled != nil {
		result["is_endpoint_public_ip_enabled"] = bool(*obj.IsEndpointPublicIpEnabled)
	}

	if obj.KubernetesVersion != nil {
		result["kubernetes_version"] = string(*obj.KubernetesVersion)
	}

	nodePools := []interface{}{}
	for _, item := range obj.NodePools {
		nodePools = append(nodePools, OkeNodePoolDetailsToMap(item))
	}
	result["node_pools"] = nodePools

	if obj.PodsCidr != nil {
		result["pods_cidr"] = string(*obj.PodsCidr)
	}

	result["service_lb_subnet_ids"] = obj.ServiceLbSubnetIds

	if obj.ServicesCidr != nil {
		result["services_cidr"] = string(*obj.ServicesCidr)
	}

	result["type"] = string(obj.Type)

	if obj.VcnId != nil {
		result["vcn_id"] = string(*obj.VcnId)
	}

	return result
}

func (s *DifStackResourceCrud) mapToNewOmkDetails(fieldKeyFormat string) (oci_dif.NewOmkDetails, error) {
	result := oci_dif.NewOmkDetails{}

	if clusterNamespaceProfileVersionId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "cluster_namespace_profile_version_id")); ok {
		tmp := clusterNamespaceProfileVersionId.(string)
		result.ClusterNamespaceProfileVersionId = &tmp
	}

	if namespaceAnnotations, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "namespace_annotations")); ok {
		interfaces := namespaceAnnotations.([]interface{})
		tmp := make([]oci_dif.OmkNamespaceKeyValue, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "namespace_annotations"), stateDataIndex)
			converted, err := s.mapToOmkNamespaceKeyValue(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "namespace_annotations")) {
			result.NamespaceAnnotations = tmp
		}
	}

	if namespaceLabels, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "namespace_labels")); ok {
		interfaces := namespaceLabels.([]interface{})
		tmp := make([]oci_dif.OmkNamespaceKeyValue, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "namespace_labels"), stateDataIndex)
			converted, err := s.mapToOmkNamespaceKeyValue(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "namespace_labels")) {
			result.NamespaceLabels = tmp
		}
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToOmkUpdateNewDetails(fieldKeyFormat string) (oci_dif.OmkUpdateNewDetails, error) {
	result := oci_dif.OmkUpdateNewDetails{}

	if clusterNamespaceProfileVersionId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "cluster_namespace_profile_version_id")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "cluster_namespace_profile_version_id")) {
		tmp := clusterNamespaceProfileVersionId.(string)
		result.ClusterNamespaceProfileVersionId = &tmp
	}

	if namespaceAnnotations, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "namespace_annotations")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "namespace_annotations")) {
		interfaces := namespaceAnnotations.([]interface{})
		tmp := make([]oci_dif.OmkNamespaceKeyValue, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "namespace_annotations"), stateDataIndex)
			converted, err := s.mapToOmkNamespaceKeyValue(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "namespace_annotations")) {
			result.NamespaceAnnotations = tmp
		}
	}

	if namespaceLabels, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "namespace_labels")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "namespace_labels")) {
		interfaces := namespaceLabels.([]interface{})
		tmp := make([]oci_dif.OmkNamespaceKeyValue, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "namespace_labels"), stateDataIndex)
			converted, err := s.mapToOmkNamespaceKeyValue(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "namespace_labels")) {
			result.NamespaceLabels = tmp
		}
	}

	return result, nil
}

func NewOmkDetailsToMap(obj *oci_dif.NewOmkDetails) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.ClusterNamespaceProfileVersionId != nil {
		result["cluster_namespace_profile_version_id"] = string(*obj.ClusterNamespaceProfileVersionId)
	}

	namespaceAnnotations := []interface{}{}
	for _, item := range obj.NamespaceAnnotations {
		namespaceAnnotations = append(namespaceAnnotations, OmkNamespaceKeyValueToMap(item))
	}
	result["namespace_annotations"] = namespaceAnnotations

	namespaceLabels := []interface{}{}
	for _, item := range obj.NamespaceLabels {
		namespaceLabels = append(namespaceLabels, OmkNamespaceKeyValueToMap(item))
	}
	result["namespace_labels"] = namespaceLabels

	return result
}

func (s *DifStackResourceCrud) mapToObjectStorageDetail(fieldKeyFormat string) (oci_dif.ObjectStorageDetail, error) {
	result := oci_dif.ObjectStorageDetail{}

	if autoTiering, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "auto_tiering")); ok {
		result.AutoTiering = oci_dif.AutoTieringEnum(autoTiering.(string))
	}

	if externalDataLake, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "external_data_lake")); ok {
		if tmpList := externalDataLake.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "external_data_lake"), 0)
			tmp, err := s.mapToBucketReference(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert external_data_lake, encountered error: %v", err)
			}
			result.ExternalDataLake = &tmp
		}
	}

	if instanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		tmp := instanceId.(string)
		result.InstanceId = &tmp
	}

	if objectVersioning, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "object_versioning")); ok {
		result.ObjectVersioning = oci_dif.ObjectVersioningEnum(objectVersioning.(string))
	}

	if storageTier, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "storage_tier")); ok {
		result.StorageTier = oci_dif.StorageTierEnum(storageTier.(string))
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToObjectStorageUpdateDetail(fieldKeyFormat string) (oci_dif.ObjectStorageUpdateDetail, error) {
	result := oci_dif.ObjectStorageUpdateDetail{}

	if instanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		tmp := instanceId.(string)
		result.InstanceId = &tmp
	}
	// Only changed fields
	if s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "auto_tiering")) {
		if autoTiering, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "auto_tiering")); ok {
			result.AutoTiering = oci_dif.AutoTieringEnum(autoTiering.(string))
		}
	}
	if s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "object_versioning")) {
		if objectVersioning, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "object_versioning")); ok {
			result.ObjectVersioning = oci_dif.ObjectVersioningEnum(objectVersioning.(string))
		}
	}
	return result, nil
}

func ObjectStorageDetailToMap(obj oci_dif.ObjectStorageDetail) map[string]interface{} {
	result := map[string]interface{}{}

	result["auto_tiering"] = string(obj.AutoTiering)

	if obj.ExternalDataLake != nil {
		result["external_data_lake"] = []interface{}{BucketReferenceToMap(obj.ExternalDataLake)}
	}

	if obj.InstanceId != nil {
		result["instance_id"] = string(*obj.InstanceId)
	}

	result["object_versioning"] = string(obj.ObjectVersioning)

	result["storage_tier"] = string(obj.StorageTier)

	return result
}

func (s *DifStackResourceCrud) mapToOkeDetail(fieldKeyFormat string) (oci_dif.OkeDetail, error) {
	result := oci_dif.OkeDetail{}

	if clusterId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "cluster_id")); ok {
		tmp := clusterId.(string)
		result.ClusterId = &tmp
	}

	if instanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		tmp := instanceId.(string)
		result.InstanceId = &tmp
	}

	if namespace, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "namespace_name")); ok {
		tmp := namespace.(string)
		result.NamespaceName = &tmp
	}

	if newOkeDetails, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "new_oke_details")); ok {
		if tmpList := newOkeDetails.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "new_oke_details"), 0)
			tmp, err := s.mapToNewOkeDetails(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert new_oke_details, encountered error: %v", err)
			}
			result.NewOkeDetails = &tmp
		}
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToOkeUpdateDetail(fieldKeyFormat string) (oci_dif.OkeUpdateDetail, error) {
	result := oci_dif.OkeUpdateDetail{}

	if instanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		tmp := instanceId.(string)
		result.InstanceId = &tmp
	}

	if newOkeDetails, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "new_oke_details")); ok {
		if tmpList := newOkeDetails.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "new_oke_details"), 0)
			tmp, err := s.mapToUpdateOkeDetails(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert new_oke_details, encountered error: %v", err)
			}
			result.NewOkeDetails = &tmp
		}
	}

	return result, nil
}

func OkeDetailToMap(obj oci_dif.OkeDetail) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.ClusterId != nil {
		result["cluster_id"] = string(*obj.ClusterId)
	}

	if obj.InstanceId != nil {
		result["instance_id"] = string(*obj.InstanceId)
	}

	if obj.NamespaceName != nil {
		result["namespace_name"] = string(*obj.NamespaceName)
	}

	if obj.NewOkeDetails != nil {
		result["new_oke_details"] = []interface{}{NewOkeDetailsToMap(obj.NewOkeDetails)}
	}

	return result
}

func OkeNodePoolAdditionalDetailsToMap(obj oci_dif.OkeNodePoolAdditionalDetails) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.NodePoolId != nil {
		result["node_pool_id"] = string(*obj.NodePoolId)
	}

	if obj.NodePoolName != nil {
		result["node_pool_name"] = string(*obj.NodePoolName)
	}

	if obj.Type != nil {
		result["type"] = string(*obj.Type)
	}

	return result
}

func (s *DifStackResourceCrud) mapToOkeNodePoolDetails(fieldKeyFormat string) (oci_dif.OkeNodePoolDetails, error) {
	result := oci_dif.OkeNodePoolDetails{}

	if bootVolumeSizeInGBs, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "boot_volume_size_in_gbs")); ok {
		tmp := bootVolumeSizeInGBs.(string)
		tmpInt64, err := strconv.ParseInt(tmp, 10, 64)
		if err != nil {
			return result, fmt.Errorf("unable to convert bootVolumeSizeInGBs string: %s to an int64 and encountered error: %v", tmp, err)
		}
		result.BootVolumeSizeInGBs = &tmpInt64
	}

	if imageId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "image_id")); ok {
		tmp := imageId.(string)
		result.ImageId = &tmp
	}

	if initialVirtualNodeLabels, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "initial_virtual_node_labels")); ok {
		interfaces := initialVirtualNodeLabels.([]interface{})
		tmp := make([]oci_dif.InitialVirtualNodeLabels, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "initial_virtual_node_labels"), stateDataIndex)
			converted, err := s.mapToInitialVirtualNodeLabels(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "initial_virtual_node_labels")) {
			result.InitialVirtualNodeLabels = tmp
		}
	}

	if isVirtualNode, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "is_virtual_node")); ok {
		tmp := isVirtualNode.(bool)
		result.IsVirtualNode = &tmp
	}

	if kubernetesVersion, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "kubernetes_version")); ok {
		tmp := kubernetesVersion.(string)
		result.KubernetesVersion = &tmp
	}

	if maxPodsPerNode, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "max_pods_per_node")); ok {
		tmp := maxPodsPerNode.(int)
		result.MaxPodsPerNode = &tmp
	}

	if memoryInGBs, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "memory_in_gbs")); ok {
		tmp := memoryInGBs.(float64)
		result.MemoryInGBs = &tmp
	}

	if nodeMetadata, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "node_metadata")); ok {
		result.NodeMetadata = tfresource.ObjectMapToStringMap(nodeMetadata.(map[string]interface{}))
	}

	if nodeNsgIds, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "node_nsg_ids")); ok {
		interfaces := nodeNsgIds.([]interface{})
		tmp := make([]string, len(interfaces))
		for i := range interfaces {
			if interfaces[i] != nil {
				tmp[i] = interfaces[i].(string)
			}
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "node_nsg_ids")) {
			result.NodeNsgIds = tmp
		}
	}

	if nodePoolName, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "node_pool_name")); ok {
		tmp := nodePoolName.(string)
		result.NodePoolName = &tmp
	}

	if nodeShape, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "node_shape")); ok {
		tmp := nodeShape.(string)
		result.NodeShape = &tmp
	}

	if ocpus, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "ocpus")); ok {
		tmp := ocpus.(float64)
		result.Ocpus = &tmp
	}

	if placementConfigs, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "placement_configs")); ok {
		interfaces := placementConfigs.([]interface{})
		tmp := make([]oci_dif.OkeNodePoolPlacementConfig, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "placement_configs"), stateDataIndex)
			converted, err := s.mapToOkeNodePoolPlacementConfig(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "placement_configs")) {
			result.PlacementConfigs = tmp
		}
	}

	if podNsgIds, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "pod_nsg_ids")); ok {
		interfaces := podNsgIds.([]interface{})
		tmp := make([]string, len(interfaces))
		for i := range interfaces {
			if interfaces[i] != nil {
				tmp[i] = interfaces[i].(string)
			}
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "pod_nsg_ids")) {
			result.PodNsgIds = tmp
		}
	}

	if podShape, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "pod_shape")); ok {
		tmp := podShape.(string)
		result.PodShape = &tmp
	}

	if podSubnetIds, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "pod_subnet_ids")); ok {
		interfaces := terraformCollectionList(podSubnetIds)
		tmp := make([]string, len(interfaces))
		for i := range interfaces {
			if interfaces[i] != nil {
				tmp[i] = interfaces[i].(string)
			}
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "pod_subnet_ids")) {
			result.PodSubnetIds = tmp
		}
	}

	if size, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "size")); ok {
		tmp := size.(int)
		result.Size = &tmp
	}

	if taints, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "taints")); ok {
		interfaces := taints.([]interface{})
		tmp := make([]oci_dif.Taints, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "taints"), stateDataIndex)
			converted, err := s.mapToTaints(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "taints")) {
			result.Taints = tmp
		}
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToOkeNodePoolUpdateDetails(fieldKeyFormat string) (oci_dif.OkeNodePoolUpdateDetails, error) {
	result := oci_dif.OkeNodePoolUpdateDetails{}

	if bootVolumeSizeInGBs, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "boot_volume_size_in_gbs")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "boot_volume_size_in_gbs")) {
		tmp := bootVolumeSizeInGBs.(string)
		tmpInt64, err := strconv.ParseInt(tmp, 10, 64)
		if err != nil {
			return result, fmt.Errorf("unable to convert bootVolumeSizeInGBs string: %s to an int64 and encountered error: %v", tmp, err)
		}
		result.BootVolumeSizeInGBs = &tmpInt64
	}

	if imageId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "image_id")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "image_id")) {
		tmp := imageId.(string)
		result.ImageId = &tmp
	}

	if initialVirtualNodeLabels, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "initial_virtual_node_labels")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "initial_virtual_node_labels")) {
		interfaces := initialVirtualNodeLabels.([]interface{})
		tmp := make([]oci_dif.InitialVirtualNodeLabels, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "initial_virtual_node_labels"), stateDataIndex)
			converted, err := s.mapToInitialVirtualNodeLabels(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "initial_virtual_node_labels")) {
			result.InitialVirtualNodeLabels = tmp
		}
	}

	if isVirtualNode, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "is_virtual_node")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "is_virtual_node")) {
		tmp := isVirtualNode.(bool)
		result.IsVirtualNode = &tmp
	}

	if kubernetesVersion, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "kubernetes_version")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "kubernetes_version")) {
		tmp := kubernetesVersion.(string)
		result.KubernetesVersion = &tmp
	}

	if maxPodsPerNode, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "max_pods_per_node")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "max_pods_per_node")) {
		tmp := maxPodsPerNode.(int)
		result.MaxPodsPerNode = &tmp
	}

	if memoryInGBs, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "memory_in_gbs")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "memory_in_gbs")) {
		tmp := memoryInGBs.(float64)
		result.MemoryInGBs = &tmp
	}

	if nodeMetadata, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "node_metadata")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "node_metadata")) {
		result.NodeMetadata = tfresource.ObjectMapToStringMap(nodeMetadata.(map[string]interface{}))
	}

	if nodeNsgIds, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "node_nsg_ids")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "node_nsg_ids")) {
		interfaces := nodeNsgIds.([]interface{})
		tmp := make([]string, len(interfaces))
		for i := range interfaces {
			if interfaces[i] != nil {
				tmp[i] = interfaces[i].(string)
			}
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "node_nsg_ids")) {
			result.NodeNsgIds = tmp
		}
	}

	if nodePoolName, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "node_pool_name")); ok {
		tmp := nodePoolName.(string)
		result.NodePoolName = &tmp
	}

	if nodeShape, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "node_shape")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "node_shape")) {
		tmp := nodeShape.(string)
		result.NodeShape = &tmp
	}

	if ocpus, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "ocpus")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "ocpus")) {
		tmp := ocpus.(float64)
		result.Ocpus = &tmp
	}

	if placementConfigs, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "placement_configs")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "placement_configs")) {
		interfaces := placementConfigs.([]interface{})
		tmp := make([]oci_dif.OkeNodePoolPlacementConfig, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "placement_configs"), stateDataIndex)
			converted, err := s.mapToOkeNodePoolPlacementConfig(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "placement_configs")) {
			result.PlacementConfigs = tmp
		}
	}

	if podNsgIds, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "pod_nsg_ids")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "pod_nsg_ids")) {
		interfaces := podNsgIds.([]interface{})
		tmp := make([]string, len(interfaces))
		for i := range interfaces {
			if interfaces[i] != nil {
				tmp[i] = interfaces[i].(string)
			}
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "pod_nsg_ids")) {
			result.PodNsgIds = tmp
		}
	}

	if podShape, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "pod_shape")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "pod_shape")) {
		tmp := podShape.(string)
		result.PodShape = &tmp
	}

	if podSubnetIds, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "pod_subnet_ids")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "pod_subnet_ids")) {
		interfaces := terraformCollectionList(podSubnetIds)
		tmp := make([]string, len(interfaces))
		for i := range interfaces {
			if interfaces[i] != nil {
				tmp[i] = interfaces[i].(string)
			}
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "pod_subnet_ids")) {
			result.PodSubnetIds = tmp
		}
	}

	if size, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "size")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "size")) {
		tmp := size.(int)
		result.Size = &tmp
	}

	if taints, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "taints")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "taints")) {
		interfaces := taints.([]interface{})
		tmp := make([]oci_dif.Taints, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "taints"), stateDataIndex)
			converted, err := s.mapToTaints(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "taints")) {
			result.Taints = tmp
		}
	}

	return result, nil
}

func OkeNodePoolDetailsToMap(obj oci_dif.OkeNodePoolDetails) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.BootVolumeSizeInGBs != nil {
		result["boot_volume_size_in_gbs"] = strconv.FormatInt(*obj.BootVolumeSizeInGBs, 10)
	}

	if obj.ImageId != nil {
		result["image_id"] = string(*obj.ImageId)
	}

	initialVirtualNodeLabels := []interface{}{}
	for _, item := range obj.InitialVirtualNodeLabels {
		initialVirtualNodeLabels = append(initialVirtualNodeLabels, InitialVirtualNodeLabelsToMap(item))
	}
	result["initial_virtual_node_labels"] = initialVirtualNodeLabels

	if obj.IsVirtualNode != nil {
		result["is_virtual_node"] = bool(*obj.IsVirtualNode)
	}

	if obj.KubernetesVersion != nil {
		result["kubernetes_version"] = string(*obj.KubernetesVersion)
	}

	if obj.MaxPodsPerNode != nil {
		result["max_pods_per_node"] = int(*obj.MaxPodsPerNode)
	}

	if obj.MemoryInGBs != nil {
		result["memory_in_gbs"] = float64(*obj.MemoryInGBs)
	}

	result["node_metadata"] = obj.NodeMetadata

	result["node_nsg_ids"] = obj.NodeNsgIds

	if obj.NodePoolName != nil {
		result["node_pool_name"] = string(*obj.NodePoolName)
	}

	if obj.NodeShape != nil {
		result["node_shape"] = string(*obj.NodeShape)
	}

	if obj.Ocpus != nil {
		result["ocpus"] = float64(*obj.Ocpus)
	}

	placementConfigs := []interface{}{}
	for _, item := range obj.PlacementConfigs {
		placementConfigs = append(placementConfigs, OkeNodePoolPlacementConfigToMap(item))
	}
	result["placement_configs"] = placementConfigs

	result["pod_nsg_ids"] = obj.PodNsgIds

	if obj.PodShape != nil {
		result["pod_shape"] = string(*obj.PodShape)
	}

	result["pod_subnet_ids"] = obj.PodSubnetIds

	if obj.Size != nil {
		result["size"] = int(*obj.Size)
	}

	taints := []interface{}{}
	for _, item := range obj.Taints {
		taints = append(taints, TaintsToMap(item))
	}
	result["taints"] = taints

	return result
}

func (s *DifStackResourceCrud) mapToOkeNodePoolPlacementConfig(fieldKeyFormat string) (oci_dif.OkeNodePoolPlacementConfig, error) {
	result := oci_dif.OkeNodePoolPlacementConfig{}

	if availabilityDomain, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "availability_domain")); ok {
		tmp := availabilityDomain.(string)
		result.AvailabilityDomain = &tmp
	}

	if faultDomains, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "fault_domains")); ok {
		interfaces := faultDomains.([]interface{})
		tmp := make([]string, len(interfaces))
		for i := range interfaces {
			if interfaces[i] != nil {
				tmp[i] = interfaces[i].(string)
			}
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "fault_domains")) {
			result.FaultDomains = tmp
		}
	}

	if subnetId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "subnet_id")); ok {
		tmp := subnetId.(string)
		result.SubnetId = &tmp
	}

	return result, nil
}

func OkeNodePoolPlacementConfigToMap(obj oci_dif.OkeNodePoolPlacementConfig) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.AvailabilityDomain != nil {
		result["availability_domain"] = string(*obj.AvailabilityDomain)
	}

	result["fault_domains"] = obj.FaultDomains

	if obj.SubnetId != nil {
		result["subnet_id"] = string(*obj.SubnetId)
	}

	return result
}

func (s *DifStackResourceCrud) mapToOmkDetail(fieldKeyFormat string) (oci_dif.OmkDetail, error) {
	result := oci_dif.OmkDetail{}

	if clusterId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "cluster_id")); ok {
		tmp := clusterId.(string)
		result.ClusterId = &tmp
	}

	if clusterNamespaceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "cluster_namespace_id")); ok {
		tmp := clusterNamespaceId.(string)
		result.ClusterNamespaceId = &tmp
	}

	if instanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		tmp := instanceId.(string)
		result.InstanceId = &tmp
	}

	if namespace, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "namespace_name")); ok {
		tmp := namespace.(string)
		result.NamespaceName = &tmp
	}

	if newOmkDetails, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "new_omk_details")); ok {
		if tmpList := newOmkDetails.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "new_omk_details"), 0)
			tmp, err := s.mapToNewOmkDetails(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert new_omk_details, encountered error: %v", err)
			}
			result.NewOmkDetails = &tmp
		}
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToOmkUpdateDetail(fieldKeyFormat string) (oci_dif.OmkUpdateDetail, error) {
	result := oci_dif.OmkUpdateDetail{}

	if instanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		tmp := instanceId.(string)
		result.InstanceId = &tmp
	}

	if newOmkDetails, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "new_omk_details")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "new_omk_details")) {
		if tmpList := newOmkDetails.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "new_omk_details"), 0)
			tmp, err := s.mapToOmkUpdateNewDetails(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert new_omk_details, encountered error: %v", err)
			}
			result.NewOmkDetails = &tmp
		}
	}

	return result, nil
}

func OmkDetailToMap(obj oci_dif.OmkDetail) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.ClusterId != nil {
		result["cluster_id"] = string(*obj.ClusterId)
	}

	if obj.ClusterNamespaceId != nil {
		result["cluster_namespace_id"] = string(*obj.ClusterNamespaceId)
	}

	if obj.InstanceId != nil {
		result["instance_id"] = string(*obj.InstanceId)
	}

	if obj.NamespaceName != nil {
		result["namespace_name"] = string(*obj.NamespaceName)
	}

	if obj.NewOmkDetails != nil {
		result["new_omk_details"] = []interface{}{NewOmkDetailsToMap(obj.NewOmkDetails)}
	}

	return result
}

func (s *DifStackResourceCrud) mapToOmkNamespaceKeyValue(fieldKeyFormat string) (oci_dif.OmkNamespaceKeyValue, error) {
	result := oci_dif.OmkNamespaceKeyValue{}

	if key, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "key")); ok {
		tmp := key.(string)
		result.Key = &tmp
	}

	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "value")); ok {
		tmp := value.(string)
		result.Value = &tmp
	}

	return result, nil
}

func OmkNamespaceKeyValueToMap(obj oci_dif.OmkNamespaceKeyValue) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.Key != nil {
		result["key"] = string(*obj.Key)
	}

	if obj.Value != nil {
		result["value"] = string(*obj.Value)
	}

	return result
}

func (s *DifStackResourceCrud) mapToOpenSearchDashboardNode(fieldKeyFormat string) (oci_dif.OpenSearchDashboardNode, error) {
	result := oci_dif.OpenSearchDashboardNode{}

	if opendashboardNodeCount, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "opendashboard_node_count")); ok {
		tmp := opendashboardNodeCount.(int)
		result.OpendashboardNodeCount = &tmp
	}

	if opendashboardNodeHostMemoryGB, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "opendashboard_node_host_memory_gb")); ok {
		tmp := opendashboardNodeHostMemoryGB.(int)
		result.OpendashboardNodeHostMemoryGB = &tmp
	}

	if opendashboardNodeHostOcpuCount, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "opendashboard_node_host_ocpu_count")); ok {
		tmp := opendashboardNodeHostOcpuCount.(int)
		result.OpendashboardNodeHostOcpuCount = &tmp
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToOpenSearchUpdateDashboardNode(fieldKeyFormat string) (oci_dif.OpenSearchUpdateDashboardNode, error) {
	result := oci_dif.OpenSearchUpdateDashboardNode{}

	if opendashboardNodeCount, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "opendashboard_node_count")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "opendashboard_node_count")) {
		tmp := opendashboardNodeCount.(int)
		result.OpendashboardNodeCount = &tmp
	}

	if opendashboardNodeHostMemoryGB, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "opendashboard_node_host_memory_gb")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "opendashboard_node_host_memory_gb")) {
		tmp := opendashboardNodeHostMemoryGB.(int)
		result.OpendashboardNodeHostMemoryGB = &tmp
	}

	if opendashboardNodeHostOcpuCount, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "opendashboard_node_host_ocpu_count")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "opendashboard_node_host_ocpu_count")) {
		tmp := opendashboardNodeHostOcpuCount.(int)
		result.OpendashboardNodeHostOcpuCount = &tmp
	}

	return result, nil
}

func OpenSearchDashboardNodeToMap(obj *oci_dif.OpenSearchDashboardNode) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.OpendashboardNodeCount != nil {
		result["opendashboard_node_count"] = int(*obj.OpendashboardNodeCount)
	}

	if obj.OpendashboardNodeHostMemoryGB != nil {
		result["opendashboard_node_host_memory_gb"] = int(*obj.OpendashboardNodeHostMemoryGB)
	}

	if obj.OpendashboardNodeHostOcpuCount != nil {
		result["opendashboard_node_host_ocpu_count"] = int(*obj.OpendashboardNodeHostOcpuCount)
	}

	return result
}

func (s *DifStackResourceCrud) mapToOpenSearchDataNode(fieldKeyFormat string) (oci_dif.OpenSearchDataNode, error) {
	result := oci_dif.OpenSearchDataNode{}

	if dataNodeCount, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "data_node_count")); ok {
		tmp := dataNodeCount.(int)
		result.DataNodeCount = &tmp
	}

	if dataNodeHostMemoryGB, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "data_node_host_memory_gb")); ok {
		tmp := dataNodeHostMemoryGB.(int)
		result.DataNodeHostMemoryGB = &tmp
	}

	if dataNodeHostOcpuCount, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "data_node_host_ocpu_count")); ok {
		tmp := dataNodeHostOcpuCount.(int)
		result.DataNodeHostOcpuCount = &tmp
	}

	if dataNodeStorageGB, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "data_node_storage_gb")); ok {
		tmp := dataNodeStorageGB.(int)
		result.DataNodeStorageGB = &tmp
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToOpenSearchUpdateDataNode(fieldKeyFormat string) (oci_dif.OpenSearchUpdateDataNode, error) {
	result := oci_dif.OpenSearchUpdateDataNode{}

	if dataNodeCount, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "data_node_count")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "data_node_count")) {
		tmp := dataNodeCount.(int)
		result.DataNodeCount = &tmp
	}

	if dataNodeHostMemoryGB, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "data_node_host_memory_gb")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "data_node_host_memory_gb")) {
		tmp := dataNodeHostMemoryGB.(int)
		result.DataNodeHostMemoryGB = &tmp
	}

	if dataNodeHostOcpuCount, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "data_node_host_ocpu_count")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "data_node_host_ocpu_count")) {
		tmp := dataNodeHostOcpuCount.(int)
		result.DataNodeHostOcpuCount = &tmp
	}

	if dataNodeStorageGB, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "data_node_storage_gb")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "data_node_storage_gb")) {
		tmp := dataNodeStorageGB.(int)
		result.DataNodeStorageGB = &tmp
	}

	return result, nil
}

func OpenSearchDataNodeToMap(obj *oci_dif.OpenSearchDataNode) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.DataNodeCount != nil {
		result["data_node_count"] = int(*obj.DataNodeCount)
	}

	if obj.DataNodeHostMemoryGB != nil {
		result["data_node_host_memory_gb"] = int(*obj.DataNodeHostMemoryGB)
	}

	if obj.DataNodeHostOcpuCount != nil {
		result["data_node_host_ocpu_count"] = int(*obj.DataNodeHostOcpuCount)
	}

	if obj.DataNodeStorageGB != nil {
		result["data_node_storage_gb"] = int(*obj.DataNodeStorageGB)
	}

	return result
}

func (s *DifStackResourceCrud) mapToOpenSearchDetail(fieldKeyFormat string) (oci_dif.OpenSearchDetail, error) {
	result := oci_dif.OpenSearchDetail{}

	if dashboardNode, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "dashboard_node")); ok {
		if tmpList := dashboardNode.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "dashboard_node"), 0)
			tmp, err := s.mapToOpenSearchDashboardNode(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert dashboard_node, encountered error: %v", err)
			}
			result.DashboardNode = &tmp
		}
	}

	if dataNode, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "data_node")); ok {
		if tmpList := dataNode.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "data_node"), 0)
			tmp, err := s.mapToOpenSearchDataNode(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert data_node, encountered error: %v", err)
			}
			result.DataNode = &tmp
		}
	}

	if instanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		tmp := instanceId.(string)
		result.InstanceId = &tmp
	}

	if masterNode, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "master_node")); ok {
		if tmpList := masterNode.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "master_node"), 0)
			tmp, err := s.mapToOpenSearchMasterNode(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert master_node, encountered error: %v", err)
			}
			result.MasterNode = &tmp
		}
	}

	if masterSecretId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "master_secret_id")); ok {
		tmp := masterSecretId.(string)
		result.MasterSecretId = &tmp
	}

	if subnetId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "subnet_id")); ok {
		tmp := subnetId.(string)
		result.SubnetId = &tmp
	}

	if version, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "version")); ok {
		tmp := version.(string)
		result.Version = &tmp
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToOpenSearchUpdateDetail(fieldKeyFormat string) (oci_dif.OpenSearchUpdateDetail, error) {
	result := oci_dif.OpenSearchUpdateDetail{}

	if dashboardNode, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "dashboard_node")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "dashboard_node")) {
		if tmpList := dashboardNode.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "dashboard_node"), 0)
			tmp, err := s.mapToOpenSearchUpdateDashboardNode(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert dashboard_node, encountered error: %v", err)
			}
			result.DashboardNode = &tmp
		}
	}

	if dataNode, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "data_node")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "data_node")) {
		if tmpList := dataNode.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "data_node"), 0)
			tmp, err := s.mapToOpenSearchUpdateDataNode(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert data_node, encountered error: %v", err)
			}
			result.DataNode = &tmp
		}
	}

	if instanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		tmp := instanceId.(string)
		result.InstanceId = &tmp
	}

	if masterNode, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "master_node")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "master_node")) {
		if tmpList := masterNode.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "master_node"), 0)
			tmp, err := s.mapToOpenSearchUpdateMasterNode(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert master_node, encountered error: %v", err)
			}
			result.MasterNode = &tmp
		}
	}

	if masterSecretId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "master_secret_id")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "master_secret_id")) {
		tmp := masterSecretId.(string)
		result.MasterSecretId = &tmp
	}

	if version, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "version")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "version")) {
		tmp := version.(string)
		result.Version = &tmp
	}

	return result, nil
}

func OpenSearchDetailToMap(obj oci_dif.OpenSearchDetail) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.DashboardNode != nil {
		result["dashboard_node"] = []interface{}{OpenSearchDashboardNodeToMap(obj.DashboardNode)}
	}

	if obj.DataNode != nil {
		result["data_node"] = []interface{}{OpenSearchDataNodeToMap(obj.DataNode)}
	}

	if obj.InstanceId != nil {
		result["instance_id"] = string(*obj.InstanceId)
	}

	if obj.MasterNode != nil {
		result["master_node"] = []interface{}{OpenSearchMasterNodeToMap(obj.MasterNode)}
	}

	if obj.MasterSecretId != nil {
		result["master_secret_id"] = string(*obj.MasterSecretId)
	}

	if obj.SubnetId != nil {
		result["subnet_id"] = string(*obj.SubnetId)
	}

	if obj.Version != nil {
		result["version"] = string(*obj.Version)
	}

	return result
}

func (s *DifStackResourceCrud) mapToOpenSearchMasterNode(fieldKeyFormat string) (oci_dif.OpenSearchMasterNode, error) {
	result := oci_dif.OpenSearchMasterNode{}

	if masterNodeCount, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "master_node_count")); ok {
		tmp := masterNodeCount.(int)
		result.MasterNodeCount = &tmp
	}

	if masterNodeHostMemoryGB, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "master_node_host_memory_gb")); ok {
		tmp := masterNodeHostMemoryGB.(int)
		result.MasterNodeHostMemoryGB = &tmp
	}

	if masterNodeHostOcpuCount, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "master_node_host_ocpu_count")); ok {
		tmp := masterNodeHostOcpuCount.(int)
		result.MasterNodeHostOcpuCount = &tmp
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToOpenSearchUpdateMasterNode(fieldKeyFormat string) (oci_dif.OpenSearchUpdateMasterNode, error) {
	result := oci_dif.OpenSearchUpdateMasterNode{}

	if masterNodeCount, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "master_node_count")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "master_node_count")) {
		tmp := masterNodeCount.(int)
		result.MasterNodeCount = &tmp
	}

	if masterNodeHostMemoryGB, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "master_node_host_memory_gb")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "master_node_host_memory_gb")) {
		tmp := masterNodeHostMemoryGB.(int)
		result.MasterNodeHostMemoryGB = &tmp
	}

	if masterNodeHostOcpuCount, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "master_node_host_ocpu_count")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "master_node_host_ocpu_count")) {
		tmp := masterNodeHostOcpuCount.(int)
		result.MasterNodeHostOcpuCount = &tmp
	}

	return result, nil
}

func OpenSearchMasterNodeToMap(obj *oci_dif.OpenSearchMasterNode) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.MasterNodeCount != nil {
		result["master_node_count"] = int(*obj.MasterNodeCount)
	}

	if obj.MasterNodeHostMemoryGB != nil {
		result["master_node_host_memory_gb"] = int(*obj.MasterNodeHostMemoryGB)
	}

	if obj.MasterNodeHostOcpuCount != nil {
		result["master_node_host_ocpu_count"] = int(*obj.MasterNodeHostOcpuCount)
	}

	return result
}

func (s *DifStackResourceCrud) mapToPostgreSqlCredentials(fieldKeyFormat string) (oci_dif.PostgreSqlCredentials, error) {
	result := oci_dif.PostgreSqlCredentials{}

	if secretId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "secret_id")); ok {
		tmp := secretId.(string)
		result.SecretId = &tmp
	}

	if secretVersion, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "secret_version")); ok {
		tmp := secretVersion.(string)
		result.SecretVersion = &tmp
	}

	if username, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "username")); ok {
		tmp := username.(string)
		result.Username = &tmp
	}

	return result, nil
}

func PostgreSqlCredentialsToMap(obj *oci_dif.PostgreSqlCredentials) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.SecretId != nil {
		result["secret_id"] = string(*obj.SecretId)
	}

	if obj.SecretVersion != nil {
		result["secret_version"] = string(*obj.SecretVersion)
	}

	if obj.Username != nil {
		result["username"] = string(*obj.Username)
	}

	return result
}

func (s *DifStackResourceCrud) mapToPostgreSqlDbSystemDetail(fieldKeyFormat string) (oci_dif.PostgreSqlDbSystemDetail, error) {
	result := oci_dif.PostgreSqlDbSystemDetail{}

	if configId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "config_id")); ok {
		tmp := configId.(string)
		result.ConfigId = &tmp
	}

	if credentials, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "credentials")); ok {
		if tmpList := credentials.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "credentials"), 0)
			tmp, err := s.mapToPostgreSqlCredentials(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert credentials, encountered error: %v", err)
			}
			result.Credentials = &tmp
		}
	}

	if dbVersion, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "db_version")); ok {
		tmp := dbVersion.(string)
		result.DbVersion = &tmp
	}

	if instanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		tmp := instanceId.(string)
		result.InstanceId = &tmp
	}

	if instanceMemorySizeInGBs, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_memory_size_in_gbs")); ok {
		tmp := instanceMemorySizeInGBs.(int)
		result.InstanceMemorySizeInGBs = &tmp
	}

	if instanceOcpuCount, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_ocpu_count")); ok {
		tmp := instanceOcpuCount.(int)
		result.InstanceOcpuCount = &tmp
	}

	if iops, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "iops")); ok {
		tmp := iops.(string)
		tmpInt64, err := strconv.ParseInt(tmp, 10, 64)
		if err != nil {
			return result, fmt.Errorf("unable to convert iops string: %s to an int64 and encountered error: %v", tmp, err)
		}
		result.Iops = &tmpInt64
	}

	if networkDetails, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "network_details")); ok {
		if tmpList := networkDetails.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "network_details"), 0)
			tmp, err := s.mapToPostgreSqlNetworkDetails(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert network_details, encountered error: %v", err)
			}
			result.NetworkDetails = &tmp
		}
	}

	if nodeCount, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "node_count")); ok {
		tmp := nodeCount.(int)
		result.NodeCount = &tmp
	}

	if nodeDetails, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "node_details")); ok {
		interfaces := nodeDetails.([]interface{})
		tmp := make([]oci_dif.PostgreSqlNodeDetail, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "node_details"), stateDataIndex)
			converted, err := s.mapToPostgreSqlNodeDetail(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "node_details")) {
			result.NodeDetails = tmp
		}
	}

	if shape, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "shape")); ok {
		tmp := shape.(string)
		result.Shape = &tmp
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToPostgreSqlDbSystemUpdateDetail(fieldKeyFormat string) (oci_dif.PostgreSqlDbSystemUpdateDetail, error) {
	result := oci_dif.PostgreSqlDbSystemUpdateDetail{}

	if instanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		tmp := instanceId.(string)
		result.InstanceId = &tmp
	}

	if instanceMemorySizeInGBs, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_memory_size_in_gbs")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "instance_memory_size_in_gbs")) {
		tmp := instanceMemorySizeInGBs.(int)
		result.InstanceMemorySizeInGBs = &tmp
	}

	if instanceOcpuCount, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_ocpu_count")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "instance_ocpu_count")) {
		tmp := instanceOcpuCount.(int)
		result.InstanceOcpuCount = &tmp
	}

	if iops, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "iops")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "iops")) {
		tmp := iops.(string)
		tmpInt64, err := strconv.ParseInt(tmp, 10, 64)
		if err != nil {
			return result, fmt.Errorf("unable to convert iops string: %s to an int64 and encountered error: %v", tmp, err)
		}
		result.Iops = &tmpInt64
	}

	if networkDetails, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "network_details")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "network_details")) {
		if tmpList := networkDetails.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "network_details"), 0)
			tmp, err := s.mapToPostgreSqlNetworkUpdateDetails(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert network_details, encountered error: %v", err)
			}
			result.NetworkDetails = &tmp
		}
	}

	if shape, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "shape")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "shape")) {
		tmp := shape.(string)
		result.Shape = &tmp
	}

	return result, nil
}

func PostgreSqlDbSystemDetailToMap(obj oci_dif.PostgreSqlDbSystemDetail) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.ConfigId != nil {
		result["config_id"] = string(*obj.ConfigId)
	}

	if obj.Credentials != nil {
		result["credentials"] = []interface{}{PostgreSqlCredentialsToMap(obj.Credentials)}
	}

	if obj.DbVersion != nil {
		result["db_version"] = string(*obj.DbVersion)
	}

	if obj.InstanceId != nil {
		result["instance_id"] = string(*obj.InstanceId)
	}

	if obj.InstanceMemorySizeInGBs != nil {
		result["instance_memory_size_in_gbs"] = int(*obj.InstanceMemorySizeInGBs)
	}

	if obj.InstanceOcpuCount != nil {
		result["instance_ocpu_count"] = int(*obj.InstanceOcpuCount)
	}

	if obj.Iops != nil {
		result["iops"] = strconv.FormatInt(*obj.Iops, 10)
	}

	if obj.NetworkDetails != nil {
		result["network_details"] = []interface{}{PostgreSqlNetworkDetailsToMap(obj.NetworkDetails, false)}
	}

	if obj.NodeCount != nil {
		result["node_count"] = int(*obj.NodeCount)
	}

	nodeDetails := []interface{}{}
	for _, item := range obj.NodeDetails {
		nodeDetails = append(nodeDetails, PostgreSqlNodeDetailToMap(item))
	}
	result["node_details"] = nodeDetails

	if obj.Shape != nil {
		result["shape"] = string(*obj.Shape)
	}

	return result
}

func (s *DifStackResourceCrud) mapToPostgreSqlNetworkDetails(fieldKeyFormat string) (oci_dif.PostgreSqlNetworkDetails, error) {
	result := oci_dif.PostgreSqlNetworkDetails{}

	if isReaderEndpointEnabled, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "is_reader_endpoint_enabled")); ok {
		tmp := isReaderEndpointEnabled.(bool)
		result.IsReaderEndpointEnabled = &tmp
	}

	if nsgIds, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "nsg_ids")); ok {
		set := nsgIds.(*schema.Set)
		interfaces := set.List()
		tmp := make([]string, len(interfaces))
		for i := range interfaces {
			if interfaces[i] != nil {
				tmp[i] = interfaces[i].(string)
			}
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "nsg_ids")) {
			result.NsgIds = tmp
		}
	}

	if primaryDbEndpointPrivateIp, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "primary_db_endpoint_private_ip")); ok {
		tmp := primaryDbEndpointPrivateIp.(string)
		result.PrimaryDbEndpointPrivateIp = &tmp
	}

	if subnetId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "subnet_id")); ok {
		tmp := subnetId.(string)
		result.SubnetId = &tmp
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToPostgreSqlNetworkUpdateDetails(fieldKeyFormat string) (oci_dif.PostgreSqlNetworkUpdateDetails, error) {
	result := oci_dif.PostgreSqlNetworkUpdateDetails{}

	if isReaderEndpointEnabled, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "is_reader_endpoint_enabled")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "is_reader_endpoint_enabled")) {
		tmp := isReaderEndpointEnabled.(bool)
		result.IsReaderEndpointEnabled = &tmp
	}

	if nsgIds, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "nsg_ids")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "nsg_ids")) {
		set := nsgIds.(*schema.Set)
		interfaces := set.List()
		tmp := make([]string, len(interfaces))
		for i := range interfaces {
			if interfaces[i] != nil {
				tmp[i] = interfaces[i].(string)
			}
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "nsg_ids")) {
			result.NsgIds = tmp
		}
	}
	return result, nil
}

func PostgreSqlNetworkDetailsToMap(obj *oci_dif.PostgreSqlNetworkDetails, datasource bool) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.IsReaderEndpointEnabled != nil {
		result["is_reader_endpoint_enabled"] = bool(*obj.IsReaderEndpointEnabled)
	}

	nsgIds := []interface{}{}
	for _, item := range obj.NsgIds {
		nsgIds = append(nsgIds, item)
	}
	if datasource {
		result["nsg_ids"] = nsgIds
	} else {
		result["nsg_ids"] = schema.NewSet(tfresource.LiteralTypeHashCodeForSets, nsgIds)
	}

	if obj.PrimaryDbEndpointPrivateIp != nil {
		result["primary_db_endpoint_private_ip"] = string(*obj.PrimaryDbEndpointPrivateIp)
	}

	if obj.SubnetId != nil {
		result["subnet_id"] = string(*obj.SubnetId)
	}

	return result
}

func (s *DifStackResourceCrud) mapToPostgreSqlNodeDetail(fieldKeyFormat string) (oci_dif.PostgreSqlNodeDetail, error) {
	result := oci_dif.PostgreSqlNodeDetail{}

	if displayName, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "display_name")); ok {
		tmp := displayName.(string)
		result.DisplayName = &tmp
	}

	if privateIp, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "private_ip")); ok {
		tmp := privateIp.(string)
		result.PrivateIp = &tmp
	}

	return result, nil
}

func PostgreSqlNodeDetailToMap(obj oci_dif.PostgreSqlNodeDetail) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.DisplayName != nil {
		result["display_name"] = string(*obj.DisplayName)
	}

	if obj.PrivateIp != nil {
		result["private_ip"] = string(*obj.PrivateIp)
	}

	return result
}

func ServiceDetailResponseToMap(obj oci_dif.ServiceDetailResponse) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.AdditionalDetails != nil {
		result["additional_details"] = []interface{}{AdditionalDetailsToMap(obj.AdditionalDetails)}
	}

	if obj.CurrentArtifactPath != nil {
		result["current_artifact_path"] = string(*obj.CurrentArtifactPath)
	}

	if obj.DisplayName != nil {
		result["display_name"] = string(*obj.DisplayName)
	}

	if obj.InstanceId != nil {
		result["instance_id"] = string(*obj.InstanceId)
	}

	if obj.ServiceId != nil {
		result["service_id"] = string(*obj.ServiceId)
	}

	if obj.ServiceType != nil {
		result["service_type"] = string(*obj.ServiceType)
	}

	if obj.ServiceUrl != nil {
		result["service_url"] = string(*obj.ServiceUrl)
	}

	if obj.Status != nil {
		result["status"] = string(*obj.Status)
	}

	return result
}

func (s *DifStackResourceCrud) mapToShapeConfig(fieldKeyFormat string) (oci_dif.ShapeConfig, error) {
	result := oci_dif.ShapeConfig{}

	if memoryInGBs, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "memory_in_gbs")); ok {
		tmp := memoryInGBs.(int)
		result.MemoryInGBs = &tmp
	}

	if ocpus, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "ocpus")); ok {
		tmp := ocpus.(int)
		result.Ocpus = &tmp
	}

	return result, nil
}

func ShapeConfigToMap(obj *oci_dif.ShapeConfig) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.MemoryInGBs != nil {
		result["memory_in_gbs"] = int(*obj.MemoryInGBs)
	}

	if obj.Ocpus != nil {
		result["ocpus"] = int(*obj.Ocpus)
	}

	return result
}

func StackSummaryToMap(obj oci_dif.StackSummary) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.CompartmentId != nil {
		result["compartment_id"] = string(*obj.CompartmentId)
	}

	if obj.DefinedTags != nil {
		result["defined_tags"] = tfresource.DefinedTagsToMap(obj.DefinedTags)
	}

	if obj.DisplayName != nil {
		result["display_name"] = string(*obj.DisplayName)
	}

	result["freeform_tags"] = obj.FreeformTags

	if obj.Id != nil {
		result["id"] = string(*obj.Id)
	}

	if obj.LifecycleDetails != nil {
		result["lifecycle_details"] = string(*obj.LifecycleDetails)
	}

	result["state"] = string(obj.LifecycleState)

	if obj.SystemTags != nil {
		result["system_tags"] = tfresource.SystemTagsToMap(obj.SystemTags)
	}

	if obj.TimeCreated != nil {
		result["time_created"] = obj.TimeCreated.String()
	}

	if obj.TimeUpdated != nil {
		result["time_updated"] = obj.TimeUpdated.String()
	}

	return result
}

func (s *DifStackResourceCrud) mapToTaints(fieldKeyFormat string) (oci_dif.Taints, error) {
	result := oci_dif.Taints{}

	if effect, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "effect")); ok {
		tmp := effect.(string)
		result.Effect = &tmp
	}

	if key, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "key")); ok {
		tmp := key.(string)
		result.Key = &tmp
	}

	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "value")); ok {
		tmp := value.(string)
		result.Value = &tmp
	}

	return result, nil
}

func TaintsToMap(obj oci_dif.Taints) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.Effect != nil {
		result["effect"] = string(*obj.Effect)
	}

	if obj.Key != nil {
		result["key"] = string(*obj.Key)
	}

	if obj.Value != nil {
		result["value"] = string(*obj.Value)
	}

	return result
}

func (s *DifStackResourceCrud) updateCompartment(ctx context.Context, compartment interface{}) error {
	changeCompartmentRequest := oci_dif.ChangeStackCompartmentRequest{}

	compartmentTmp := compartment.(string)
	changeCompartmentRequest.CompartmentId = &compartmentTmp

	idTmp := s.D.Id()
	changeCompartmentRequest.StackId = &idTmp

	changeCompartmentRequest.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "dif")

	response, err := s.Client.ChangeStackCompartment(ctx, changeCompartmentRequest)
	if err != nil {
		log.Printf("[ERROR] ChangeStackCompartment failed: stackId=%s error=%v", idTmp, err)
		return err
	}
	var _chgWr, _chgOpc string
	if response.OpcWorkRequestId != nil {
		_chgWr = *response.OpcWorkRequestId
	}
	if response.OpcRequestId != nil {
		_chgOpc = *response.OpcRequestId
	}
	log.Printf("[INFO] ChangeStackCompartment initiated: stackId=%s workRequestId=%s opcRequestId=%s", idTmp, _chgWr, _chgOpc)

	workId := response.OpcWorkRequestId
	return s.getStackFromWorkRequest(ctx, workId, tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "dif"), "dataintelligenceentity", oci_dif.ActionTypeUpdated, s.D.Timeout(schema.TimeoutUpdate))
}

func (s *DifStackResourceCrud) mapToAdbArtifactsDetail(fieldKeyFormat string) (oci_dif.AdbArtifactsDetail, error) {
	result := oci_dif.AdbArtifactsDetail{}

	if instanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		tmp := instanceId.(string)
		result.InstanceId = &tmp
	}

	if objectStoragePath, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "artifact_object_storage_path")); ok {
		tmp := objectStoragePath.(string)
		result.ArtifactObjectStoragePath = &tmp
	}
	if dbCredentials, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "db_credentials")); ok {
		interfaces := dbCredentials.([]interface{})
		tmp := make([]oci_dif.DbCredentialsDetail, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "db_credentials"), stateDataIndex)
			converted, err := s.mapToDbCredentialsDetail(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "db_credentials")) {
			result.DbCredentials = tmp
		}
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToComponentValueOverridesDetail(fieldKeyFormat string) (oci_dif.ComponentValueOverride, error) {
	result := oci_dif.ComponentValueOverride{}
	if compName, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "component_name")); ok {
		tmp := compName.(string)
		result.ComponentName = &tmp
	}
	if valOverrides, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "value_overrides")); ok {
		v := map[string]string{}
		for k, val := range valOverrides.(map[string]interface{}) {
			if val != nil {
				v[k] = val.(string)
			}
		}
		result.ValueOverrides = v
	}
	return result, nil
}

func (s *DifStackResourceCrud) mapToDataflowArtifactsDetail(fieldKeyFormat string) (oci_dif.DataflowArtifactsDetail, error) {
	result := oci_dif.DataflowArtifactsDetail{}

	if instanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		tmp := instanceId.(string)
		result.InstanceId = &tmp
	}

	if execute, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "execute")); ok {
		tmp := execute.(string)
		result.Execute = &tmp
	}

	if archiveUri, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "archive_uri")); ok {
		tmp := archiveUri.(string)
		result.ArchiveUri = &tmp
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToDbCredentialsDetail(fieldKeyFormat string) (oci_dif.DbCredentialsDetail, error) {
	result := oci_dif.DbCredentialsDetail{}

	if userName, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "user_name")); ok {
		tmp := userName.(string)
		result.UserName = &tmp
	}

	if secretId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "secret_id")); ok {
		tmp := secretId.(string)
		result.SecretId = &tmp
	}

	if userType, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "user_type")); ok {
		tmp := userType.(string)
		result.UserType = &tmp
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToGgcsArtifactsDetail(fieldKeyFormat string) (oci_dif.GgcsArtifactsDetail, error) {
	result := oci_dif.GgcsArtifactsDetail{}

	if instanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		tmp := instanceId.(string)
		result.InstanceId = &tmp
	}

	if objectStoragePath, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "artifact_object_storage_path")); ok {
		tmp := objectStoragePath.(string)
		result.ArtifactObjectStoragePath = &tmp
	}
	if ggcsUsers, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "users")); ok {
		interfaces := ggcsUsers.([]interface{})
		tmp := make([]oci_dif.GgcsUserDetail, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "users"), stateDataIndex)
			converted, err := s.mapToGgcsUserDetail(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "users")) {
			result.Users = tmp
		}
	}

	if ggcsSources, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "sources")); ok {
		interfaces := ggcsSources.([]interface{})
		tmp := make([]oci_dif.GgcsSourceDetail, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "sources"), stateDataIndex)
			converted, err := s.mapToGgcsSourceDetail(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "sources")) {
			result.Sources = tmp
		}
	}

	if ggcsTargets, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "targets")); ok {
		interfaces := ggcsTargets.([]interface{})
		tmp := make([]oci_dif.GgcsTargetDetail, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "targets"), stateDataIndex)
			converted, err := s.mapToGgcsTargetDetail(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "targets")) {
			result.Targets = tmp
		}
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToGgcsSourceDetail(fieldKeyFormat string) (oci_dif.GgcsSourceDetail, error) {
	result := oci_dif.GgcsSourceDetail{}

	if sourceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "source_id")); ok {
		tmp := sourceId.(string)
		result.SourceId = &tmp
	}

	if action, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "action")); ok {
		tmp := oci_dif.WorkflowActionEnum(action.(string))
		result.Action = tmp
	}

	if targetUri, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "target_uri")); ok {
		tmp := targetUri.(string)
		result.TargetUri = &tmp
	}

	if targetConnectionName, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "target_connection_name")); ok {
		tmp := targetConnectionName.(string)
		result.TargetConnectionName = &tmp
	}

	if shouldStartSourceOperations, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "should_start_source_operations")); ok {
		tmp := shouldStartSourceOperations.(bool)
		result.ShouldStartSourceOperations = &tmp
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToGgcsTargetDetail(fieldKeyFormat string) (oci_dif.GgcsTargetDetail, error) {
	result := oci_dif.GgcsTargetDetail{}

	if targetId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "target_id")); ok {
		tmp := targetId.(string)
		result.TargetId = &tmp
	}

	if action, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "action")); ok {
		tmp := oci_dif.WorkflowActionEnum(action.(string))
		result.Action = tmp
	}

	if sourceUri, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "source_uri")); ok {
		tmp := sourceUri.(string)
		result.SourceUri = &tmp
	}

	if sourceConnectionName, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "source_connection_name")); ok {
		tmp := sourceConnectionName.(string)
		result.SourceConnectionName = &tmp
	}

	if shouldStartTargetOperations, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "should_start_target_operations")); ok {
		tmp := shouldStartTargetOperations.(bool)
		result.ShouldStartTargetOperations = &tmp
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToGgcsUserDetail(fieldKeyFormat string) (oci_dif.GgcsUserDetail, error) {
	result := oci_dif.GgcsUserDetail{}

	if userName, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "user_name")); ok {
		tmp := userName.(string)
		result.UserName = &tmp
	}

	if secretId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "secret_id")); ok {
		tmp := secretId.(string)
		result.SecretId = &tmp
	}

	if userType, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "user_type")); ok {
		tmp := userType.(string)
		result.UserType = &tmp
	}

	if action, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "action")); ok {
		tmp := oci_dif.WorkflowActionEnum(action.(string))
		result.Action = tmp
	}

	return result, nil
}

func (s *DifStackResourceCrud) mapToOkeArtifactsDetail(fieldKeyFormat string) (oci_dif.OkeArtifactsDetail, error) {
	result := oci_dif.OkeArtifactsDetail{}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "action")); ok {
		result.Action = oci_dif.OkeArtifactActionEnum(value.(string))
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "helm_chart_details")); ok {
		for _, raw := range value.([]interface{}) {
			item := raw.(map[string]interface{})
			release := item["release_name"].(string)
			chart := oci_dif.HelmChartDetails{ReleaseName: &release}
			if url, ok := item["image_url"].(string); ok && url != "" {
				chart.ImageUrl = &url
			}
			result.HelmChartDetails = append(result.HelmChartDetails, chart)
		}
	}

	if instanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		tmp := instanceId.(string)
		result.InstanceId = &tmp
	}
	if secrets, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "secrets")); ok {
		interfaces := secrets.([]interface{})
		secretsSlice := make([]oci_dif.SecretDetail, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "secrets"), stateDataIndex)
			converted, err := s.mapToSecretDetail(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			secretsSlice[i] = converted
		}
		if len(secretsSlice) > 0 {
			result.Secrets = secretsSlice
		}
	}
	if manifestPath, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "manifest_object_storage_path")); ok {
		tmp := manifestPath.(string)
		result.ManifestObjectStoragePath = &tmp
	}
	if compVals, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "component_value_overrides")); ok {
		interfaces := compVals.([]interface{})
		overridesSlice := make([]oci_dif.ComponentValueOverride, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "component_value_overrides"), stateDataIndex)
			converted, err := s.mapToComponentValueOverridesDetail(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			overridesSlice[i] = converted
		}
		if len(overridesSlice) > 0 {
			result.ComponentValueOverrides = overridesSlice
		}
	}
	return result, nil
}

// Helper mapping for secrets

func (s *DifStackResourceCrud) mapToOmkArtifactsDetail(fieldKeyFormat string) (oci_dif.OmkArtifactsDetail, error) {
	result := oci_dif.OmkArtifactsDetail{}

	if instanceId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		tmp := instanceId.(string)
		result.InstanceId = &tmp
	}
	if secrets, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "secrets")); ok {
		interfaces := secrets.([]interface{})
		secretsSlice := make([]oci_dif.SecretDetail, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "secrets"), stateDataIndex)
			converted, err := s.mapToSecretDetail(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			secretsSlice[i] = converted
		}
		if len(secretsSlice) > 0 {
			result.Secrets = secretsSlice
		}
	}
	if manifestPath, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "manifest_object_storage_path")); ok {
		tmp := manifestPath.(string)
		result.ManifestObjectStoragePath = &tmp
	}
	if compVals, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "component_value_overrides")); ok {
		interfaces := compVals.([]interface{})
		overridesSlice := make([]oci_dif.ComponentValueOverride, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "component_value_overrides"), stateDataIndex)
			converted, err := s.mapToComponentValueOverridesDetail(fieldKeyFormatNextLevel)
			if err != nil {
				return result, err
			}
			overridesSlice[i] = converted
		}
		if len(overridesSlice) > 0 {
			result.ComponentValueOverrides = overridesSlice
		}
	}
	return result, nil
}

func (s *DifStackResourceCrud) mapToSecretDataDetail(fieldKeyFormat string) (oci_dif.SecretData, error) {
	result := oci_dif.SecretData{}
	if key, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "key")); ok {
		tmp := key.(string)
		result.Key = &tmp
	}
	if secretId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "secret_id")); ok {
		tmp := secretId.(string)
		result.SecretId = &tmp
	}
	return result, nil
}

func (s *DifStackResourceCrud) mapToSecretDetail(fieldKeyFormat string) (oci_dif.SecretDetail, error) {
	result := oci_dif.SecretDetail{}

	if secretName, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "secret_name")); ok {
		tmp := secretName.(string)
		result.SecretName = &tmp
	}
	if templatePath, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "template_object_storage_path")); ok {
		tmp := templatePath.(string)
		result.TemplateObjectStoragePath = &tmp
	}
	if secretData, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "secret_data")); ok {
		interfaces := secretData.([]interface{})
		dataSlice := make([]oci_dif.SecretData, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNext := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "secret_data"), stateDataIndex)
			converted, err := s.mapToSecretDataDetail(fieldKeyFormatNext)
			if err != nil {
				return result, err
			}
			dataSlice[i] = converted
		}
		if len(dataSlice) > 0 {
			result.SecretData = dataSlice
		}
	}
	return result, nil
}

func (s *DifStackResourceCrud) mapToPostgresqlArtifactsDetail(fieldKeyFormat string) (oci_dif.PostgresqlArtifactsDetail, error) {
	result := oci_dif.PostgresqlArtifactsDetail{}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "instance_id")); ok {
		tmp := value.(string)
		result.InstanceId = &tmp
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "artifact_object_storage_path")); ok {
		tmp := value.(string)
		result.ArtifactObjectStoragePath = &tmp
	}
	if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "db_credentials")); ok {
		items := value.([]interface{})
		credentials := make([]oci_dif.DbCredentialsDetail, len(items))
		for i := range items {
			nestedFormat := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "db_credentials"), i)
			converted, err := s.mapToDbCredentialsDetail(nestedFormat)
			if err != nil {
				return result, err
			}
			credentials[i] = converted
		}
		result.DbCredentials = credentials
	}
	return result, nil
}

func (s *DifStackResourceCrud) mapToShapeConfigUpdate(fieldKeyFormat string) (oci_dif.ShapeConfig, error) {
	result := oci_dif.ShapeConfig{}

	if s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "memory_in_gbs")) || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "ocpus")) {
		if memoryInGBs, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "memory_in_gbs")); ok {
			tmp := memoryInGBs.(int)
			result.MemoryInGBs = &tmp
		}
		if ocpus, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "ocpus")); ok {
			tmp := ocpus.(int)
			result.Ocpus = &tmp
		}
	}

	return result, nil
}

func scanStackChanges(d *schema.ResourceData) (hasAdditions, hasDeletions, hasUpdates bool) {
	// Services (TypeSet)
	if d.HasChange("services") {
		oldVal, newVal := d.GetChange("services")
		oldSet := oldVal.(*schema.Set)
		newSet := newVal.(*schema.Set)
		oldList := oldSet.List()
		newList := newSet.List()

		oldMap := make(map[string]bool)
		for _, v := range oldList {
			if v != nil {
				oldMap[v.(string)] = true
			}
		}
		newMap := make(map[string]bool)
		for _, v := range newList {
			if v != nil {
				newMap[v.(string)] = true
			}
		}
		for v := range newMap {
			if !oldMap[v] {
				hasAdditions = true
			}
		}
		for v := range oldMap {
			if !newMap[v] {
				hasDeletions = true
			}
		}
	}

	// Stack templates (TypeSet)
	if d.HasChange("stack_templates") {
		oldVal, newVal := d.GetChange("stack_templates")
		oldSet := oldVal.(*schema.Set)
		newSet := newVal.(*schema.Set)
		oldList := oldSet.List()
		newList := newSet.List()

		oldMap := make(map[string]bool)
		for _, v := range oldList {
			if v != nil {
				oldMap[v.(string)] = true
			}
		}
		newMap := make(map[string]bool)
		for _, v := range newList {
			if v != nil {
				newMap[v.(string)] = true
			}
		}
		for v := range newMap {
			if !oldMap[v] {
				hasAdditions = true
			}
		}
		for v := range oldMap {
			if !newMap[v] {
				hasDeletions = true
			}
		}
	}

	// Service blocks: adb, dataflow, genai, ggcs, objectstorage, aidataplatform, omk, oke
	for _, block := range []string{
		"adb", "aidataplatform", "cache", "dataflow", "dataintegration", "enterpriseai",
		"genai", "ggcs", "managedkafka", "objectstorage", "oke", "omk", "opensearch", "postgresql",
	} {
		if d.HasChange(block) {
			oldRaw, newRaw := d.GetChange(block)
			if block == "cache" {
				add, remove, update := cacheChanges(oldRaw, newRaw)
				hasAdditions = hasAdditions || add
				hasDeletions = hasDeletions || remove
				hasUpdates = hasUpdates || update
				continue
			}
			oldList := oldRaw.([]interface{})
			newList := newRaw.([]interface{})
			if len(newList) > len(oldList) {
				hasAdditions = true
			} else if len(newList) < len(oldList) {
				hasDeletions = true
			} else {
				// In-place edits to the block (note: this includes artifact fields as they share the same schema)
				hasUpdates = true
			}
		}
	}

	// Top-level fields treated as standard updates
	for _, field := range []string{"defined_tags", "freeform_tags", "notification_email"} {
		if d.HasChange(field) {
			hasUpdates = true
		}
	}

	return
}

// didTriggerIncrease returns true if a numeric trigger field increased (new > old)

func didTriggerIncrease(d *schema.ResourceData, field string) bool {
	if _, ok := d.GetOkExists(field); ok && d.HasChange(field) {
		oldRaw, newRaw := d.GetChange(field)
		oldVal, okOld := oldRaw.(int)
		newVal, okNew := newRaw.(int)
		if okOld && okNew {
			return newVal > oldVal
		}
	}
	return false
}

func (s *DifStackResourceCrud) AddServiceWithContext(ctx context.Context) error {
	request := oci_dif.AddServiceRequest{}

	// Fetch current stack to detect existing service instances
	stackId := s.D.Id()
	current, err := s.Client.GetStack(ctx, oci_dif.GetStackRequest{
		StackId: &stackId,
		RequestMetadata: oci_common.RequestMetadata{
			RetryPolicy: tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "dif"),
		},
	})
	if err != nil {
		log.Printf("[ERROR] GetStack for AddService failed: stackId=%s error=%v", stackId, err)
		return err
	}
	var _opc string
	if current.OpcRequestId != nil {
		_opc = *current.OpcRequestId
	}
	log.Printf("[INFO] GetStack for AddService success: stackId=%s opcRequestId=%s", stackId, _opc)

	existingServiceInstances := make(map[string]bool)
	for _, sd := range current.Stack.ServiceDetails {
		if sd.InstanceId != nil && *sd.InstanceId != "" {
			existingServiceInstances[*sd.InstanceId] = true
		}
	}

	existingServiceIdentities := make(map[string]bool)
	for _, detail := range current.Stack.ServiceDetails {
		if detail.ServiceType != nil && detail.InstanceId != nil {
			existingServiceIdentities[*detail.ServiceType+"#"+*detail.InstanceId] = true
		}
	}

	// Track which service blocks have new instances
	newServiceInstances := make(map[string]bool)
	for block, serviceName := range difBlockToService {
		if s.D.HasChange(block) {
			oldRaw, newRaw := s.D.GetChange(block)
			if block == "cache" {
				additions, _, _ := cacheChanges(oldRaw, newRaw)
				newServiceInstances[serviceName] = additions
				continue
			}
			oldList := oldRaw.([]interface{})
			newList := newRaw.([]interface{})
			if len(newList) > len(oldList) {
				newServiceInstances[serviceName] = true
			}
		}
	}

	// Build per-service request only for new instances
	if newServiceInstances["ADB"] {
		if adb, ok := s.D.GetOkExists("adb"); ok {
			interfaces := adb.([]interface{})
			var filtered []oci_dif.AdbDetail
			for i := range interfaces {
				fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "adb", i)
				converted, err := s.mapToAdbDetail(fieldKeyFormat)
				if err != nil {
					return err
				}
				if converted.InstanceId != nil && !existingServiceInstances[*converted.InstanceId] {
					filtered = append(filtered, converted)
				}
			}
			if len(filtered) > 0 {
				request.Adb = filtered
			}
		}
	}
	if newServiceInstances["DATAFLOW"] {
		if dataflow, ok := s.D.GetOkExists("dataflow"); ok {
			interfaces := dataflow.([]interface{})
			var filtered []oci_dif.DataflowDetail
			for i := range interfaces {
				fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "dataflow", i)
				converted, err := s.mapToDataflowDetail(fieldKeyFormat)
				if err != nil {
					return err
				}
				if converted.InstanceId != nil && !existingServiceInstances[*converted.InstanceId] {
					filtered = append(filtered, converted)
				}
			}
			if len(filtered) > 0 {
				request.Dataflow = filtered
			}
		}
	}
	if newServiceInstances["GENAI"] {
		if genai, ok := s.D.GetOkExists("genai"); ok {
			interfaces := genai.([]interface{})
			var filtered []oci_dif.GenAiDetail
			for i := range interfaces {
				fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "genai", i)
				converted, err := s.mapToGenAiDetail(fieldKeyFormat)
				if err != nil {
					return err
				}
				if converted.InstanceId != nil && !existingServiceInstances[*converted.InstanceId] {
					filtered = append(filtered, converted)
				}
			}
			if len(filtered) > 0 {
				request.Genai = filtered
			}
		}
	}
	if newServiceInstances["GGCS"] {
		if ggcs, ok := s.D.GetOkExists("ggcs"); ok {
			interfaces := ggcs.([]interface{})
			var filtered []oci_dif.GgcsDetail
			for i := range interfaces {
				fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "ggcs", i)
				converted, err := s.mapToGgcsDetail(fieldKeyFormat)
				if err != nil {
					return err
				}
				if converted.InstanceId != nil && !existingServiceInstances[*converted.InstanceId] {
					filtered = append(filtered, converted)
				}
			}
			if len(filtered) > 0 {
				request.Ggcs = filtered
			}
		}
	}
	if newServiceInstances["OBJECTSTORAGE"] {
		if objectstorage, ok := s.D.GetOkExists("objectstorage"); ok {
			interfaces := objectstorage.([]interface{})
			var filtered []oci_dif.ObjectStorageDetail
			for i := range interfaces {
				fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "objectstorage", i)
				converted, err := s.mapToObjectStorageDetail(fieldKeyFormat)
				if err != nil {
					return err
				}
				if converted.InstanceId != nil && !existingServiceInstances[*converted.InstanceId] {
					filtered = append(filtered, converted)
				}
			}
			if len(filtered) > 0 {
				request.Objectstorage = filtered
			}
		}
	}
	if newServiceInstances["AIDATAPLATFORM"] {
		if aidp, ok := s.D.GetOkExists("aidataplatform"); ok {
			interfaces := aidp.([]interface{})
			var filtered []oci_dif.AiDataPlatformDetail
			for i := range interfaces {
				fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "aidataplatform", i)
				converted, err := s.mapToAiDataPlatformDetail(fieldKeyFormat)
				if err != nil {
					return err
				}
				if converted.InstanceId != nil && !existingServiceInstances[*converted.InstanceId] {
					filtered = append(filtered, converted)
				}
			}
			if len(filtered) > 0 {
				request.Aidataplatform = filtered
			}
		}
	}
	if newServiceInstances["OMK"] {
		if omk, ok := s.D.GetOkExists("omk"); ok {
			interfaces := omk.([]interface{})
			var filtered []oci_dif.OmkDetail
			for i := range interfaces {
				fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "omk", i)
				converted, err := s.mapToOmkDetail(fieldKeyFormat)
				if err != nil {
					return err
				}
				if converted.InstanceId != nil && !existingServiceInstances[*converted.InstanceId] {
					filtered = append(filtered, converted)
				}
			}
			if len(filtered) > 0 {
				request.Omk = filtered
			}
		}
	}
	if newServiceInstances["OKE"] {
		if oke, ok := s.D.GetOkExists("oke"); ok {
			interfaces := oke.([]interface{})
			var filtered []oci_dif.OkeDetail
			for i := range interfaces {
				fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "oke", i)
				converted, err := s.mapToOkeDetail(fieldKeyFormat)
				if err != nil {
					return err
				}
				if converted.InstanceId != nil && !existingServiceInstances[*converted.InstanceId] {
					filtered = append(filtered, converted)
				}
			}
			if len(filtered) > 0 {
				request.Oke = filtered
			}
		}
	}
	if newServiceInstances["CACHE"] {
		if value, ok := s.D.GetOkExists("cache"); ok {
			interfaces := value.([]interface{})
			var filtered []oci_dif.CacheServiceDetail
			for i := range interfaces {
				converted, err := s.mapToCacheServiceDetail(fmt.Sprintf("cache.%d.%%s", i))
				if err != nil {
					return err
				}
				existing := existingCacheInstances(&current.Stack)
				clusters := []oci_dif.CacheClusterDetail{}
				for _, cluster := range converted.Clusters {
					if cluster.InstanceId != nil && !existing["clusters#"+*cluster.InstanceId] {
						clusters = append(clusters, cluster)
					}
				}
				var users []oci_dif.CacheUserDetail
				for _, user := range converted.Users {
					if user.InstanceId != nil && !existing["users#"+*user.InstanceId] {
						users = append(users, user)
					}
				}
				if len(clusters) > 0 || len(users) > 0 {
					converted.Clusters = clusters
					converted.Users = users
					filtered = append(filtered, converted)
				}
			}
			request.Cache = filtered
		}
	}
	if newServiceInstances["DATAINTEGRATION"] {
		if value, ok := s.D.GetOkExists("dataintegration"); ok {
			interfaces := value.([]interface{})
			var filtered []oci_dif.DataIntegrationDetail
			for i := range interfaces {
				converted, err := s.mapToDataIntegrationDetail(fmt.Sprintf("dataintegration.%d.%%s", i))
				if err != nil {
					return err
				}
				if converted.InstanceId != nil && !existingServiceIdentities["DATAINTEGRATION#"+*converted.InstanceId] {
					filtered = append(filtered, converted)
				}
			}
			request.Dataintegration = filtered
		}
	}
	if newServiceInstances["ENTERPRISEAI"] {
		if value, ok := s.D.GetOkExists("enterpriseai"); ok {
			interfaces := value.([]interface{})
			var filtered []oci_dif.EnterpriseAiDetail
			for i := range interfaces {
				converted, err := s.mapToEnterpriseAiDetail(fmt.Sprintf("enterpriseai.%d.%%s", i))
				if err != nil {
					return err
				}
				if converted.InstanceId != nil && !existingServiceIdentities["ENTERPRISEAI#"+*converted.InstanceId] {
					filtered = append(filtered, converted)
				}
			}
			request.Enterpriseai = filtered
		}
	}
	if newServiceInstances["MANAGEDKAFKA"] {
		if value, ok := s.D.GetOkExists("managedkafka"); ok {
			interfaces := value.([]interface{})
			var filtered []oci_dif.ManagedKafkaDetail
			for i := range interfaces {
				converted, err := s.mapToManagedKafkaDetail(fmt.Sprintf("managedkafka.%d.%%s", i))
				if err != nil {
					return err
				}
				if converted.InstanceId != nil && !existingServiceIdentities["MANAGEDKAFKA#"+*converted.InstanceId] {
					filtered = append(filtered, converted)
				}
			}
			request.Managedkafka = filtered
		}
	}
	if newServiceInstances["OPENSEARCH"] {
		if value, ok := s.D.GetOkExists("opensearch"); ok {
			interfaces := value.([]interface{})
			var filtered []oci_dif.OpenSearchDetail
			for i := range interfaces {
				converted, err := s.mapToOpenSearchDetail(fmt.Sprintf("opensearch.%d.%%s", i))
				if err != nil {
					return err
				}
				if converted.InstanceId != nil && !existingServiceIdentities["OPENSEARCH#"+*converted.InstanceId] {
					filtered = append(filtered, converted)
				}
			}
			request.Opensearch = filtered
		}
	}
	if newServiceInstances["POSTGRESQL"] {
		if value, ok := s.D.GetOkExists("postgresql"); ok {
			interfaces := value.([]interface{})
			var filtered []oci_dif.PostgreSqlDbSystemDetail
			for i := range interfaces {
				converted, err := s.mapToPostgreSqlDbSystemDetail(fmt.Sprintf("postgresql.%d.%%s", i))
				if err != nil {
					return err
				}
				if converted.InstanceId != nil && !existingServiceIdentities["POSTGRESQL#"+*converted.InstanceId] {
					filtered = append(filtered, converted)
				}
			}
			request.Postgresql = filtered
		}
	}

	// Detect added services and templates from sets
	addedServices := make(map[string]bool)
	addedTemplates := make(map[string]bool)
	if s.D.HasChange("services") {
		oldSvc, newSvc := s.D.GetChange("services")
		oldSvcSet := oldSvc.(*schema.Set)
		newSvcSet := newSvc.(*schema.Set)
		for _, s := range newSvcSet.List() {
			svc := s.(string)
			if !oldSvcSet.Contains(svc) {
				addedServices[svc] = true
			}
		}
	}
	if s.D.HasChange("stack_templates") {
		oldTpl, newTpl := s.D.GetChange("stack_templates")
		oldTplSet := oldTpl.(*schema.Set)
		newTplSet := newTpl.(*schema.Set)
		for _, t := range newTplSet.List() {
			tpl := t.(string)
			if !oldTplSet.Contains(tpl) {
				addedTemplates[tpl] = true
			}
		}
	}

	// Get current services and templates
	currentServices := make(map[string]bool)
	if svcSet, ok := s.D.GetOk("services"); ok {
		for _, s := range svcSet.(*schema.Set).List() {
			currentServices[s.(string)] = true
		}
	}
	currentTemplates := make(map[string]bool)
	if tplSet, ok := s.D.GetOk("stack_templates"); ok {
		for _, t := range tplSet.(*schema.Set).List() {
			currentTemplates[t.(string)] = true
		}
	}

	// Add services from set additions
	var servicesToAdd []oci_dif.ServiceEnum
	var templatesToAdd []oci_dif.StackTemplateEnum
	for template := range addedTemplates {
		templatesToAdd = append(templatesToAdd, oci_dif.StackTemplateEnum(template))
	}
	for svc := range addedServices {
		servicesToAdd = append(servicesToAdd, oci_dif.ServiceEnum(svc))
		if tpl, ok := difServiceToTemplate[svc]; ok && currentTemplates[tpl] {
			templatesToAdd = append(templatesToAdd, oci_dif.StackTemplateEnum(tpl))
		}
	}

	// For new instances in blocks, add service and template if present in sets
	for svc := range newServiceInstances {
		if currentServices[svc] {
			servicesToAdd = append(servicesToAdd, oci_dif.ServiceEnum(svc))
			if tpl, ok := difServiceToTemplate[svc]; ok && currentTemplates[tpl] {
				templatesToAdd = append(templatesToAdd, oci_dif.StackTemplateEnum(tpl))
			}
		}
	}

	servicesToAdd = deduplicateServices(servicesToAdd)
	templatesToAdd = deduplicateTemplates(templatesToAdd)
	if len(servicesToAdd) > 0 {
		request.Services = servicesToAdd
	}
	if len(templatesToAdd) > 0 {
		request.StackTemplates = templatesToAdd
	}

	// Reject an empty action after filtering instances already present in the Stack.
	if len(request.Adb) == 0 && len(request.Dataflow) == 0 && len(request.Genai) == 0 &&
		len(request.Ggcs) == 0 && len(request.Objectstorage) == 0 &&
		len(request.Aidataplatform) == 0 && len(request.Omk) == 0 && len(request.Oke) == 0 &&
		len(request.Cache) == 0 && len(request.Dataintegration) == 0 && len(request.Enterpriseai) == 0 &&
		len(request.Managedkafka) == 0 && len(request.Opensearch) == 0 && len(request.Postgresql) == 0 {
		return fmt.Errorf("no new service instances to add after filtering existing Stack services")
	}

	idTmp := s.D.Id()
	request.StackId = &idTmp
	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "dif")

	resp, err := s.Client.AddService(ctx, request)
	if err != nil {
		log.Printf("[ERROR] AddService failed: stackId=%s error=%v", idTmp, err)
		return err
	}
	var _addWr, _addOpc string
	if resp.OpcWorkRequestId != nil {
		_addWr = *resp.OpcWorkRequestId
	}
	if resp.OpcRequestId != nil {
		_addOpc = *resp.OpcRequestId
	}
	log.Printf("[INFO] AddService initiated: stackId=%s workRequestId=%s opcRequestId=%s", idTmp, _addWr, _addOpc)
	workId := resp.OpcWorkRequestId
	err = s.getStackFromWorkRequest(ctx, workId, tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "dif"), "dataintelligenceentity", oci_dif.ActionTypeCreated, s.D.Timeout(schema.TimeoutCreate))
	if err != nil {
		return err
	}
	val := s.D.Get("add_service_trigger")
	s.D.Set("add_service_trigger", val)
	return nil
}

func (s *DifStackResourceCrud) DeployArtifactsWithContext(ctx context.Context) error {
	request := oci_dif.DeployArtifactsRequest{}

	// Only include instances with actual artifact payloads
	if adb, ok := s.D.GetOkExists("adb"); ok {
		interfaces := adb.([]interface{})
		var tmp []oci_dif.AdbArtifactsDetail
		for i := range interfaces {
			if interfaces[i] == nil {
				continue
			}
			if item, ok := interfaces[i].(map[string]interface{}); ok && hasAdbArtifactDeployment(item) {
				fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "adb", i)
				converted, err := s.mapToAdbArtifactsDetail(fieldKeyFormat)
				if err != nil {
					return err
				}
				tmp = append(tmp, converted)
			}
		}
		if len(tmp) > 0 {
			request.Adb = tmp
		}
	}
	if dataflow, ok := s.D.GetOkExists("dataflow"); ok {
		interfaces := dataflow.([]interface{})
		var tmp []oci_dif.DataflowArtifactsDetail
		for i := range interfaces {
			if interfaces[i] == nil {
				continue
			}
			if item, ok := interfaces[i].(map[string]interface{}); ok && hasDataflowArtifactDeployment(item) {
				fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "dataflow", i)
				converted, err := s.mapToDataflowArtifactsDetail(fieldKeyFormat)
				if err != nil {
					return err
				}
				tmp = append(tmp, converted)
			}
		}
		if len(tmp) > 0 {
			request.Dataflow = tmp
		}
	}
	if ggcs, ok := s.D.GetOkExists("ggcs"); ok {
		interfaces := ggcs.([]interface{})
		var tmp []oci_dif.GgcsArtifactsDetail
		for i := range interfaces {
			if interfaces[i] == nil {
				continue
			}
			if item, ok := interfaces[i].(map[string]interface{}); ok && hasGgcsArtifactDeployment(item) {
				fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "ggcs", i)
				converted, err := s.mapToGgcsArtifactsDetail(fieldKeyFormat)
				if err != nil {
					return err
				}
				tmp = append(tmp, converted)
			}
		}
		if len(tmp) > 0 {
			request.Ggcs = tmp
		}
	}

	// OMK Artifact Deployment
	if omk, ok := s.D.GetOkExists("omk"); ok {
		interfaces := omk.([]interface{})
		var tmp []oci_dif.OmkArtifactsDetail
		for i := range interfaces {
			if interfaces[i] == nil {
				continue
			}
			if item, ok := interfaces[i].(map[string]interface{}); ok && hasOmkArtifactDeployment(item) {
				fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "omk", i)
				converted, err := s.mapToOmkArtifactsDetail(fieldKeyFormat)
				if err != nil {
					return err
				}
				tmp = append(tmp, converted)
			}
		}
		if len(tmp) > 0 {
			request.Omk = tmp
		}
	}

	// OKE Artifact Deployment (same as OMK)
	if oke, ok := s.D.GetOkExists("oke"); ok {
		interfaces := oke.([]interface{})
		var tmp []oci_dif.OkeArtifactsDetail
		for i := range interfaces {
			if interfaces[i] == nil {
				continue
			}
			if item, ok := interfaces[i].(map[string]interface{}); ok && hasOkeArtifactDeployment(item) {
				fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "oke", i)
				converted, err := s.mapToOkeArtifactsDetail(fieldKeyFormat)
				if err != nil {
					return err
				}
				tmp = append(tmp, converted)
			}
		}
		if len(tmp) > 0 {
			request.Oke = tmp
		}
	}
	if postgresql, ok := s.D.GetOkExists("postgresql"); ok {
		interfaces := postgresql.([]interface{})
		var tmp []oci_dif.PostgresqlArtifactsDetail
		for i := range interfaces {
			if interfaces[i] == nil {
				continue
			}
			if item, ok := interfaces[i].(map[string]interface{}); ok && hasPostgresqlArtifactDeployment(item) {
				fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "postgresql", i)
				converted, err := s.mapToPostgresqlArtifactsDetail(fieldKeyFormat)
				if err != nil {
					return err
				}
				tmp = append(tmp, converted)
			}
		}
		if len(tmp) > 0 {
			request.Postgresql = tmp
		}
	}

	if value, ok := s.D.GetOkExists("aidataplatform"); ok {
		interfaces := value.([]interface{})
		var tmp []oci_dif.AidpArtifactsDetail
		for i, raw := range interfaces {
			if item, ok := raw.(map[string]interface{}); ok && hasAidpArtifactDeployment(item) {
				converted, err := s.mapToAidpArtifactsDetail(fmt.Sprintf("aidataplatform.%d.%%s", i))
				if err != nil {
					return err
				}
				tmp = append(tmp, converted)
			}
		}
		if len(tmp) > 0 {
			request.Aidataplatform = tmp
		}
	}

	if value, ok := s.D.GetOkExists("dataintegration"); ok {
		interfaces := value.([]interface{})
		var tmp []oci_dif.DataIntegrationArtifactsDetail
		for i, raw := range interfaces {
			if item, ok := raw.(map[string]interface{}); ok && hasDataIntegrationArtifactDeployment(item) {
				converted, err := s.mapToDataIntegrationArtifactsDetail(fmt.Sprintf("dataintegration.%d.%%s", i))
				if err != nil {
					return err
				}
				tmp = append(tmp, converted)
			}
		}
		if len(tmp) > 0 {
			request.Dataintegration = tmp
		}
	}

	if value, ok := s.D.GetOkExists("enterpriseai"); ok {
		interfaces := value.([]interface{})
		var tmp []oci_dif.EnterpriseAiArtifactsDetail
		for i, raw := range interfaces {
			if item, ok := raw.(map[string]interface{}); ok && hasEnterpriseAiArtifactDeployment(item) {
				converted, err := s.mapToEnterpriseAiArtifactsDetail(fmt.Sprintf("enterpriseai.%d.%%s", i))
				if err != nil {
					return err
				}
				tmp = append(tmp, converted)
			}
		}
		if len(tmp) > 0 {
			request.Enterpriseai = tmp
		}
	}

	if value, ok := s.D.GetOkExists("managedkafka"); ok {
		interfaces := value.([]interface{})
		var tmp []oci_dif.ManagedKafkaArtifactsDetail
		for i, raw := range interfaces {
			if item, ok := raw.(map[string]interface{}); ok && hasManagedKafkaArtifactDeployment(item) {
				converted, err := s.mapToManagedKafkaArtifactsDetail(fmt.Sprintf("managedkafka.%d.%%s", i))
				if err != nil {
					return err
				}
				tmp = append(tmp, converted)
			}
		}
		if len(tmp) > 0 {
			request.Managedkafka = tmp
		}
	}

	// Build services and templates from those with artifacts
	servicesWithArtifacts := make(map[string]bool)
	templatesWithArtifacts := make(map[string]bool)
	if request.Adb != nil && len(request.Adb) > 0 {
		servicesWithArtifacts["ADB"] = true
		templatesWithArtifacts["DATALAKE"] = true
	}
	if request.Dataflow != nil && len(request.Dataflow) > 0 {
		servicesWithArtifacts["DATAFLOW"] = true
		templatesWithArtifacts["DATATRANSFORMATION"] = true
	}
	if request.Ggcs != nil && len(request.Ggcs) > 0 {
		servicesWithArtifacts["GGCS"] = true
		templatesWithArtifacts["DATAPIPELINE"] = true
	}
	if request.Omk != nil && len(request.Omk) > 0 {
		servicesWithArtifacts["OMK"] = true
		templatesWithArtifacts["DEVOPSTOOLKIT"] = true
	}
	if request.Oke != nil && len(request.Oke) > 0 {
		servicesWithArtifacts["OKE"] = true
		templatesWithArtifacts["DEVOPSTOOLKIT"] = true
	}
	if request.Postgresql != nil && len(request.Postgresql) > 0 {
		servicesWithArtifacts["POSTGRESQL"] = true
		templatesWithArtifacts["DATALAKE"] = true
	}

	if len(request.Aidataplatform) > 0 {
		servicesWithArtifacts["AIDATAPLATFORM"] = true
		templatesWithArtifacts["AISERVICES"] = true
	}
	if len(request.Dataintegration) > 0 {
		servicesWithArtifacts["DATAINTEGRATION"] = true
		templatesWithArtifacts["DATATRANSFORMATION"] = true
	}
	if len(request.Enterpriseai) > 0 {
		servicesWithArtifacts["ENTERPRISEAI"] = true
		templatesWithArtifacts["AISERVICES"] = true
	}
	if len(request.Managedkafka) > 0 {
		servicesWithArtifacts["MANAGEDKAFKA"] = true
		templatesWithArtifacts["DATAPIPELINE"] = true
	}

	// If nothing to deploy, reset trigger and exit
	if (request.Adb == nil || len(request.Adb) == 0) &&
		(request.Dataflow == nil || len(request.Dataflow) == 0) &&
		(request.Ggcs == nil || len(request.Ggcs) == 0) &&
		(request.Omk == nil || len(request.Omk) == 0) &&
		(request.Oke == nil || len(request.Oke) == 0) &&
		(request.Postgresql == nil || len(request.Postgresql) == 0) &&
		len(request.Aidataplatform) == 0 && len(request.Dataintegration) == 0 &&
		len(request.Enterpriseai) == 0 && len(request.Managedkafka) == 0 {
		val := s.D.Get("deploy_artifacts_trigger")
		s.D.Set("deploy_artifacts_trigger", val)
		return nil
	}

	// Assign services/templates derived from artifacts
	if len(servicesWithArtifacts) > 0 {
		var svc []oci_dif.ServiceEnum
		for k := range servicesWithArtifacts {
			svc = append(svc, oci_dif.ServiceEnum(k))
		}
		request.Services = svc
	}
	if len(templatesWithArtifacts) > 0 {
		var tmpl []oci_dif.StackTemplateEnum
		for k := range templatesWithArtifacts {
			tmpl = append(tmpl, oci_dif.StackTemplateEnum(k))
		}
		request.StackTemplates = tmpl
	}

	idTmp := s.D.Id()
	request.StackId = &idTmp

	if subnetId, ok := s.D.GetOkExists("subnet_id"); ok {
		tmp := subnetId.(string)
		request.SubnetId = &tmp
	}
	if request.SubnetId == nil && len(request.Postgresql) > 0 {
		request.SubnetId = postgresqlArtifactSubnetID(s.D.Get("postgresql"))
	}

	if value, ok := s.D.GetOkExists("archive_bucket_instance_id"); ok {
		tmp := value.(string)
		request.ArchiveBucketInstanceId = &tmp
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "dif")

	response, err := s.Client.DeployArtifacts(ctx, request)
	if err != nil {
		log.Printf("[ERROR] DeployArtifacts failed: stackId=%s error=%v", idTmp, err)
		return err
	}
	var _wrDep, _opcDep string
	if response.OpcWorkRequestId != nil {
		_wrDep = *response.OpcWorkRequestId
	}
	if response.OpcRequestId != nil {
		_opcDep = *response.OpcRequestId
	}
	log.Printf("[INFO] DeployArtifacts initiated: stackId=%s workRequestId=%s opcRequestId=%s", idTmp, _wrDep, _opcDep)
	workId := response.OpcWorkRequestId
	err = s.getStackFromWorkRequest(ctx, workId, tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "dif"), "artifactdeployentity", oci_dif.ActionTypeUpdated, s.D.Timeout(schema.TimeoutCreate))
	if err != nil {
		return err
	}

	val := s.D.Get("deploy_artifacts_trigger")
	s.D.Set("deploy_artifacts_trigger", val)
	return nil
}
