# Create a child tenancy

This example creates a child tenancy using the organization's default subscription. OCI emails activation instructions to the child tenancy administrator when creation succeeds.

## Prerequisites

- Authenticate the OCI provider as a principal in the parent tenancy with permission to create child tenancies. See [Details for Organization Management](https://docs.oracle.com/en-us/iaas/Content/Identity/Reference/organizationsreference.htm).
- Use the parent tenancy OCID for `parent_tenancy_ocid` and choose a child home region that the parent tenancy subscribes to. Configure the provider region separately, for example with the `OCI_REGION` environment variable or in your OCI configuration profile. See [Configuring the Provider](https://docs.oracle.com/en-us/iaas/Content/dev/terraform/configuring.htm).
- Choose a unique lowercase child tenancy name without special characters. Provide an administrator email address that can receive the activation message.

## Run the example

Set all four variables in your own `terraform.tfvars` file, then run:

```sh
terraform init
terraform validate
terraform plan -out=child-tenancy.tfplan
```

Review the plan. To create the child tenancy, run `terraform apply child-tenancy.tfplan`. Keep the Terraform state and saved plan private because they can include the administrator email.

## Cleanup

Terraform destroy removes the resource from state. To delete the child tenancy in OCI, follow [Delete a Created Child Tenancy of an Organization](https://docs.oracle.com/en-us/iaas/Content/General/Tasks/deleting_tenancy.htm).
