// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package psql

import (
	"context"
	"fmt"
	"log"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"

	oci_common "github.com/oracle/oci-go-sdk/v65/common"
	oci_psql "github.com/oracle/oci-go-sdk/v65/psql"

	"github.com/oracle/terraform-provider-oci/internal/client"
	"github.com/oracle/terraform-provider-oci/internal/tfresource"
)

func PsqlDbSystemResource() *schema.Resource {
	return &schema.Resource{
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts: &schema.ResourceTimeout{
			Create: tfresource.GetTimeoutDuration("1h"),
			Update: tfresource.GetTimeoutDuration("1h"),
			Delete: tfresource.GetTimeoutDuration("1h"),
		},
		CreateContext: createPsqlDbSystemWithContext,
		ReadContext:   readPsqlDbSystemWithContext,
		UpdateContext: updatePsqlDbSystemWithContext,
		DeleteContext: deletePsqlDbSystemWithContext,
		CustomizeDiff: psqlDbSystemCustomizeDiff,
		Schema: map[string]*schema.Schema{
			// Required
			"compartment_id": {
				Type:     schema.TypeString,
				Required: true,
			},
			"db_version": {
				Type:     schema.TypeString,
				Required: true,
			},
			"display_name": {
				Type:     schema.TypeString,
				Required: true,
			},
			"network_details": {
				Type:     schema.TypeList,
				Required: true,
				MaxItems: 1,
				MinItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						// Required
						"subnet_id": {
							Type:     schema.TypeString,
							Required: true,
							ForceNew: true,
						},

						// Optional
						"is_reader_endpoint_enabled": {
							Type:     schema.TypeBool,
							Optional: true,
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
							ForceNew: true,
						},

						// Computed
					},
				},
			},
			"shape": {
				Type:     schema.TypeString,
				Required: true,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return normalizeShape(old) == normalizeShape(new)
				},
			},
			"storage_details": {
				Type:     schema.TypeList,
				Required: true,
				MaxItems: 1,
				MinItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						// Required
						"is_regionally_durable": {
							Type:     schema.TypeBool,
							Required: true,
							ForceNew: true,
						},
						"system_type": {
							Type:             schema.TypeString,
							Required:         true,
							ForceNew:         true,
							DiffSuppressFunc: tfresource.EqualIgnoreCaseSuppressDiff,
							ValidateFunc: validation.StringInSlice([]string{
								"OCI_OPTIMIZED_STORAGE",
							}, true),
						},

						// Optional
						"availability_domain": {
							Type:             schema.TypeString,
							Optional:         true,
							ForceNew:         true,
							DiffSuppressFunc: tfresource.EqualIgnoreCaseSuppressDiff,
						},
						"iops": {
							Type:             schema.TypeString,
							Optional:         true,
							Computed:         true,
							ValidateFunc:     tfresource.ValidateInt64TypeString,
							DiffSuppressFunc: tfresource.Int64StringDiffSuppressFunction,
						},
						"kms_key_id": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},

						// Computed
					},
				},
			},

			// Optional
			"allow_major_version_upgrade": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				Description: "Allow in-place upgrades when db_version changes to a higher major version. When false, changing db_version replaces the database system. This setting has no effect during creation.",
			},
			"config_id": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringLenBetween(1, 255),
			},
			"credentials": {
				Type:          schema.TypeList,
				Optional:      true,
				Computed:      true,
				MaxItems:      1,
				MinItems:      1,
				ConflictsWith: []string{"source.0.primary_db_system_id"},
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						// Required
						"password_details": {
							Type:     schema.TypeList,
							Required: true,
							MaxItems: 1,
							MinItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									// Required
									"password_type": {
										Type:             schema.TypeString,
										Required:         true,
										Sensitive:        true,
										DiffSuppressFunc: tfresource.EqualIgnoreCaseSuppressDiff,
										ValidateFunc: validation.StringInSlice([]string{
											"PLAIN_TEXT",
											"VAULT_SECRET",
										}, true),
									},

									// Optional
									"password": {
										Type:      schema.TypeString,
										Optional:  true,
										Computed:  true,
										Sensitive: true,
									},
									"secret_id": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
									},
									"secret_version": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
									},
									// Computed
								},
							},
						},
						"username": {
							Type:     schema.TypeString,
							Required: true,
							ForceNew: true,
						},

						// Optional

						// Computed
					},
				},
			},
			"apply_config": {
				Type:     schema.TypeString,
				Optional: true,
				ValidateFunc: validation.StringInSlice([]string{
					"RESTART",
					"RELOAD",
				}, true),
			},
			"apply_change_mode_to_stand_alone": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ValidateFunc: validation.StringInSlice([]string{
					"IMMEDIATELY",
					"REPLAY_PENDING_UPDATES",
				}, true),
				ConflictsWith: []string{"source.0.primary_db_system_id"},
			},
			"defined_tags": {
				Type:             schema.TypeMap,
				Optional:         true,
				Computed:         true,
				DiffSuppressFunc: tfresource.DefinedTagsDiffSuppressFunction,
				Elem:             schema.TypeString,
			},
			"description": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
			},
			"freeform_tags": {
				Type:     schema.TypeMap,
				Optional: true,
				Computed: true,
				Elem:     schema.TypeString,
			},
			"instance_count": {
				Type:     schema.TypeInt,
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
			"instances_details": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				ForceNew: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						// Required

						// Optional
						"description": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"display_name": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"private_ip": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},

						// Computed
					},
				},
			},
			"management_policy": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				MinItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"autoscaling_policy": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							MaxItems: 1,
							MinItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									"is_enabled": {
										Type:     schema.TypeBool,
										Required: true,
									},
									"targets": {
										Type:     schema.TypeList,
										Required: true,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												"capacity": {
													Type:     schema.TypeList,
													Required: true,
													MaxItems: 1,
													MinItems: 1,
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"maximum_count": {
																Type:     schema.TypeInt,
																Required: true,
															},
															"minimum_count": {
																Type:     schema.TypeInt,
																Required: true,
															},
														},
													},
												},
												"policies": {
													Type:     schema.TypeList,
													Optional: true,
													Elem: &schema.Resource{
														Schema: map[string]*schema.Schema{
															"policy_type": {
																Type:             schema.TypeString,
																Required:         true,
																DiffSuppressFunc: tfresource.EqualIgnoreCaseSuppressDiff,
																ValidateFunc: validation.StringInSlice([]string{
																	"SCHEDULED",
																	"THRESHOLD",
																}, true),
															},
															"display_name": {
																Type:     schema.TypeString,
																Optional: true,
																Computed: true,
															},
															"execution_schedule": {
																Type:     schema.TypeList,
																Optional: true,
																Computed: true,
																MaxItems: 1,
																MinItems: 1,
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"expression": {
																			Type:     schema.TypeString,
																			Optional: true,
																			Computed: true,
																		},
																		"timezone": {
																			Type:     schema.TypeString,
																			Optional: true,
																			Computed: true,
																		},
																	},
																},
															},
															"is_enabled": {
																Type:     schema.TypeBool,
																Optional: true,
																Computed: true,
															},
															"metric": {
																Type:     schema.TypeList,
																Optional: true,
																Computed: true,
																MaxItems: 1,
																MinItems: 1,
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"name": {
																			Type:     schema.TypeString,
																			Optional: true,
																			Computed: true,
																		},
																		"source": {
																			Type:     schema.TypeString,
																			Optional: true,
																			Computed: true,
																		},
																	},
																},
															},
															"rules": {
																Type:     schema.TypeList,
																Optional: true,
																Computed: true,
																Elem: &schema.Resource{
																	Schema: map[string]*schema.Schema{
																		"adjustment_count": {
																			Type:     schema.TypeInt,
																			Optional: true,
																			Computed: true,
																		},
																		"cool_down_in_seconds": {
																			Type:     schema.TypeInt,
																			Optional: true,
																			Computed: true,
																		},
																		"direction": {
																			Type:     schema.TypeString,
																			Optional: true,
																			Computed: true,
																		},
																		"evaluation_window_in_seconds": {
																			Type:     schema.TypeInt,
																			Optional: true,
																			Computed: true,
																		},
																		"operator": {
																			Type:     schema.TypeString,
																			Optional: true,
																			Computed: true,
																		},
																		"threshold": {
																			Type:     schema.TypeFloat,
																			Optional: true,
																			Computed: true,
																		},
																	},
																},
															},
															"target_capacity": {
																Type:     schema.TypeInt,
																Optional: true,
																Computed: true,
															},
														},
													},
												},
												"scaling_target": {
													Type:             schema.TypeString,
													Required:         true,
													DiffSuppressFunc: tfresource.EqualIgnoreCaseSuppressDiff,
													ValidateFunc: validation.StringInSlice([]string{
														"READ_REPLICAS",
													}, true),
												},
											},
										},
									},
								},
							},
						},
						// Required

						// Optional
						"backup_policy": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							MaxItems: 1,
							MinItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									// Required

									// Optional
									"backup_start": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
										DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
											return isNoneManagementPolicy(old, new, d)
										},
									},
									"copy_policy": {
										Type:     schema.TypeList,
										Optional: true,
										MaxItems: 1,
										MinItems: 1,
										Elem: &schema.Resource{
											Schema: map[string]*schema.Schema{
												// Required
												"compartment_id": {
													Type:     schema.TypeString,
													Required: true,
												},

												// Optional
												"kms_key_ids": {
													Type:     schema.TypeList,
													Optional: true,
													Computed: true,
													Elem: &schema.Schema{
														Type: schema.TypeString,
													},
												},
												"regions": {
													Type:     schema.TypeList,
													Required: true,
													Elem: &schema.Schema{
														Type: schema.TypeString,
													},
												},
												"retention_period": {
													Type:     schema.TypeInt,
													Optional: true,
												},

												// Computed
											},
										},
									},
									"days_of_the_month": {
										Type:     schema.TypeList,
										Optional: true,
										Computed: true,
										MaxItems: 28,
										MinItems: 1,
										Elem: &schema.Schema{
											Type: schema.TypeInt,
										},
										DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
											return isNoneManagementPolicy(old, new, d)
										},
									},
									"days_of_the_week": {
										Type:     schema.TypeList,
										Optional: true,
										Computed: true,
										Elem: &schema.Schema{
											Type: schema.TypeString,
										},
										DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
											return isNoneManagementPolicy(old, new, d)
										},
									},
									"kind": {
										Type:             schema.TypeString,
										Optional:         true,
										Computed:         true,
										DiffSuppressFunc: tfresource.EqualIgnoreCaseSuppressDiff,
										ValidateFunc: validation.StringInSlice([]string{
											"DAILY",
											"MONTHLY",
											"NONE",
											"WEEKLY",
										}, true),
									},
									"retention_days": {
										Type:     schema.TypeInt,
										Optional: true,
										Computed: true,
										DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
											return isNoneManagementPolicy(old, new, d)
										},
									},

									// Computed
								},
							},
						},
						"maintenance_window_start": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"pitr_policy": {
							Type:     schema.TypeList,
							Optional: true,
							Computed: true,
							MaxItems: 1,
							MinItems: 1,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									// Required

									// Optional
									"kind": {
										Type:             schema.TypeString,
										Optional:         true,
										Computed:         true,
										DiffSuppressFunc: tfresource.EqualIgnoreCaseSuppressDiff,
										ValidateFunc: validation.StringInSlice([]string{
											"NONE",
											"STANDARD",
										}, true),
									},
									"restore_days": {
										Type:     schema.TypeInt,
										Optional: true,
										Computed: true,
									},

									// Computed
								},
							},
						},

						// Computed
					},
				},
			},
			"odsp_insight_details": {
				Type:     schema.TypeList,
				Optional: true,
				MaxItems: 1,
				MinItems: 1,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return isOdspInsightDisabled(old, new, d)
				},
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						// Required
						"kind": {
							Type:             schema.TypeString,
							Required:         true,
							DiffSuppressFunc: tfresource.EqualIgnoreCaseSuppressDiff,
							ValidateFunc: validation.StringInSlice([]string{
								"DISABLED",
								"ENABLED",
							}, true),
						},

						// Optional
						"odsp_insight_list": {
							Type:     schema.TypeList,
							Optional: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									// Required

									// Optional
									"insight_type": {
										Type:     schema.TypeString,
										Optional: true,
										Computed: true,
									},
									"retention_period_in_days": {
										Type:     schema.TypeInt,
										Optional: true,
										Computed: true,
									},

									// Computed
								},
							},
							DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
								return isOdspInsightDisabled(old, new, d)
							},
						},

						// Computed
					},
				},
			},
			"replication_config": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				MinItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						// Required

						// Optional
						"is_rpo_enforced": {
							Type:             schema.TypeBool,
							Optional:         true,
							Computed:         true,
							DiffSuppressFunc: tfresource.Int64StringDiffSuppressFunction,
						},
						"rpo_in_seconds": {
							Type:         schema.TypeString,
							Optional:     true,
							Computed:     true,
							ValidateFunc: tfresource.ValidateInt64TypeString,
						},
					},
				},
			},
			"patch_operations": {
				Type:     schema.TypeList,
				Optional: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						// Required
						"operation": {
							Type:             schema.TypeString,
							Required:         true,
							DiffSuppressFunc: tfresource.EqualIgnoreCaseSuppressDiff,
							ValidateFunc: validation.StringInSlice([]string{
								"INSERT",
								"REMOVE",
							}, true),
						},
						"selection": {
							Type:     schema.TypeString,
							Required: true,
						},

						// Optional
						"value": {
							Type:             schema.TypeMap,
							Optional:         true,
							DiffSuppressFunc: tfresource.JsonStringDiffSuppressFunction,
						},
						"from": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"position": {
							Type:     schema.TypeString,
							Optional: true,
						},
						"selected_item": {
							Type:     schema.TypeString,
							Optional: true,
						},

						// Computed
					},
				},
			},
			"source": {
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				MaxItems: 1,
				MinItems: 1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						// Required
						"source_type": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ValidateFunc: validation.StringInSlice([]string{
								"BACKUP",
								"DB_SYSTEM",
								"NONE",
								"POINT_IN_TIME_DB_SYSTEM",
							}, true),
						},

						// Optional
						"backup_id": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
						},
						"db_system_id": {
							Type:     schema.TypeString,
							Optional: true,
							Computed: true,
							ForceNew: true,
						},
						"is_having_restore_config_overrides": {
							Type:     schema.TypeBool,
							Optional: true,
							Computed: true,
						},
						"primary_db_system_id": {
							Type:          schema.TypeString,
							Optional:      true,
							ConflictsWith: []string{"apply_change_mode_to_stand_alone"},
						},
						"time_to_restore": {
							Type:             schema.TypeString,
							Optional:         true,
							Computed:         true,
							ForceNew:         true,
							DiffSuppressFunc: tfresource.TimeDiffSuppressFunction,
						},

						// Computed
					},
				},
			},
			"state": {
				Type:             schema.TypeString,
				Optional:         true,
				Computed:         true,
				DiffSuppressFunc: tfresource.EqualIgnoreCaseSuppressDiff,
				ValidateFunc: validation.StringInSlice([]string{
					string(oci_psql.DbSystemLifecycleStateInactive),
					string(oci_psql.DbSystemLifecycleStateActive),
				}, true),
			},
			"system_type": {
				Type:     schema.TypeString,
				Optional: true,
				Computed: true,
				ForceNew: true,
			},
			"upgrade_options": {
				Type:        schema.TypeList,
				Optional:    true,
				Description: "Optional post-upgrade operations, applied only when db_version changes and allow_major_version_upgrade is true. If omitted or empty, verification and vacuum are skipped.",
				Elem: &schema.Schema{
					Type: schema.TypeString,
					ValidateFunc: validation.StringInSlice([]string{
						"RUN_POST_UPGRADE_VERIFICATION",
						"RUN_POST_UPGRADE_VACUUM",
					}, false),
				},
			},

			// Computed
			"admin_username": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"instances": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						// Required

						// Optional

						// Computed
						"availability_domain": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"description": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"display_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"lifecycle_details": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"state": {
							Type:     schema.TypeString,
							Computed: true,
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
				},
			},
			"kerberos_auth_details": {
				Type:     schema.TypeList,
				Optional: true,
				MaxItems: 1,
				MinItems: 1,
				DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
					return isKerberosDisabled(old, new, d)
				},
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						// Optional
						"backup_credentials": {
							Type:     schema.TypeList,
							Optional: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									// Required

									// Optional
									"keytab_secret_id": {
										Type:     schema.TypeString,
										Optional: true,
									},
									"keytab_secret_version": {
										Type:             schema.TypeString,
										Optional:         true,
										ValidateFunc:     tfresource.ValidateInt64TypeString,
										DiffSuppressFunc: tfresource.Int64StringDiffSuppressFunction,
									},
									"realm_name": {
										Type:     schema.TypeString,
										Optional: true,
									},

									// Computed
								},
							},
							DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
								return isKerberosDisabled(old, new, d)
							},
						},
						"credentials": {
							Type:     schema.TypeList,
							Optional: true,
							Elem: &schema.Resource{
								Schema: map[string]*schema.Schema{
									// Required

									// Optional
									"keytab_secret_id": {
										Type:     schema.TypeString,
										Optional: true,
									},
									"keytab_secret_version": {
										Type:             schema.TypeString,
										Optional:         true,
										ValidateFunc:     tfresource.ValidateInt64TypeString,
										DiffSuppressFunc: tfresource.Int64StringDiffSuppressFunction,
									},
									"realm_name": {
										Type:     schema.TypeString,
										Optional: true,
									},

									// Computed
								},
							},
							DiffSuppressFunc: func(k, old, new string, d *schema.ResourceData) bool {
								return isKerberosDisabled(old, new, d)
							},
						},

						// Required
						"kind": {
							Type:             schema.TypeString,
							Required:         true,
							DiffSuppressFunc: tfresource.EqualIgnoreCaseSuppressDiff,
							ValidateFunc: validation.StringInSlice([]string{
								"DISABLED",
								"ENABLED",
							}, true),
						},
						// Computed
					},
				},
			},
			"lifecycle_details": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"system_role": {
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
}

func psqlDbSystemCustomizeDiff(_ context.Context, d *schema.ResourceDiff, _ interface{}) error {
	if err := psqlDbSystemAutoscalingTimezoneDiff(d); err != nil {
		return err
	}
	if d.Id() == "" || !d.HasChange("db_version") {
		return nil
	}
	// Preserve replacement unless the plan explicitly opts into an upgrade.
	if !d.NewValueKnown("allow_major_version_upgrade") || !psqlDbSystemUpgradeRequested(d) {
		return d.ForceNew("db_version")
	}
	if d.NewValueKnown("db_version") {
		oldVersion, newVersion := d.GetChange("db_version")
		if err := validatePsqlDbSystemUpgradeVersion(oldVersion.(string), newVersion.(string)); err != nil {
			return err
		}
	}
	// The service selects a new default configuration for the target version.
	// Do not carry the old computed configuration into the upgrade request or plan.
	config := d.GetRawConfig()
	if !config.IsNull() && config.GetAttr("config_id").IsNull() {
		return d.SetNewComputed("config_id")
	}
	return nil
}

func psqlDbSystemUpgradeRequested(d interface {
	HasChange(string) bool
	Get(string) interface{}
}) bool {
	allowed, _ := d.Get("allow_major_version_upgrade").(bool)
	return d.HasChange("db_version") && allowed
}

func validatePsqlDbSystemUpgradeVersion(oldVersion, newVersion string) error {
	oldMajor, err := strconv.Atoi(strings.Split(oldVersion, ".")[0])
	if err != nil {
		return fmt.Errorf("cannot determine the current major db_version from %q", oldVersion)
	}
	newMajor, err := strconv.Atoi(newVersion)
	if err != nil || newMajor <= 0 || strconv.Itoa(newMajor) != newVersion {
		return fmt.Errorf("db_version must be a target major version, for example \"17\"")
	}
	if newMajor <= oldMajor {
		return fmt.Errorf("db_version can only be upgraded to a higher major version (current: %s, requested: %s)", oldVersion, newVersion)
	}
	return nil
}

func createPsqlDbSystemWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &PsqlDbSystemResourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).PostgresqlClient()
	var powerOff = false
	if powerState, ok := sync.D.GetOkExists("state"); ok {
		wantedPowerState := oci_psql.DbSystemLifecycleStateEnum(strings.ToUpper(powerState.(string)))
		if wantedPowerState == oci_psql.DbSystemLifecycleStateInactive {
			powerOff = true
		}
	}

	if e := tfresource.CreateResourceWithContext(ctx, d, sync); e != nil {
		return tfresource.HandleDiagError(m, e)
	}

	if powerOff {
		if err := sync.StopDbSystem(ctx); err != nil {
			return tfresource.HandleDiagError(m, err)
		}
		sync.D.Set("state", oci_psql.DbSystemLifecycleStateInactive)
	}
	return nil

}

func readPsqlDbSystemWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &PsqlDbSystemResourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).PostgresqlClient()

	return tfresource.HandleDiagError(m, tfresource.ReadResourceWithContext(ctx, sync))
}

func updatePsqlDbSystemWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &PsqlDbSystemResourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).PostgresqlClient()

	powerOn, powerOff := false, false

	if sync.D.HasChange("state") {
		wantedState := strings.ToUpper(sync.D.Get("state").(string))
		if oci_psql.DbSystemLifecycleStateActive == oci_psql.DbSystemLifecycleStateEnum(wantedState) {
			powerOn = true
		} else if oci_psql.DbSystemLifecycleStateInactive == oci_psql.DbSystemLifecycleStateEnum(wantedState) {
			powerOff = true
		}
	}

	if powerOn {
		if err := sync.StartDbSystem(ctx); err != nil {
			return tfresource.HandleDiagError(m, err)
		}
		sync.D.Set("state", oci_psql.DbSystemLifecycleStateActive)
	}

	if err := tfresource.UpdateResourceWithContext(ctx, d, sync); err != nil {
		return tfresource.HandleDiagError(m, err)
	}

	if powerOff {
		if err := sync.StopDbSystem(ctx); err != nil {
			return tfresource.HandleDiagError(m, err)
		}
		sync.D.Set("state", oci_psql.DbSystemLifecycleStateInactive)
	}

	return nil
}

func deletePsqlDbSystemWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &PsqlDbSystemResourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).PostgresqlClient()
	sync.DisableNotFoundRetries = true

	return tfresource.HandleDiagError(m, tfresource.DeleteResourceWithContext(ctx, d, sync))
}

type PsqlDbSystemResourceCrud struct {
	tfresource.BaseCrud
	Client                 *oci_psql.PostgresqlClient
	Res                    *oci_psql.DbSystem
	PatchResponse          *oci_psql.DbSystem
	DisableNotFoundRetries bool
}

func (s *PsqlDbSystemResourceCrud) ID() string {
	return *s.Res.Id
}

func (s *PsqlDbSystemResourceCrud) CreatedPending() []string {
	return []string{
		string(oci_psql.DbSystemLifecycleStateCreating),
	}
}

func (s *PsqlDbSystemResourceCrud) CreatedTarget() []string {
	return []string{
		string(oci_psql.DbSystemLifecycleStateActive),
		string(oci_psql.DbSystemLifecycleStateNeedsAttention),
	}
}

func (s *PsqlDbSystemResourceCrud) DeletedPending() []string {
	return []string{
		string(oci_psql.DbSystemLifecycleStateDeleting),
	}
}

func (s *PsqlDbSystemResourceCrud) DeletedTarget() []string {
	return []string{
		string(oci_psql.DbSystemLifecycleStateDeleted),
	}
}

func (s *PsqlDbSystemResourceCrud) CreateWithContext(ctx context.Context) error {
	request := oci_psql.CreateDbSystemRequest{}

	if compartmentId, ok := s.D.GetOkExists("compartment_id"); ok {
		tmp := compartmentId.(string)
		request.CompartmentId = &tmp
	}

	if configId, ok := s.D.GetOkExists("config_id"); ok {
		tmp := configId.(string)
		request.ConfigId = &tmp
	}

	if credentials, ok := s.D.GetOkExists("credentials"); ok {
		if tmpList := credentials.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "credentials", 0)
			tmp, err := s.mapToCredentials(fieldKeyFormat)
			if err != nil {
				return err
			}
			request.Credentials = &tmp
		}
	}

	if dbVersion, ok := s.D.GetOkExists("db_version"); ok {
		tmp := dbVersion.(string)
		request.DbVersion = &tmp
	}

	if definedTags, ok := s.D.GetOkExists("defined_tags"); ok {
		convertedDefinedTags, err := tfresource.MapToDefinedTags(definedTags.(map[string]interface{}))
		if err != nil {
			return err
		}
		request.DefinedTags = convertedDefinedTags
	}

	if description, ok := s.D.GetOkExists("description"); ok {
		tmp := description.(string)
		request.Description = &tmp
	}

	if displayName, ok := s.D.GetOkExists("display_name"); ok {
		tmp := displayName.(string)
		request.DisplayName = &tmp
	}

	if freeformTags, ok := s.D.GetOkExists("freeform_tags"); ok {
		request.FreeformTags = tfresource.ObjectMapToStringMap(freeformTags.(map[string]interface{}))
	}

	if instanceCount, ok := s.D.GetOkExists("instance_count"); ok {
		tmp := instanceCount.(int)
		request.InstanceCount = &tmp
	}

	if instanceMemorySizeInGBs, ok := s.D.GetOkExists("instance_memory_size_in_gbs"); ok {
		tmp := instanceMemorySizeInGBs.(int)
		request.InstanceMemorySizeInGBs = &tmp
	}

	if instanceOcpuCount, ok := s.D.GetOkExists("instance_ocpu_count"); ok {
		tmp := instanceOcpuCount.(int)
		request.InstanceOcpuCount = &tmp
	}

	if instancesDetails, ok := s.D.GetOkExists("instances_details"); ok {
		interfaces := instancesDetails.([]interface{})
		tmp := make([]oci_psql.CreateDbInstanceDetails, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "instances_details", stateDataIndex)
			converted, err := s.mapToCreateDbInstanceDetails(fieldKeyFormat)
			if err != nil {
				return err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 || s.D.HasChange("instances_details") {
			request.InstancesDetails = tmp
		}
	}

	if managementPolicy, ok := s.D.GetOkExists("management_policy"); ok {
		if tmpList := managementPolicy.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "management_policy", 0)
			tmp, err := s.mapToManagementPolicyDetails(fieldKeyFormat)
			if err != nil {
				return err
			}
			request.ManagementPolicy = &tmp
		}
	}

	if networkDetails, ok := s.D.GetOkExists("network_details"); ok {
		if tmpList := networkDetails.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "network_details", 0)
			tmp, err := s.mapToNetworkDetails(fieldKeyFormat)
			if err != nil {
				return err
			}
			request.NetworkDetails = &tmp
		}
	}

	if odspInsightDetails, ok := s.D.GetOkExists("odsp_insight_details"); ok {
		if tmpList := odspInsightDetails.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "odsp_insight_details", 0)
			tmp, err := s.mapToOdspInsightDetails(fieldKeyFormat)
			if err != nil {
				return err
			}
			request.OdspInsightDetails = tmp
		}
	}

	if replicationConfig, ok := s.D.GetOkExists("replication_config"); ok {
		if tmpList := replicationConfig.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "replication_config", 0)
			tmp, err := s.mapToCreateReplicationConfigDetails(fieldKeyFormat)
			if err != nil {
				return err
			}
			request.ReplicationConfig = &tmp
		}
	}

	if shape, ok := s.D.GetOkExists("shape"); ok {
		tmp := normalizeShape(shape.(string))
		request.Shape = &tmp
	}

	if source, ok := s.D.GetOkExists("source"); ok {
		if tmpList := source.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "source", 0)
			tmp, err := s.mapToSourceDetails(fieldKeyFormat)
			if err != nil {
				return err
			}
			request.Source = tmp
		}
	}

	if storageDetails, ok := s.D.GetOkExists("storage_details"); ok {
		if tmpList := storageDetails.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "storage_details", 0)
			tmp, err := s.mapToStorageDetails(fieldKeyFormat)
			if err != nil {
				return err
			}
			request.StorageDetails = tmp
		}
	}

	if systemType, ok := s.D.GetOkExists("system_type"); ok {
		request.SystemType = oci_psql.DbSystemSystemTypeEnum(systemType.(string))
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "psql")

	response, err := s.Client.CreateDbSystem(ctx, request)
	if err != nil {
		return err
	}

	workId := response.OpcWorkRequestId
	var identifier *string
	identifier = response.Id
	if identifier != nil {
		s.D.SetId(*identifier)
	}
	return s.getDbSystemFromWorkRequest(ctx, workId, tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "psql"), oci_psql.ActionTypeCreated, s.D.Timeout(schema.TimeoutCreate))
}

func (s *PsqlDbSystemResourceCrud) Patch(ctx context.Context) error {
	request := oci_psql.PatchDbSystemRequest{}

	tmp := s.D.Id()
	request.DbSystemId = &tmp

	if patchOperations, ok := s.D.GetOkExists("patch_operations"); ok {

		interfaces := patchOperations.([]interface{})
		tmp := make([]oci_psql.PatchInstruction, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "patch_operations", stateDataIndex)
			converted, err := s.mapToPatchInstruction(fieldKeyFormat)
			if err != nil {
				return err
			}
			tmp[i] = converted
		}
		if len(tmp) != 0 {
			request.Items = tmp
		} else {
			return nil
		}
	}

	if len(request.Items) == 0 && !s.D.HasChange("instance_count") {
		return nil
	}

	//Check if instance count has changed when applying patch operation
	if (len(request.Items) != 0 && !s.D.HasChange("instance_count")) || (len(request.Items) == 0 && s.D.HasChange("instance_count")) {
		return fmt.Errorf("please update the instance count of the dbSystem while doing a patch operation to add/remove replica")
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "psql")
	response, err := s.Client.PatchDbSystem(ctx, request)
	if err != nil {
		return err
	}

	workId := response.OpcWorkRequestId
	return s.getDbSystemFromWorkRequest(ctx, workId, tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "psql"), oci_psql.ActionTypeCreated, s.D.Timeout(schema.TimeoutCreate))
}

func (s *PsqlDbSystemResourceCrud) getDbSystemFromWorkRequest(ctx context.Context, workId *string, retryPolicy *oci_common.RetryPolicy,
	actionTypeEnum oci_psql.ActionTypeEnum, timeout time.Duration) error {

	// Wait until it finishes
	dbSystemId, err := dbSystemWaitForWorkRequest(ctx, workId, "dbsystem",
		actionTypeEnum, timeout, s.DisableNotFoundRetries, s.Client)

	if err != nil {
		return err
	}
	s.D.SetId(*dbSystemId)

	return s.GetWithContext(ctx)
}

func dbSystemWorkRequestShouldRetryFunc(timeout time.Duration) func(response oci_common.OCIOperationResponse) bool {
	startTime := time.Now()
	stopTime := startTime.Add(timeout)
	return func(response oci_common.OCIOperationResponse) bool {

		// Stop after timeout has elapsed
		if time.Now().After(stopTime) {
			return false
		}

		// Make sure we stop on default rules
		if tfresource.ShouldRetry(response, false, "psql", startTime) {
			return true
		}

		// Only stop if the time Finished is set
		if workRequestResponse, ok := response.Response.(oci_psql.GetWorkRequestResponse); ok {
			return workRequestResponse.TimeFinished == nil
		}
		return false
	}
}

func dbSystemWaitForWorkRequest(ctx context.Context, wId *string, entityType string, action oci_psql.ActionTypeEnum,
	timeout time.Duration, disableFoundRetries bool, client *oci_psql.PostgresqlClient) (*string, error) {
	retryPolicy := tfresource.GetRetryPolicy(disableFoundRetries, "psql")
	retryPolicy.ShouldRetryOperation = dbSystemWorkRequestShouldRetryFunc(timeout)

	response := oci_psql.GetWorkRequestResponse{}
	stateConf := &retry.StateChangeConf{
		Pending: []string{
			string(oci_psql.OperationStatusInProgress),
			string(oci_psql.OperationStatusAccepted),
			string(oci_psql.OperationStatusCanceling),
		},
		Target: []string{
			string(oci_psql.OperationStatusSucceeded),
			string(oci_psql.OperationStatusFailed),
			string(oci_psql.OperationStatusCanceled),
		},
		Refresh: func() (interface{}, string, error) {
			var err error
			response, err = client.GetWorkRequest(ctx,
				oci_psql.GetWorkRequestRequest{
					WorkRequestId: wId,
					RequestMetadata: oci_common.RequestMetadata{
						RetryPolicy: retryPolicy,
					},
				})
			wr := &response.WorkRequest
			return wr, string(wr.Status), err
		},
		Timeout: timeout,
	}
	if _, e := stateConf.WaitForStateContext(ctx); e != nil {
		return nil, e
	}

	var identifier *string
	// The work request response contains an array of objects that finished the operation
	for _, res := range response.Resources {
		if strings.Contains(strings.ToLower(*res.EntityType), entityType) {
			identifier = res.Identifier
			break
		}
	}

	// The workrequest may have failed, check for errors if identifier is not found or work failed or got cancelled
	if identifier == nil || response.Status == oci_psql.OperationStatusFailed || response.Status == oci_psql.OperationStatusCanceled {
		return nil, getErrorFromPsqlDbSystemWorkRequest(ctx, client, wId, retryPolicy, entityType, action)
	}

	return identifier, nil
}

func getErrorFromPsqlDbSystemWorkRequest(ctx context.Context, client *oci_psql.PostgresqlClient, workId *string, retryPolicy *oci_common.RetryPolicy, entityType string, action oci_psql.ActionTypeEnum) error {
	response, err := client.ListWorkRequestErrors(ctx,
		oci_psql.ListWorkRequestErrorsRequest{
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

	workRequestErr := fmt.Errorf("work request did not succeed, workId: %s, entity: %s, action: %s. Message: %s", *workId, entityType, action, errorMessage)

	return workRequestErr
}

func (s *PsqlDbSystemResourceCrud) GetWithContext(ctx context.Context) error {
	request := oci_psql.GetDbSystemRequest{}

	tmp := s.D.Id()
	request.DbSystemId = &tmp

	if excludedFields, ok := s.D.GetOkExists("excluded_fields"); ok {
		interfaces := excludedFields.([]interface{})
		tmp := make([]oci_psql.GetDbSystemExcludedFieldsEnum, len(interfaces))
		for i := range interfaces {
			if interfaces[i] != nil {
				tmp[i] = interfaces[i].(oci_psql.GetDbSystemExcludedFieldsEnum)
			}
		}
		if len(tmp) != 0 || s.D.HasChange("excluded_fields") {
			request.ExcludedFields = tmp
		}
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "psql")

	response, err := s.Client.GetDbSystem(ctx, request)
	if err != nil {
		return err
	}

	s.Res = &response.DbSystem
	return nil
}

func (s *PsqlDbSystemResourceCrud) UpdateWithContext(ctx context.Context) error {
	upgrading := psqlDbSystemUpgradeRequested(s.D)
	if s.D.HasChange("db_version") && !upgrading {
		return fmt.Errorf("db_version changes require allow_major_version_upgrade = true for an in-place update; otherwise the database system must be replaced")
	}
	if upgrading {
		if err := s.UpgradeDbSystem(ctx); err != nil {
			return err
		}
	}

	if s.isStandaloneToWarmStandbyConversion() {
		err := s.convertStandaloneToWarmStandbyConversion(ctx)
		if err != nil {
			return err
		}
	} else if s.isWarmStandbyToStandaloneConversion() {
		err := s.convertWarmStandbyToStandaloneConversion(ctx)
		if err != nil {
			return err
		}
	}

	if _, ok := s.D.GetOkExists("credentials"); ok && s.D.HasChange("credentials") {
		err := s.ResetMasterUserPassword(ctx)
		if err != nil {
			return err
		}
	}
	if compartment, ok := s.D.GetOkExists("compartment_id"); ok && s.D.HasChange("compartment_id") {
		oldRaw, newRaw := s.D.GetChange("compartment_id")
		if newRaw != "" && oldRaw != "" {
			err := s.updateCompartment(ctx, compartment)
			if err != nil {
				return err
			}
		}
	}
	request := oci_psql.UpdateDbSystemRequest{}

	if configId, ok := s.D.GetOkExists("config_id"); ok && s.D.HasChange("config_id") && !upgrading {
		configRequest := oci_psql.UpdateDbConfigParams{}

		tmp := configId.(string)
		configRequest.ConfigId = &tmp

		if applyConfig, ok := s.D.GetOkExists("apply_config"); ok {
			configRequest.ApplyConfig = oci_psql.UpdateDbConfigParamsApplyConfigEnum(applyConfig.(string))
		} else {
			configRequest.ApplyConfig = oci_psql.UpdateDbConfigParamsApplyConfigReload
		}

		request.DbConfigurationParams = &configRequest
	}

	tmp := s.D.Id()
	request.DbSystemId = &tmp

	if definedTags, ok := s.D.GetOkExists("defined_tags"); ok && s.D.HasChange("defined_tags") {
		convertedDefinedTags, err := tfresource.MapToDefinedTags(definedTags.(map[string]interface{}))
		if err != nil {
			return err
		}
		request.DefinedTags = convertedDefinedTags
	}

	if description, ok := s.D.GetOkExists("description"); ok && s.D.HasChange("description") {
		tmp := description.(string)
		request.Description = &tmp
	}

	if displayName, ok := s.D.GetOkExists("display_name"); ok && s.D.HasChange("display_name") {
		tmp := displayName.(string)
		request.DisplayName = &tmp
	}

	if freeformTags, ok := s.D.GetOkExists("freeform_tags"); ok && s.D.HasChange("freeform_tags") {
		request.FreeformTags = tfresource.ObjectMapToStringMap(freeformTags.(map[string]interface{}))
	}

	if instanceMemorySizeInGBs, ok := s.D.GetOkExists("instance_memory_size_in_gbs"); ok && s.D.HasChange("instance_memory_size_in_gbs") {
		tmp := instanceMemorySizeInGBs.(int)
		request.InstanceMemorySizeInGBs = &tmp
	}

	if instanceOcpuCount, ok := s.D.GetOkExists("instance_ocpu_count"); ok && s.D.HasChange("instance_ocpu_count") {
		tmp := instanceOcpuCount.(int)
		request.InstanceOcpuCount = &tmp
	}

	if kerberosAuthDetails, ok := s.D.GetOkExists("kerberos_auth_details"); ok && s.D.HasChange("kerberos_auth_details") {
		if tmpList := kerberosAuthDetails.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "kerberos_auth_details", 0)
			oldVal, newVal := s.D.GetChange(fmt.Sprintf(fieldKeyFormat, "kind"))
			if oldVal == "ENABLED" && newVal == "" {
				s.D.Set("kerberos_auth_details.kind", "DISABLED")
			}
			tmp, err := s.mapToKerberosAuthDetails(fieldKeyFormat)
			if err != nil {
				return err
			}
			request.KerberosAuthDetails = tmp
		} else {
			var baseObject oci_psql.KerberosAuthDetails
			details := oci_psql.DisabledKerberosAuthDetails{}
			baseObject = details
			request.KerberosAuthDetails = baseObject
		}
	}

	if managementPolicy, ok := s.D.GetOkExists("management_policy"); ok && s.D.HasChange("management_policy") {
		if tmpList := managementPolicy.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "management_policy", 0)
			tmp, err := s.mapToManagementPolicyDetails(fieldKeyFormat)
			if err != nil {
				return err
			}
			request.ManagementPolicy = &tmp
		}
	}

	if networkDetails, ok := s.D.GetOkExists("network_details"); ok && s.D.HasChange("network_details") {
		if tmpList := networkDetails.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "network_details", 0)
			tmp, err := s.mapToUpdateNetworkDetails(fieldKeyFormat)
			if err != nil {
				return err
			}
			request.NetworkDetails = &tmp
		}
	}

	if odspInsightDetails, ok := s.D.GetOkExists("odsp_insight_details"); ok && s.D.HasChange("odsp_insight_details") {
		if tmpList := odspInsightDetails.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "odsp_insight_details", 0)
			oldVal, newVal := s.D.GetChange(fmt.Sprintf(fieldKeyFormat, "kind"))
			if oldVal == "ENABLED" && newVal == "" {
				s.D.Set("odsp_insight_details.kind", "DISABLED")
			}
			tmp, err := s.mapToOdspInsightDetails(fieldKeyFormat)
			if err != nil {
				return err
			}
			request.OdspInsightDetails = tmp
		} else {
			var baseObject oci_psql.OdspInsightDetails
			details := oci_psql.DisabledInsightDetails{}
			baseObject = details
			request.OdspInsightDetails = baseObject
		}
	}

	if replicationConfig, ok := s.D.GetOkExists("replication_config"); ok && s.D.HasChange("replication_config") {
		if tmpList := replicationConfig.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "replication_config", 0)
			tmp, err := s.mapToUpdateReplicationConfigDetails(fieldKeyFormat)
			if err != nil {
				return err
			}
			request.ReplicationConfig = &tmp
		}
	}

	if shape, ok := s.D.GetOkExists("shape"); ok && s.D.HasChange("shape") {
		tmp := normalizeShape(shape.(string))
		request.Shape = &tmp
	}

	if s.D.HasChange("shape") || s.D.HasChange("instance_ocpu_count") || s.D.HasChange("instance_memory_size_in_gbs") {
		if shape, ok := s.D.GetOkExists("shape"); ok {
			tmp := normalizeShape(shape.(string))
			request.Shape = &tmp
		}
		if instanceOcpuCount, ok := s.D.GetOkExists("instance_ocpu_count"); ok {
			tmp := instanceOcpuCount.(int)
			request.InstanceOcpuCount = &tmp
		}
		if instanceMemorySizeInGBs, ok := s.D.GetOkExists("instance_memory_size_in_gbs"); ok {
			tmp := instanceMemorySizeInGBs.(int)
			request.InstanceMemorySizeInGBs = &tmp
		}
		configId, hasConfig := s.D.GetOkExists("config_id")
		if upgrading && s.Res != nil && s.Res.ConfigId != nil {
			// A computed config_id is unknown in the plan; use the configuration
			// returned by the completed upgrade for the subsequent resize.
			configId, hasConfig = *s.Res.ConfigId, true
		}
		if hasConfig {
			configRequest := oci_psql.UpdateDbConfigParams{}

			tmp := configId.(string)
			configRequest.ConfigId = &tmp

			if applyConfig, ok := s.D.GetOkExists("apply_config"); ok {
				configRequest.ApplyConfig = oci_psql.UpdateDbConfigParamsApplyConfigEnum(applyConfig.(string))
			} else {
				configRequest.ApplyConfig = oci_psql.UpdateDbConfigParamsApplyConfigReload
			}
			request.DbConfigurationParams = &configRequest
		}
	}

	if storageDetails, ok := s.D.GetOkExists("storage_details"); ok && s.D.HasChange("storage_details") {
		if tmpList := storageDetails.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "storage_details", 0)
			tmp, err := s.mapToUpdateStorageDetailsParams(fieldKeyFormat)
			if err != nil {
				return err
			}
			request.StorageDetails = &tmp
		}
	}

	// Upgrade-only and options-only changes do not need a second update operation.
	if reflect.DeepEqual(request.UpdateDbSystemDetails, oci_psql.UpdateDbSystemDetails{}) {
		if err := s.GetWithContext(ctx); err != nil {
			return err
		}
		return s.Patch(ctx)
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "psql")

	response, err := s.Client.UpdateDbSystem(ctx, request)
	if err != nil {
		return err
	}

	workId := response.OpcWorkRequestId
	err = s.getDbSystemFromWorkRequest(ctx, workId, tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "psql"), oci_psql.ActionTypeInProgress, s.D.Timeout(schema.TimeoutUpdate))
	if err != nil {
		return err
	}
	err = s.Patch(ctx)
	if err != nil {
		log.Printf("[ERROR] Failed to execute Patch operation: %v", err)
		return err
	}
	return nil
}

func (s *PsqlDbSystemResourceCrud) DeleteWithContext(ctx context.Context) error {
	request := oci_psql.DeleteDbSystemRequest{}

	tmp := s.D.Id()
	request.DbSystemId = &tmp

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "psql")

	response, err := s.Client.DeleteDbSystem(ctx, request)
	if err != nil {
		return err
	}

	workId := response.OpcWorkRequestId
	// Wait until it finishes
	_, delWorkRequestErr := dbSystemWaitForWorkRequest(ctx, workId, "dbsystem",
		oci_psql.ActionTypeDeleted, s.D.Timeout(schema.TimeoutDelete), s.DisableNotFoundRetries, s.Client)
	return delWorkRequestErr
}

func (s *PsqlDbSystemResourceCrud) SetData() error {
	if s.Res.AdminUsername != nil {
		s.D.Set("admin_username", *s.Res.AdminUsername)
	}

	if s.Res.CompartmentId != nil {
		s.D.Set("compartment_id", *s.Res.CompartmentId)
	}

	if s.Res.ConfigId != nil {
		s.D.Set("config_id", *s.Res.ConfigId)
	}

	if s.Res.DbVersion != nil {
		parts := strings.Split(*s.Res.DbVersion, ".")
		s.D.Set("db_version", parts[0])
	}

	if s.Res.DefinedTags != nil {
		s.D.Set("defined_tags", tfresource.DefinedTagsToMap(s.Res.DefinedTags))
	}

	if s.Res.Description != nil {
		s.D.Set("description", *s.Res.Description)
	}

	if s.Res.DisplayName != nil {
		s.D.Set("display_name", *s.Res.DisplayName)
	}

	s.D.Set("freeform_tags", s.Res.FreeformTags)

	if s.Res.InstanceCount != nil {
		s.D.Set("instance_count", *s.Res.InstanceCount)
	}

	if s.Res.InstanceMemorySizeInGBs != nil {
		s.D.Set("instance_memory_size_in_gbs", *s.Res.InstanceMemorySizeInGBs)
	}

	if s.Res.InstanceOcpuCount != nil {
		s.D.Set("instance_ocpu_count", *s.Res.InstanceOcpuCount)
	}

	instances := []interface{}{}
	for _, item := range s.Res.Instances {
		instances = append(instances, DbInstanceToMap(item))
	}
	s.D.Set("instances", instances)

	if s.Res.LifecycleDetails != nil {
		s.D.Set("lifecycle_details", *s.Res.LifecycleDetails)
	}

	if s.Res.ManagementPolicy != nil {
		s.D.Set("management_policy", []interface{}{ManagementPolicyToMap(s.Res.ManagementPolicy)})
	} else {
		s.D.Set("management_policy", nil)
	}

	if s.Res.NetworkDetails != nil {
		s.D.Set("network_details", []interface{}{NetworkDetailsToMap(s.Res.NetworkDetails, false)})
	} else {
		s.D.Set("network_details", nil)
	}

	if s.Res.OdspInsightDetails != nil {
		odspInsightDetailsArray := []interface{}{}
		if odspInsightDetailsMap := OdspInsightDetailsToMap(&s.Res.OdspInsightDetails); odspInsightDetailsMap != nil {
			odspInsightDetailsArray = append(odspInsightDetailsArray, odspInsightDetailsMap)
		}
		s.D.Set("odsp_insight_details", odspInsightDetailsArray)
	} else {
		s.D.Set("odsp_insight_details", nil)
	}

	if s.Res.ReplicationConfig != nil {
		s.D.Set("replication_config", []interface{}{ReplicationConfigToMap(s.Res.ReplicationConfig)})
	} else {
		s.D.Set("replication_config", nil)
	}

	if s.Res.Shape != nil {
		shape := "PostgreSQL." + *s.Res.Shape + "." + strconv.Itoa(*s.Res.InstanceOcpuCount) + "." + strconv.Itoa(*s.Res.InstanceMemorySizeInGBs) + "GB"

		if s.Res.ConfigId != nil {
			if s.isFlexibleConfig(s.Res.ConfigId) {
				shape = "PostgreSQL." + strings.TrimSuffix(*s.Res.Shape, "."+strconv.Itoa(*s.Res.InstanceOcpuCount)+"."+strconv.Itoa(*s.Res.InstanceMemorySizeInGBs)+"GB")
			}
		}
		s.D.Set("shape", shape)
	}

	if s.Res.Source != nil {
		sourceArray := []interface{}{}
		if sourceMap := SourceDetailsToMap(&s.Res.Source); sourceMap != nil {
			sourceArray = append(sourceArray, sourceMap)
		}
		s.D.Set("source", sourceArray)
		if isWarmStandby(&s.Res.Source) {
			s.D.Set("apply_change_mode_to_stand_alone", nil)
		}
	} else {
		s.D.Set("source", nil)
	}

	if s.Res.KerberosAuthDetails != nil {
		kerberosAuthDetailsArray := []interface{}{}
		if kerberosAuthDetailsMap := KerberosAuthDetailsToMap(&s.Res.KerberosAuthDetails); kerberosAuthDetailsMap != nil {
			kerberosAuthDetailsArray = append(kerberosAuthDetailsArray, kerberosAuthDetailsMap)
		}
		s.D.Set("kerberos_auth_details", kerberosAuthDetailsArray)
	} else {
		s.D.Set("kerberos_auth_details", nil)
	}

	s.D.Set("state", s.Res.LifecycleState)

	if s.Res.StorageDetails != nil {
		storageDetailsArray := []interface{}{}
		if storageDetailsMap := StorageDetailsToMap(&s.Res.StorageDetails); storageDetailsMap != nil {
			storageDetailsArray = append(storageDetailsArray, storageDetailsMap)
		}
		s.D.Set("storage_details", storageDetailsArray)
	} else {
		s.D.Set("storage_details", nil)
	}

	s.D.Set("system_role", s.Res.SystemRole)

	if s.Res.SystemTags != nil {
		s.D.Set("system_tags", tfresource.SystemTagsToMap(s.Res.SystemTags))
	}

	s.D.Set("system_type", s.Res.SystemType)

	if s.Res.TimeCreated != nil {
		s.D.Set("time_created", s.Res.TimeCreated.String())
	}

	if s.Res.TimeUpdated != nil {
		s.D.Set("time_updated", s.Res.TimeUpdated.String())
	}
	return nil
}

func (s *PsqlDbSystemResourceCrud) StartDbSystem(ctx context.Context) error {
	request := oci_psql.StartDbSystemRequest{}

	if configId, ok := s.D.GetOkExists("config_id"); ok {
		tmp := configId.(string)
		if psqlDbSystemUpgradeRequested(s.D) {
			// Start the old version before applying the target configuration in UpgradeDbSystem.
			oldConfig, _ := s.D.GetChange("config_id")
			tmp = oldConfig.(string)
		}
		if tmp != "" {
			request.ConfigId = &tmp
		}
	}

	idTmp := s.D.Id()
	request.DbSystemId = &idTmp

	if instanceMemorySizeInGBs, ok := s.D.GetOkExists("instance_memory_size_in_gbs"); ok {
		tmp := instanceMemorySizeInGBs.(int)
		request.InstanceMemorySizeInGBs = &tmp
	}

	if instanceOcpuCount, ok := s.D.GetOkExists("instance_ocpu_count"); ok {
		tmp := instanceOcpuCount.(int)
		request.InstanceOcpuCount = &tmp
	}

	if shape, ok := s.D.GetOkExists("shape"); ok {
		tmp := shape.(string)
		request.Shape = &tmp
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "psql")

	_, err := s.Client.StartDbSystem(ctx, request)
	if err != nil {
		return err
	}

	retentionPolicyFunc := func() bool { return s.Res.LifecycleState == oci_psql.DbSystemLifecycleStateActive }
	return tfresource.WaitForResourceConditionWithContext(ctx, s, retentionPolicyFunc, s.D.Timeout(schema.TimeoutUpdate))
}

func (s *PsqlDbSystemResourceCrud) StopDbSystem(ctx context.Context) error {
	request := oci_psql.StopDbSystemRequest{}

	idTmp := s.D.Id()
	request.DbSystemId = &idTmp

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "psql")

	_, err := s.Client.StopDbSystem(ctx, request)
	if err != nil {
		return err
	}

	retentionPolicyFunc := func() bool { return s.Res.LifecycleState == oci_psql.DbSystemLifecycleStateInactive }
	return tfresource.WaitForResourceConditionWithContext(ctx, s, retentionPolicyFunc, s.D.Timeout(schema.TimeoutUpdate))
}

func (s *PsqlDbSystemResourceCrud) UpgradeDbSystem(ctx context.Context) error {
	if !psqlDbSystemUpgradeRequested(s.D) {
		return fmt.Errorf("an in-place upgrade requires changing db_version and setting allow_major_version_upgrade = true")
	}
	oldVersion, newVersion := s.D.GetChange("db_version")
	if err := validatePsqlDbSystemUpgradeVersion(oldVersion.(string), newVersion.(string)); err != nil {
		return err
	}
	request := oci_psql.UpgradeDbSystemRequest{}

	// Omit a configuration carried over only from state so the service can choose
	// a new default. Explicit configurations must be validated by the service.
	configConfigured := false
	if config := s.D.GetRawConfig(); !config.IsNull() {
		configConfigured = !config.GetAttr("config_id").IsNull()
	}
	if configId, ok := s.D.GetOk("config_id"); ok && (configConfigured || s.D.HasChange("config_id")) {
		tmp := configId.(string)
		request.ConfigId = &tmp
	}

	idTmp := s.D.Id()
	request.DbSystemId = &idTmp

	if dbVersion, ok := s.D.GetOkExists("db_version"); ok {
		tmp := dbVersion.(string)
		request.DbVersion = &tmp
	}

	if upgradeOptions, ok := s.D.GetOkExists("upgrade_options"); ok {
		interfaces := upgradeOptions.([]interface{})
		tmp := make([]oci_psql.UpgradeDbSystemDetailsOptionsEnum, len(interfaces))
		for i := range interfaces {
			if interfaces[i] != nil {
				tmp[i] = oci_psql.UpgradeDbSystemDetailsOptionsEnum(interfaces[i].(string))
			}
		}
		if len(tmp) != 0 || s.D.HasChange("upgrade_options") {
			request.Options = tmp
		}
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "psql")

	response, err := s.Client.UpgradeDbSystem(ctx, request)
	if err != nil {
		return err
	}
	if response.OpcWorkRequestId == nil || *response.OpcWorkRequestId == "" {
		return fmt.Errorf("UpgradeDbSystem response is missing opc-work-request-id")
	}

	return s.getDbSystemFromWorkRequest(ctx, response.OpcWorkRequestId, request.RequestMetadata.RetryPolicy,
		oci_psql.ActionTypeUpdated, s.D.Timeout(schema.TimeoutUpdate))
}

func (s *PsqlDbSystemResourceCrud) ResetMasterUserPassword(ctx context.Context) error {
	request := oci_psql.ResetMasterUserPasswordRequest{}

	idTmp := s.D.Id()
	request.DbSystemId = &idTmp

	if credentials, ok := s.D.GetOkExists("credentials"); ok && s.D.HasChange("credentials") {
		if tmpList := credentials.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "credentials", 0)
			if _, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "password_details")); ok && s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "password_details")) {
				fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "password_details"), 0)
				tmp, err := s.mapToPasswordDetails(fieldKeyFormatNextLevel)
				if err != nil {
					return err
				}
				request.PasswordDetails = tmp
			}
		}
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "psql")

	_, err := s.Client.ResetMasterUserPassword(ctx, request)
	if err != nil {
		return err
	}

	if waitErr := tfresource.WaitForUpdatedStateWithContext(ctx, s.D, s); waitErr != nil {
		return waitErr
	}

	return nil
}

func (s *PsqlDbSystemResourceCrud) mapToAutoscalingExecutionSchedule(fieldKeyFormat string) (oci_psql.AutoscalingExecutionSchedule, error) {
	result := oci_psql.AutoscalingExecutionSchedule{}

	if expression, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "expression")); ok {
		tmp := expression.(string)
		result.Expression = &tmp
	}

	if timezone, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "timezone")); ok {
		tmp := timezone.(string)
		result.Timezone = &tmp
	}

	return result, nil
}

func AutoscalingExecutionScheduleToMap(obj *oci_psql.AutoscalingExecutionSchedule) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.Expression != nil {
		result["expression"] = string(*obj.Expression)
	}

	if obj.Timezone != nil {
		result["timezone"] = string(*obj.Timezone)
	}

	return result
}

func (s *PsqlDbSystemResourceCrud) mapToAutoscalingMetric(fieldKeyFormat string) (oci_psql.AutoscalingMetric, error) {
	result := oci_psql.AutoscalingMetric{}

	if name, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "name")); ok {
		result.Name = oci_psql.AutoscalingMetricNameEnum(name.(string))
	}

	if source, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "source")); ok {
		result.Source = oci_psql.AutoscalingMetricSourceEnum(source.(string))
	}

	return result, nil
}

func AutoscalingMetricToMap(obj *oci_psql.AutoscalingMetric) map[string]interface{} {
	result := map[string]interface{}{}

	result["name"] = string(obj.Name)

	result["source"] = string(obj.Source)

	return result
}

func (s *PsqlDbSystemResourceCrud) mapToAutoscalingPolicy(fieldKeyFormat string) (oci_psql.AutoscalingPolicy, error) {
	result := oci_psql.AutoscalingPolicy{}

	if isEnabled, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "is_enabled")); ok {
		tmp := isEnabled.(bool)
		result.IsEnabled = &tmp
	}

	if targets, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "targets")); ok {
		interfaces := targets.([]interface{})
		tmp := make([]oci_psql.AutoscalingTarget, len(interfaces))
		for i := range interfaces {
			stateDataIndex := i
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "targets"), stateDataIndex)
			converted, err := s.mapToAutoscalingTarget(fieldKeyFormatNextLevel)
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

func AutoscalingPolicyToMap(obj *oci_psql.AutoscalingPolicy) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.IsEnabled != nil {
		result["is_enabled"] = bool(*obj.IsEnabled)
	}

	targets := []interface{}{}
	for _, item := range obj.Targets {
		targets = append(targets, AutoscalingTargetToMap(item))
	}
	result["targets"] = targets

	return result
}

func (s *PsqlDbSystemResourceCrud) mapToAutoscalingPolicyDetails(fieldKeyFormat string) (oci_psql.AutoscalingPolicyDetails, error) {
	var baseObject oci_psql.AutoscalingPolicyDetails
	//discriminator
	policyTypeRaw, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "policy_type"))
	var policyType string
	if ok {
		policyType = policyTypeRaw.(string)
	} else {
		policyType = "" // default value
	}
	switch strings.ToLower(policyType) {
	case strings.ToLower("SCHEDULED"):
		details := oci_psql.ScheduledAutoscalingPolicy{}
		if executionSchedule, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "execution_schedule")); ok {
			if tmpList := executionSchedule.([]interface{}); len(tmpList) > 0 {
				fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "execution_schedule"), 0)
				tmp, err := s.mapToAutoscalingExecutionSchedule(fieldKeyFormatNextLevel)
				if err != nil {
					return details, fmt.Errorf("unable to convert execution_schedule, encountered error: %v", err)
				}
				details.ExecutionSchedule = &tmp
			}
		}
		if targetCapacity, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "target_capacity")); ok {
			tmp := targetCapacity.(int)
			details.TargetCapacity = &tmp
		}
		if displayName, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "display_name")); ok {
			tmp := displayName.(string)
			details.DisplayName = &tmp
		}
		if isEnabled, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "is_enabled")); ok {
			tmp := isEnabled.(bool)
			details.IsEnabled = &tmp
		}
		baseObject = details
	case strings.ToLower("THRESHOLD"):
		details := oci_psql.ThresholdAutoscalingPolicy{}
		if metric, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "metric")); ok {
			if tmpList := metric.([]interface{}); len(tmpList) > 0 {
				fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "metric"), 0)
				tmp, err := s.mapToAutoscalingMetric(fieldKeyFormatNextLevel)
				if err != nil {
					return details, fmt.Errorf("unable to convert metric, encountered error: %v", err)
				}
				details.Metric = &tmp
			}
		}
		if rules, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "rules")); ok {
			interfaces := rules.([]interface{})
			tmp := make([]oci_psql.AutoscalingThresholdRule, len(interfaces))
			for i := range interfaces {
				stateDataIndex := i
				fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "rules"), stateDataIndex)
				converted, err := s.mapToAutoscalingThresholdRule(fieldKeyFormatNextLevel)
				if err != nil {
					return details, err
				}
				tmp[i] = converted
			}
			if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "rules")) {
				details.Rules = tmp
			}
		}
		if displayName, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "display_name")); ok {
			tmp := displayName.(string)
			details.DisplayName = &tmp
		}
		if isEnabled, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "is_enabled")); ok {
			tmp := isEnabled.(bool)
			details.IsEnabled = &tmp
		}
		baseObject = details
	default:
		return nil, fmt.Errorf("unknown policy_type '%v' was specified", policyType)
	}
	return baseObject, nil
}

func AutoscalingPolicyDetailsToMap(obj oci_psql.AutoscalingPolicyDetails) map[string]interface{} {
	result := map[string]interface{}{}
	switch v := (obj).(type) {
	case oci_psql.ScheduledAutoscalingPolicy:
		result["policy_type"] = "SCHEDULED"

		if v.ExecutionSchedule != nil {
			result["execution_schedule"] = []interface{}{AutoscalingExecutionScheduleToMap(v.ExecutionSchedule)}
		}

		if v.TargetCapacity != nil {
			result["target_capacity"] = int(*v.TargetCapacity)
		}
	case oci_psql.ThresholdAutoscalingPolicy:
		result["policy_type"] = "THRESHOLD"

		if v.Metric != nil {
			result["metric"] = []interface{}{AutoscalingMetricToMap(v.Metric)}
		}

		rules := []interface{}{}
		for _, item := range v.Rules {
			rules = append(rules, AutoscalingThresholdRuleToMap(item))
		}
		result["rules"] = rules
	default:
		log.Printf("[WARN] Received 'policy_type' of unknown type %v", obj)
		return nil
	}

	if displayName := obj.GetDisplayName(); displayName != nil {
		result["display_name"] = *displayName
	}
	if isEnabled := obj.GetIsEnabled(); isEnabled != nil {
		result["is_enabled"] = *isEnabled
	}

	return result
}

func (s *PsqlDbSystemResourceCrud) mapToAutoscalingTarget(fieldKeyFormat string) (oci_psql.AutoscalingTarget, error) {
	var baseObject oci_psql.AutoscalingTarget
	//discriminator
	scalingTargetRaw, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "scaling_target"))
	var scalingTarget string
	if ok {
		scalingTarget = scalingTargetRaw.(string)
	} else {
		scalingTarget = "" // default value
	}
	switch strings.ToLower(scalingTarget) {
	case strings.ToLower("READ_REPLICAS"):
		details := oci_psql.ReadReplicasAutoscalingTarget{}
		if capacity, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "capacity")); ok {
			if tmpList := capacity.([]interface{}); len(tmpList) > 0 {
				fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "capacity"), 0)
				tmp, err := s.mapToReadReplicasAutoscalingTargetCapacity(fieldKeyFormatNextLevel)
				if err != nil {
					return details, fmt.Errorf("unable to convert capacity, encountered error: %v", err)
				}
				details.Capacity = &tmp
			}
		}
		policies := s.D.Get(fmt.Sprintf(fieldKeyFormat, "policies")).([]interface{})
		// The API requires an empty array, rather than null, to clear all policies.
		details.Policies = make([]oci_psql.AutoscalingPolicyDetails, len(policies))
		for i := range policies {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "policies"), i)
			converted, err := s.mapToAutoscalingPolicyDetails(fieldKeyFormatNextLevel)
			if err != nil {
				return details, err
			}
			details.Policies[i] = converted
		}
		baseObject = details
	default:
		return nil, fmt.Errorf("unknown scaling_target '%v' was specified", scalingTarget)
	}
	return baseObject, nil
}

func AutoscalingTargetToMap(obj oci_psql.AutoscalingTarget) map[string]interface{} {
	result := map[string]interface{}{}
	switch v := (obj).(type) {
	case oci_psql.ReadReplicasAutoscalingTarget:
		result["scaling_target"] = "READ_REPLICAS"

		if v.Capacity != nil {
			result["capacity"] = []interface{}{ReadReplicasAutoscalingTargetCapacityToMap(v.Capacity)}
		}

		policies := []interface{}{}
		for _, item := range v.Policies {
			policies = append(policies, AutoscalingPolicyDetailsToMap(item))
		}
		result["policies"] = policies
	default:
		log.Printf("[WARN] Received 'scaling_target' of unknown type %v", obj)
		return nil
	}

	return result
}

func (s *PsqlDbSystemResourceCrud) mapToAutoscalingThresholdRule(fieldKeyFormat string) (oci_psql.AutoscalingThresholdRule, error) {
	result := oci_psql.AutoscalingThresholdRule{}

	if adjustmentCount, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "adjustment_count")); ok {
		tmp := adjustmentCount.(int)
		result.AdjustmentCount = &tmp
	}

	if coolDownInSeconds, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "cool_down_in_seconds")); ok {
		tmp := coolDownInSeconds.(int)
		result.CoolDownInSeconds = &tmp
	}

	if direction, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "direction")); ok {
		result.Direction = oci_psql.AutoscalingThresholdRuleDirectionEnum(direction.(string))
	}

	if evaluationWindowInSeconds, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "evaluation_window_in_seconds")); ok {
		tmp := evaluationWindowInSeconds.(int)
		result.EvaluationWindowInSeconds = &tmp
	}

	if operator, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "operator")); ok {
		result.Operator = oci_psql.AutoscalingThresholdRuleOperatorEnum(operator.(string))
	}

	if threshold, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "threshold")); ok {
		tmp := threshold.(float64)
		result.Threshold = &tmp
	}

	return result, nil
}

func AutoscalingThresholdRuleToMap(obj oci_psql.AutoscalingThresholdRule) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.AdjustmentCount != nil {
		result["adjustment_count"] = int(*obj.AdjustmentCount)
	}

	if obj.CoolDownInSeconds != nil {
		result["cool_down_in_seconds"] = int(*obj.CoolDownInSeconds)
	}

	result["direction"] = string(obj.Direction)

	if obj.EvaluationWindowInSeconds != nil {
		result["evaluation_window_in_seconds"] = int(*obj.EvaluationWindowInSeconds)
	}

	result["operator"] = string(obj.Operator)

	if obj.Threshold != nil {
		result["threshold"] = float64(*obj.Threshold)
	}

	return result
}

func (s *PsqlDbSystemResourceCrud) mapToBackupCopyPolicy(fieldKeyFormat string) (oci_psql.BackupCopyPolicy, error) {
	result := oci_psql.BackupCopyPolicy{}

	if compartmentId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "compartment_id")); ok {
		tmp := compartmentId.(string)
		result.CompartmentId = &tmp
	}

	if kmsKeyIds, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "kms_key_ids")); ok {
		interfaces := kmsKeyIds.([]interface{})
		tmp := make([]string, len(interfaces))
		for i := range interfaces {
			if interfaces[i] != nil {
				tmp[i] = interfaces[i].(string)
			}
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "kms_key_ids")) {
			result.KmsKeyIds = tmp
		}
	}

	if regions, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "regions")); ok {
		interfaces := regions.([]interface{})
		tmp := make([]string, len(interfaces))
		for i := range interfaces {
			if interfaces[i] != nil {
				tmp[i] = interfaces[i].(string)
			}
		}
		if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "regions")) {
			result.Regions = tmp
		}
	}

	if retentionPeriod, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "retention_period")); ok {
		tmp := retentionPeriod.(int)
		result.RetentionPeriod = &tmp
	}

	return result, nil
}

func BackupCopyPolicyToMap(obj *oci_psql.BackupCopyPolicy) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.CompartmentId != nil {
		result["compartment_id"] = string(*obj.CompartmentId)
	}

	result["kms_key_ids"] = obj.KmsKeyIds

	result["regions"] = obj.Regions

	if obj.RetentionPeriod != nil {
		result["retention_period"] = int(*obj.RetentionPeriod)
	}

	return result
}

func (s *PsqlDbSystemResourceCrud) mapToBackupPolicy(fieldKeyFormat string) (oci_psql.BackupPolicy, error) {
	var baseObject oci_psql.BackupPolicy
	//discriminator
	kindRaw, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "kind"))
	var kind string
	if ok {
		kind = kindRaw.(string)
	} else {
		kind = "" // default value
	}
	switch strings.ToLower(kind) {
	case strings.ToLower("DAILY"):
		details := oci_psql.DailyBackupPolicy{}
		if backupStart, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "backup_start")); ok {
			tmp := strings.TrimSuffix(backupStart.(string), " UTC")
			details.BackupStart = &tmp
		}
		if copyPolicy, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "copy_policy")); ok {
			if tmpList := copyPolicy.([]interface{}); len(tmpList) > 0 {
				fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "copy_policy"), 0)
				tmp, err := s.mapToBackupCopyPolicy(fieldKeyFormatNextLevel)
				if err != nil {
					return details, fmt.Errorf("unable to convert copy_policy, encountered error: %v", err)
				}
				details.CopyPolicy = &tmp
			}
		}
		if retentionDays, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "retention_days")); ok {
			tmp := retentionDays.(int)
			details.RetentionDays = &tmp
		}
		baseObject = details
	case strings.ToLower("MONTHLY"):
		details := oci_psql.MonthlyBackupPolicy{}
		if backupStart, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "backup_start")); ok {
			tmp := strings.TrimSuffix(backupStart.(string), " UTC")
			details.BackupStart = &tmp
		}
		if daysOfTheMonth, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "days_of_the_month")); ok {
			interfaces := daysOfTheMonth.([]interface{})
			tmp := make([]int, len(interfaces))
			for i := range interfaces {
				if interfaces[i] != nil {
					tmp[i] = interfaces[i].(int)
				}
			}
			if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "days_of_the_month")) {
				details.DaysOfTheMonth = tmp
			}
		}
		if copyPolicy, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "copy_policy")); ok {
			if tmpList := copyPolicy.([]interface{}); len(tmpList) > 0 {
				fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "copy_policy"), 0)
				tmp, err := s.mapToBackupCopyPolicy(fieldKeyFormatNextLevel)
				if err != nil {
					return details, fmt.Errorf("unable to convert copy_policy, encountered error: %v", err)
				}
				details.CopyPolicy = &tmp
			}
		}
		if retentionDays, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "retention_days")); ok {
			tmp := retentionDays.(int)
			details.RetentionDays = &tmp
		}
		baseObject = details
	case strings.ToLower("NONE"):
		details := oci_psql.NoneBackupPolicy{}
		if copyPolicy, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "copy_policy")); ok {
			if tmpList := copyPolicy.([]interface{}); len(tmpList) > 0 {
				fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "copy_policy"), 0)
				tmp, err := s.mapToBackupCopyPolicy(fieldKeyFormatNextLevel)
				if err != nil {
					return details, fmt.Errorf("unable to convert copy_policy, encountered error: %v", err)
				}
				details.CopyPolicy = &tmp
			}
		}
		baseObject = details
	case strings.ToLower("WEEKLY"):
		details := oci_psql.WeeklyBackupPolicy{}
		if backupStart, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "backup_start")); ok {
			tmp := strings.TrimSuffix(backupStart.(string), " UTC")
			details.BackupStart = &tmp
		}
		if daysOfTheWeek, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "days_of_the_week")); ok {
			interfaces := daysOfTheWeek.([]interface{})
			tmp := make([]oci_psql.WeeklyBackupPolicyDaysOfTheWeekEnum, len(interfaces))
			for i := range interfaces {
				if interfaces[i] != nil {
					str := interfaces[i].(string)

					tmp[i], _ = oci_psql.GetMappingWeeklyBackupPolicyDaysOfTheWeekEnum(str)
				}
			}
			if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "days_of_the_week")) {
				details.DaysOfTheWeek = tmp
			}
		}
		if copyPolicy, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "copy_policy")); ok {
			if tmpList := copyPolicy.([]interface{}); len(tmpList) > 0 {
				fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "copy_policy"), 0)
				tmp, err := s.mapToBackupCopyPolicy(fieldKeyFormatNextLevel)
				if err != nil {
					return details, fmt.Errorf("unable to convert copy_policy, encountered error: %v", err)
				}
				details.CopyPolicy = &tmp
			}
		}
		if retentionDays, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "retention_days")); ok {
			tmp := retentionDays.(int)
			details.RetentionDays = &tmp
		}
		baseObject = details
	default:
		return nil, fmt.Errorf("unknown kind '%v' was specified", kind)
	}
	return baseObject, nil
}

func BackupPolicyToMap(obj *oci_psql.BackupPolicy) map[string]interface{} {
	result := map[string]interface{}{}
	switch v := (*obj).(type) {
	case oci_psql.DailyBackupPolicy:
		result["kind"] = "DAILY"

		if v.BackupStart != nil {
			result["backup_start"] = strings.TrimSuffix(string(*v.BackupStart), " UTC")
		}

		if v.CopyPolicy != nil {
			result["copy_policy"] = []interface{}{BackupCopyPolicyToMap(v.CopyPolicy)}
		}

		if v.RetentionDays != nil {
			result["retention_days"] = int(*v.RetentionDays)
		}
	case oci_psql.MonthlyBackupPolicy:
		result["kind"] = "MONTHLY"

		if v.BackupStart != nil {
			result["backup_start"] = strings.TrimSuffix(string(*v.BackupStart), " UTC")
		}

		result["days_of_the_month"] = v.DaysOfTheMonth
		result["days_of_the_month"] = v.DaysOfTheMonth

		if v.CopyPolicy != nil {
			result["copy_policy"] = []interface{}{BackupCopyPolicyToMap(v.CopyPolicy)}
		}

		if v.RetentionDays != nil {
			result["retention_days"] = int(*v.RetentionDays)
		}
	case oci_psql.NoneBackupPolicy:
		result["kind"] = "NONE"

		if v.CopyPolicy != nil {
			result["copy_policy"] = []interface{}{BackupCopyPolicyToMap(v.CopyPolicy)}
		}

		if v.RetentionDays != nil {
			result["retention_days"] = int(*v.RetentionDays)
		}
	case oci_psql.WeeklyBackupPolicy:
		result["kind"] = "WEEKLY"

		if v.BackupStart != nil {
			result["backup_start"] = strings.TrimSuffix(string(*v.BackupStart), " UTC")
		}

		result["days_of_the_week"] = v.DaysOfTheWeek
		result["days_of_the_week"] = v.DaysOfTheWeek

		if v.CopyPolicy != nil {
			result["copy_policy"] = []interface{}{BackupCopyPolicyToMap(v.CopyPolicy)}
		}

		if v.RetentionDays != nil {
			result["retention_days"] = int(*v.RetentionDays)
		}
	default:
		log.Printf("[WARN] Received 'kind' of unknown type %v", *obj)
		return nil
	}

	return result
}

func (s *PsqlDbSystemResourceCrud) mapToCreateDbInstanceDetails(fieldKeyFormat string) (oci_psql.CreateDbInstanceDetails, error) {
	result := oci_psql.CreateDbInstanceDetails{}

	if description, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "description")); ok {
		tmp := description.(string)
		result.Description = &tmp
	}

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

func CreateDbInstanceDetailsToMap(obj oci_psql.CreateDbInstanceDetails) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.Description != nil {
		result["description"] = string(*obj.Description)
	}

	if obj.DisplayName != nil {
		result["display_name"] = string(*obj.DisplayName)
	}

	if obj.PrivateIp != nil {
		result["private_ip"] = string(*obj.PrivateIp)
	}

	return result
}

func (s *PsqlDbSystemResourceCrud) mapToCreateReplicationConfigDetails(fieldKeyFormat string) (oci_psql.CreateReplicationConfigDetails, error) {
	result := oci_psql.CreateReplicationConfigDetails{}

	_, new := s.D.GetChange("replication_config")
	list, ok := new.([]interface{})

	if !ok || len(list) == 0 {
		log.Printf("!!!! Replication config is removed new")
		tmp := false
		result.IsRpoEnforced = &tmp
	} else if isRpoEnforced, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "is_rpo_enforced")); ok {
		tmp := isRpoEnforced.(bool)
		result.IsRpoEnforced = &tmp
	}

	if rpoInSeconds, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "rpo_in_seconds")); ok {
		tmp := rpoInSeconds.(string)
		tmpInt64, err := strconv.ParseInt(tmp, 10, 64)
		if err != nil {
			return result, fmt.Errorf("unable to convert rpoInSeconds string: %s to an int64 and encountered error: %v", tmp, err)
		}
		result.RpoInSeconds = &tmpInt64
	}

	return result, nil
}

func (s *PsqlDbSystemResourceCrud) mapToUpdateReplicationConfigDetails(fieldKeyFormat string) (oci_psql.UpdateReplicationConfigDetails, error) {
	result := oci_psql.UpdateReplicationConfigDetails{}

	if isRpoEnforced, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "is_rpo_enforced")); ok {
		tmp := isRpoEnforced.(bool)
		result.IsRpoEnforced = &tmp
	}

	if rpoInSeconds, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "rpo_in_seconds")); ok {
		tmp := rpoInSeconds.(string)
		tmpInt64, err := strconv.ParseInt(tmp, 10, 64)
		if err != nil {
			return result, fmt.Errorf("unable to convert rpoInSeconds string: %s to an int64 and encountered error: %v", tmp, err)
		}
		result.RpoInSeconds = &tmpInt64
	}

	return result, nil
}

func ReplicationConfigToMap(obj *oci_psql.ReplicationConfig) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.IsRpoEnforced != nil {
		result["is_rpo_enforced"] = bool(*obj.IsRpoEnforced)
	}

	if obj.RpoInSeconds != nil {
		result["rpo_in_seconds"] = strconv.FormatInt(*obj.RpoInSeconds, 10)
	}

	return result
}

func (s *PsqlDbSystemResourceCrud) mapToCredentials(fieldKeyFormat string) (oci_psql.Credentials, error) {
	result := oci_psql.Credentials{}

	if passwordDetails, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "password_details")); ok {
		if tmpList := passwordDetails.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "password_details"), 0)
			tmp, err := s.mapToPasswordDetails(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert password_details, encountered error: %v", err)
			}
			result.PasswordDetails = tmp
		}
	}

	if username, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "username")); ok {
		tmp := username.(string)
		result.Username = &tmp
	}

	return result, nil
}

func CredentialsToMap(obj *oci_psql.Credentials) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.PasswordDetails != nil {
		passwordDetailsArray := []interface{}{}
		if passwordDetailsMap := PasswordDetailsToMap(&obj.PasswordDetails); passwordDetailsMap != nil {
			passwordDetailsArray = append(passwordDetailsArray, passwordDetailsMap)
		}
		result["password_details"] = passwordDetailsArray
	}

	if obj.Username != nil {
		result["username"] = string(*obj.Username)
	}

	return result
}

func DbInstanceToMap(obj oci_psql.DbInstance) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.AvailabilityDomain != nil {
		result["availability_domain"] = string(*obj.AvailabilityDomain)
	}

	if obj.Description != nil {
		result["description"] = string(*obj.Description)
	}

	if obj.DisplayName != nil {
		result["display_name"] = string(*obj.DisplayName)
	}

	if obj.Id != nil {
		result["id"] = string(*obj.Id)
	}

	if obj.LifecycleDetails != nil {
		result["lifecycle_details"] = string(*obj.LifecycleDetails)
	}

	result["state"] = string(obj.LifecycleState)

	if obj.TimeCreated != nil {
		result["time_created"] = obj.TimeCreated.String()
	}

	if obj.TimeUpdated != nil {
		result["time_updated"] = obj.TimeUpdated.String()
	}

	return result
}

func DbSystemSummaryToMap(obj oci_psql.DbSystemSummary) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.CompartmentId != nil {
		result["compartment_id"] = string(*obj.CompartmentId)
	}

	if obj.ConfigId != nil {
		result["config_id"] = string(*obj.ConfigId)
	}

	if obj.DbVersion != nil {
		result["db_version"] = string(*obj.DbVersion)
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

	if obj.InstanceCount != nil {
		result["instance_count"] = int(*obj.InstanceCount)
	}

	if obj.InstanceMemorySizeInGBs != nil {
		result["instance_memory_size_in_gbs"] = int(*obj.InstanceMemorySizeInGBs)
	}

	if obj.InstanceOcpuCount != nil {
		result["instance_ocpu_count"] = int(*obj.InstanceOcpuCount)
	}

	if obj.LifecycleDetails != nil {
		result["lifecycle_details"] = string(*obj.LifecycleDetails)
	}

	if obj.Shape != nil {
		result["shape"] = string(*obj.Shape)
	}

	result["state"] = string(obj.LifecycleState)

	if obj.SystemTags != nil {
		result["system_tags"] = tfresource.SystemTagsToMap(obj.SystemTags)
	}

	result["system_type"] = string(obj.SystemType)

	if obj.TimeCreated != nil {
		result["time_created"] = obj.TimeCreated.String()
	}

	if obj.TimeUpdated != nil {
		result["time_updated"] = obj.TimeUpdated.String()
	}

	return result
}

func (s *PsqlDbSystemResourceCrud) mapToKerberosAuthDetails(fieldKeyFormat string) (oci_psql.KerberosAuthDetails, error) {
	var baseObject oci_psql.KerberosAuthDetails
	//discriminator
	kindRaw, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "kind"))
	var kind string
	if ok {
		kind = kindRaw.(string)
	} else {
		kind = "" // default value
	}
	switch strings.ToLower(kind) {
	case strings.ToLower("DISABLED"):
		details := oci_psql.DisabledKerberosAuthDetails{}
		baseObject = details
	case strings.ToLower("ENABLED"):
		details := oci_psql.EnabledKerberosAuthDetails{}
		if backupCredentials, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "backup_credentials")); ok {
			interfaces := backupCredentials.([]interface{})
			tmp := make([]oci_psql.KerberosCredential, len(interfaces))
			for i := range interfaces {
				stateDataIndex := i
				fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "backup_credentials"), stateDataIndex)
				converted, err := s.mapToKerberosCredential(fieldKeyFormatNextLevel)
				if err != nil {
					return details, err
				}
				tmp[i] = converted
			}
			if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "backup_credentials")) {
				details.BackupCredentials = tmp
			}
		}
		if credentials, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "credentials")); ok {
			interfaces := credentials.([]interface{})
			tmp := make([]oci_psql.KerberosCredential, len(interfaces))
			for i := range interfaces {
				stateDataIndex := i
				fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "credentials"), stateDataIndex)
				converted, err := s.mapToKerberosCredential(fieldKeyFormatNextLevel)
				if err != nil {
					return details, err
				}
				tmp[i] = converted
			}
			if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "credentials")) {
				details.Credentials = tmp
			}
		}
		baseObject = details
	default:
		return nil, fmt.Errorf("unknown kind '%v' was specified", kind)
	}
	return baseObject, nil
}

func KerberosAuthDetailsToMap(obj *oci_psql.KerberosAuthDetails) map[string]interface{} {
	result := map[string]interface{}{}
	switch v := (*obj).(type) {
	case oci_psql.DisabledKerberosAuthDetails:
		result["kind"] = "DISABLED"
	case oci_psql.EnabledKerberosAuthDetails:
		result["kind"] = "ENABLED"

		backupCredentials := []interface{}{}
		for _, item := range v.BackupCredentials {
			backupCredentials = append(backupCredentials, KerberosCredentialToMap(item))
		}
		result["backup_credentials"] = backupCredentials

		credentials := []interface{}{}
		for _, item := range v.Credentials {
			credentials = append(credentials, KerberosCredentialToMap(item))
		}
		result["credentials"] = credentials
	default:
		log.Printf("[WARN] Received 'kind' of unknown type %v", *obj)
		return nil
	}

	return result
}

func (s *PsqlDbSystemResourceCrud) mapToKerberosCredential(fieldKeyFormat string) (oci_psql.KerberosCredential, error) {
	result := oci_psql.KerberosCredential{}

	if keytabSecretId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "keytab_secret_id")); ok {
		tmp := keytabSecretId.(string)
		result.KeytabSecretId = &tmp
	}

	if keytabSecretVersion, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "keytab_secret_version")); ok {
		tmp := keytabSecretVersion.(string)
		tmpInt64, err := strconv.ParseInt(tmp, 10, 64)
		if err != nil {
			return result, fmt.Errorf("unable to convert keytabSecretVersion string: %s to an int64 and encountered error: %v", tmp, err)
		}
		result.KeytabSecretVersion = &tmpInt64
	}

	if realmName, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "realm_name")); ok {
		tmp := realmName.(string)
		result.RealmName = &tmp
	}

	return result, nil
}

func KerberosCredentialToMap(obj oci_psql.KerberosCredential) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.KeytabSecretId != nil {
		result["keytab_secret_id"] = string(*obj.KeytabSecretId)
	}

	if obj.KeytabSecretVersion != nil {
		result["keytab_secret_version"] = strconv.FormatInt(*obj.KeytabSecretVersion, 10)
	}

	if obj.RealmName != nil {
		result["realm_name"] = string(*obj.RealmName)
	}

	return result
}

func (s *PsqlDbSystemResourceCrud) mapToManagementPolicyDetails(fieldKeyFormat string) (oci_psql.ManagementPolicyDetails, error) {
	result := oci_psql.ManagementPolicyDetails{}

	if autoscalingPolicy, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "autoscaling_policy")); ok {
		if tmpList := autoscalingPolicy.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "autoscaling_policy"), 0)
			tmp, err := s.mapToAutoscalingPolicy(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert autoscaling_policy, encountered error: %v", err)
			}
			result.AutoscalingPolicy = &tmp
		}
	}

	if backupPolicy, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "backup_policy")); ok {
		if tmpList := backupPolicy.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "backup_policy"), 0)
			tmp, err := s.mapToBackupPolicy(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert backup_policy, encountered error: %v", err)
			}
			result.BackupPolicy = tmp
		}
	}

	if maintenanceWindowStart, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "maintenance_window_start")); ok {
		tmp := maintenanceWindowStart.(string)
		result.MaintenanceWindowStart = &tmp
	}

	if pitrPolicy, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "pitr_policy")); ok {
		if tmpList := pitrPolicy.([]interface{}); len(tmpList) > 0 {
			fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "pitr_policy"), 0)
			tmp, err := s.mapToPitrPolicy(fieldKeyFormatNextLevel)
			if err != nil {
				return result, fmt.Errorf("unable to convert pitr_policy, encountered error: %v", err)
			}
			result.PitrPolicy = tmp
		}
	}

	return result, nil
}

func ManagementPolicyToMap(obj *oci_psql.ManagementPolicy) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.AutoscalingPolicy != nil {
		result["autoscaling_policy"] = []interface{}{AutoscalingPolicyToMap(obj.AutoscalingPolicy)}
	}

	if obj.BackupPolicy != nil {
		backupPolicyArray := []interface{}{}
		if backupPolicyMap := BackupPolicyToMap(&obj.BackupPolicy); backupPolicyMap != nil {
			backupPolicyArray = append(backupPolicyArray, backupPolicyMap)
		}
		result["backup_policy"] = backupPolicyArray
	}

	if obj.MaintenanceWindowStart != nil {
		result["maintenance_window_start"] = string(*obj.MaintenanceWindowStart)
	}

	if obj.PitrPolicy != nil {
		pitrPolicyArray := []interface{}{}
		if pitrPolicyMap := PitrPolicyToMap(&obj.PitrPolicy); pitrPolicyMap != nil {
			pitrPolicyArray = append(pitrPolicyArray, pitrPolicyMap)
		}
		result["pitr_policy"] = pitrPolicyArray
	}

	return result
}

func (s *PsqlDbSystemResourceCrud) mapToNetworkDetails(fieldKeyFormat string) (oci_psql.NetworkDetails, error) {
	result := oci_psql.NetworkDetails{}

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

func (s *PsqlDbSystemResourceCrud) mapToUpdateNetworkDetails(fieldKeyFormat string) (oci_psql.UpdateNetworkDetails, error) {
	result := oci_psql.UpdateNetworkDetails{}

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

	return result, nil
}

func NetworkDetailsToMap(obj *oci_psql.NetworkDetails, datasource bool) map[string]interface{} {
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

func (s *PsqlDbSystemResourceCrud) mapToOdspInsight(fieldKeyFormat string) (oci_psql.OdspInsight, error) {
	result := oci_psql.OdspInsight{}

	if insightType, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "insight_type")); ok {
		result.InsightType = oci_psql.OdspInsightInsightTypeEnum(insightType.(string))
	}

	if retentionPeriodInDays, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "retention_period_in_days")); ok {
		tmp := retentionPeriodInDays.(int)
		result.RetentionPeriodInDays = &tmp
	}

	return result, nil
}

func OdspInsightToMap(obj oci_psql.OdspInsight) map[string]interface{} {
	result := map[string]interface{}{}

	result["insight_type"] = string(obj.InsightType)

	if obj.RetentionPeriodInDays != nil {
		result["retention_period_in_days"] = int(*obj.RetentionPeriodInDays)
	}

	return result
}

func (s *PsqlDbSystemResourceCrud) mapToOdspInsightDetails(fieldKeyFormat string) (oci_psql.OdspInsightDetails, error) {
	var baseObject oci_psql.OdspInsightDetails
	//discriminator
	kindRaw, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "kind"))
	var kind string
	if ok {
		kind = kindRaw.(string)
	} else {
		kind = "" // default value
	}
	switch strings.ToLower(kind) {
	case strings.ToLower("DISABLED"):
		details := oci_psql.DisabledInsightDetails{}
		baseObject = details
	case strings.ToLower("ENABLED"):
		details := oci_psql.EnabledInsightDetails{}
		if odspInsightList, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "odsp_insight_list")); ok {
			interfaces := odspInsightList.([]interface{})
			tmp := make([]oci_psql.OdspInsight, len(interfaces))
			for i := range interfaces {
				stateDataIndex := i
				fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "odsp_insight_list"), stateDataIndex)
				converted, err := s.mapToOdspInsight(fieldKeyFormatNextLevel)
				if err != nil {
					return details, err
				}
				tmp[i] = converted
			}
			if len(tmp) != 0 || s.D.HasChange(fmt.Sprintf(fieldKeyFormat, "odsp_insight_list")) {
				details.OdspInsightList = tmp
			}
		}
		baseObject = details
	default:
		return nil, fmt.Errorf("unknown kind '%v' was specified", kind)
	}
	return baseObject, nil
}

func OdspInsightDetailsToMap(obj *oci_psql.OdspInsightDetails) map[string]interface{} {
	result := map[string]interface{}{}
	switch v := (*obj).(type) {
	case oci_psql.DisabledInsightDetails:
		result["kind"] = "DISABLED"
	case oci_psql.EnabledInsightDetails:
		result["kind"] = "ENABLED"

		odspInsightList := []interface{}{}
		for _, item := range v.OdspInsightList {
			odspInsightList = append(odspInsightList, OdspInsightToMap(item))
		}
		result["odsp_insight_list"] = odspInsightList
	default:
		log.Printf("[WARN] Received 'kind' of unknown type %v", *obj)
		return nil
	}

	return result
}

func (s *PsqlDbSystemResourceCrud) mapToPasswordDetails(fieldKeyFormat string) (oci_psql.PasswordDetails, error) {
	var baseObject oci_psql.PasswordDetails
	//discriminator
	passwordTypeRaw, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "password_type"))
	var passwordType string
	if ok {
		passwordType = passwordTypeRaw.(string)
	} else {
		passwordType = "" // default value
	}
	switch strings.ToLower(passwordType) {
	case strings.ToLower("PLAIN_TEXT"):
		details := oci_psql.PlainTextPasswordDetails{}
		if password, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "password")); ok {
			tmp := password.(string)
			details.Password = &tmp
		}
		baseObject = details
	case strings.ToLower("VAULT_SECRET"):
		details := oci_psql.VaultSecretPasswordDetails{}
		if secretId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "secret_id")); ok {
			tmp := secretId.(string)
			details.SecretId = &tmp
		}
		if secretVersion, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "secret_version")); ok {
			tmp := secretVersion.(string)
			details.SecretVersion = &tmp
		}
		baseObject = details
	default:
		return nil, fmt.Errorf("unknown password_type '%v' was specified", passwordType)
	}
	return baseObject, nil
}

func PasswordDetailsToMap(obj *oci_psql.PasswordDetails) map[string]interface{} {
	result := map[string]interface{}{}
	switch v := (*obj).(type) {
	case oci_psql.PlainTextPasswordDetails:
		result["password_type"] = "PLAIN_TEXT"

		if v.Password != nil {
			result["password"] = string(*v.Password)
		}
	case oci_psql.VaultSecretPasswordDetails:
		result["password_type"] = "VAULT_SECRET"

		if v.SecretId != nil {
			result["secret_id"] = string(*v.SecretId)
		}

		if v.SecretVersion != nil {
			result["secret_version"] = string(*v.SecretVersion)
		}
	default:
		log.Printf("[WARN] Received 'password_type' of unknown type %v", *obj)
		return nil
	}

	return result
}

func (s *PsqlDbSystemResourceCrud) mapToPitrPolicy(fieldKeyFormat string) (oci_psql.PitrPolicy, error) {
	var baseObject oci_psql.PitrPolicy
	//discriminator
	kindRaw, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "kind"))
	var kind string
	if ok {
		kind = kindRaw.(string)
	} else {
		kind = "" // default value
	}
	switch strings.ToLower(kind) {
	case strings.ToLower("NONE"):
		details := oci_psql.NonePitrPolicy{}
		baseObject = details
	case strings.ToLower("STANDARD"):
		details := oci_psql.StandardPitrPolicy{}
		if restoreDays, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "restore_days")); ok {
			tmp := restoreDays.(int)
			details.RestoreDays = &tmp
		}
		baseObject = details
	default:
		return nil, fmt.Errorf("unknown kind '%v' was specified", kind)
	}
	return baseObject, nil
}

func PitrPolicyToMap(obj *oci_psql.PitrPolicy) map[string]interface{} {
	result := map[string]interface{}{}
	switch v := (*obj).(type) {
	case oci_psql.NonePitrPolicy:
		result["kind"] = "NONE"
	case oci_psql.StandardPitrPolicy:
		result["kind"] = "STANDARD"

		if v.RestoreDays != nil {
			result["restore_days"] = int(*v.RestoreDays)
		}
	default:
		log.Printf("[WARN] Received 'kind' of unknown type %v", *obj)
		return nil
	}

	return result
}

func (s *PsqlDbSystemResourceCrud) mapToReadReplicasAutoscalingTargetCapacity(fieldKeyFormat string) (oci_psql.ReadReplicasAutoscalingTargetCapacity, error) {
	result := oci_psql.ReadReplicasAutoscalingTargetCapacity{}

	if maximumCount, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "maximum_count")); ok {
		tmp := maximumCount.(int)
		result.MaximumCount = &tmp
	}

	if minimumCount, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "minimum_count")); ok {
		tmp := minimumCount.(int)
		result.MinimumCount = &tmp
	}

	return result, nil
}

func ReadReplicasAutoscalingTargetCapacityToMap(obj *oci_psql.ReadReplicasAutoscalingTargetCapacity) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.MaximumCount != nil {
		result["maximum_count"] = int(*obj.MaximumCount)
	}

	if obj.MinimumCount != nil {
		result["minimum_count"] = int(*obj.MinimumCount)
	}

	return result
}

func (s *PsqlDbSystemResourceCrud) mapToPatchInstruction(fieldKeyFormat string) (oci_psql.PatchInstruction, error) {
	var baseObject oci_psql.PatchInstruction
	//discriminator
	operationRaw, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "operation"))
	var operation string
	if ok {
		operation = operationRaw.(string)
	} else {
		operation = "" // default value
	}
	switch strings.ToLower(operation) {
	case strings.ToLower("INSERT"):
		details := oci_psql.PatchInsertInstruction{}
		if value, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "value")); ok {
			details.Value = &value
		}
		if selection, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "selection")); ok {
			tmp := selection.(string)
			details.Selection = &tmp
		}
		baseObject = details
	case strings.ToLower("REMOVE"):
		details := oci_psql.PatchRemoveInstruction{}
		if selection, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "selection")); ok {
			tmp := selection.(string)
			details.Selection = &tmp
		}
		baseObject = details
	default:
		return nil, fmt.Errorf("unknown operation '%v' was specified", operation)
	}
	return baseObject, nil
}

func (s *PsqlDbSystemResourceCrud) mapToSourceDetails(fieldKeyFormat string) (oci_psql.SourceDetails, error) {
	var baseObject oci_psql.SourceDetails
	//discriminator
	sourceTypeRaw, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "source_type"))
	var sourceType string
	if ok {
		sourceType = sourceTypeRaw.(string)
	} else {
		sourceType = "" // default value
	}
	switch strings.ToLower(sourceType) {
	case strings.ToLower("BACKUP"):
		details := oci_psql.BackupSourceDetails{}
		if backupId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "backup_id")); ok {
			tmp := backupId.(string)
			details.BackupId = &tmp
		}
		if isHavingRestoreConfigOverrides, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "is_having_restore_config_overrides")); ok {
			tmp := isHavingRestoreConfigOverrides.(bool)
			details.IsHavingRestoreConfigOverrides = &tmp
		}
		baseObject = details
	case strings.ToLower("DB_SYSTEM"):
		details := oci_psql.PrimaryDbSystemSourceDetails{}
		if primaryDbSystemId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "primary_db_system_id")); ok {
			tmp := primaryDbSystemId.(string)
			details.PrimaryDbSystemId = &tmp
		}
		baseObject = details
	case strings.ToLower("NONE"):
		details := oci_psql.NoneSourceDetails{}
		baseObject = details
	case strings.ToLower("POINT_IN_TIME_DB_SYSTEM"):
		details := oci_psql.PointInTimeDbSystemSourceDetails{}
		if dbSystemId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "db_system_id")); ok {
			tmp := dbSystemId.(string)
			details.DbSystemId = &tmp
		}
		if timeToRestore, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "time_to_restore")); ok {
			tmp, err := time.Parse(time.RFC3339, timeToRestore.(string))
			if err != nil {
				return details, err
			}
			details.TimeToRestore = &oci_common.SDKTime{Time: tmp}
		}
		baseObject = details
	default:
		return nil, fmt.Errorf("unknown source_type '%v' was specified", sourceType)
	}
	return baseObject, nil
}

func SourceDetailsToMap(obj *oci_psql.SourceDetails) map[string]interface{} {
	result := map[string]interface{}{}
	switch v := (*obj).(type) {
	case oci_psql.BackupSourceDetails:
		result["source_type"] = "BACKUP"

		if v.BackupId != nil {
			result["backup_id"] = string(*v.BackupId)
		}

		if v.IsHavingRestoreConfigOverrides != nil {
			result["is_having_restore_config_overrides"] = bool(*v.IsHavingRestoreConfigOverrides)
		}
	case oci_psql.PrimaryDbSystemSourceDetails:
		result["source_type"] = "DB_SYSTEM"

		if v.PrimaryDbSystemId != nil {
			result["primary_db_system_id"] = string(*v.PrimaryDbSystemId)
		}
	case oci_psql.NoneSourceDetails:
		result["source_type"] = "NONE"
	case oci_psql.PointInTimeDbSystemSourceDetails:
		result["source_type"] = "POINT_IN_TIME_DB_SYSTEM"

		if v.DbSystemId != nil {
			result["db_system_id"] = string(*v.DbSystemId)
		}

		if v.TimeToRestore != nil {
			result["time_to_restore"] = v.TimeToRestore.Format(time.RFC3339Nano)
		}
	default:
		log.Printf("[WARN] Received 'source_type' of unknown type %v", *obj)
		return nil
	}

	return result
}

func (s *PsqlDbSystemResourceCrud) mapToStorageDetails(fieldKeyFormat string) (oci_psql.StorageDetails, error) {
	var baseObject oci_psql.StorageDetails
	//discriminator
	systemTypeRaw, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "system_type"))
	var systemType string
	if ok {
		systemType = systemTypeRaw.(string)
	} else {
		systemType = "" // default value
	}
	switch strings.ToLower(systemType) {
	case strings.ToLower("OCI_OPTIMIZED_STORAGE"):
		details := oci_psql.OciOptimizedStorageDetails{}
		if iops, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "iops")); ok {
			tmp := iops.(string)
			tmpInt64, err := strconv.ParseInt(tmp, 10, 64)
			if err != nil {
				return details, fmt.Errorf("unable to convert iops string: %s to an int64 and encountered error: %v", tmp, err)
			}
			details.Iops = &tmpInt64
		}
		if availabilityDomain, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "availability_domain")); ok {
			tmp := availabilityDomain.(string)
			details.AvailabilityDomain = &tmp
		}
		if isRegionallyDurable, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "is_regionally_durable")); ok {
			tmp := isRegionallyDurable.(bool)
			details.IsRegionallyDurable = &tmp
		}
		if kmsKeyId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "kms_key_id")); ok {
			tmp := kmsKeyId.(string)
			details.KmsKeyId = &tmp
		}
		baseObject = details
	default:
		return nil, fmt.Errorf("unknown system_type '%v' was specified", systemType)
	}
	return baseObject, nil
}

func (s *PsqlDbSystemResourceCrud) mapToUpdateStorageDetailsParams(fieldKeyFormat string) (oci_psql.UpdateStorageDetailsParams, error) {
	var baseObject oci_psql.UpdateStorageDetailsParams
	//discriminator
	systemTypeRaw, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "system_type"))
	var systemType string
	if ok {
		systemType = systemTypeRaw.(string)
	} else {
		systemType = "" // default value
	}
	switch strings.ToLower(systemType) {
	case strings.ToLower("OCI_OPTIMIZED_STORAGE"):
		details := oci_psql.OciOptimizedStorageDetails{}
		if iops, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "iops")); ok {
			tmp := iops.(string)
			tmpInt64, err := strconv.ParseInt(tmp, 10, 64)
			if err != nil {
				return baseObject, fmt.Errorf("unable to convert iops string: %s to an int64 and encountered error: %v", tmp, err)
			}
			details.Iops = &tmpInt64
		}
		if kmsKeyId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "kms_key_id")); ok {
			tmp := kmsKeyId.(string)
			details.KmsKeyId = &tmp
		}
		baseObject = oci_psql.UpdateStorageDetailsParams{Iops: details.Iops, KmsKeyId: details.KmsKeyId}
	default:
		return baseObject, fmt.Errorf("unknown system_type '%v' was specified", systemType)
	}
	return baseObject, nil
}

func StorageDetailsToMap(obj *oci_psql.StorageDetails) map[string]interface{} {
	result := map[string]interface{}{}
	switch v := (*obj).(type) {
	case oci_psql.OciOptimizedStorageDetails:
		result["system_type"] = "OCI_OPTIMIZED_STORAGE"

		if v.Iops != nil {
			result["iops"] = strconv.FormatInt(*v.Iops, 10)
		}

		if v.AvailabilityDomain != nil {
			result["availability_domain"] = string(*v.AvailabilityDomain)
		}

		if v.IsRegionallyDurable != nil {
			result["is_regionally_durable"] = bool(*v.IsRegionallyDurable)
		}

		if v.KmsKeyId != nil {
			result["kms_key_id"] = string(*v.KmsKeyId)
		}
	default:
		log.Printf("[WARN] Received 'system_type' of unknown type %v", *obj)
		return nil
	}

	return result
}

func (s *PsqlDbSystemResourceCrud) mapToUpdateDbConfigParams(fieldKeyFormat string) (oci_psql.UpdateDbConfigParams, error) {
	result := oci_psql.UpdateDbConfigParams{}

	if applyConfig, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "apply_config")); ok {
		result.ApplyConfig = oci_psql.UpdateDbConfigParamsApplyConfigEnum(applyConfig.(string))
	}

	if configId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "config_id")); ok {
		tmp := configId.(string)
		result.ConfigId = &tmp
	}

	return result, nil
}

func UpdateDbConfigParamsToMap(obj *oci_psql.UpdateDbConfigParams) map[string]interface{} {
	result := map[string]interface{}{}

	result["apply_config"] = string(obj.ApplyConfig)

	if obj.ConfigId != nil {
		result["config_id"] = string(*obj.ConfigId)
	}

	return result
}

func (s *PsqlDbSystemResourceCrud) updateCompartment(ctx context.Context, compartment interface{}) error {
	changeCompartmentRequest := oci_psql.ChangeDbSystemCompartmentRequest{}

	compartmentTmp := compartment.(string)
	changeCompartmentRequest.CompartmentId = &compartmentTmp

	idTmp := s.D.Id()
	changeCompartmentRequest.DbSystemId = &idTmp

	changeCompartmentRequest.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "psql")

	_, err := s.Client.ChangeDbSystemCompartment(ctx, changeCompartmentRequest)
	if err != nil {
		return err
	}

	return nil
}

func (s *PsqlDbSystemResourceCrud) isFlexibleConfig(configId *string) bool {
	if strings.Contains(*configId, "defaultconfiguration") {
		request := oci_psql.GetDefaultConfigurationRequest{}
		request.DefaultConfigurationId = configId
		request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "psql")
		response, err := s.Client.GetDefaultConfiguration(context.Background(), request)

		if err == nil && response.IsFlexible != nil && *response.IsFlexible {
			return true
		}
	} else {
		request := oci_psql.GetConfigurationRequest{}
		request.ConfigurationId = configId
		request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "psql")
		response, err := s.Client.GetConfiguration(context.Background(), request)
		if err == nil && response.IsFlexible != nil && *response.IsFlexible {
			return true
		}
	}
	return false
}

func isNoneManagementPolicy(old, new string, d *schema.ResourceData) bool {
	fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "management_policy", 0)
	fieldKeyFormatNextLevel := fmt.Sprintf("%s.%d.%%s", fmt.Sprintf(fieldKeyFormat, "backup_policy"), 0)
	kindRaw, ok := d.GetOkExists(fmt.Sprintf(fieldKeyFormatNextLevel, "kind"))
	if ok {
		if kindRaw.(string) == "NONE" {
			return true
		}
	}
	return false
}

func normalizeShape(s string) string {
	const prefix = "PostgreSQL."

	if strings.HasPrefix(s, prefix) {
		return s
	} else {
		return prefix + s
	}
}

func isOdspInsightDisabled(old, new string, d *schema.ResourceData) bool {
	fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "odsp_insight_details", 0)
	_, ok := d.GetOkExists(fmt.Sprintf(fieldKeyFormat, "kind"))
	if ok {
		oldVal, newVal := d.GetChange(fmt.Sprintf(fieldKeyFormat, "kind"))
		if oldVal == "" && newVal == "DISABLED" {
			return true
		}
		if oldVal == "DISABLED" && newVal == "" {
			return true
		}
	}
	return false
}

func isKerberosDisabled(old, new string, d *schema.ResourceData) bool {
	fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "kerberos_auth_details", 0)
	_, ok := d.GetOkExists(fmt.Sprintf(fieldKeyFormat, "kind"))
	if ok {
		oldVal, newVal := d.GetChange(fmt.Sprintf(fieldKeyFormat, "kind"))
		if oldVal == "" && newVal == "DISABLED" {
			return true
		}
		if oldVal == "DISABLED" && newVal == "" {
			return true
		}
	}
	return false
}

func isReplicationRpoEnforced(old, new string, d *schema.ResourceData) bool {
	fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "replication_config", 0)
	kindRaw, ok := d.GetOkExists(fmt.Sprintf(fieldKeyFormat, "is_rpo_enforced"))
	if ok {
		if kindRaw.(bool) {
			return true
		}
	}
	return false
}

func (s *PsqlDbSystemResourceCrud) isStandaloneToWarmStandbyConversion() bool {
	if systemRole, ok := s.D.GetOkExists("system_role"); ok {
		if role, ok := systemRole.(string); ok && role == "STANDALONE_DB_SYSTEM" {
			if source, ok := s.D.GetOkExists("source"); ok && source != nil {
				fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "source", 0)
				if _, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "primary_db_system_id")); ok {
					return true
				}
			}
		}
	}
	return false
}

func (s *PsqlDbSystemResourceCrud) convertStandaloneToWarmStandbyConversion(ctx context.Context) error {
	if systemRole, ok := s.D.GetOkExists("system_role"); ok {
		if role, ok := systemRole.(string); ok && role == "STANDALONE_DB_SYSTEM" {
			if source, ok := s.D.GetOkExists("source"); ok && source != nil && source != "" {
				fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "source", 0)
				if primaryDbSystemId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "primary_db_system_id")); ok && primaryDbSystemId != "" {
					dbSystemId := s.D.Id()
					varPrimaryDbSystemId := primaryDbSystemId.(string)
					changeRoleToReplicaRequest := oci_psql.ChangeRoleToReplicaRequest{}
					changeRoleToReplicaDetails := oci_psql.ChangeRoleToReplicaDetails{}
					changeRoleToReplicaDetails.PrimaryDbSystemId = &varPrimaryDbSystemId
					changeRoleToReplicaRequest.ChangeRoleToReplicaDetails = changeRoleToReplicaDetails
					changeRoleToReplicaRequest.DbSystemId = &dbSystemId
					response, err := s.Client.ChangeRoleToReplica(ctx, changeRoleToReplicaRequest)
					if err != nil {
						return err
					}

					workId := response.OpcWorkRequestId
					err = s.getDbSystemFromWorkRequest(ctx, workId, tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "psql"), oci_psql.ActionTypeInProgress, s.D.Timeout(schema.TimeoutUpdate))
					if err != nil {
						return err
					}
					s.D.Set("apply_change_mode_to_stand_alone", nil)
				}
			}
		}
	}
	return nil
}

func (s *PsqlDbSystemResourceCrud) isWarmStandbyToStandaloneConversion() bool {
	if systemRole, ok := s.D.GetOkExists("system_role"); ok {
		if role, ok := systemRole.(string); ok && role == "WARM_STANDBY_DB_SYSTEM" {
			if changeMode, ok := s.D.GetOkExists("apply_change_mode_to_stand_alone"); ok && changeMode != nil && changeMode != "" {
				return true
			}
			sourceDetails, ok := s.D.GetOkExists("source")
			if !ok || sourceDetails == "" || sourceDetails == nil {
				return true
			}
			if _, ok := s.D.GetOkExists("source"); ok {
				fieldKeyFormat := fmt.Sprintf("%s.%d.%%s", "source", 0)
				primaryDbSystemId, ok := s.D.GetOkExists(fmt.Sprintf(fieldKeyFormat, "primary_db_system_id"))
				if !ok || primaryDbSystemId == "" || primaryDbSystemId == nil {
					return true
				}
			}
		}
	}
	return false
}

func (s *PsqlDbSystemResourceCrud) convertWarmStandbyToStandaloneConversion(ctx context.Context) error {
	if systemRole, ok := s.D.GetOkExists("system_role"); ok {
		if role, ok := systemRole.(string); ok && role == "WARM_STANDBY_DB_SYSTEM" {
			if _, ok := s.D.GetOkExists("apply_change_mode_to_stand_alone"); ok {
				if applyChangeToStandAlone, ok := s.D.GetOkExists("apply_change_mode_to_stand_alone"); ok {
					if applyChangeToStandAlone == nil || applyChangeToStandAlone == "" {
						applyChangeToStandAlone = "REPLAY_PENDING_UPDATES"
					}
					changeRoleToStandaloneRequest := oci_psql.ChangeRoleToStandaloneRequest{}

					changeRoleToStandaloneDetails := oci_psql.ChangeRoleToStandaloneDetails{}
					tmp := applyChangeToStandAlone.(string)
					changeRoleToStandaloneDetails.ChangeMode = oci_psql.ChangeRoleToStandaloneDetailsChangeModeEnum(tmp)
					dbSystemId := s.D.Id()
					changeRoleToStandaloneRequest.DbSystemId = &dbSystemId
					changeRoleToStandaloneRequest.ChangeRoleToStandaloneDetails = changeRoleToStandaloneDetails

					response, err := s.Client.ChangeRoleToStandalone(ctx, changeRoleToStandaloneRequest)
					if err != nil {
						return err
					}

					workId := response.OpcWorkRequestId
					err = s.getDbSystemFromWorkRequest(ctx, workId, tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "psql"), oci_psql.ActionTypeInProgress, s.D.Timeout(schema.TimeoutUpdate))
					if err != nil {
						return err
					}
				}
			}
		}

	}
	return nil
}

func isWarmStandby(obj *oci_psql.SourceDetails) bool {
	switch v := (*obj).(type) {
	case oci_psql.PrimaryDbSystemSourceDetails:
		if v.PrimaryDbSystemId != nil {
			return true
		}
	default:
		return false
	}

	return false
}
