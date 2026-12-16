# JMS backward compatibility example

In workflow option 5, enter `jms/backward_compatibility` as the example path.
Set `TF_VAR_region`, `TF_VAR_fleet_ocid`, and the JMS `CLIENT_HOST_OVERRIDES`
entry for the same environment. Authenticate the `terraform-federation-test`
OCI CLI profile before running the workflow.

This example reads an existing fleet's analysis-result lists and export settings,
and creates a SCAN_LIBRARY task schedule using fields available before JMS 11.
It reads the schedule through its singular and plural data sources. The released
provider creates the schedule; the development provider must refresh its state
with no plan changes. The workflow then destroys the schedule.

The default recurrence starts in 2030 so the scan will not execute during the
check. Set `TF_VAR_execution_recurrences` to another future recurrence when needed.
The example uses session-token authentication; the workflow supplies the provider
requirement for each phase.

It also verifies existing data-source configurations without the JMS 11
work-request filters. With an empty fleet, it cannot verify populated
analysis-result filtering. New labels and scheduled exports are covered by the
JMS acceptance tests and feature examples.
