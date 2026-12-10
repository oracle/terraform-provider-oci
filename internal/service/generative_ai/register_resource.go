// Copyright (c) 2017, 2024, Oracle and/or its affiliates. All rights reserved.
// Licensed under the Mozilla Public License v2.0

package generative_ai

import "github.com/oracle/terraform-provider-oci/internal/tfresource"

func RegisterResource() {
	tfresource.RegisterResource("oci_generative_ai_dedicated_ai_cluster", GenerativeAiDedicatedAiClusterResource)
	tfresource.RegisterResource("oci_generative_ai_endpoint", GenerativeAiEndpointResource)
	tfresource.RegisterResource("oci_generative_ai_generative_ai_private_endpoint", GenerativeAiGenerativeAiPrivateEndpointResource)
	tfresource.RegisterResource("oci_generative_ai_hosted_application", GenerativeAiHostedApplicationResource)
	tfresource.RegisterResource("oci_generative_ai_hosted_application_storage", GenerativeAiHostedApplicationStorageResource)
	tfresource.RegisterResource("oci_generative_ai_hosted_application_iam", GenerativeAiHostedApplicationIamResource)
	tfresource.RegisterResource("oci_generative_ai_hosted_deployment", GenerativeAiHostedDeploymentResource)
	tfresource.RegisterResource("oci_generative_ai_imported_model", GenerativeAiImportedModelResource)
	tfresource.RegisterResource("oci_generative_ai_model", GenerativeAiModelResource) // Register the factory without constructing the resource eagerly.
	tfresource.RegisterResource("oci_generative_ai_project", GenerativeAiProjectResource)
	tfresource.RegisterResource("oci_generative_ai_routing_profile", GenerativeAiRoutingProfileResource)
	tfresource.RegisterResource("oci_generative_ai_semantic_store", GenerativeAiSemanticStoreResource)
}
