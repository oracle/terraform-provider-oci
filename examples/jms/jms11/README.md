# JMS 11 feature example

In workflow option 7, enter `jms/jms11` as the example path. Use the development
provider built after the rebase.

Set `TF_VAR_region`, `TF_VAR_fleet_ocid`, `TF_VAR_analytic_bucket_name`, and
`TF_VAR_analytic_bucket_namespace` for the same environment. Configure the JMS
`CLIENT_HOST_OVERRIDES` entry and authenticate the `terraform-federation-test`
OCI CLI profile. The workflow supplies the provider requirement.

This example creates an application label and an EXPORT_DATA task schedule on
an existing fleet, then reads both through their singular and plural data
sources. The fleet and destination bucket must already exist. The service must
have permission to use the bucket. The workflow destroys only the label and
schedule it creates.

The default recurrence starts in 2030 to keep execution outside the test window;
replace `TF_VAR_execution_recurrences` with another future start when needed.
The example verifies schedule management and stored filter settings, rather
than executing an export.

## Analysis-result acceptance fixture

The crypto, Java migration, and performance tuning analysis-result acceptance
checks require `TF_VAR_jms_missing_analysis_work_request_ocid`. Set it to a validly
formatted work request OCID that does not exist in the target environment. The
checks assert that this filter returns no results; do not use a completed work
request or leave it unset. Fixture OCIDs belong in environment variables.
