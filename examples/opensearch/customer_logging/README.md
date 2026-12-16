# Customer logging example

Use OCI profile `oc1` with security-token authentication. Set `TF_VAR_region`
and `TF_VAR_compartment_id` for a dedicated test compartment. Set
`TF_VAR_config_file_profile=oc1` to select that profile. For a service test
endpoint, set `CLIENT_HOST_OVERRIDES` for the OpenSearch cluster client.
The customer-logging-enabled Limits property must be enabled for the service tenancy.

This example creates a VCN, subnet, and OpenSearch cluster with 10-day log retention.
For backward compatibility, use the existing `opensearch/opensearch_cluster`
example without adding logging configuration, supplying environment-specific test
variables for the released-provider baseline and local-provider plan comparison.

Run through the TERSI workflow tool's Example Test and Backward-Compatibility-Test steps.
Destroy the example resources after testing. Changing retention and another cluster
setting should be done in separate applies because the service accepts logging-only updates.

## Acceptance tests

In the workflow tool's **Acceptance Test** menu, select:

- `TestOpensearchOpensearchClusterResource_customerLogging`
- `TestOpensearchOpensearchClusterPipelineResource_customerLogging`

Both scenarios check creation with 10-day retention, update to 11 days,
singular/list data-source readback, and an ordinary display-name update that
preserves retention. The pipeline scenario uses a prepared enforcing sink cluster,
VCN/subnet/NSG, matching Vault username/password secrets, and two dedicated private
Object Storage buckets for input and source coordination. The service resource
principal must be able to read the buckets and secret bundles and manage bucket objects.

The pipeline scenario requires all eight fixture variables below. It is skipped
when fixtures are absent; check that the required live run reports no skips.

- `TF_VAR_customer_logging_sink_cluster_id`: an active enforcing sink cluster.
- `TF_VAR_customer_logging_vcn_id`: the test VCN.
- `TF_VAR_customer_logging_subnet_id`: a subnet in that VCN.
- `TF_VAR_customer_logging_nsg_id`: an NSG in that VCN.
- `TF_VAR_customer_logging_username_secret_id`: the sink username in Vault.
- `TF_VAR_customer_logging_password_secret_id`: the matching sink password in Vault.
- `TF_VAR_customer_logging_source_bucket`: a dedicated input bucket in the test tenancy and region.
- `TF_VAR_customer_logging_coordination_bucket`: a separate coordination bucket in the same namespace.

The scenario creates and destroys its pipeline. Prepared fixtures are referenced
without modification. After testing, delete any disposable fixtures you created;
empty the buckets before deleting them. Vault secrets follow scheduled deletion.
Keep secret values out of source control and uploaded logs.
