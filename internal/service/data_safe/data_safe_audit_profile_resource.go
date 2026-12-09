// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package data_safe

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/oracle/terraform-provider-oci/internal/client"
	"github.com/oracle/terraform-provider-oci/internal/tfresource"

	oci_common "github.com/oracle/oci-go-sdk/v65/common"
	oci_data_safe "github.com/oracle/oci-go-sdk/v65/datasafe"
)

func DataSafeAuditProfileResource() *schema.Resource {
	return &schema.Resource{
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Timeouts:      tfresource.DefaultTimeout,
		CreateContext: createDataSafeAuditProfileWithContext,
		ReadContext:   readDataSafeAuditProfileWithContext,
		UpdateContext: updateDataSafeAuditProfileWithContext,
		DeleteContext: deleteDataSafeAuditProfileWithContext,
		Schema: map[string]*schema.Schema{
			// Required
			"compartment_id": {
				Type:     schema.TypeString,
				Required: true,
			},
			"target_id": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},
			"target_type": {
				Type:     schema.TypeString,
				Required: true,
				ForceNew: true,
			},

			// Optional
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
			"display_name": {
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
			"is_audit_trail_collection_continued_after_member_removal": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"is_override_global_paid_usage": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"is_override_global_retention_setting": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"is_paid_usage_enabled": {
				Type:     schema.TypeBool,
				Optional: true,
				Computed: true,
			},
			"offline_months": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"online_months": {
				Type:     schema.TypeInt,
				Optional: true,
				Computed: true,
			},
			"change_retention_trigger": {
				Type:     schema.TypeInt,
				Optional: true,
			},
			// Computed
			"audit_collected_volume": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"audit_trails": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						// Required

						// Optional
						"compartment_id": {
							Type:     schema.TypeString,
							Computed: true,
						},

						// Computed
						"audit_collection_start_time": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"audit_profile_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"can_update_last_archive_time_on_target": {
							Type:     schema.TypeBool,
							Computed: true,
						},
						"defined_tags": {
							Type:     schema.TypeMap,
							Computed: true,
							Elem:     schema.TypeString,
						},
						"description": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"display_name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"freeform_tags": {
							Type:     schema.TypeMap,
							Computed: true,
							Elem:     schema.TypeString,
						},
						"id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"is_auto_purge_enabled": {
							Type:     schema.TypeBool,
							Computed: true,
						},
						"lifecycle_details": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"peer_target_database_key": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"purge_job_details": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"purge_job_status": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"purge_job_time": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"state": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"status": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"system_tags": {
							Type:     schema.TypeMap,
							Computed: true,
							Elem:     schema.TypeString,
						},
						"target_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"target_type": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"time_created": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"time_last_collected": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"time_updated": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"trail_location": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"trail_source": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"work_request_id": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
			"lifecycle_details": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"offline_months_source": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"online_months_source": {
				Type:     schema.TypeString,
				Computed: true,
			},
			"paid_usage_source": {
				Type:     schema.TypeString,
				Computed: true,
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
}

func createDataSafeAuditProfileWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &DataSafeAuditProfileResourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).DataSafeClient()
	if e := tfresource.HandleDiagError(m, tfresource.CreateResourceWithContext(ctx, d, sync)); e != nil {
		return e
	}
	return nil
}

func readDataSafeAuditProfileWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &DataSafeAuditProfileResourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).DataSafeClient()

	return tfresource.HandleDiagError(m, tfresource.ReadResourceWithContext(ctx, sync))
}

func updateDataSafeAuditProfileWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &DataSafeAuditProfileResourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).DataSafeClient()
	offlineMonths, _ := sync.D.GetOk("offline_months")
	onlineMonths, _ := sync.D.GetOk("online_months")
	isOverrideGlobalRetentionSetting, _ := sync.D.GetOk("is_override_global_retention_setting")
	if sync.D.Get("target_type") == string(oci_data_safe.AuditProfileTargetTypeTargetDatabase) && sync.D.Id() == "" {
		id, err := sync.fetchAuditProfileIdByTargetId(ctx)
		if err != nil {
			return tfresource.HandleDiagError(m, fmt.Errorf("failed to fetch audit profile ID: %v", err))
		}
		sync.D.SetId(id)
	}
	if _, ok := sync.D.GetOkExists("change_retention_trigger"); ok && sync.D.HasChange("change_retention_trigger") {
		oldRaw, newRaw := sync.D.GetChange("change_retention_trigger")
		oldValue := oldRaw.(int)
		newValue := newRaw.(int)
		if oldValue < newValue {
			err := sync.ChangeRetention(ctx, offlineMonths.(int), onlineMonths.(int), isOverrideGlobalRetentionSetting.(bool))

			if err != nil {
				return tfresource.HandleDiagError(m, err)
			}
		} else {
			sync.D.Set("change_retention_trigger", oldRaw)
			return tfresource.HandleDiagError(m, fmt.Errorf("new value of trigger should be greater than the old value"))
		}
	}

	if err := tfresource.HandleDiagError(m, tfresource.UpdateResourceWithContext(ctx, d, sync)); err != nil {
		return err
	}

	return nil
}

func deleteDataSafeAuditProfileWithContext(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	sync := &DataSafeAuditProfileResourceCrud{}
	sync.D = d
	sync.Client = m.(*client.OracleClients).DataSafeClient()
	sync.DisableNotFoundRetries = true
	if sync.D.Get("target_type") == string(oci_data_safe.AuditProfileTargetTypeTargetDatabase) {
		return nil
	}
	return tfresource.HandleDiagError(m, tfresource.DeleteResourceWithContext(ctx, d, sync))
}

type DataSafeAuditProfileResourceCrud struct {
	tfresource.BaseCrud
	Client                 *oci_data_safe.DataSafeClient
	Res                    *oci_data_safe.AuditProfile
	DisableNotFoundRetries bool
}

func (s *DataSafeAuditProfileResourceCrud) ID() string {
	if s.Res != nil && s.Res.Id != nil && *s.Res.Id != "" {
		return *s.Res.Id
	}
	return s.D.Id()
}

func (s *DataSafeAuditProfileResourceCrud) CreatedPending() []string {
	switch s.D.Get("target_type") {
	case string(oci_data_safe.AuditProfileTargetTypeTargetDatabase):
		return []string{string(oci_data_safe.AuditProfileLifecycleStateActive), string(oci_data_safe.AuditProfileLifecycleStateNeedsAttention)}
	default:
		return []string{string(oci_data_safe.AuditProfileLifecycleStateCreating)}
	}
}

func (s *DataSafeAuditProfileResourceCrud) CreatedTarget() []string {
	return []string{
		string(oci_data_safe.AuditProfileLifecycleStateActive),
		string(oci_data_safe.AuditProfileLifecycleStateNeedsAttention),
	}
}

func (s *DataSafeAuditProfileResourceCrud) DeletedPending() []string {
	return []string{string(oci_data_safe.AuditProfileLifecycleStateDeleting)}
}

func (s *DataSafeAuditProfileResourceCrud) DeletedTarget() []string {
	return []string{string(oci_data_safe.AuditProfileLifecycleStateDeleted)}
}

func (s *DataSafeAuditProfileResourceCrud) CreateWithContext(ctx context.Context) error {
	if s.D.Get("target_type") == string(oci_data_safe.AuditProfileTargetTypeTargetDatabase) {
		id, err := s.fetchAuditProfileIdByTargetId(ctx)
		if err != nil {
			return fmt.Errorf("failed to fetch audit profile ID: %v", err)
		}
		s.D.SetId(id)
		return nil
	}
	request := oci_data_safe.CreateAuditProfileRequest{}

	if compartmentId, ok := s.D.GetOkExists("compartment_id"); ok {
		tmp := compartmentId.(string)
		request.CompartmentId = &tmp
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

	if isAuditTrailCollectionContinuedAfterMemberRemoval, ok := s.D.GetOkExists("is_audit_trail_collection_continued_after_member_removal"); ok {
		tmp := isAuditTrailCollectionContinuedAfterMemberRemoval.(bool)
		request.IsAuditTrailCollectionContinuedAfterMemberRemoval = &tmp
	}

	if isOverrideGlobalPaidUsage, ok := s.D.GetOkExists("is_override_global_paid_usage"); ok {
		tmp := isOverrideGlobalPaidUsage.(bool)
		request.IsOverrideGlobalPaidUsage = &tmp
	}

	if isOverrideGlobalRetentionSetting, ok := s.D.GetOkExists("is_override_global_retention_setting"); ok {
		tmp := isOverrideGlobalRetentionSetting.(bool)
		request.IsOverrideGlobalRetentionSetting = &tmp
	}

	if isPaidUsageEnabled, ok := s.D.GetOkExists("is_paid_usage_enabled"); ok {
		tmp := isPaidUsageEnabled.(bool)
		request.IsPaidUsageEnabled = &tmp
	}

	if offlineMonths, ok := s.D.GetOkExists("offline_months"); ok {
		tmp := offlineMonths.(int)
		request.OfflineMonths = &tmp
	}

	if onlineMonths, ok := s.D.GetOkExists("online_months"); ok {
		tmp := onlineMonths.(int)
		request.OnlineMonths = &tmp
	}

	if targetId, ok := s.D.GetOkExists("target_id"); ok {
		tmp := targetId.(string)
		request.TargetId = &tmp
	}

	if targetType, ok := s.D.GetOkExists("target_type"); ok {
		request.TargetType = oci_data_safe.AuditProfileTargetTypeEnum(targetType.(string))
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "data_safe")

	response, err := s.Client.CreateAuditProfile(ctx, request)
	if err != nil {
		return err
	}

	workId := response.OpcWorkRequestId
	var identifier *string
	identifier = response.Id
	if identifier != nil {
		s.D.SetId(*identifier)
	}
	return s.getAuditProfileFromWorkRequest(ctx, workId, tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "data_safe"), oci_data_safe.WorkRequestResourceActionTypeCreated, s.D.Timeout(schema.TimeoutCreate))
}

func (s *DataSafeAuditProfileResourceCrud) getAuditProfileFromWorkRequest(ctx context.Context, workId *string, retryPolicy *oci_common.RetryPolicy,
	actionTypeEnum oci_data_safe.WorkRequestResourceActionTypeEnum, timeout time.Duration) error {

	// Wait until it finishes
	auditProfileId, err := auditProfileWaitForWorkRequest(ctx, workId, "auditprofile",
		actionTypeEnum, timeout, s.DisableNotFoundRetries, s.Client)

	if err != nil {
		return err
	}
	s.D.SetId(*auditProfileId)

	return s.GetWithContext(ctx)
}

func auditProfileWorkRequestShouldRetryFunc(timeout time.Duration) func(response oci_common.OCIOperationResponse) bool {
	startTime := time.Now()
	stopTime := startTime.Add(timeout)
	return func(response oci_common.OCIOperationResponse) bool {

		// Stop after timeout has elapsed
		if time.Now().After(stopTime) {
			return false
		}

		// Make sure we stop on default rules
		if tfresource.ShouldRetry(response, false, "data_safe", startTime) {
			return true
		}

		// Only stop if the time Finished is set
		if workRequestResponse, ok := response.Response.(oci_data_safe.GetWorkRequestResponse); ok {
			return workRequestResponse.TimeFinished == nil
		}
		return false
	}
}

func auditProfileWaitForWorkRequest(ctx context.Context, wId *string, entityType string, action oci_data_safe.WorkRequestResourceActionTypeEnum,
	timeout time.Duration, disableFoundRetries bool, client *oci_data_safe.DataSafeClient) (*string, error) {
	retryPolicy := tfresource.GetRetryPolicy(disableFoundRetries, "data_safe")
	retryPolicy.ShouldRetryOperation = auditProfileWorkRequestShouldRetryFunc(timeout)

	response := oci_data_safe.GetWorkRequestResponse{}
	stateConf := &retry.StateChangeConf{
		Pending: []string{
			string(oci_data_safe.WorkRequestStatusInProgress),
			string(oci_data_safe.WorkRequestStatusAccepted),
			string(oci_data_safe.WorkRequestStatusCanceling),
		},
		Target: []string{
			string(oci_data_safe.WorkRequestStatusSucceeded),
			string(oci_data_safe.WorkRequestStatusFailed),
			string(oci_data_safe.WorkRequestStatusCanceled),
		},
		Refresh: func() (interface{}, string, error) {
			var err error
			response, err = client.GetWorkRequest(ctx,
				oci_data_safe.GetWorkRequestRequest{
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
			if res.ActionType == action {
				identifier = res.Identifier
				break
			}
		}
	}

	// The workrequest may have failed, check for errors if identifier is not found or work failed or got cancelled
	if identifier == nil || response.Status == oci_data_safe.WorkRequestStatusFailed || response.Status == oci_data_safe.WorkRequestStatusCanceled {
		return nil, getErrorFromDataSafeAuditProfileWorkRequest(ctx, client, wId, retryPolicy, entityType, action)
	}

	return identifier, nil
}

func getErrorFromDataSafeAuditProfileWorkRequest(ctx context.Context, client *oci_data_safe.DataSafeClient, workId *string, retryPolicy *oci_common.RetryPolicy, entityType string, action oci_data_safe.WorkRequestResourceActionTypeEnum) error {
	response, err := client.ListWorkRequestErrors(ctx,
		oci_data_safe.ListWorkRequestErrorsRequest{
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

func (s *DataSafeAuditProfileResourceCrud) GetWithContext(ctx context.Context) error {
	request := oci_data_safe.GetAuditProfileRequest{}

	tmp := s.D.Id()
	request.AuditProfileId = &tmp

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "data_safe")

	response, err := s.Client.GetAuditProfile(ctx, request)
	if err != nil {
		return err
	}

	s.Res = &response.AuditProfile
	return nil
}

func (s *DataSafeAuditProfileResourceCrud) UpdateWithContext(ctx context.Context) error {
	if compartment, ok := s.D.GetOkExists("compartment_id"); ok && s.D.HasChange("compartment_id") {
		oldRaw, newRaw := s.D.GetChange("compartment_id")
		if newRaw != "" && oldRaw != "" {
			err := s.updateCompartment(ctx, compartment)
			if err != nil {
				return err
			}
		}
	}
	request := oci_data_safe.UpdateAuditProfileRequest{}

	tmp := s.D.Id()
	request.AuditProfileId = &tmp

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

	if isAuditTrailCollectionContinuedAfterMemberRemoval, ok := s.D.GetOkExists("is_audit_trail_collection_continued_after_member_removal"); ok {
		tmp := isAuditTrailCollectionContinuedAfterMemberRemoval.(bool)
		request.IsAuditTrailCollectionContinuedAfterMemberRemoval = &tmp
	}

	if isOverrideGlobalPaidUsage, ok := s.D.GetOkExists("is_override_global_paid_usage"); ok {
		tmp := isOverrideGlobalPaidUsage.(bool)
		request.IsOverrideGlobalPaidUsage = &tmp
	}

	if isPaidUsageEnabled, ok := s.D.GetOkExists("is_paid_usage_enabled"); ok {
		tmp := isPaidUsageEnabled.(bool)
		request.IsPaidUsageEnabled = &tmp
	}

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "data_safe")

	response, err := s.Client.UpdateAuditProfile(ctx, request)
	if err != nil {
		return err
	}

	workId := response.OpcWorkRequestId
	return s.getAuditProfileFromWorkRequest(ctx, workId, tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "data_safe"), oci_data_safe.WorkRequestResourceActionTypeUpdated, s.D.Timeout(schema.TimeoutUpdate))
}

func (s *DataSafeAuditProfileResourceCrud) fetchAuditProfileIdByTargetId(ctx context.Context) (string, error) {
	request := oci_data_safe.ListAuditProfilesRequest{}
	var auditProfile = new(oci_data_safe.AuditProfile)
	if compartmentId, ok := s.D.GetOkExists("compartment_id"); ok {
		tmp := compartmentId.(string)
		request.CompartmentId = &tmp
	}

	if targetId, ok := s.D.GetOkExists("target_id"); ok {
		tmp := targetId.(string)
		request.TargetId = &tmp
	}
	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "data_safe")

	response, err := s.Client.ListAuditProfiles(ctx, request)
	if err != nil {
		return "", err
	}
	if len(response.AuditProfileCollection.Items) > 0 {
		tmp1 := &response.AuditProfileCollection.Items[0]
		auditProfile.Id = tmp1.Id
		s.D.Set("is_override_global_retention_setting", tmp1.IsOverrideGlobalRetentionSetting)
	}

	if auditProfile.Id == nil {
		return "", fmt.Errorf("no audit profile found matching the criteria")
	}
	s.D.SetId(*auditProfile.Id)
	return *auditProfile.Id, nil
}

func (s *DataSafeAuditProfileResourceCrud) DeleteWithContext(ctx context.Context) error {
	if s.D.Get("target_type").(string) == string(oci_data_safe.AuditProfileTargetTypeTargetDatabase) {
		return fmt.Errorf("audit profile for a target database cannot be deleted")
	}
	request := oci_data_safe.DeleteAuditProfileRequest{}

	tmp := s.D.Id()
	request.AuditProfileId = &tmp

	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "data_safe")

	response, err := s.Client.DeleteAuditProfile(ctx, request)
	if err != nil {
		return err
	}

	workId := response.OpcWorkRequestId
	// Wait until it finishes
	_, delWorkRequestErr := auditProfileWaitForWorkRequest(ctx, workId, "auditprofile",
		oci_data_safe.WorkRequestResourceActionTypeDeleted, s.D.Timeout(schema.TimeoutDelete), s.DisableNotFoundRetries, s.Client)
	return delWorkRequestErr
}

func (s *DataSafeAuditProfileResourceCrud) SetData() error {
	if s.Res.AuditCollectedVolume != nil {
		s.D.Set("audit_collected_volume", strconv.FormatInt(*s.Res.AuditCollectedVolume, 10))
	}

	auditTrails := []interface{}{}
	for _, item := range s.Res.AuditTrails {
		auditTrails = append(auditTrails, AuditTrailToMap(item))
	}
	s.D.Set("audit_trails", auditTrails)

	if s.Res.CompartmentId != nil {
		s.D.Set("compartment_id", *s.Res.CompartmentId)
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

	if s.Res.IsAuditTrailCollectionContinuedAfterMemberRemoval != nil {
		s.D.Set("is_audit_trail_collection_continued_after_member_removal", *s.Res.IsAuditTrailCollectionContinuedAfterMemberRemoval)
	}

	if s.Res.IsOverrideGlobalPaidUsage != nil {
		s.D.Set("is_override_global_paid_usage", *s.Res.IsOverrideGlobalPaidUsage)
	}

	if s.Res.IsOverrideGlobalRetentionSetting != nil {
		s.D.Set("is_override_global_retention_setting", *s.Res.IsOverrideGlobalRetentionSetting)
	}

	if s.Res.IsPaidUsageEnabled != nil {
		s.D.Set("is_paid_usage_enabled", *s.Res.IsPaidUsageEnabled)
	}

	if s.Res.LifecycleDetails != nil {
		s.D.Set("lifecycle_details", *s.Res.LifecycleDetails)
	}

	if s.Res.OfflineMonths != nil {
		s.D.Set("offline_months", *s.Res.OfflineMonths)
	}

	if s.Res.OfflineMonthsSource != nil {
		s.D.Set("offline_months_source", *s.Res.OfflineMonthsSource)
	}

	if s.Res.OnlineMonths != nil {
		s.D.Set("online_months", *s.Res.OnlineMonths)
	}

	if s.Res.OnlineMonthsSource != nil {
		s.D.Set("online_months_source", *s.Res.OnlineMonthsSource)
	}

	if s.Res.PaidUsageSource != nil {
		s.D.Set("paid_usage_source", *s.Res.PaidUsageSource)
	}

	s.D.Set("state", s.Res.LifecycleState)

	if s.Res.SystemTags != nil {
		s.D.Set("system_tags", tfresource.SystemTagsToMap(s.Res.SystemTags))
	}

	if s.Res.TargetId != nil {
		s.D.Set("target_id", *s.Res.TargetId)
	}

	s.D.Set("target_type", s.Res.TargetType)

	if s.Res.TimeCreated != nil {
		s.D.Set("time_created", s.Res.TimeCreated.String())
	}

	if s.Res.TimeUpdated != nil {
		s.D.Set("time_updated", s.Res.TimeUpdated.String())
	}

	if s.Res.IsOverrideGlobalPaidUsage != nil {
		s.D.Set("is_override_global_paid_usage", *s.Res.IsOverrideGlobalPaidUsage)
	}

	return nil
}

func (s *DataSafeAuditProfileResourceCrud) ChangeRetention(ctx context.Context, offlineMonths int, onlineMonths int, isOverrideGlobalRetentionSetting bool) error {
	request := oci_data_safe.ChangeRetentionRequest{}

	idTmp := s.D.Id()
	request.AuditProfileId = &idTmp
	request.OfflineMonths = &offlineMonths
	request.OnlineMonths = &onlineMonths
	request.IsOverrideGlobalRetentionSetting = &isOverrideGlobalRetentionSetting
	request.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "data_safe")
	response, err := s.Client.ChangeRetention(ctx, request)
	if err != nil {
		return err
	}

	if waitErr := tfresource.WaitForUpdatedStateWithContext(ctx, s.D, s); waitErr != nil {
		return waitErr
	}

	val := s.D.Get("change_retention_trigger")
	s.D.Set("change_retention_trigger", val)

	workId := response.OpcWorkRequestId
	return s.getAuditProfileFromWorkRequest(ctx, workId, tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "data_safe"), oci_data_safe.WorkRequestResourceActionTypeUpdated, s.D.Timeout(schema.TimeoutUpdate))

}

func AuditProfileSummaryToMap(obj oci_data_safe.AuditProfileSummary) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.AuditCollectedVolume != nil {
		result["audit_collected_volume"] = strconv.FormatInt(*obj.AuditCollectedVolume, 10)
	}

	if obj.CompartmentId != nil {
		result["compartment_id"] = string(*obj.CompartmentId)
	}

	if obj.DefinedTags != nil {
		result["defined_tags"] = tfresource.DefinedTagsToMap(obj.DefinedTags)
	}

	if obj.Description != nil {
		result["description"] = string(*obj.Description)
	}

	if obj.DisplayName != nil {
		result["display_name"] = string(*obj.DisplayName)
	}

	result["freeform_tags"] = obj.FreeformTags

	if obj.Id != nil {
		result["id"] = string(*obj.Id)
	}

	if obj.IsOverrideGlobalPaidUsage != nil {
		result["is_override_global_paid_usage"] = bool(*obj.IsOverrideGlobalPaidUsage)
	}

	if obj.IsOverrideGlobalRetentionSetting != nil {
		result["is_override_global_retention_setting"] = bool(*obj.IsOverrideGlobalRetentionSetting)
	}

	if obj.IsPaidUsageEnabled != nil {
		result["is_paid_usage_enabled"] = bool(*obj.IsPaidUsageEnabled)
	}

	if obj.LifecycleDetails != nil {
		result["lifecycle_details"] = string(*obj.LifecycleDetails)
	}

	if obj.OfflineMonths != nil {
		result["offline_months"] = int(*obj.OfflineMonths)
	}

	if obj.OnlineMonths != nil {
		result["online_months"] = int(*obj.OnlineMonths)
	}

	result["state"] = string(obj.LifecycleState)

	if obj.TargetId != nil {
		result["target_id"] = string(*obj.TargetId)
	}

	result["target_type"] = string(obj.TargetType)

	if obj.TimeCreated != nil {
		result["time_created"] = obj.TimeCreated.String()
	}

	if obj.TimeUpdated != nil {
		result["time_updated"] = obj.TimeUpdated.String()
	}

	return result
}

func AuditTrailToMap(obj oci_data_safe.AuditTrail) map[string]interface{} {
	result := map[string]interface{}{}

	if obj.AuditCollectionStartTime != nil {
		result["audit_collection_start_time"] = obj.AuditCollectionStartTime.String()
	}

	if obj.AuditProfileId != nil {
		result["audit_profile_id"] = string(*obj.AuditProfileId)
	}

	if obj.CanUpdateLastArchiveTimeOnTarget != nil {
		result["can_update_last_archive_time_on_target"] = bool(*obj.CanUpdateLastArchiveTimeOnTarget)
	}

	if obj.CompartmentId != nil {
		result["compartment_id"] = string(*obj.CompartmentId)
	}

	if obj.DefinedTags != nil {
		result["defined_tags"] = tfresource.DefinedTagsToMap(obj.DefinedTags)
	}

	if obj.Description != nil {
		result["description"] = string(*obj.Description)
	}

	if obj.DisplayName != nil {
		result["display_name"] = string(*obj.DisplayName)
	}

	result["freeform_tags"] = obj.FreeformTags

	if obj.Id != nil {
		result["id"] = string(*obj.Id)
	}

	if obj.IsAutoPurgeEnabled != nil {
		result["is_auto_purge_enabled"] = bool(*obj.IsAutoPurgeEnabled)
	}

	if obj.LifecycleDetails != nil {
		result["lifecycle_details"] = string(*obj.LifecycleDetails)
	}

	if obj.PeerTargetDatabaseKey != nil {
		result["peer_target_database_key"] = int(*obj.PeerTargetDatabaseKey)
	}

	if obj.PurgeJobDetails != nil {
		result["purge_job_details"] = string(*obj.PurgeJobDetails)
	}

	result["purge_job_status"] = string(obj.PurgeJobStatus)

	if obj.PurgeJobTime != nil {
		result["purge_job_time"] = obj.PurgeJobTime.String()
	}

	result["state"] = string(obj.LifecycleState)

	result["status"] = string(obj.Status)

	if obj.SystemTags != nil {
		result["system_tags"] = tfresource.SystemTagsToMap(obj.SystemTags)
	}

	if obj.TargetId != nil {
		result["target_id"] = string(*obj.TargetId)
	}

	result["target_type"] = string(obj.TargetType)

	if obj.TimeCreated != nil {
		result["time_created"] = obj.TimeCreated.String()
	}

	if obj.TimeLastCollected != nil {
		result["time_last_collected"] = obj.TimeLastCollected.String()
	}

	if obj.TimeUpdated != nil {
		result["time_updated"] = obj.TimeUpdated.String()
	}

	if obj.TrailLocation != nil {
		result["trail_location"] = string(*obj.TrailLocation)
	}

	result["trail_source"] = string(obj.TrailSource)

	if obj.WorkRequestId != nil {
		result["work_request_id"] = string(*obj.WorkRequestId)
	}

	return result
}

func (s *DataSafeAuditProfileResourceCrud) updateCompartment(ctx context.Context, compartment interface{}) error {
	changeCompartmentRequest := oci_data_safe.ChangeAuditProfileCompartmentRequest{}

	idTmp := s.D.Id()
	changeCompartmentRequest.AuditProfileId = &idTmp

	compartmentTmp := compartment.(string)
	changeCompartmentRequest.CompartmentId = &compartmentTmp

	changeCompartmentRequest.RequestMetadata.RetryPolicy = tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "data_safe")

	response, err := s.Client.ChangeAuditProfileCompartment(ctx, changeCompartmentRequest)
	if err != nil {
		return err
	}

	workId := response.OpcWorkRequestId
	return s.getAuditProfileFromWorkRequest(ctx, workId, tfresource.GetRetryPolicy(s.DisableNotFoundRetries, "data_safe"), oci_data_safe.WorkRequestResourceActionTypeUpdated, s.D.Timeout(schema.TimeoutUpdate))
}
