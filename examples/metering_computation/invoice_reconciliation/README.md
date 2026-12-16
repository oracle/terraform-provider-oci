# Invoice reconciliation usage query

A small Usage API example, similar to `../usage_only`. It calls `RequestSummarizedUsages` through `oci_metering_computation_usage`, filters on one billing invoice OCID, and groups monthly cost results by invoice and service.

This example does not create a schedule, generate report files, or require an Object Storage bucket.

## Inputs

Copy `terraform.tfvars.example` to `terraform.tfvars` and supply:

- `tenancy_ocid`: the customer tenancy.
- `region`: a Usage API region with invoice-reconciliation support and invoice data.
- `invoice_id`: a billing invoice OCID, not a schedule or saved-report ID.
- `time_usage_started` and `time_usage_ended`: valid RFC3339 start/end times.

Terraform does **not** automatically load `terraform.tfvars.example`. Create the actual `terraform.tfvars` file and replace its placeholders before starting Example Test, or export the matching `TF_VAR_` variables before launching a fresh workflow process. The workflow cannot answer Terraform's interactive variable prompts; missing inputs fail with `No value for required variable` / `EOF` during both apply and cleanup.

If `TF_VAR_tenancy_ocid` and `TF_VAR_region` are already supplied by your environment, the local `terraform.tfvars` file can contain just `invoice_id`, `time_usage_started`, and `time_usage_ended`. Do not leave placeholder tenancy/region entries in that file: file values override `TF_VAR_` values. The repository ignores `*.tfvars` files.

Dates remain required API inputs. In the current invoice-reconciliation implementation, request dates do not restrict the selected invoice facts; the invoice filter selects the data.

The query uses `COST`, not `USAGE_ONLY`, because invoice reconciliation does not support `USAGE_ONLY`. A successful request is not, by itself, proof that returned amounts reconcile to the entire invoice.

## Run

Use the feature provider build and an authenticated `terraform-federation-test` security-token profile authorized for the supplied tenancy.

For TERSI, select **7 — Example Test** and enter:

```text
metering_computation/invoice_reconciliation
```

Set `TF_VAR_region` in the terminal launching the workflow as well; it is used for authentication before Terraform reads the input file. Keep it consistent with `region`.

The workflow supplies the provider-source declaration. For standalone use, add a local `required_providers_block.tf`:

```hcl
terraform {
  required_providers {
    oci = {
      source = "oracle/oci"
    }
  }
}
```

With the workflow's local provider installation configured:

```sh
terraform init -plugin-dir="$provider_bin_path"
terraform validate
terraform apply
terraform state show oci_metering_computation_usage.invoice_reconciliation
```

The returned `items` are stored in Terraform state. This provider runs the query when creating the Terraform resource; an unchanged apply does not fetch it again. `terraform destroy` removes the query from state, not the invoice or its usage records.

Keep local inputs, credentials, and Terraform state out of version control.
