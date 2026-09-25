# Redis cluster IPv6 endpoints

This example creates one non-sharded cluster and one sharded cluster in an existing dual-stack subnet. It demonstrates the computed IPv6 endpoint fields on both the cluster resource and the `oci_redis_redis_cluster` data source.

The subnet, VCN, and their network configuration are external prerequisites. This example does not create, modify, or delete them, or create any tag namespaces.

## Prerequisites

1. Use a region and subnet where OCI Cache IPv6 endpoints are supported. The subnet must have both IPv4 and IPv6 address space available for the clusters.
2. Have permission to create and delete clusters in the target compartment and use the existing subnet.
3. Use a provider build that exposes `primary_endpoint_ipv6address`, `replicas_endpoint_ipv6address`, and `discovery_endpoint_ipv6address`.
4. Copy `terraform.tfvars.example` to `terraform.tfvars` and supply `compartment_id` and `subnet_id`. These have no defaults. A separate VCN OCID is not needed because the subnet already belongs to a VCN.
5. Authenticate the configured OCI profile before running. The defaults use `SecurityToken`, profile `DEFAULT`, and region `us-ashburn-1`.

The defaults match the IPv6 acceptance test: `VALKEY_8_1`, two nodes in the non-sharded cluster, and three shards with two nodes per shard in the sharded cluster. Each node has 2 GB of memory. Override these settings in `terraform.tfvars` as needed; `shard_count` must be an odd integer of at least three.

## Run

If your Terraform configuration does not already declare the OCI provider source, add the following block to a separate `.tf` file before initializing. The provider-development workflow supplies this block automatically, so do not add a duplicate when running through that workflow.

```hcl
terraform {
  required_providers {
    oci = {
      source = "oracle/oci"
    }
  }
}
```

```sh
terraform init
terraform plan
terraform apply
terraform output
terraform plan
```

The outputs include each cluster OCID and the IPv6 endpoints from both its resource and data source:

- `nonsharded_cluster`: `primary_endpoint_ipv6address` and `replicas_endpoint_ipv6address`.
- `sharded_cluster`: `discovery_endpoint_ipv6address`.

For an IPv6-enabled cluster, the applicable addresses should be populated and match the corresponding values under `data_source`. Endpoints for the other cluster mode are not expected. These fields are computed by the provider from the API response; do not set them in the resource configuration. The final plan should report no changes.

The display names use a fixed prefix so that repeated plans do not introduce name changes. Set a different `display_name_prefix` for independent runs, and keep it unchanged during a run.

## Cleanup and workflow testing

A normal `terraform apply` leaves both clusters running. To delete only the two clusters created by this example, run `terraform destroy`. The existing subnet and VCN are not managed in this state and are not deleted.

For provider-development testing, select **Step 7: Example Test** and enter `redis/redis_cluster_ipv6`. Configure the variables and intended environment before starting. Step 7 initializes the local provider, applies the example, and then destroys the test clusters. It does not run the final no-change plan shown above or the dedicated acceptance test's endpoint assertions; inspect the endpoint outputs in its report as well.
