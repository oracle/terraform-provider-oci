---
subcategory: "Fleet Software Update"
layout: "oci"
page_title: "Oracle Cloud Infrastructure: oci_fleet_software_update_release_versions"
sidebar_current: "docs-oci-datasource-fleet_software_update-release_versions"
description: |-
  Provides the list of Release Versions in Oracle Cloud Infrastructure Fleet Software Update service
---

# Data Source: oci_fleet_software_update_release_versions
This data source provides the list of Release Versions in Oracle Cloud Infrastructure Fleet Software Update service.

Lists release version tokens.


## Example Usage

```hcl
data "oci_fleet_software_update_release_versions" "test_release_versions" {
	#Required
	version_type = var.release_version_version_type

	#Optional
	major_family = var.release_version_major_family
}
```

## Argument Reference

The following arguments are supported:

* `major_family` - (Optional) A filter to return only release versions that belong to the specified major version family. 
* `version_type` - (Required) Release version category to return. 


## Attributes Reference

The following attributes are exported:

* `release_version_collection` - The list of release_version_collection.

### ReleaseVersion Reference

The following attributes are exported:

* `items` - Catalog entries for the requested release version category. 
	* `display_name` - Display name for the release version. 
	* `is_latest` - Whether this entry is the latest supported release version for the category. 
	* `major_family` - Major version family grouping (for example, EXA_OL_8). 
	* `release_version_key` - Release version key 
	* `status` - Status of the release version. 

