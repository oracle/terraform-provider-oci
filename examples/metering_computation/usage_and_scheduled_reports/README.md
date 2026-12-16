# Usage queries and scheduled reports

This is a legacy-compatible configuration for TERSI option **5 — Backward-Compatibility-Test**.
It exercises all five existing resource/data-source types changed by the invoice-reconciliation feature in one report:

| Terraform block | Coverage |
| --- | --- |
| `oci_metering_computation_usage.test_usage` | Usage resource |
| `oci_metering_computation_schedule.test_schedule` | Schedule resource |
| `data.oci_metering_computation_schedule.test_schedule` | Singular schedule data source |
| `data.oci_metering_computation_scheduled_run.test_scheduled_run` | Singular scheduled-run data source |
| `data.oci_metering_computation_scheduled_runs.test_scheduled_runs` | Scheduled-runs list data source |

The example intentionally omits invoice filtering/grouping, `invoice_id`, `report_type`,
`output_options`, and the new output formats. It must work with the released provider
before the workflow checks the same configuration and state with the local provider.

## Safety and prerequisites

- Use a test tenancy and an authenticated `terraform-federation-test` security-token
  profile with permission to query usage, create/read/delete schedules, and read scheduled runs.
- Use an existing test bucket with the permissions required for scheduled-report
  delivery. The defaults reuse `../schedule/main.tf`: bucket `costCsv`, namespace
  `r1uoqjtybbv4`, destination region `us-seattle-1`. These are example values, not a
  live verification of your destination. Override them if they do not match your
  test tenancy. The example does not create or delete the bucket.
- Supply an existing completed scheduled-run OCID whose parent schedule still exists
  and is accessible in the same tenancy and region. The list lookup uses the parent
  schedule ID returned by that run, so a separate `schedule_id` input is not needed.
- The workflow creates and deletes a separate Cost Analysis schedule. The existing
  run and its parent schedule are read only; do not import them as managed resources.
- Choose a unique `schedule_name` and a **fixed future** `schedule_time_scheduled`,
  comfortably after the test will finish. Do not use `timestamp()` or change inputs
  between phases: this would cause a replacement plan rather than test compatibility.
  The default is `2026-11-12T00:00:00Z`; override it before that date becomes current
  or past, and leave enough time for cleanup.
- The schedule can generate reports if it reaches its start time before cleanup.
  If cleanup fails, remove only the test schedule created by this configuration.

## Inputs and execution

1. Supply the three required inputs before launching the workflow:
   `TF_VAR_tenancy_ocid`, `TF_VAR_region`, and `TF_VAR_scheduled_run_id`.
   Keep using your existing valid exports; no credentials or OCIDs are hardcoded.
2. The other inputs now have defaults. The usage interval is
   `2020-01-01T00:00:00.000Z` through `2020-01-02T00:00:00.000Z`, matching the existing
   `usage` and `usage_only` examples. Override it with another fixed historical
   interval aligned to UTC midnight if needed. Check the bucket and future schedule
   time described above before running the test.
3. `terraform.tfvars` is optional if the environment supplies the three required
   inputs and the defaults fit your test environment. For overrides, copy
   `terraform.tfvars.example` to `terraform.tfvars`, then uncomment and fill only
   the relevant assignments. Do not leave active placeholder assignments: file
   values override environment variables and defaults. The template itself is not
   loaded automatically. Keep `TF_VAR_region` set even when using a file, since
   workflow authentication happens before Terraform reads it. The workflow cannot
   answer interactive prompts for missing required variables.
4. Select **5 — Backward-Compatibility-Test**, answer `y`, and enter:

   ```text
   metering_computation/usage_and_scheduled_reports
   ```

TERSI supplies `required_providers_block.tf`. The workflow initializes and applies the
released provider, checks for a no-change plan, initializes the local provider,
checks for another no-change plan, and destroys the test resources. Do not replace
this process with a local-provider-only example or acceptance-test run.

Keep inputs unchanged and do not suppress diffs with `ignore_changes`. If either
post-apply plan proposes changes, inspect that failure before uploading evidence.
Successful formatting or `terraform validate` alone does not prove backward compatibility.

After a successful run, check that the generated `/tmp/back-compat-dexreq<id>_<timestamp>.txt`
contains all five Terraform types above, including reads/refreshes during the
local-provider plan, and that cleanup succeeded. Use that complete report as evidence.
The local workflow replaces its previous matching backward-compatibility attachment;
separate runs of `usage` and `schedule` should not be assumed to accumulate coverage.

Keep `terraform.tfvars`, credentials, state, and generated logs out of version control.
No root outputs are needed: the workflow logs provide the execution evidence without
introducing output-only diffs from newly added computed attributes.
