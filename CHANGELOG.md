## 10.1.0 (December 22, 2026)

### Added
- Support additional DIF services
- Support FIFO queues in OCI Queue service
- Support for OCI Compute: RDMA Fabric Details in Capacity Topology HPC Island API
- Support for Remote SSH access for Data Science Notebooks VS Code Integration
- Support for compartment isolation of email domains
- Support Advanced URL Filtering with Network Firewall validation

### Bug Fix
- Prevent sending node_source_details and node_shape_config updates if there are no changes
- Write Data Safe audit trail start time in RFC3339

## 10.0.0 (December 16, 2026)

### Added
- Support for Exadata Fleet Update - Search criteria for Exadata Releases 26.1
- Support for Java Management Service 11.0
- OCI Cache IPv6 endpoint support with acceptance tests and example
- Support for OKE: Portable Subnet Selection for Public and Private Kubernetes Load Balancers
- Support for invoice reconciliation in Metering Computation
- Support OpenSearch cluster and pipeline customer logging
- Support for OCI Control Center (OCC) 4.9 Feature Release

### Deprecation
- Removed Capacity_management_Internal Resources and Datasources

### Bug Fix
- Clarify child tenancy Terraform setup and cleanup
- Preserve channels for in-place Windows UMA updates

## 9.16.0 (December 9, 2026)

### Added
- Support caller-supplied OKE ServiceAccount tokens
- Optimize in-process provider execution
- Support public OCI provider package
- Support for ADB-S: NewDev - Autonomous AI Vector Database
- Customer-initiated DenseIO diagnostic reboot support with explicit local NVMe data-loss acknowledgement
- Support for Deprecate optional field kmsKeyId in UpdateFusionEnvironment API
- Support for PostgreSQL Auto Scaling
- Support for Data Safe - Audit Trails management for Target Database Group
- Support for ZRCV Protected Database Dashboard (Analytics API)
- Support for DBaaS Select AI for Exadata and Database Cloud Services
- Support for Multi-cloud object storage support
- Support for BDS 3.6.0 - Feature Enhancement
- Support for LBaaS ICMP ping response based on backend set health
- Support for OCI Globally Distributed Database was restored in v9.15.0

### Bug Fix
- Prevent OCI Cache config set replacement caused by item reordering
- revert node_pool_cycling_details change
- Handle omitted backend weight with ignore_changes

## 9.15.0 (November 25, 2026)

### Added
- Support for Thales HSM support for ADBD and ADB-CC
- Support for OCI GoldenGate deployment type: Oracle AI Data Catalog
- Support for Strengthening control-plane security, automation, scalability, and observability
- Support for standalone instance pool maintenance policy
- Support for OCI Batch Service capacity reservations

### Bug Fix
- DataSafe Audit profile management resource update and retention fix
- Correct Terraform compartment-name uniqueness documentation
- Preserve zero TTL values in DNS RRSets, stop sending the deprecated compartmentId request parameter, and improve DNS resolver and RRSet documentation
- upgrade Go to 1.26.11


## 9.14.0 (November 17, 2026)

### Added
- Support older-version acknowledgement for database resource
- Support for Rolling-upgrade feature enhancements
- Support for Dynamic Weighted Load Balancing for LBaaS
- Support for ADB-S: Support Agent-to-Agent (A2A) and MCP Server as Part of Built-in Tools
- Support for CCCP API changes to support public APIs TerminateInstance, AttachVolume, DetachVolume
- Support for Lustre File Service (LFS): Object Tiering - policy based data movement between storage tiers
- Support for customer SSL decryption for ExaDB-C@C infrastructure management connections
- S- Support for FA Platform: CPQ Migration
- Support for ADB-S: Built-in Tools - Add Concurrent Sessions as an Input

### Bug Fix
- Honor provider region for OKE workload identity
- Compare mount target throughput numerically
- fixed vulnerability in golang.org/x/net package

## 9.13.0 (November 11, 2026)

### Added
- Support OCI Data Science SMOKE enhancements, custom networking and capacity reservations
- Support for Exadata Fleet Update DB/GI/Guest OS version control (EXADB-XS/EXADB-D/EXADB-C@C)
- Support for Launch Override Support in Instance Pools


## 9.12.0 (November 4, 2026)

### Added
- Support for OCIR: Enabling Pull-through cache, multi-region and top-level repository capabilities and Global Endpoint for US Multi region
- Support for listingId in SELF usage submission APIs

### Bug Fix
- Data Science artifact signature lifecycle handling and model deployment update support
- Restore systemTags support to container engine resources
- Prevent sending node_pool_cycling_details in update request if there are no changes
- Fix database import panic on nil Data Guard IDs
- Run Terraform Integration Test - ADBD

## 9.11.0 (October 21, 2026)

### Added
- Support for Oracle Public Safety and Security (AI-World)
- OCI OpenSearch remote reindexing support and tests
- Support for OCI GoldenGate Release 12 connections
- Support for OCI Console support for Dynamic Resource VM Resource Management
- Support for GenAI - Bring Your Own Reservations for DAC
- Support for Include support for PostgreSQL (Changes to existing API/UI-ONLY)
- Support child tenancy creation with governance options
- Support for CDB Clone and Snapshot feature for ExaDB-XS databases | ExaDB-XS
- Support for Major version migrations (in-place upgrade) and documentation updates

### Bug Fix
- Update Managed Kafka Addon entity

## 9.10.0 (October 14, 2026)

### Added
- DEXREQ-9012: Database Migration Data Verification support
- Support for ADBS: Essbase Integration as External App
- Support for DBMCI - Key Pool for Oracle Database@AWS
- Support for DBAAS - Key Pool for Oracle Database@AWS
- Support OpenSearch master user authentication details

### Bug Fix
- cosmetic changes to reduce patches
- Retry KMS key creation on DNS NXDOMAIN
- TERSI-5525 correct identity tag default documentation references
- Support DEFAULT validator type for identity tag

## 9.9.0 (October 6, 2026)

### Added
- Support for Alloy - SKU Configuration/Enablement
- Support remote NVMe volumes
- Support for TERSI-4567 Extension to be Completed GenAI API Key Support

### Bug Fix
- remove duplicate shape argument from core instance example
- Correct OAC management attribute references
- Support OCI Cache upgrades with custom configuration sets
- TERSI-5553 support non-IAM hosted deployment destroy
- Metering Computation resource discovery only at tenancy scope

## 9.8.0 (September 30, 2026)

### Added
- Fixed root compartment export name resolution
- Fixed documentation categorization and explicitly mention unavailable resources
- Support for Data Safe - ExaDB-C@C and ExaDB-D integration for target registration at scale
- Support for NatOnDrg
- Support for VM Cluster horizontal scaling | ADB-D & ADB-C@C - Phase 2
- Support for Data Safe - Data Subsetting support

### Deprecation
- Add kms_key_id deprecation notice for Fusion Environment

### Bug Fix
- Fixed indentation in of markdown files for database_migration & ocvp services
- Resource Discovery authentication error guidance
- Propagate context while retrieving DB home information
- Fix artifacts container configuration Terraform documentation
- Handle Data Safe finding details returned as strings and stabilize refresh
- Remove privateIpId suppression from instance configuration.
- Refresh current DB home after database upgrade

## 9.3.0 (September 22, 2026)

### Added
- DEXREQ-8552: fix generated Assessment conflicts
- Support for Generative AI model discovery and routing profiles
- support for Data Safe Crypto Posture Assessment
- Support for Usage Based SaaS listings on Marketplace [SELF v2]
- OCI Functions source_details support for container images, archives, pre-built sources, runtime configuration, runtime data sources, validation, work-request waits, tests, examples, deprecation message and documentations
- Support for Recurring Maintenance Window
- Support for Data Science: Bring Your Own Reservations

### Deprecation
- WLMS EOL - deprecating terraform resources

### Bug Fix
- Retire security attribute before delete

## 9.2.0 (September 16, 2026)

### Added
- Support OCVP VMware binary action data sources
- Support for BYOK - Bring Your Own Keys for PSQL.


## 9.1.0 (September 9, 2026)

### Added
- Support for Configurable fault domain
- Redis CRR secondary and standalone conversion support with tests and documentation

### Bug Fix
- Fix ResolverEndpoint security attributes state handling
- ignore empty string for maximum_surge and maximum_unavailable

## 8.30.0 (September 2, 2026)

### Added
- Fix for outdated OCI tutorial link and always-free TLS certificate example
- Support for OCI IoT Service: IoT Flow Runtime (Node-RED)
- Support for Quick Launch option for BaseDB
- Support for In Tenancy Validation (ITV) Control Plane Service
- Support for ADB-S: Ability to Change Maintenance Window Post Provisioning

### Bug Fix
- Deprecate 2025 Terraform Support for distributed_database

## 8.29.0 (August 25, 2026)

### Added
- Support for ZPR Security Attribute Onboarding for RCV CP
- Support for BDS 3.5.0 - Feature Enhancements
- Support for MySQL HeatWave Service: Blue/Green Deployments

### Bug Fix
- Remove restrictive DNS zone validation
- Send optional FastConnect update fields only when changed

## 8.28.0 (August 19, 2026)

### Added
- Support for Support out-of-place restore (iRestore) - ZDRLA | ExaDB-C@C
- IPv4-IPv6 dualStack support for computeinstanceagent Data sources

### Bug Fix
- support Hosted Deployment IAM application
- Tolerate released private IP during mount target read (GetPrivateIp 404 wedges refresh) 
- Notice to Deprecate 2025 Terraform Support for distributed_database
- remove hardcoded local path

## 8.27.0 (August 11, 2026)

### Added
- Support for Compute Host Group API - Quick Recycle Settings Enhancement
- Support for Exadata Live Update for ExaDB-C@C DomU update |ExaDB-D/C@C/XS
- Support for HDDP Control Plane DEXREQ Oracle Cloud Infrastructure (OCI) Healthcare Device Data Platform (HDDP) Service
- Support for Local Timezone in Resource Scheduler
- Support for ADBS: Availability Domain Selection During and Post Provisioning

### Bug Fix
- DATASEC-11511 Fix ZPR configuration discovery import ID

## 8.26.0 (August 5, 2026)

### Added
- context propagation for management resources in database_management service
- context propagation for resources in database_management - part 3
- context support into database_management resources - part 1
- Support for ACD Backup info and Cloning Phase 2 (Timestamp, CPU parameter, subsetting) | ADB-D & ADB-CC
- Support for Automatic failover with FSFO
- Support for OpenSearch cluster network security groups
- Upgrading packages to fix vulnerabilities

### Bug Fix
- resolve no-op patches
- Disable DevOps pipeline commit triggers after Merino migration

## 8.25.0 (July 28, 2026)

### Added
- Support for Azure & GCP KMS Integration for ExaDB-XS
- context propagation for subset of resources in database service.
- Support for OCI-AWS interconnect virtual circuit fields
- Support for OCI GoldenGate Release 11 connections
- Support for Tasks for ORM : Tracking Ticket API Access Control for ADB-D and ADB-C@C
- Support Retention Lock for Block Backups

### Bug Fix
- Database Tools - MCP Server, DB API Gateway Config, IAM Auth (Data Plane)

## 8.24.0 (July 22, 2026)

### Added
- Support for multiple semantic models in OAC PaaS instances
- Support for Multiple Fastconnect Enhancements
- Support for File Storage Service Compartment level quotas
- Support Generative AI hosted application and deployment resources

### Bug Fix
- Clarify container repositories data source attributes
- Fix Data Safe target database credential-only updates
- Fix migration asset docs example
- go vet fix for Logf call

## 8.23.0 (July 14, 2026)

### Added
- FSS persistent volumes for Container Instances
- Support for ZPR Security Attribute Onboarding for ODA Private endpoint
- Support for datacc service
- Support for Adding AI Agents features support in AIDP
- Support for GPU Memory Cluster Support In Instance Pool
- Support for OSMH: Endpoint Update for IPv6 GA
- placement_constraint_details (optional parameter) to oci_core_compute_cluster resource
- Support for Data Safe auditing usability enhancements
- support for Default DRG RT Management resource
- Support generic WorkloadIdentityFederation authentication for non-OKE kubernetes

### Bug Fix
- Fix IPv6 semantic diff suppression for core VNIC pair details
- oci_psa_private_service_access resource discovery
- Improve events rule condition and action schema

## 8.22.0 (July 8, 2026)

### Added
- Support generic WorkloadIdentityFederation authentication for non-OKE kubernetes

### Bug Fix
- Fix IPv6 semantic diff suppression for core VNIC pair details
- oci_psa_private_service_access resource discovery
- Improve events rule condition and action schema

## 8.21.0 (June 30, 2026)

### Added
- Support for Generative AI project resource and memory config updates
- Support for CCP Windows Alloy BYOL project
- Support for Sending a tags-only update can still send compute-node scale intent.
- Support initial jitter for Data Science schedules
- Support for Point in Time Recovery (PITR) for PSQL.
- Support for Object Storage Bucket Encryption Keys (UI & API)
- Support for SKE: Virtual Node Pool Cycling

### Bug Fix
- Reconcile replica KMS key state for block volume replicas
- Fix Unable to set sysvar_binlog_row_value_options to empty string

## 8.20.0 (June 24, 2026)

### Added
- Support for API Gateway - Static Redirect URL in Authentication policy plugin
- Support for Ability to push OCI Log Analytics Log Group details for an OPA instance attached to the OIC Integration instance
- security attributes for resolverEndpoints
- Support for ADBS: Ability to query and find ADBS instances

### Bug Fix
- Docs for Object Storage Private Endpoint support
- fixed body parameter interface for functions and adbd resources

## 8.19.0 (June 16, 2026)

### Added
- Support for Support for Kerberos Auth for Postgresql
- Support for Cross Region Replication with Hot Standby
- Support for Start/Stop db system
- Support for PSQL Performance Insights.
- Support for Multi-Link Organization Management Platform
- Support for APM - APM data to Log Analytics Services
- Support for OKE: OKE Node Pool Support for Compute Clusters and HostGroup
- support for OCI opensearch coordinator node
- Support for Oracle Cloud Migrations ZPR Support
- Support for APM - Config API Update to Allow Storage of Large Data Files - API Only
- Security attributes field in object storage private endpoint
- Support for Operator Access Control Integration for ExaDB-D in Public Cloud
- Support for Desktop as a Service: ZPR Security Attributes

### Bug Fix
- Fix database destroy state handling
- Only send localVolumeSizeInGB in UpdateInstanceShapeConfigDetails when specified
- Fix for Software Update Variable Name And Secret Exposed Vul
- Fix DevOps deploy environment network channel NSGs

## 8.18.0 (June 10, 2026)

### Added
- Support for IdentityPropagationTrust JWT/RPST and X509/UPST Terraform attributes
- Support for Delegate Access Control for Exadata Database Service on Exascale Infrastructure
- Support for Oracle assisted Patching on ExaDB-XS
- Support for Public connectivity for Kafka clusters
- Support for exporting LOGAN Log Groups and Ingest Time Rules
- Support for IPv6 Single Stack Support for P0 Customers
- Support for Improve visibility of mapping between GMC and GMF
- Support for Self-Hosted Models: Improved DAC user experience for hardware shapes for DAC hardware.
- Support for MHS - IPv6 support on MySQL endpoints
- Support for DBM - API changes for ZPR Security Attribute Support - API only
- Support for Support VMware BYOL with VCF 5.2 (Fast Follow) && Bug Fix - Esxi host current_commitment and next_commitment variables do not not apply
- Support for Exascale Phase 2.5 Ability to Provision More VMs
- Support for OPSI - API changes for ZPR Security Attribute Support - API only

### Bug Fix
- Added Autonomous Test Changes for Sub Test in ADBCC
- Update domains user example to avoid default password value
- OIC3 : Terraform Service tag (system tags) going out of sync; cannot execute plan
- Per-Tenancy Synchronization in oci_identity_policy provider to fix NoEtagMatch failures

## 8.17.0 (June 2, 2026)

### Added
- Support for DBM - API changes for ZPR Security Attribute Support - API only
- Support for Support VMware BYOL with VCF 5.2 (Fast Follow) && Bug Fix - Esxi host current_commitment and next_commitment variables do not not apply
- Support for Exascale Phase 2.5 Ability to Provision More VMs
- Support for OPSI - API changes for ZPR Security Attribute Support - API only

### Bug Fix
- TERSI-5365: Bug 39270780 - OIC3 : Terraform Service tag (system tags) going out of sync; cannot execute plan
- Per-Tenancy Synchronization in oci_identity_policy provider to fix NoEtagMatch failures

## 8.16.0 (May 27, 2026)

### Added
- CRUD operations for saved searches
- Support for Multicloud Policy API
- Support for compute shape selection to check capacity while creating CPG
- Support for GGS Disaster Recovery Phase 2
- Support for OCI Data Science SM-OKE
- Support for ZeroETL Mirror Phase 4
- Support for Monthly infrastructure maintenance using scheduling policy | Policy, Planing and Monthly MR ExaCC, ExaCS
- Support for OCI Data Science Multiple Inference Endpoints Support
- Support for Flex Dense Update Parameter in API for Local Volume Attached to VM
- Support for Veridata as GoldenGate Deployment Type
- Support for NGFW - OHAI Monitoring requirements & Certificate rotation improvements (API Only)
- Support for ODSC - ML Applications - IDCS Auth Modes Removal
- Support for Zero Trust Packet Routing on OKE
- Support for VM Cluster horizontal scaling | ADB-D & ADB-C@C

### Bug Fix
- Handle Missing Infrastructure lifecycle state without forcing distributed database recreation
- Wait for VCN DNS resolver association data source availability
- Fix Instance Configuration Security Attribute Mapping

## 8.15.0 (May 20, 2026)

### Added
- Support for New Data Source for Resource Query for Terraform
- Support for Resource Analytics - ADW and OAC CPU config options
- Changes for BDS 3.4.0 - Feature Enhancements and New Feature Additions
- Support for BDS 3.3.0 - Feature Enhancements
- Support for Log Analytics Resource Export
- Support for Resource Analytics Data Population Status on Tenancy Attachment
- Support for Customer Cost Anomaly Detection TC and SDK changes
- Support for MHS - Create replica DB system
- Support for Database Tools - MCP Server, DB API Gateway Config, IAM Auth (Control Plane)
- Support for CPG / SG Support In Compute Capacity Report APIs (API ONLY Release)
- Support for Streaming service - WorkRequest feature for CP operation
- Support for imported certificates


## 8.14.0 (May 13, 2026)

### Added
- Support for Add a new networkType - ACCELERATEDPV
- Support for Database Tools - MCP Server, DB API Gateway Config, IAM Auth API ONLY (Data Plane)
- Support for OCI IoT Service Indirectly Connected Devices
- Support for PATCH APIs to add/delete multiple IPv6 prefixes

### Bug Fix
- Treat failed Batch Context as deleted during destroy
- Updated timeout for update network firewall workflow.
- Support to delete GUA on VCN using existing boolean

## 8.13.0 (May 5, 2026)

### Added
- Support for Backup Config and zero data loss protection fields
- Support detaching all load balancers from instance pools
- Support for preserving db_domain on oci_database_db_system updates without recreation
- Fix pipeline hydration list WR retry logic

### Bug Fix
- remove default value of generate_type in autonomous database wallet
- Avoid parallelism in all NLB CP sub resources, Update Backend Set, Update Backend Set Unified and Update Listener bug fixes

## 8.12.0 (April 29, 2026)

### Added
- support to enable dualstack for all service
- Support for OCI Batch Service – Release Version 1.0.2
- Support for [Java Management Service] OCA Plugins IPv6 GA readiness - Java Downloads Component (SDKs & TERSI ONLY)
- Support for [Java Management Service] OCA Plugins IPv6 GA readiness
- Support for [Java Management Service] OCA Plugins IPv6 GA readiness - Standalone Plane Component (SDKs & TERSI ONLY)
- Support for OCI Cache - Backup and Restore
- new shapes for rerank v4
- Support for Cloud Guard - Terraform updateTarget API
- changes to omit macsec from cc update requests if cc is in ccg

### Bug Fix
- Support for ignore_defined_tags in IdentityDomains resources

## 8.11.0 (April 22, 2026)

### Added
- Support reserved private IPs for Compute GPU memory clusters
- Context aware vaiant of function WaitForWorkRequest
- Support for GGS Release 10 Connections
- context propagation for subset of resources in database service.
- Support for Ability to change data reco sparse percentage - ExaDB-D and ExaDB-C@C
- Support for Functions Logging Enhancements
- Enable dual-stack endpoints for Events client
- Support for USAGE_ONLY queryType in usage-api
- Support for Implement CLI/SDK changes as part of ipv6 GA (API ONLY)

### Bug Fix
- Fixing build errors

## 8.10.0 (April 15, 2026)

### Added
- Support for Support VMware BYOL with VCF 5.2
- Support for Build resiliency for Globally Distributed Database Services
- Support for Compute
- Support for Implement Customer self-service feature to add egress ports
- Support for OCI IoT service: Flexible Domain Group Resourcing Bug Fixes (non breaking changes API ONLY)
- Support for Cross-region Data Guard for Azure/GCP/AWS KMS-based databases
- Support for OCI FSS Ransomware Protection - Snapshot Lock
- OCI Control Center Alarm and Notifications feature terraform integrations
- Support for ADB-S: Adding Spatial Studio to Database Tools on the OCI console

### Bug Fix
- OIC3 : Trying To Update OIC Allowlisting Using Terraform script Fails
- Support for on demand bootstrap script execution
- Mend remaining inconsistencies between VCN IPv6 CIDR config and Terraform States

## 8.9.0 (April 8, 2026)

### Added
- Support for load balancer bulk attach/detach for instance pools
- Support for Oracle AI for Data
- Support for Object S3 Virtual Style- Existing buckets
- Support for OKE Generic VNIC Attachments
- Support for IPA - Add currentSize field to GET instancePool APIs (API ONLY)
- Support for OSMH v3.2 Updates to ALX, Ubuntu Support and Dynamic Groupings
- Support for VMware to OLVM Virtual Machine Migrations
- Support for Management Agent: Support for IPv6 dual-stack

### Bug Fix
- Preserve configured IPv6 pair details and derive missing pair details from API during refresh
- Terraform backward compatibility for subnet IPv6 prefix configuration

## 8.8.1 (April 2, 2026)

### Bug Fix
- Registered missing resource/datasource oci_gdp_* (Hotfix)

## 8.8.0 (April 1, 2026)

### Added
- Support for Subscription Model/Tiered pricing for SaaS Listings [SELF]
- support for zero data enable flag
- Support for Minor changes to existing OIC CP Public API to support approved existing DR design
- File Storage Service IPv6 mount target support, support for Custom CA certificates for LDAP Feature on Mount Targets
- Adding support for additional ADB types in Ops Insights
- Support for NLBCP - Reserved Private IP Support
- Support for Oracle Cloud Migration (OCM) - Bring Your Own Subnet (BYOS)
- Support for Custom CA certificates for LDAP Feature on Mount Targets
- Support for Data Science: Support Public Internet Access for Model Deployment

### Bug Fix
- correct oci_artifacts_container_repository import docs

## 8.7.0 (March 24, 2026)

### Bug Fix
- Inconsistency between VCN IPv6 CIDR config and Terraform States

## 8.6.0 (March 17, 2026)

### Added
- Support for ExaDB-C@C Custom TLS Scan Listener Port
- Support to Globally Distributed Database on Autonomous and Exascale Infrastructure and UI redwood migration
- Support for ML nodes

### Bug Fix
- getLifecycleStateReflect() fails to get to struct when the object is a pointer to an interface
- deploy_pipeline_parameters update fix

## 8.5.0 (March 10, 2026)

### Added
- Support for OCI IAM Identity Verification
- Support for Guarded Data Pipelines - GDP
- Support for IP Pool self serve API enhancements
- Support for CCCP - API changes to support VCNIP IP Lifetime feature

### Deprecation
- variables and init_variables fields in resource oci_mysql_mysql_configuration

### Bug Fix
- added support for real resource for ADBCC
- AIDP resource should wait for work request to succeed with proper entitytype
- for mising Image field in desktops collection list
- Support for IdentityDomains tags ordering and Group Members issue fix

## 8.4.0 (March 4, 2026)

### Added
- support for preserving state file on 404 for CRUD operations when ENV Var is set
- Support for User Managed Maintenance Schedules.
- 03/04 -  Support for OCI Cache with Valkey 8.1
- Support for Create Multiple Standby Databases in DG environment. | BaseDB
- Support for OS Patching Support Base DB
- Support for Data Safe - Accept TargetDatabase user credentials while running Data Masking
- Support for Ops Insights: Exadata Cost Management (Chargeback)

### Deprecation
- Removed password

### Bug Fix
- Removing unused service_configurations parameter from Cloud Guard Configuration documentation
- inference_key fix

## 8.3.0 (February 24, 2026)

### Added
- Support for OCI Private DNS - Zone Transparency and bug fixes
- Support for Exadata Fleet Update single patching support for Oracle assisted Patching on ExaDB-XS
- Support for MySQL HeatWave Service: Telemetry configuration
- Support for OCI Generative AI Agent - Model Selection Support at Agent and Tool level
- Support for SQLEndpoint Logging integration with OCI Logging

### Bug Fix
- allow send recoveryWindowInDays as 0 in ACD creation

## 8.2.0 (February 18, 2026)

### Added
- Support for Database Management : ExaDB-D/ExaDB-C@C Storage Monitoring
- Ip Pool Terraform
- Support for Customer-controlled publicIP decommission
- Support for MySQL HeatWave Service: Deferred Scheduled Maintenance
- Support for Compute: Declarative GPU Memory Cluster API


## 8.1.0 (February 10, 2026)

### Added
- Support for CP: Work on assessment TERSI ticket TERSI-4354 Workflow Style UI for Migrations
- Support for GenAI Image Generation
- Support for Exadata Fleet Update GI/DB fleet patching support for ExaDB-XS
- Support for FC Guardrails Create CrossConnect API
- Support for Compute Control Plane: Support Burstable Shapes in Capacity Report
- Support for MySQL HeatWave Service: Flexible Configuration Support (API ONLY)
- new listVulnerabilities endpoint plus extended response models for some of the existing endpoints

### Bug Fix
- Issue with updating shapes on the configuration and DB system resources
- Fix DisplayName null error for DevopsDeployEnvironments DataSource
- database encryption key location

## 8.0.0 (February 4, 2026)

### Added
- Support Exascale for VM Storage
- Support for Desktop as a Service: Video Input
- Support for Compute API IPV6 Support
- Support for Host API change - Adding a new field in listComputeHosts
- Support for Exascale Phase 2 Exascale for VM Storage | ExaDB-C@C
- Support for Desktop as a Service: Boot Volume Sizing
- Support for Pool Image Update
- Support for Desktop as a Service: Connection History and Status
- Desktop as a Service: Ephemeral Desktops
- Support for NGFW - Support for smaller Firewall (1Gbps) API ONLY Release
- Support for Log Analytics JuniperBerry Release

### Deprecation
- Removed GlobabllyDistributedDatabase

### Bug Fix
- Ignore changes to system_tags for Resource Analytics resources
- oci_dns_rrset behaviour changes
- OCI Terraform blocks customers from adding more than 2 IPv6 prefixes to a subnet

## 7.32.0 (January 27, 2026)

### Added
- Support for KMS on AWS
- Support for message fanout with filtering using Consumer Groups in Queue Service
- Support for Enable more processor families in cluster selection - Managed Kafka
- Support for IPA - Add Compute Cluster support to Instance Pools
- Support for BYOCA and CA Issuance Rules in OCI Certificates
- Support for OCVS Customer Operation Improvements
- Support for DIF - Addition of OCI Services
- Support for OCI OpenSearch Service LBaaS to NLB migration

### Bug Fix
- refactor computeHost to computeHosts
- Bugfix for UpdateLog in Logging provider

## 7.31.0 (January 21, 2026)

### Added
- Support for OCI IoT service: Flexible Domain Group Resourcing
- Support for SDK/CLI ExaDB-C@C Granular Scheduling & Infra Patching Improvements/Fixes
- Support for Allow skipDatapatch, skipClosedPDBs and applyDatapatch options in console UI | ExaCS&ExaCC
- Support for [DBaaS] DbConnectionBundle and Service-Owned Certificates DB Cloud Databases
- Support for ADB-S: Support Transportable Tablespaces
- Support for ADBS: Extend Wallet Rotation Grace Period to 72 hours
- fix for stateful resource for context aware resources (SIGINT propagation)
- Support to use retry-after header for 409 errors in retries


## 7.30.0 (January 14, 2026)

### Added
- Support for Log Analytics Associations
- junits - Follow up for Vanity URL support using API Gateway
- Support for OpenAI OSS 120B/20B Terraform DUE 1/14 OCI Generative AI - Project Starlight OSS 120B and 20B
- Support for Support out-of-place restore (iRestore), (ExaDB-D/C@C/XS/Base DB)
- support for Fleet Application Management Service 2.0.4
- Support for Exadata Fleet Update - Add Search criteria for Exadata Releases 25.1 and 25.2
- Support for Customer Cost Anomaly Detection
- Support for [Elastic Pools with Colocated Members] Terraform Support in Prod Region ADB-S
- Enable Forwarding of ZPR Security Attributes for Private Endpoint Creation
- Support for HeatWave Service: MyDAS (MySQL Data Analysis System)

### Bug Fix
- Set CapacityReservationId on UpdateInstance for correct reservation binding
- Giversion support for 26ai versions

## 7.29.0 (December 16, 2025)

### Added
- Support for New CP Public APIs to Support Additional Features in Oracle Integration Cloud (OIC) - REDWOOD MIGRATION
- Support for OCI Compute Farm (OCF) Service – Initial Release
- Support for OCI Data Science - Model Explorer
- Support for Configure backend NSG at OKE cluster level
- Support for IDCS MappedAttributes API to OCI SDK, CLI and Terraform provider
- Support for Ability to Create ACLs for Oracle Integration Cloud (OIC) Design Time
- Support for Firmware Pinning using Host Groups
- OIC member support for Full Stack Disaster Recovery


## 7.28.0 (December 10, 2025)

### Added
- max_attempts configuration option in retry configuration
- Log Analytics Entity Associations CRUD operations support
- Support for Project Flash
- ListMulticloudsubscriptions and ListMulticloudResources APIs for Multicloud service
- Support for ADB-S: Display Elastic Pool Cost Savings in OCI Console
- Changes to Resource Discovery flow for context aware SIGINT


### Bug Fix
- oci_ocvp_sddc system_tag fix
- Support for Resource Analytics with OBO tokens
- terraform bugfix for adbs switchover doc
- Added data source support for ML Application Implementation Version resource

## 7.27.0 (November 20, 2025)

### Added
- Support for Marketplace Service Catalog Access Control feature
- Support for Compute: GPU Memory Fabric API - Firmware Pinning
- Support for Refresh Exa Dataguard Health
- Support for AWS integration for DB@AWS - DBMCI
- Support for Private Service Access
- Support for GGS Zero ETL Usability Improvements
- Support for Zero-Trust Packet Routing (ZPR) Security Attribute Onboarding for bastion service
- Support for IPv6 and Reserved IPs in API Gateway
- Support for IoT actions APIs and spec bug fixes
- Support for [Terraform] Support AWS KMS integration for DB@AWS
- Support for Data Catalog - ZPR Intercom
- Revert SIGINT changes for ODSC
- config for retries

### Bug Fix
- added support for real resource for Autonomous CC

## 7.26.1 (November 13, 2025)
- Reverted Support for Passing TF CLI context to Go SDK

## 7.26.0 (November 12, 2025)

### Added
- Deprecation message
- Support for Passing TF CLI context to Go SDK
- support for Fleet Application Management Service 2.0.3
- Support for Multi-Shape Family Virtual Machine Instances on Dedicated Virtual Machine Hosts
- Support for [Multi Cloud Limits] - Add support for allocating limits by partner cloud
- Support for OKE: Kubernetes Versions Format API update
- lookup image by URI

## 7.25.0 (November 4, 2025)

### Added
- Support for new service Data Intelligence Foundation
- Support for VM Instance - Snapshot/Restore Read only
- ZPR and PSA support
- Support for IPA-Graceful Termination of Instance in Instance Pool

### Bug Fix
- make test compile failure

## 7.24.0 (October 29, 2025)

### Added
- Support for HeatWave MySQL Service: Configurable Version Upgrade Policies
- Support for ADBS: Autonomous Name Change
- Support for Oracle Cloud AI Services Language - Enhancement-Rel4.2
- Support for LBaaS Support for online conversion of IPv4 LB to dual stack IPv4 and IPv6
- Support for ADB-S: Vanity URL support using API Gateway
- Support for Lustre File Service: LFS Object Storage Bi-Directional Sync
- support for Database Tools Identity
- Support for Support for Apple as a Social IDP
- Support for Zero-Trust Packet Routing (ZPR) Security Attribute Onboarding for File Storage Service
- FSDR support for database events integration
- Support for Zero-Trust Packet Routing (ZPR) Security Attribute Onboarding for Streaming Service
- Support for JMS common variables
- Support for Host API - Add computeHostInSubtree query param to existing ListComputeHosts api.
- Support for (ORM-174501 GA-2) IPv4-Prefix-for-Subnet & Flexible CIDR support for secondary IPs on VNIC
- support for Dual Stack Endpoint
- entry in ChangeLog

### Bug Fix
- secret id fix and other test case fixes

## 7.23.0 (October 22, 2025)

### Added
- Support for OCI FSS support for additional LDAP schema RFC2307bis.
- Support for Fleet Software Update to support 26ai version
- Support for FAaaS IPv6 Support
- Support for [SIGINT] Passing context to GO SDK
- Unit shape exposure in SDK and Terraform for genai
- Support for Standalone Plane - Subscription Ack not being updateable
- Support for JMS Fleet Agent Configuration resource
- Support for JMS common variables
- Fix devops deploy helm stage set_values and set_string bug
- API Doc link and example link to resource doc
- Support for OCI Data Science - ML Pipelines - Parameterized pipelines

### Bug Fix
- for resourcemanager in provider version 7.22
- Increase time out limit for Vm Cluster resource

## 7.22.0 (October 7, 2025)

### Added
- Support for sigint context to go sdk for GoldenGate
- Support for AI Data Platform
- Support for Data Guard support to convert Physical Standby to Snapshot Standby and vice versa|ExaCS|ExaCC
- Support for Dynamic Resource VM
- Support for Oracle Cloud Infrastructure (OCI) Internet of Things (IoT) Service
- Support for RMS - ZPR security attribute support for PE
- Support for ZPR Security Attributes
- Support for ZPR security attribute for Functions
- Support for OIC: ZPR security attribute support for private endpoint
- Support for HeatWave Service: Zerotrust Packet Routing (ZPR)
- Support for Opensearch - ZPR security attribute support
- Support for [OCI Cache] - ZPR Security Attributes
- OKE Add-ons option list API update, add should_show_all_versions flag
- Support for GGS Release 9 Connections
- Support for GGS ZPR security attribute support
- Support for GGS API for Multi-cloud


## 7.21.0 (October 1, 2025)

### Added
- Support for Immutable Backup and Undelete DB | ADB-D and ADB on ExaC@C
- Support for sigint context to go sdk for GoldenGate
- support for distinct instance_shape_config in capacity reservations
- Support for Generative AI - Private Endpoint support for DAC
- Support for Vertical Stack Update for Guest OS and GI using generic scheduling mechanism or point operations
- Support for ADB-S: ADB@GCP (Oasis) Google Key Management Support (GCP CMEK) R3
- Support for Datastore Management for Standard Shapes
- Support for Reselling NVAIE License from NVidia
- Support for Long Running Functions With Guaranteed Response Delivery
- Support for Resource Analytics service
- Support for Multicloud service

### Bug Fix
- for MongoDB API support | ADB-D & ADB-C@C
- Issue updating management policies with type set to None.

## 7.20.0 (September 23, 2025)

### Added
- Support for Java Management Service 10.0 - Standalone Plane Component (SDKs & TERSI ONLY)
- Support for Java Management Service 10.0
- Support for ExaDB-D Exascale Integration
- Support for OCI Cache Discovery Endpoint for Sharded Clusters
- Support for Marketplace Metadata for Attribution and Attestation
- Support for Data Safe - Confidence Level support in Data Discovery


## 7.19.0 (September 17, 2025)

### Added
- Support for BaseDB@Partner Clouds- DBAAS Support
- Ensure that WR does not error out if there are no work request errors
- Support for ADB-S: Refreshable Metadata Clones

### Deprecation
- Support for IPv6 for OCI FSS

### Bug Fix
- Fixing tunnel inspection and nat rules names for herds reset export resources failure.
- display name causing update issue

## 7.18.0 (September 10, 2025)

### Added
- Support for Support resource locking for Email Delivery
- Support for OCI FSS IPv6 Support

### Bug Fix
- TERSI-7599: 08/11-NewDev - UDX fixes only to allow ENTERPRISE_EDITION_EXTREME_PERFORMANCE

## 7.17.0 (September 4, 2025)

### Added
- Support for AutoScale-DB-Vault | ExaDB-XS
- Support for Backup Validation (V2)- Terraform HeatWave Service: Backup Validation
- Support for ADB-S: Provide Available Capacity When Joining an Elastic Pool
- Support for Container Governance Service
- Support for dbmulticloud GCP and azure fixes
- Prod Endpoint for AI Vision Service Stream Video Processing
- Support for AI Vision Service Stream Video Processing

## 7.16.0 (August 27, 2025)

### Added
- Support for Compute: GPU Memory Fabric API Update - availableHostCount
- Support for Mixed License, Recovery Point Time, filter deployments by type
- Support for E6 - Standard x86 shape for BaseDB on DRCC Butterfly | BaseDB
- Support for OCI Generative AI Agent - CY25 Q2 Release
- Support for New managed service leveraging full capabilities and performance potential of raw Apache Kafka
- Support for Oracle 19C Database in Exadata Database Service on Exascale Infrastructure (ExaDB-XS)
- MySQL database support for FSDR
- Data Safe Support for Target Database Group


## 7.15.0 (August 20, 2025)

### Added
- Support for APIGW Resource Locking
- Support for IPv6-Prefix-for-Subnet & Flexible CIDR support for secondary IPs on VNIC Multi-Prefix-for-Subnet & Flexible CIDR support for secondary IP addresses on VNIC
- Support for PDB Snapshots on ExaDB-XS


## 7.14.0 (August 13, 2025)

### Added
- Support for scimQuery field for findingAnalytics API in data safe
- Support for ODSC - Distributed Training V2 (DTv2)
- Support for OCI Cache - Customer Managed Config Sets
- Support for AI Vision Service Stream Video Processing
- Support for GoldenGate Connections Release 8
- Support for OL8 migration for Devops Build runner
- Support for fields computeClusterId and placementConstraintDetails in Instance Configuration Launch Details
- Max Parallel Chunks configurable via env
- Formatting changes in files

### Bug Fix
- Fix using security_attributes in UpdateInstance and add tests
- remove usages of freeformTags and definedTags from ApplianceImageSummary
- EXACC update fix to send destionationDetails
- Resolved errors with VCN update requests for IPv6 CIDRs

## 7.13.0 (August 6, 2025)

### Added
- Max Parallel Chunks configurable via env
- Formatting changes in files

### Bug Fix
- for Create route table when route rule contains route_type.
- Api Gateway terraform correction to align with public sdk resource locking changes
- Adbs switchover logic and secret Id bug

## 7.12.0 (July 30, 2025)

### Added
- Support for ODSC - Enable Burstable for Data Science Notebooks, ML Jobs, and ML Pipeline
- Support for APM - Scheduled Backend Queries - UI & API
- Support for Ops Insights support for ADB@ExaCC
- oprional parameters to import
- Support for API Platform Cloud Service
- Support for OCI Data Science Multi Model Deployment Experience
- Support for Design/Implement CPU architecture agnostic configurations
- Support for Secrets in Vault - Cross Region Replication Feature
- Support for APM - Agent & Configurations Updates

### Bug Fix
- Update domain override logic to get realm domain from oci-go-sdk instead of using regex to extract realmn domain
- Fix for VCN is_ipv6enabled plan drift on apply.
- ed - Pagination for resource discovery of private zones

## 7.11.0 (July 23, 2025)

### Added
- Support for Customer Contact for Operational Notifications Phase 2 | ADB-D & ADB-C@C
- Support for Rel 2.0 Enhancement: Oracle Cloud AI Services Document Understanding
- Support for Ability to specify tags when adding a standby database or creating a database from backup | ExaDB-D, ExaDB-XS, ExaDB-CC
- Support for Management Agent: Centralized management of Named Credentials from Management Agent Cloud Service
- Support for ADB-S: Scheduled Upgrade to 23ai
- Support for Autoscaling to support Custom Metrics feature
- Support for ACD - OKV Endpoint group| ADB-D and ADB-C@C
- Support monitoring of Cloud DB System for Database Management Service

### Deprecation
- Deprecated Anomaly Detection service

### Bug Fix
- upgradted go pkg cloudflare/circl@v1.6.0

## 7.10.0 (July 16, 2025)

### Added
- Support for GenAI Agents Tools API
- Support for BDS - Automatic Replacement of failed Master (MN0/MN1) and Utility nodes (UN0/UN1)
- Support for OSP OCI integration service: Fraud changes
### Bug Fix
Fix unpinning of addon version
- Check OIDC is enabled in state to prevent drift
- fixed backup type issue
- OS Management Hub: unregister managed instance on resource deletion
ed - To support TF import of KMS vault replica.

## 7.9.0 (July 09, 2025)

### Added
Added - Support for OSP OCI integration service: Fraud changes
Support for GenAI Agents Tools API
Support for BDS - Automatic Replacement of failed Master (MN0/MN1) and Utility nodes (UN0/UN1)
### Bug Fix
OS Management Hub: unregister managed instance on resource deletion
To support TF import of KMS vault replica.

## 7.8.0 (July 5, 2025)

### Added
- Support for [Elastic Pool Support for Child Tenancies] Terraform Support in Prod Region ADB-S: Elastic Pool Support for Child Tenancies
- Support for PKCS11 Library Integration for Azure key store | ExaDB-D
- Support for Support for customer-initiated collection of diagnostic information
- Support for AWS for ADBD
- Support for HeatWave Service: Bring Your Own Key (BYOK)
- Support for all DBaaS Verticals to onboard to System Tags| DBAAS Platform
- Support for MultiCloud Data Plane Integration for Database services dbmulticloud changes
### Bug Fix
- Corrected Cloud Database Management Integration Test and added Example Test
## 7.7.0 (June 24, 2025)

### Added
- Support for BYoIPv6 support on LBaaS (API ONLY Release)
- Log Analytics EntityTypes CRUD operations support
- Demand Signal and Internal Demand signal tests - DEXREQ-7202
- Support for AWS_S3 in database provision
- Support for Exadata Fleet Update 23ai upgrade fleet support (GI/DB for ExaCS and ExaCC)
- Support for CMEK for Oracle NoSQL Hosted Environments
- Support for Integrate native Redis Service authentication with OCI IAM/Identity
### Bug Fix
- Updated Schema to include vpc password
- Fix the nsgIds not working in create DataFlow SQLEndpoint request

## 7.6.0 (June 18, 2025)

### Added
- Support for OCI Cache - RBAC/ACL Support
- capacityBins & computeBareMetalHostId fields in GET DVH API response
- Support for Privileged API Access Control for Oracle Database Services
- Support for WebLogic Management Service

## 7.5.0 (June 11, 2025)

### Bug Fix
- Updating the Type of should_include_oidc_config_file to Bool
, Check if the IP address in Nil before dereferencing it to avoid Nil pointer causing terraform to crash
- Fixing broken Integration & Example tests for DbSystem Patch Resource

## 7.4.0 (June 04, 2025)

### Added
- Support for Release 7 Connections
- Support for HostGroups - Compute Control Plane
- Support for Fleet Application Management Service 2.0
- Support for Release 7 Connections
- Support for HostGroups - Compute Control Plane
- Support for Fleet Application Management Service 2.0
- Support for Standby: DMS online migration using snapshot standby
- Support for Release 7 Connections
- Support for Terraform integration for HeatWave Service: Soft delete backup HeatWave Service: Soft delete backup
- Support for HostGroups - Compute Control Plane
- Support for Fleet Application Management Service 2.0
- Support for Cross Region Backup Copy Support | ADB-D and ADB-C@C
Support for MySQL MEM APIs
- Release for v7.3.0
- Increasing parallel writes for Resource Discovery
- Commented out unused enum states
- increase devops deployment default timeouts to two hours
- Support for NewDev_BaseDB
- Support for BDS 3.0.30 Release - Feature Enhancements
- Support for Carbon Emissions Analysis:Power based Calculation
removed patch files
- Support for Predictable OIDC Discovery
- Targeted Launch support to Launch Instance API
- Support for HeatWave Service: REST
- Support for Nat Rules for Network Firewall
- Support for ADM vulnerability-audit warnings
- Support for APM - Synthetics - content type Playwright scripts
### Bug Fix
Updatable addon list
- Bootstrap Execution triggering during all updates

## 7.3.0 (May 28, 2025)

### Added
- Increase devops deployment default timeouts to two hours
- Support for NewDev_BaseDB
- Support for BDS 3.0.30 Release - Feature Enhancements
- Support for Carbon Emissions Analysis:Power based Calculation
removed patch files
- Support for Predictable OIDC Discovery
- Targeted Launch support to Launch Instance API
- Support for HeatWave Service: REST
- Support for Nat Rules for Network Firewall
- Support for ADM vulnerability-audit warnings
- Support for APM - Synthetics - content type Playwright scripts
### Bug Fix
- Bootstrap Execution triggering during all updates

## 7.2.0 (May 20, 2025)

### Added
- Support for Autonomous Recovery Service - Long Term Archive Feature
- MySQL HeatWave Service: Network Security Group (NSG)
- README.md of service examples with magic button
- README.md of service examples with magic button
- Release for v7.1.0
- Support for OpenSearch OBO metering for external customers
- Support for bulk PDB enablement and monitoring in Database Management Service
### Bug Fix
- fixed oci_adm_knowledge_bases data source docs to reflect the implementation
- Remove computed parameter from target_ids UA/SA unset Baseline APIs in Data Safe
- Format
- fix infinite loop for OSMH resource discovery

## 7.2.0 (May 20, 2025)

### Added
- Support for Autonomous Recovery Service - Long Term Archive Feature
- MySQL HeatWave Service: Network Security Group (NSG)
- README.md of service examples with magic button
- README.md of service examples with magic button
- Release for v7.1.0
- Support for OpenSearch OBO metering for external customers
- Support for bulk PDB enablement and monitoring in Database Management Service
### Bug Fix
- fixed oci_adm_knowledge_bases data source docs to reflect the implementation
- Remove computed parameter from target_ids UA/SA unset Baseline APIs in Data Safe
- Format
- fix infinite loop for OSMH resource discovery

## 7.1.0 (May 14, 2025)

### Added
- Support for OpenSearch OBO metering for external customers
- Support for bulk PDB enablement and monitoring in Database Management Service
### Bug Fix
- fix infinite loop for OSMH resource discovery

## 7.0.0 (May 06, 2025)

### Added
- deprecated service mesh
- deprecated OS Management Service
- filter to ListSystemVersions api to get Latest Versions only
- Support for Logging Analytics Ironwood Release
- Support for new migration phase to current list

## 6.37.0 (April 30, 2025)

### Added
- Support for adding custom pre check step in DR Plans
- Support for OKE: Node Cycling Improvements
- Support for HeatWave Service: Change DB System Deletion Policy AutomaticBackupRetention default to RETAIN.
- provider support for Resource Scheduler enhancement feature
### Bug Fix
- move capacity_reservation_id update to the same request as shape update
- TERRAFORM_ISSUE:NOSQL: Change on compartmentId of child table should be ignored

## 6.36.0 (April 23, 2025)

### Added
- Support for iSCSI-3 Persistant Reservation for Block Volume
- Support for public network access control.
- Support for DBM: Database Life Cycle Management (Externally Registered Database Patching)
### Bug Fix
- core instance resource security_attributes documentation
- Exacs dbHome, pdb, cvm bug fixes

## 6.35.0 (April 16, 2025)

### Added
- Support for Add Cross-AD DR for GGS deployment in a multi-AD region
- Security Attributes feature to Load Balancer Service
### Bug Fix
- Container Instance HTTP health check port field set to required
- Fix for privateenpointip and displayName params in update
- For for zpr provider updates

## 6.34.0 (April 09, 2025)

### Added
- Support for New API header property to support Dry Run of Function Invocation
- Support for Phase 2 - Add ZeroETL as a resource in Golden Gate Cloud Service
- Support for Ekm-Xrr
- Support for Connector Source/Targets with Private Endpoints
- Support for VCNIP - IP Lifetime support and related feature
- Support for ML Application Service
- Support for Stack Monitoring:Telegraf and Collectd Resources Import
- Support for New OCI Native Service - Lustre File Service (LFS)
- ECPU Support for OPSI Warehouses
### Bug Fix
- BDS Bug Fixes
Issue with Creating Autonomous Database Disaster Recovery Peer from Resource Manager.
- Fix assignPublicIp mapping in core_instance_configuration_resource

## 6.34.0 (April 09, 2025)

### Added
- Support for New API header property to support Dry Run of Function Invocation
- Support for Phase 2 - Add ZeroETL as a resource in Golden Gate Cloud Service
- Support for Ekm-Xrr
- Support for Connector Source/Targets with Private Endpoints
- Support for VCNIP - IP Lifetime support and related feature
- Support for ML Application Service
- Support for Stack Monitoring:Telegraf and Collectd Resources Import
- Support for New OCI Native Service - Lustre File Service (LFS)
- ECPU Support for OPSI Warehouses
### Bug Fix
- BDS Bug Fixes
Issue with Creating Autonomous Database Disaster Recovery Peer from Resource Manager.
- Fix assignPublicIp mapping in core_instance_configuration_resource

## 6.33.0 (April 02, 2025)

### Added
- Support for ML Application Service
- Support for Stack Monitoring:Telegraf and Collectd Resources Import
- Support for New OCI Native Service - Lustre File Service (LFS)
- ECPU Support for OPSI Warehouses
### Bug Fix
- BDS Bug Fixes
- Issue with Creating Autonomous Database Disaster Recovery Peer from Resource Manager.
- Fix assignPublicIp mapping in core_instance_configuration_resource

## 6.32.0 (March 26, 2025)

### Added
- Support for Stack Monitoring to detect OCI compute launch and auto-enable host monitoring
- Support for Spec Change to Fix Misspelled Property
- Support for Host API - Host visibility improvements
- Tag Support for Maintenance Windows in Stack Monitoring
- Support for Stack Monitoring: Easy Onboarding Phase 2
### Bug Fix
- Database vmcluster update to include cloudautomationupdate only when changed
- IdentityDomains fixes for App resource; Doc update for User, Group

## 6.31.0 (March 18,2025)

### Added
- Support for Compute GPU Memory Cluster and Fabric in GPU Control Plane
- Support for Add second Standby to AuDG deployments | ADB-D and ADB-C@C
- Support for Add schedules to customer-initiated backups.
- Add support for private and 3rd party software repositories and rebooting of instances to OS Management Hub
- README.md of service examples with magic button

### Bug Fix
- OKE terraform provider bug fix: add data source for oidc discovery endpoint, fix update issue for oidc auth and update docs
- Database resource changes to support external keystore for add standby and update database admin password

## 6.30.0 (March 11, 2025)

### Added
- Support for ExaDB-C@C Exascale Integration
- Support for ExaDB-D | IPV6 Support
- Support for OCI Data Science Model Store changes for AQUA
- Support for NewDev - ExaCC/ExaCS
- Support for HeatWave Service: Scheduled Cross-Region Backup Copy
Terraform support for OpenSearch Data Prepper Pipeline
tests for datasafe security assessment
- Support for Data Safe - Discovery and Masking enhancements
### Bug Fix

- database_database_resource.go update handling

## 6.29.0 (March 06, 2025)

### Added
- Support for Long-term backup retention Phase 1
- Support for Allow admins to specify user Quotas for their filesystems
- OpenSearch API update for Major version upgrade
- Support for Oracle Database @ Azure in ExaDB-XS service
- Support for Cross Region Replication
- Container Instance : Remoed unsupported COMMAND

## 6.28.0 (February 28, 2025)

### Added
- Support for OIDC multi issuer support
- Support for OCI Cache - Valkey Support and valkey migration
- Support for HeatWave MySQL Service: Extra Configuration Parameters, System Tags
- Support for BYODKIM
- Support for X11 M | Exadata Infrastructure Support on ExaDB-C@C
- Support for EXADB-D- X11M
- Support for Dataflow Integration and Storage Mounts with Pipelines
- Support for DBLM: Database Life Cycle Management (Externally Registered Database Vulnerability and Patching)

### Bug Fix
- Make secret version optional and computed for cross connects

## 6.27.0 (February 19, 2025)

### Added
- Support for ADB-S: Maintenance Window Enhancements
- Support for Java Management Service 9.1
- Provider changes to support Terraform Plugin Framework and migrating vault_secret_version_data_source to use framework

## 6.26.0 (February 12, 2025)

### Added
- Support for Organizations
- Support for IPV6 for BaseDB
- Support for Backup/Recovery Enhancements Phase 2 | ADB-D C@C
- Support for Stack Monitoring: Support for Monitoring Templates
- Support for Connections R6
- Support for File Storage: Onboard to System Tags.
- Support for IPv6 on OKE
- Support for secret generation in SiV
### Bug Fix
- Fix update call for password change and apply config type while moving from fixed to flex database
to use the correct Id for updating options config resource

## 6.25.0 (February 05, 2025)

### Added
- Support for MHS - DB system database mode and access mode
- Export and import of user defined sensitive types in Data Safe
- Support for Data Science Scheduler
- Support for MHS Persistent read load balancer endpoint
- Support for OCI Data Science List Service Managed Container Endpoint
- Support for ExaDB-C@C Granular Maintenance Scheduling support for Exadata Infrastructure Components Phase 2 InfraPatching

## 6.24.0 (January 29, 2025)

### Added
- Support for External HSM Support ExaDB-C@C
- Support for Ops Insights : Support External MySQL Databases
- Support for DBM : Support External MySQL Databases
- Support for OPSI News Reports - Actionable Insights
- Support DR for cloud native applications running on OKE
### Bug Fix
to use the correct Id for updating options config resource

## 6.23.0 (January 29, 2025)

### Added
- Support for VCNIP - BYOASN (Bring Your Own ASN)
- Create Multiple Standby Databases in DG environment
- Support for ADB-S: Disconnecting ADG Standby and Backup-Based Peer
- Support for NLB Active/Standby Purist Mode
- Go upgrade to 1.21.13

## 6.22.0 (January 16, 2025)

### Added
- Source based routing support
- Support for Windows BYOL for VMs
- Support for ADB-S: Allow Changing Patch Level Provisioning
- Support for OpenSearch Cross Cluster Search V2
- Support for ADB-S: Backup Retention Lock
- Support for StackMonitoring: Metric Extensions : Advanced Support and Integration
- Support for Extend OBP cloud service to include new SKUs for Digital Assets editions
- Support for Data Science: Support Private Endpoint Access for Model Deployment
- Support for Add ZeroETL as a resource in GoldenGate Cloud Service
- Support Llama 3.2 unit shape in Generative AI service
- Support for BDS 3.0.29 Release - Feature Enhancements
### Bug Fix
- BaseDB CP - Fixing Integration Tests: Database Upgrade & Database Upgrade from Database Software Image
- ExaDB-XS VM Cluster Getting Replaced due to HostName Case Mismatch


## 6.21.0 (December 19, 2024)

### Added
- Support for ADB-S: Backup Retention Lock
- Support for StackMonitoring: Metric Extensions : Advanced Support and Integration
- Support for Extend OBP cloud service to include new SKUs for Digital Assets editions
- Support for Data Science: Support Private Endpoint Access for Model Deployment
- Support for Add ZeroETL as a resource in GoldenGate Cloud Service
- Support Llama 3.2 unit shape in Generative AI service
- Support for BDS 3.0.29 Release - Feature Enhancements
- Support for BDS - Kerb to IAM Automation
### Bug Fix

- Fix terraform documentation for oci_database_exadb_vm_cluster resource

## 6.20.0 (December 11, 2024)

### Added
- Support for Fleet Application Management Service v1.2
- Support for BYOK for ADB-D
- Support for Rollback Maintenance Cycle Feature
- Support for Data Flow CascadeDeleteApplication API
- Support for refresh DR Plans
- Support for Private Access to a VB service instance
### Bug Fix
- Fix for the vm network update in place issue
- Fix Instance Configuration Config Mapping
- Fix for MySQL Cross Region Copy Backup Destroy
- Incorporated more workrequest status for createSchedule and updateSchedule workflow
- Support for Wwether the volumes are preserved when a desktop pool is deleted

## 6.19.0 (November 21, 2024)

### Added
- README.md of service examples with magic button
- Release for v6.18.0
- Support for Add secretIds for sensitive connection attributes
- Support for Oracle Cloud AI Service Generative AI Agent Service

## 6.18.0 (November 13, 2024)

### Added
- Support for Add secretIds for sensitive connection attributes
- Support for Oracle Cloud AI Service Generative AI Agent Service
### Bug Fix
- Update `security_attributes` example values for Instance resources
- updating instance_reservation_configs field in oci_core_compute_capacity_reservation to typeSet
- Added - Support for Documentation Update of BSS Direct API

## 6.17.0 (November 06, 2024)

### Added
- Support to start/stop/update Data Flow SQL Endpoint
- Support for ZPR (DBaaS)
- Support for ZPR (DBaaS)
- Support for MFA Enablement v2 - Prevent customers from opting out of MFA Policy
- Support for TLS & ORDS BYO Certificates (Phase 2) | ADB-D

## 6.16.0 (October 30, 2024)

### Added
- Support for ESP & ICMP traffic support in NLB
- override_existing flag for container_engine.addon resource
- Support for Extending LBaaS to send traffic to gRPC backends
- Support to return the generated secret in response
- Support for 	Model Version Set - DataScience BugFix
- pdated resource scheduler public documentation
### Bug Fix
- Updated oci_core_instance_pool resource to allow unordered attach/detach operationsupdating tests to generate reports for Acceptance and Backward compatibility
- Fix Audit and SQL Firewall bugs - DataSafe

## 6.15.0 (October 23, 2024)

### Added
- Support for FSS Resource Locking
- Support for ADB-S: Customer Managed Keys via Azure Key Vault and AWS KMS
- Compute support for ZPR
- nlb-cp zpr support
- Support for Add DB 23ai support to Globally Distributed Autonomous Database
- Support for OCI Data Science Model Store Backup and Retention
- Support for FC Redundancy Project

### Bug Fix
- For the ACD Version selection using env variable and vmNetwork should not consider state for calculating hash
- Fixed the timestamp issue to corrected form

## 6.14.0 (October 16, 2024)

### Added
- Support for OIDC Discovery in OKE
- Support for Support Cross region Backup copy & Replication for volumes encrypted with Customer KMS Keys
- Support for GenerateOnPremConnectorConfiguration resource in Data Safe
- Support for OIDC Auth Terraform
- Support for GoldenGate new deployment creation page and extended connectivity test results
- Support for DNSSEC
- Direct API support for OCI BSS
- Support for Desktop as a Service: Desktop Session Lifecycle Management
### Bug Fix
Fixed the timestamp issue to corrected form

## 6.13.0 (October 09, 2024)

### Added
- Desktop as a Service: Shape Flexibility
- Support for Operations Insights : Autonomous Database IAM based connections
- Support for Customer Facing Scalable agent upgrade | ExaCC and ExaCS
- 9/24- Support for ZPR v1
- Support for PV Support for Launch w/Multiple Attachments Support for VMs
- Support for Stack Monitoring Maintenance Windows
- To Support for Depracate old apps admin user creation with password
- Support for Desktop as a Service: Private Access
- Support for Proxy Protocol on OCI LBaaS

## 6.12.0 (October 02, 2024)

### Added
- Support for OIC Gen3 Disaster Recovery
- Support for ZPR v1 - Oracle Cloud World Scope - OC1 ONLY
- Support for Security Attributes
- Support for change hostname label to be updatable
- Support for Zero Trust Packet Routing
### Bug Fix
- add support for tunnel configurations in create private ipsec over fastconnect
- add publish_artifact branch in ocibuild.conf file

## 6.11.0 (September 24, 2024)

### Added
- Support for ADB-S: Undelete an ADB instance - ECPUs only
- Support for FAaaS API update | expose a new boolean parameter via the existing FAaaS public API listRefreshActivites
- Support for Private Endpoint support for Object Storage
- Support for Fleet Application Management service v1.0
- Support for Configure Custom Endpoint on an OIC Gen3 Instance
- Support for assign new key versions for KMS-based DB containers
- Support for OAC - provide ability for customers to select an update window (regular/early) for their OAC instance
- Support for Recurring Alarm suppressions to Telemetry alarms
- Support for Operations Insights Cloud Support for ExaCC
- Support for DB firewall support in Data Safe Phase 2
- Support for Llama 3.1 Model Refresh
- Tests cases for FSU support for DB and GI new 23ai version
- Capacity Management release 3.1 support
- Onboard to pipeline for patches
- Handle disassociate trigger for DR Protection Group
- Support for BDS - Resource Principal Support in BDS
### Bug Fix
- Fix handling of backend max connections in load balancer provider.

- Addnode failing for dense shapes
- unset path route set name/routing policy
- Made secret access key sensitive and prevent 0 values in numeric parameters.
- Handling 404 while Deleting Storage Bucket Resource
- OKE terraform provider bug fix: add missing cluster data source
- [Terraform Provider] Virtual circuit should not pass vlan if not changed in core_virtual_circuit resource
- checkforHydration logic and single stage fix
- Database Migration changed WF Retry logic
- Resource documentation for OS_PATCH
- Autonomous Database change DbTools from list to set.
- adding entries for fleet_software_update and globally_distributed_database

## 6.10.0 (September 17, 2024)


### Added
- Support for Llama 3.1 Model Refresh
- Tests cases for FSU support for DB and GI new 23ai version
- Capacity Management release 3.1 support
- Onboard to pipeline for patches
- Support for BDS - Resource Principal Support in BDS
- Handle disassociate trigger for DR Protection Group
### Bug Fix
- OKE terraform provider bug fix: add missing cluster data source
- [Terraform Provider] Virtual circuit should not pass vlan if not changed in core_virtual_circuit resource
- checkforHydration logic and single stage fix
- Database Migration changed WF Retry logic
- Resource documentation for OS_PATCH
- Autonomous Database change DbTools from list to set.
- adding entries for fleet_software_update and globally_distributed_database
- Handling 404 while Deleting Storage Bucket Resource

## 6.9.0 (August 23, 2024)

### Added
- Support for Delegated Access Control for Exadata Cloud Services
- Support for MySQL HeatWave Service: Customer email notification
- Support for ADB-S: NewDev - Developer Databases
- Support for Database Management: Support advanced DBM features for ADB
- 08/06 Support for Sqlwatch integration Added:- 08/06 Support for Sqlwatch integration
- Load Balancer and Waf support for Request Ids (WAF Incident ID support)
- Support for Create Terraform provider for Secure Desktops Desktop as a Service
- Support for Replacing hard-coded list of items on dropdowns on the Console with response from an internal API call
- Support for ADB-S: Provide Availability Domain Details in CP
- Support for KMS Cross Region Replication for Virtual Vaults
- Support subscriptionId attribute for Autonomous Recovery Service (ZRCV)
- Support for High Performance Mount Targets (HPMT)
- Support for VMware Major and Minor Version Upgrade
- Support for Adding domain parameter in DG API
force_delete for ID Users and Groups, groups.members has type of TypeSet
- Support for Use custom diff Suppress for List of Maps in Vm Cluster Resource
- Create _management resource for Unset baseline for Security Assessment and User Assessment in Data Safe
- artifact publish changes for releash_gh branch
trigger for dev branches
### Bug Fix
- Reverted back the changes in Preview SDK
- BDS instance create


## 6.8.0 (August 21, 2024)

### Added
- Support for autonomous database-dedicated
- Support for [DMS] RDS migrations
- Support for Oracle Home Version Control - Phase 3 (Patch ACD using GoldImage) | ADB-D & ADB-C@C
- Support for OAC Embedding options for internal services and Identity Domains first-class support in Analytics APIs
- Support for MySQL HeatWave Service: Storage Auto Scaling
- Support for OCI Cache with Redis
- Support for Support for running OCI OSS operation
- Support for Extend Data Retention Period for OIC Instance

## 6.7.0 (August 13, 2024)

### Added
- Support for OIC Instance Creation for Healthcare Feature
- support for New Developer Autonomous databases.
support for subscription level limits
- Support for NLB Idle Timeout Configuration
- Support for Remove dr_plan_execution_type from DR Plan Execution data source
- Support for CalculateAuditVolumeAvailable and CalculateAuditVolumeCollected resource in Data Safe
### Bug Fix


## 6.6.0 (August 07, 2024)

### Added
- Support for BDS - Implement ODH Patching in Staged manner
- Support for Java Management Service 9.0
- Support for Pull Request - settings and protected branches
- Support for Functionality enhancements to support in-place DbSystem updates
- Support for OS Management Hub: Limit CSS/VCSS content to the latest package versions only
- remove useless code
- Support for Java Management Service 9.0 - Java Downloads Component
- Support for BDS - Autoscale with Memory Utilization
- Support for [DMS] to fix the initial load settings issue

## 6.5.0 (July 30, 2024)

### Added
- Support for Instance maintenance events api
- Support for Fleet Patching Service for ExaCS and ExaCC
- Support for Implicit JIT and Group Membership Support in OIDC Flow
-Support for OCI Cache -Lua Support on Redis 7.0.15
- Support for Stack Monitoring: Baseline / Anomalies Enhancements
- Support for Tunnel inspection rules in network firewall policy
- Support for Data Safe - Custom Alert Policy for Audit - Examples
- Support for [Expose Logical CPG ID] Terraform Support in Prod Region ADB-S: Adding an attribute to the autonomous database summary object
- Support for Goldengate Suspend Phase / Parameter File Update Support
### Bug Fix
- Fixing tvarious CC test cases
- Db_Node id setting causing an issue with backward compatability
- Take shape as input for add node
- Excluding basemodels in the stack in resource discovery

## 6.4.0 (July 24, 2024)

### Added
- Support for APM - Synthetics - SQL Monitor Type Support
- Support for Oracle Sharded Database
- Support for ADB-S: Licenses Input option for better BYOL flexibility
the cleanup files
- Support for Data Safe - Usability enhancements to data discovery feature
- Support for Operations Insights : MYSQL Analytics
- Support for [Add subscriptionId attribute support for AutonomousDatabase resource] Terraform Setup
- Support for Add subscriptionId attribute support for Cloud Exa Infra/VM Cluster
- Support for ExaDB-C@C OKV Integration Phase 2 with EXACC to Manage TDE Keys Dataguard / Create DB
- Support for linting check migrate to pipeline
### Bug Fix
- Added env.ENABLE_LINT_FOR_BACKWARD_COMPATIBILITY_FOR_ALL_RESOURCES
- Terraform bug fixes - Data safe Audit (Provider-Only)

## 6.3.0 (July 16, 2024)

### Deprecation
em_warehouse service
### Bug Fix
Autostart and autostop along with other updates.


## 6.2.0 (July 10, 2024)


### Added
- Support for Support Dynamic list of ZDM parameters for Oracle<>Oracle migrations
- Support for Shared Resources feature
### Bug Fix
Update current_version_number on secret_content update


## 6.1.0 (July 02, 2024)

### Added
- Support for Generative AI Service - Lora Fine-Tuning Method
- Support for Resource Scheduler
- Support for File Storage: Clone detach feature
- Support for Oracle Exadata Database Service on Exascale Infrastructure | ExaDB-XS
### Bug Fix
- tagging in management_agent


## 6.0.0 (June 26, 2024)

### Added
- Support for JMS Implement management resource for advancedFeatureConfiguration
- Support for Terraform integration for MHS: Manual Cross region backup copy
### Bug Fix
Fixed DB unique name parameter not getting honoured for new base DB system resource


## 5.47.0 (June 18, 2024)

### Added
- Support for ADB-S: Allow Public Access to Databases on Private Endpoint
- Support for ADB-S: Allow Public Access to Databases on Private Endpoint
- Support for MySQL <> MySQL Homogenous Migration support
- management resource for masking policy health report in Data Safe
### Bug Fix
- Terraform for fix autostart and autostop removal of scheduled operations
- Need to Set db_node_id int Set db_node function
- allow update native pod networking, only update placement config when there is a change

## 5.46.0 (June 11, 2024)

### Added
- Support for Dynamic Notification for Alarms
### Bug Fix
- oci_log_analytics_namespace source doc fix


## 5.45.0 (June 04, 2024)

### Added
- Support for ADB-S: Cross-Tenancy Autonomous Data Guard standby
examples and tests
- Support for GoldenGate - Resource Locking
- Support for Add DB2 deployment and additional connection types (R5)
### Bug Fix
- Fix function batching terraform bug
- Capacity Management Breaking change fix


## 5.44.0 (May 29, 2024)

### Added
- Support for OS Patching in Batch API Design
- Support for Java Management Service API enhancements to support SPLAT tagstore feature (API only)
- Support for Database Management : Standby Database Monitoring
### Bug Fix
fix dbHome deletion and CEI polling workrequest.

## 5.43.0 (May 23, 2024)

### Added
- Support for Fix missing TLSv1.3 protocol documentation from Load Balancer provider
- Support for ODSC - Nested Resource Principal Support
- Support for ODSC - Pipelines v2
- Create_management resource for set baseline for Security Assessment and User Assessment in Data Safe
- Support for CloudGuard - Container Workload Integrationn
- Upgraded golang version to 1.21.8 and terraform-plugin-sdk to v2.33.0
### Bug Fix
- API_KEY_UPDATE
- purge_trigger and purge_queue bugs in Queue provider
- revert Devops Deploy Deployment Execution Progress

## 5.42.0 (May 14, 2024)

### Added
- VCNIP Provide IP Inventory view and IP Utilization alerts
- Support for ExaDB-C@C Resize of Local Files Systems (non /u02)
- Support for [DMS] Fixing AWS_S3 issue in the example file
- Support for OCI NLB Proxy Protocol Support
- Support for Email Delivery: Custom Return Path API
session resumption support for LB
- Support for OS Management Hub - OCI Instance Support & ALX Support
- Create_management resource for Masking Report in Data Safe
### Bug Fix
- fix oci_log_analytics_namespace import issue

## 5.41.0 (May 07, 2024)

### Added
- Support for ExaDB-D@D Resize of Local Files Systems (non /u02)
- Support for adding pause step in DR Plan
- Support for Load Balancer LSE Prevention: Delete Protection, backend Max Connections, and Listener Max Connections
- Support for [DMS] Fixing AWS_S3 issue in the example file

## 5.40.0 (May 01, 2024)

### Added
- Support for Database Management : Support ExaCC databases Fixed merge conflicts
- Support for New Features: Network Security Group support in ZRCV cloud service
- Support for Data Safe - Pre masking health check
- Support for Ability to set Unified Auditing option for Create DBHome | ExaDB-D
- Fixed AWS_S3 migrations bug, update resource issue with the optional atributes and documentation added
OKE Workload Identity Auth support

## 5.39.0 (April 23, 2024)

### Added
- Support for Cluster Placement Group- Service
- clusterPlacementGroupId terraform implementation and tests
- add cluster placement group capability for block and boot volumes
- Support for Compute API: Replace instance boot volume via UpdateInstance
### Bug Fix
logSourceIdentifer updates for logging Analytics connectors

## 5.38.0 (April 17, 2024)

### Added
- Support for Oracle Process Automation (OPA) : Support for Start/Stop operation in Public API
- Support for ODSC - Model Deploy - Custom Public Egress Support
- Support for Cost Management - Usage Statements
- Support for Oracle Home Version Control - Phase 2 | ADB-D and ADB-C@C
- Support for OCI Cache Service with Redis - NSG Support
### Bug Fix
- Update psql Documentaiton for TF Provider

## 5.37.0 (April 09, 2024)

### Added
- DataFlow Composite Resource Principal Support Optional Param Example
- Support for DataFlow Composite Resource Principal Support
- Support for NLB Instantaneous Backend Failover
- Support for DNS-Aware Healthcheck Backend
- Stack Monitoring: Extensibility support phase 2
### Bug Fix
- add logic to ensure object_name_filter is automatically set to null if target is multipart-uploads while creating object storage lifecycle policy
- Network firewall policy fix for empty items in list network firewall policies
- Fix position issues with security/decryption rule during update
- Devops Deploy Deployment Execution Progress
Remove computed: true from the SecretContent.Name field. Manually add the logic to set both the name and content to null if nothing is provided.


## 5.36.0 (April 03, 2024)

### Added
- Support for Management Agent wait_for_host_id and prevent destroy resource
- Support for Email Delivery: Submit Configuration API
- Support for Support for TLS 1.3
- Support for Telesis IPv6 Single Stack/ Private IP Support
- Support for Cloudguard-Logging Integration for JWCC - Customer Enablement
### Bug Fix
- Handle empty members in DR Protection Group


## 5.35.0 (March 27, 2024)

### Added
- Support for ADB-S: Refreshable Clones (Phase 2 with Automatic Refresh)
support for Devops Deploy Helm Uninstall/Open Cli
- Support for Database Management MySQL Heatwave
- Support for UMA metrics, filter plugin and read_logs_from_head enablement
- Support for NLB Transparent Mode(Non-SNAT Use Case)
- Support for Alarms enhancements
- Support for create_task API for Rest task

## 5.34.0 (March 19, 2024)

### Added
- Support for APM - Attribute Management - Synthetic Spans
- Support for Enabling outbound private access using PE RCE for OIC Gen3 customers
- Support for Stack Monitoring: Discovery & Monitoring of OHS
### Bug Fix
- [Docs] Other Terraform Feedback
- remove log statement

## 5.33.0 (March 12, 2024)

### Added
- Support for OCI Control Center (OCC) 2.0 Feature Release
- Support for Adding task schedule API
- Support for New Dev License type | ADB on ADB-C@C
- Support for ACD Placement Parameters (Split, Affinity) | ADB-D and ADB-C@C
- Support for OCI Data Science Model Deployment Autoscaling
### Bug Fix
- remove hardcoded values
- remove space from url


## 5.32.0 (March 06, 2024)

### Added
- Support for Container Instance Service: Configure Linux Capabilities
- Support for OPSI News Report - SQL Insights
- Support for Launch w/Multiple Attachments Support for VMs - Phase 1 for Goldman Sachs
### Bug Fix
- Terraform Improvements

## 5.31.0 (February 28, 2024)

### Added
- Support for Database Management: Platform Bar - Tagging
- Support for Queue Source for OCH
- Support for KMS Automatic Key Rotation
- Support for Operator Access Control Enhancements
- Support for Add Standby ACDs / Enable AuDG | ADB-C@C
- Support for Support for Project Indigo and Cluster Placement Groups- phase II


## 5.30.0 (February 21, 2024)

### Added
- Support for ODSC - Bring Your Own Container for ML Jobs
- Support for Disabling Simultaneous Multithreading (SMT) on VMs
- Support for Adding schedule API


## 5.29.0 (February 13, 2024)

### Added
- Support for ADB-S: Replicating backups across regions for Cross-Region DR
- Support for Logging Analytics Hemlock Release
- Support for Network Path Analyzer: Support Overlapping Cidr
### Bug Fix
- Fix Addon Configuration Update


## 5.28.0 (February 06, 2024)

### Added
Missing DatabaseManualConnectionSubTypes to oci_database_migration_connection_resource
- Support for MySQL Database Service: Bring Your Own Certs (BYOC)
- Support for secret rotation feature in SiV
- Support for Configuration of Prometheus exporter for Management Agent
- Support for Digital Media Services - Resource Locking
- Support for Discovering all resources irrespective of their lifecycle state
### Bug Fix
- Fix the document for how to update volumes in oci_core_volume_group


## 5.27.0 (January 30, 2024)

### Added
- Support for Database Management: Database Named Credentials
- New attribute are_data_asset_references_included in dataintegration import api
- Upgrade and Manage Payment- Giro dataset fetch and add giro attribute to subscriptions resource
- Support for DIS Application Patch API
### Bug Fix
- Validate VM Cluster tag addition failing in VALIDATED state
- Consecutive Shrink action api calls fails.


## 5.26.0 (January 24, 2024)

### Added
- Support for Stack Monitoring: Monitoring Custom Apps using Process Monitoring
- Support for Oracle Cloud AI Service Generative AI Services
- Support for International Expansion of Paid Listings - Phase 3
### Bug Fix
- Fix update drg attachment when vcn_route_type provided


## 5.25.0 (January 16, 2024)

### Added
Support for Configure Acceptable Risks for Security Assessment Findings
Support for Data Safe - Users access to db objects, top 5 security assessment findings and db security feature usage
Support for suppression by dimension
Support for ADM Polyglot Audit
Support for Data Safe Support for Active DataGuard (ADG) enabled databases
Support for OL8/OL7 DomU provisioning on OL8 Infra
### Bug Fix
Fix missing discover private IPs associated with VLAN using terraform


## 5.24.0 (January 10, 2024)

### Added
- Support for GoldenGate : Stream Analytics
- Support for APM - Synthetics - Support for On Premise Vantage Point
support to update config id for a psql dbSystem
### Deprecation
- Deprecate backup_policy_id field for oci_core_volume_group
### Bug Fix
- database_management_status and operations_insights_status both not enabled together.
- Support for New Compute Shapes (VM.DenseIO.E4.Flex)

## 5.23.0 (December 12, 2023)

### Added
Support for Dedicated VM Hosts Reboot Migration
Support for Cloud Advisor Permission Model Update
Support for IdentityDomains IDCS Token Exchange
Support for AWR Hub Source in opsi service
Support for OCI customer carbon footprint reporting
Support for Data Safe - Support for top 10 commonly used sensitive types.
Support for GGS Network Changes
Support for Data Catalog Resource Locking Splat feature
Support for ADB-S: Break Glass Access (CP Support)
Parameters attribute in oci_logging_log Configuration Source block
Support for Load Balancer - Enable Resource Discovery for SSL Cipher Suites add ciphers to be exported solve undefined reqId error
### Bug Fix
Double base64 encoding of container config file content
Added implementation for long term backup retention.

## 5.22.0 (December 06, 2023)

### Added
- Support for VM Cluster Vertical scaling | ADB-D + ADB-C@C
- terraform test for reduce false positive
- Support for ARM Shapes in Data Science
- Support for Support OL8 and upgrade to OL8 | Base DB
- Support for Manage Certificates of Target Servers
- Support for Backup/Recovery Enhancements | ADB-D
support for Database Tools service connections without runtime support
- Support for Enable Multiple Clusters in an SDDC
- Support for ExaDB-C@C (EXACC) Serial Console Access to VM - History Files
- Support for ADB-S: Ability to Switch DB Tools On/Off
- Support for Update documentation for SQL firewall management resources
- Support for Increase Creation Time for VM Cluster in Terraform
- Support adding managed instances to a group
- Support for BM Capacity API for customers with dedicated capacity


## 5.21.0 (November 14, 2023)

### Added
test improvements for postgresql service
- Support for BDS Certificate Management - API ONLY Changes
- Support for IdentityDomains/IDCS API - Phase 3
### Bug Fix
- core ipsec tunnels
- Analytics - fix for AOAC-60112 change on network_security_group_ids attribute for oci_analytics_analytics_instance resource forces replacement
- Removed repeat code in SetData()


## 5.20.0 (November 07, 2023)

### Added
- Support for Java Management Service 8.0 - Java Download Component
- Support for Reorganize Terraform ExaCC example folder
- Support for Create _management resources for auto created Auditing resources in Data Safe
- Support for Add Standby ACDs / Enable AuDG | ADB-D
- Support for Java Management Service 8.0
- Support for GoldenGate Additional Connection Types R4
### Bug Fix
Update startCredentialRotation and completeCredentialRotation resource for failed scenario to get error msg from workflow


## 5.19.0 (November 01, 2023)

### Added
- Support for Full Stack Disaster Recovery Service: Test standby
- Support for Baseline and Anomaly Detection in Stack Monitoring
- Support for GoldenGate Additional Connection Types R4
- Support for DBM : Support MySQL Database Service
- Support for Stack Monitoring: Metric Extensions
- Support for Advanced SKU
- Support for MDS: Integrate with Database Management Service
- Stack Monitoring: Extensibility Support
- Support for Extend the OS Management service to manage systems in OCI Compute, in customer data centers, and in 3rd party clouds.
- Support for DB firewall support in Data Safe


## 5.18.0 (October 24, 2023)

### Added
- Support for Add MR table feature into Oracle NoSQL Database Cloud
- Support for DST Timezone and non-Rolling updates for ADBD and ADBDCC
- Support for Application Dependency Management (ADM) Remediation
- Support for filter alarms by dimension
### Bug Fix
- adding static drgrouterule using core_drg_route_table_route_rule_resource makes calls to list dynamic route rules


## 5.17.0 (October 18, 2023)

### Added
- Support for OCI Caching Service with Redis
- Support for Higher Limits for Network Firewall - Network Firewall Scalability
- Support for Unified agent operational metrics
- Support for Mount File System in Data Science Jobs and Notebooks
- Support for Resource Usage Tracking Enhancement | ADB-C@C
- Support for PDB Mgmt v2
- Support for VCN Flow Logs for Telesis - Network command center

## 5.16.0 (October 11, 2023)

### Added
- Support for Resource Usage Tracking Enhancement | ADB-C@C
- Support for PDB Mgmt v2
- Support for VCN Flow Logs for Telesis - Network command center
- Support for DIS: Import / Export
- Support for Marketplace Publisher Service, enhance Marketplace and Marketplace Publishing Services
### Deprecation
- OCVS v20200501 API support
### Bug Fix
- Only trigger recreation while change subnet_id for endpoint config on native vcn cluster


## 5.15.0 (October 04, 2023)

### Added
- Support for [ADB-S] Elastic Resource Pools
- Support for Private Cloud at Customer
- Support for External KMS
- Support for Support FSS as transfer medium for Datapump export/import
- Support for Update Replica in MySQL Heatwave Service
- Support for Private Endpoints in Data Science Notebook Sessions
- queue API changes for queue channels
- Support for X10M | ExaDB-C@C (EXACC) X10M | ExaDB-C@C (EXACC) X10M | ExaDB-C@C (EXACC) Terraform Design Review for TERSI-2466 and DEXREQ-4417
### Bug Fix
- Unset policy field from filesystem changes


## 5.14.0 (September 26, 2023)

### Added
- Support for OIC: FAaas Self Service with Henosis
- Upgrade golang version to 1.20.7
support to fetch UserAgent from env var
### Bug Fix
- Fix APM Synthetic service update the number of vantagepoints supported in monitor as per spec to 100
- Fix Resource Manager Create/Get Private Endpoint examples


## 5.13.0 (September 12, 2023)

### Added
- Support for DBM Service: Database Management SQL Tuning Sets
- Support for ADB-S: ADB Service Name Change to Serverless
- Support for Stack Monitoring: Auto-Promotion of Hosts
- Support for LifecycleDetails in Data catalog Data assets resources


## 5.12.0 (September 06, 2023)

### Added
- Support for Terraform for Serial Console Phase 1 ExaDB-C@C (EXACC) Serial Console Access to VM
- Support for refreshing security token auth


## 5.11.0 (August 29, 2023)

### Added
Support for alloy support (PLC)
- Support for APM - Synthetics - Monitoring of TCP ping test - API Only
- remove support MySql API - analyticsCluster
- Support for Encrypted FastConnect - IPsec-over-FastConnect
- Support for Resource Usage Tracking Enhancement | ADB-D
- Support for FastConnect MACSec - Fail-Open option
- Support for Compute: Instance Platform Configuration Acceleration
- GoldenGate service integration for replication
- Support for Terraform support Assign IPv6 at Compute Instance Launch
- Support for Enabling Single Sign-on support for GGS Deployments
Support for BDS - Automated Patching for OS/Kernel, Node Maintenance, Add Master/Utility


## 5.10.0 (August 22, 2023)

### Added
Support for Database In-Memory support for Autonomous Database | ADB-D and ADB on ExaC@C
Support for BDS - Cluster Profiles for Kafka
### Bug Fix
Fix reference hashicorp/oci to oracle/oci in some documents

## 5.9.0 (August 15, 2024)

### Added
- Support for Topology aware placement for cluster networks
- Support for Container Security Context
- Support for GoldenGate Maintenance R2
upport for DIS Application APIs and fix bugs.


## 5.8.0 (August 08, 2023)

### Added
- Support for Oracle Cloud AI Services Language V2.3 - Enhancement
- Support for ADB-S: Phase 2 - New ECPU-based SKUs for ADW and ATP
- Support for ADB-S: Automatic failover with upto RPO amount (1 min) of data loss
- Support for IdentityDomains/IDCS API - Phase 2
- Support for Exclude tables for replication only
- Changes to enable C3 in OPCTL
- Support for Logging Analytics Gingko Release
### Bug Fix
- Null pointer exception in CVM resource


## 5.7.0 (August 01, 2023)

### Added
Support for TLS & ORDS BYO Certificates (Phase 2) | ADB-C@C
startCredentialRotation, completeCredentialRotation, getCredentialRotationStatus terraform implementation tests and examples
Support for OPSI News Reports


## 5.6.0 (July 26, 2023)

### Added
- Support for Custom hostname Terraform Instance Pools - Custom hostname support
- Support for Budgets - Single Use Budgets
- Model Compose and Model Alias features to custom Models in document service
- Support for Tersi for Test Connectivity feature GoldenGate Test Connectivity for Connections associated with Deployments


## 5.5.0 (July 19, 2023)

### Added
- Support for Remove internal-only additionalCapabilities parameter from Container Instances Public SDK/CLI and Terraform
- Support for Architecture Agnostic Instance Launch for Customer Overlay Services
- Support for FSS: Support Kerberos with NFSv3 in FSS
- Support for Include capacity reservation checks
### Bug Fix
- updated document for content field of vault oci_vault_secret
- Adding checks for ocpu_count and storage_size_in_gbs


## 5.4.0 (July 12, 2023)

### Added
- Support for Multitenant support for Workload Identity (WRIS)
- Support for KMS key Rotation for Block/Boot Volume Backups
- Support for 3rd VM Cluster Network for DR (Data Guard) | Exa-DB-C@C (ExaCC)
- Support for Upgrade - Personal to Corporate
- Support for APM - Synthetics - Disable automatic screenshots - API Only
- Support migration without SSH to DB Host.
- Support for Patch One-Off Download Support DBCS-EXaCS-ExaCC Update
- Setting resource ID in statefile before waiting for workrequest for some sub-resources
### Bug Fix
- Adding rack_serial_number in database_exadata_infrastructure_resource.go
- Resolved Resource Discovery issue for Terraform Version Greater than 1.3


## 5.3.0 (June 28, 2023)

### Added
- Support for DBCS | Support A1 (Ampere) for VM DB
- Support for International Expansion of Paid Listings - Phase 2
- Changelog and version update for hotfix
- Support for ECPU Support for License Manager
Support for Sql Endpoints in Data Flow
- Support for OCI Container Registry (OCIR): Tagging
- Support for Automatic Primary Key Handling and Delayed Replication in MDS Channels
- Support for DBM: SQL Plan Management Support
- Using session token for integration test
### Bug Fix
- Fix APM Synthetic service vantage points schema
- Fixed target_resource_details of oci_bastion_session having unexpected diff after creation

## 5.2.1 (June 21, 2023)
### Fixed
- Reverted Identity compartment level discovery changes

## 5.2.0 (June 21, 2023)

### Added
- Support for ADB-S: Storage Allocation Enhancements
- validate function for pool state
- NSG Support for private Database Registrations/Private Endpoints.
- import dataset feature support
- Support for ARM Support for Runner Component
### Bug Fix
- Corrected outdated documentation for db_name field of the oci_database_autonomous_database resource.
- Fixed network-source/Domains/Polices resource discovery issue.

## 5.1.0 (June 14, 2023)

### Added
- Support for Java Management Service 7.0
- Support for Usage proxy: Adding APIs for MQS public API deprecation
- Support for Allow user to select the billing interval of deleted nodes
- Support for realm specific service endpoints
- Support for CASPER - ObjectStorage to have Customer Specific Domains in Customer Zone DNS
- Support for OPSI: TCPS Support for Cloud Databases
- Support for Operations Insights AIX Support
- Custom model features in Document Service
### Bug Fix
- Remove duplicate Create for resource
- updated examples for devops artifact to show options and helm example and public docs

## 5.0.0 (June 06, 2023)

### Added
- Support for Capacity Availability API
- Support for Datalake/Lakehouse Feature for MySQL HeatWave
- Support for Bulk include/exclude of migration objects enhancement. DatabaseMigration service
- Support for region override in resource principal
- Changes to README.md, License.txt, security.md and CONTRIBUTING.md for Github Audit Compliance.
### Deprecation
- Removed oci_identity_swift_password resource and datasource

## 4.123.0 (May 31, 2023)

### Added
- Support for move db operation
- Support for DBM Service: External Exadata Infrastructure Monitoring
- Support for FSS Policy-Based Snapshots
- Support for Instance Configuration feature parity improvement March 2021 Compute: Instance Configuration feature parity with downstream APIs
- support for string to float32 conversion
### Bug Fix
- Add polling for PDB resources.
- trigger recreation while change subnet_id for endpoint config and ignore order in configurations for addons

## 4.122.0 (May 24, 2023)

### Added
- Remove hardcoded passwords from golden_gate integration test codes
- ExaDB-C@C (EXACC) Data Plane Guest VMs (API/UI Only)
- Support for Node Subsetting | ADB-D
- Support for DNS Secondary Egress and creating DNS zones from zone files
- Support for unified agent config CRI parser
- Support for Create oci_dns_rrsets data source
- Changes for setting resource ID in state file before workrequest completion
### Bug Fix
- Populate user resource optional fields only if they arent empty
- Remove system tags from SZ requests
- adding fix for cloudguard detector rule condition paramter unmarshalling issue

## 4.121.0 (May 17, 2023)

### Added
- Support for FAaaS - Fusion Analytics Warehouse Integration
- Support for Scheduler for full and incremental backup
### Bug Fix
- Data Safe - ExaCS DB registration issue
- Fix APM Synthetic service example documentation

## 4.120.0 (May 10, 2023)

### Added
- Support for ADB-S: Convert ADG Standby db to Snapshot Standby (Disconnect/Reconnect)
- Support for EXACC | LACP for client/backup networks (post MVP)
- Support for Support Standard Shape-based SDDC with Block Storage as datastore

## 4.119.0 (May 03, 2023)

### Added
- Support for Oracle Process Automation (OPA) - Enable OPA Attachment with OIC
- Support for OKE: On-Demand Node Upgrade
- Added ignore_fields similar to corresponding resource tests
- Support for TLS Certs and SCAN port configuration [Phase 1]| ADB-D
- Support for High Memory VM
- Support for Visual Builder Cloud Service console plugin UI and Spec update for Matrix, VCN OCID and NAT gateway IP
### Bug Fix
- Fix APM Synthetic service example to handle

## 4.118.0 (April 26, 2023)

### Added
- Support for Enabling outbound private access using PE RCE for OIC Gen3 customers
- Support for Fractional OCPU | Expose ADB.usedDataStorageSizeInGBs to customers | ADB-D and ADB on ExaC@C Fractional OCPU | Expose ADB.usedDataStorageSizeInGBs to customers
- Added - Support for Cancel a full or incremental automatic backup
### Bug Fix
- Fix dbHome assigning database when it is not apart of the config.

## 4.117.0 (April 19, 2023)

### Added
- Support for ODA Supports Private Endpoint, fixed related issues.
### Bug Fix
- make cross connect group MACSec versions optional and computed
- TERRAFORM_GITHUB_ISSUE#1813: terraform always wants to modify if capacity mode is
- for deleting log objects

## 4.116.0 (April 12, 2023)

### Added
- Support for [Exacs Application VIP] Terraform
- Support for Manageability improvement on Discovery and Masking, User Profile Insight
### Bug Fix
- fix the bug where NAT gateways are not discovered when they are present in a compartment different than the corresponding VCN
- updating shape_config for fungible instance

## 4.115.0 (April 04, 2023)

### Added
- Retire service data connectivity
- Support for Preemptible Worker Nodes
- Support for LBaaS: HTTP healthchecks for HTTPS backendsets
- Support for OpenSearch Resize Terraform update
- README.md of service examples with magic button
### Bug Fix
- Detector_recipe_resource entityMapping fix
- Update marketplace documentation and make a resource discoverable

## 4.114.0 (March 29, 2023)

### Added
- Support for ACD & OKV Wallet Naming | ADB-D & ADB-C@C
- Support for BDS - On Demand Bootstrap script execution (Only existing API changes)
- Support for SCM: Support validating the credentials of the connection
- Support for RDMA Network Instances
- Support for Enhanced Cluster/Serverless/Cluster AddOns
### Bug Fix
- Fixed oci_database_db_home resource documentation.
- support for metric extraction in Scheduled task and is_enabled field in object collection rule
- multiple terminating lifescyle states issue for integration test

## 4.113.0 (March 22, 2023)

### Added
- Support for GoldenGate Additional Connection Types R3
- Support for Custom shapes for the build runner
- Support for ADB-S: Cheaper Autonomous Data Guard
- Support for Pre Built Functions
- Support for ADB on ExaCC | Long Term Backup Retention
- Support for ExaCS | DBRS integration
### Bug Fix
- Set compartment_id for oci_artifacts_container_configuration to fix state file inconsistency
- Test enabling resource discovery for core resources: oci_core_compute_capacity_reservation
- Edit Volume ID inside a VolumeGroup results the VG gets destoried
- Resource Discovery failing for DNS service with oci_dns_rrset resource

## 4.112.0 (March 15, 2023)

### Added
- Support for GoldenGate Maintenance
- Platform Config support for AMD Milan GPU
- Support for SDK generation for IDCS APIs
- Support for BM/VM | OS Patching Support
### Bug Fix
- Investigate Replication Resource Discovery
- Fixed response reordering issue in Network Firewall

## 4.111.0 (March 08, 2023)

### Added
- Support for OCI Data Science Custom Container Images for Model Deployment
- Support for OCM - Add Disaster Recovery Feature
- Support for Management Agent API changes
- Support for ADB-S: Long-Term Automatic Backup Retention
- Support for UpdateInstanceConstraint in Terraform

## 4.110.0 (March 01, 2023)

### Added
- adding examples for ADG and CADG, fixing is_dataguard_enabled appearing twice
### Bug Fix
- Added Resource discovery support for datascience model resource
- fix list repositories failure
- Enabling resource discovery for core - Compute Imaging CP resources

## 4.109.0 (February 22, 2023)

### Added
- Support for Async Inferencing Support for Anomaly Detection
- Support for DBM: Database Eco System For External Databases
- Changes on test and resource files for DMS Validation and Migration error cause and resolution. Reviewer comments addressed.
### Bug Fix
- Removed ForceNew: true from database db system resource

## 4.108.1 (February 21, 2023)

### Bug Fix
- Bug fix Reverted oci_marketplace_listing_package_agreement back to resource from data source


## 4.108.0 (February 15, 2023)

### Added
- Support for Visual Builder Studio
- Support for ADB-C@C | Node Subsetting
- Support for Recovery Cloud Service Onboarding
- Resource discovery for

## 4.107.0 (February 08, 2023)

### Added
- Support for ADB-S: New ECPU-based SKUs for ADW and ATP
- Support for Operations Insights : Customizable configuration
- Support for ADB-D & ADB-CC | Autonomous Data Guard v3
- Support for ADB-D | Oracle Home Version Control
- Support for Devops Deploy Helm Attestation with helm args and helm diff
### Bug Fix
- Fix oci_core_instance to enable updating KMS Key id associated with the boot volume
- Resource Discovery is not getting detected for Custom table resource in metering_computation service

## 4.106.0 (January 31, 2023)

### Added
- Support for ADB-D and ADB on ExaCC | ECPU Billing
- apm_config: support for usage and ownership details
- Support for ADB-S: Support Vault Secret ID for ADMIN Password
- Support for OCI Search Service with OpenSearch Local Role Based Access Control
- Support for Confidential VM
- Support for DevOps Deploy Shell stage
- Support for Fix Terraform Resource Discovery for Route Tables, Security List, DhcpOptions and Vlans

## 4.105.0 (January 25, 2023)

### Added
- Support for ODSC - ML Pipelines
- Support for ADB-S: Ability to Set Custom Private IP During PE Provisioning
- Support for ExaCS | Infrastructure patching v2

## 4.104.0 (January 18, 2023)

### Added
- Support for ExaCS Private DNS Integration
- Support for Configurable timeouts to OCI Service Mesh
- Support for ExaCC Multi-Rack storage expansion
- Support for ODSC - Model Store - Model Versioning
- Support for FSS : Support for cross region replication
### Bug Fix
- Fix for timeout urls
- Fix for container repository resource discovery
## 4.103.0 (January 11, 2023)

### Added
- DIS - support for workspace projects and folders
- Support for FAaaS Self-service refresh scheduling
- Support for Localization support and Announcements Customization Localization support and Announcements Customization
- Support for GoldenGate Additional Connection Types R2.
- Support for BDS - Cluster Profiles
### Deprecation
- Datasource oci_adm_vulnerability_audit_application_dependency_vulnerability is being deprecated use oci_adm_vulnerability_audit_application_dependency_vulnerabities instead
- Datasource oci_apm_synthetics_public_vantage_point is being deprecated use oci_apm_synthetics_public_vantage_points instead  
- Datasource oci_cloud_bridge_appliance_image is being deprecated use oci_cloud_bridge_appliance_images instead  
- Datasource oci_cloud_guard_data_source_event is being deprecated use oci_cloud_guard_data_source_events instead  
- Datasource oci_cloud_guard_problem_entity is being deprecated use oci_cloud_guard_problem_entities instead  
- Datasource oci_cloud_migrations_migration_plan_available_shape is being deprecated use oci_cloud_migrations_migration_plan_available_shapes instead  
- Datasource oci_data_labeling_service/data_labeling_service_annotation_format is being deprecated use oci_data_labeling_service_annotation_formats instead  
- Datasource oci_data_safe_alert_policy_rule is being deprecated use oci_data_safe_alert_policy_rules instead  
- Datasource oci_data_safe_audit_event_analytic is being deprecated use oci_data_safe_audit_event_analytics instead  
- Datasource oci_data_safe_audit_profile_available_audit_volume is being deprecated use oci_data_safe_audit_profile_available_audit_volumes instead  
- Datasource oci_data_safe_audit_profile_collected_audit_volume is being deprecated use oci_data_safe_audit_profile_collected_audit_volumes instead  
- Datasource oci_data_safe_discovery_analytic is being deprecated use oci_data_safe_discovery_analytics instead  
- Datasource oci_data_safe_masking_analytic is being deprecated use oci_data_safe_masking_analytics instead  
- Datasource oci_data_safe_masking_reports_masked_column is being deprecated use oci_data_safe_masking_reports_masked_columns instead  
- Datasource oci_database_management_db_management_private_endpoint_associated_database is being deprecated use oci_database_management_db_management_private_endpoint_associated_databases instead  
- Datasource oci_database_management_job_executions_status is being deprecated use oci_database_management_job_executions_statuses instead  
- Datasource oci_database_management_managed_database_sql_tuning_advisor_task is being deprecated use oci_database_management_managed_database_sql_tuning_advisor_tasks instead  
- Datasource oci_database_management_managed_database_sql_tuning_advisor_tasks_finding is being deprecated use oci_database_management_managed_database_sql_tuning_advisor_tasks_findings instead  
- Datasource oci_database_management_managed_database_sql_tuning_advisor_tasks_recommendation is being deprecated use oci_database_management_managed_database_sql_tuning_advisor_tasks_recommendations instead  
- Datasource oci_database_management_managed_database_user_consumer_group_privilege is being deprecated use oci_database_management_managed_database_user_consumer_group_privileges instead  
- Datasource oci_database_management_managed_database_user_data_access_container is being deprecated use oci_database_management_managed_database_user_data_access_containers instead  
- Datasource oci_database_management_managed_database_user_object_privilege is being deprecated use oci_database_management_managed_database_user_object_privileges instead  
- Datasource oci_database_management_managed_database_user_proxied_for_user is being deprecated use oci_database_management_managed_database_user_proxied_for_users instead  
- Datasource oci_database_management_managed_database_user_role is being deprecated use oci_database_management_managed_database_user_roles instead  
- Datasource oci_database_management_managed_databases_asm_property is being deprecated use oci_database_management_managed_databases_asm_properties instead  
- Datasource oci_database_management_managed_databases_database_parameter is being deprecated use oci_database_management_managed_databases_database_parameters instead  
- Datasource oci_database_management_managed_databases_user_proxy_user is being deprecated use oci_database_management_managed_databases_user_proxy_users instead  
- Datasource oci_database_management_managed_databases_user_system_privilege is being deprecated use oci_database_management_managed_databases_user_system_privileges instead  
- Datasource oci_devops_repository_author is being deprecated use oci_devops_repository_authors instead  
- Datasource oci_devops_repository_path is being deprecated use oci_devops_repository_paths instead  
- Datasource oci_em_warehouse_em_warehouse_etl_run is being deprecated use oci_em_warehouse_em_warehouse_etl_runs instead  
- Datasource oci_fusion_apps_fusion_environment_time_available_for_refresh is being deprecated use oci_fusion_apps_fusion_environment_time_available_for_refreshs instead  
- Datasource oci_golden_gate_message is being deprecated use oci_golden_gate_messages instead  
- Datasource oci_golden_gate_trail_file is being deprecated use oci_golden_gate_trail_files instead  
- Datasource oci_golden_gate_trail_sequence is being deprecated use oci_golden_gate_trail_sequences instead  
- Datasource oci_jms_fleet_installation_site is being deprecated use oci_jms_fleet_installation_sites instead  
- Datasource oci_opensearch_opensearch_version is being deprecated use oci_opensearch_opensearch_versions instead  
- Datasource oci_opsi_awr_hub_awr_snapshot is being deprecated use oci_opsi_awr_hub_awr_snapshots instead  
- Datasource oci_opsi_importable_compute_entity is being deprecated use oci_opsi_importable_compute_entities instead  
- Datasource oci_optimizer_profile_level is being deprecated use oci_optimizer_profile_levels instead  
- Datasource oci_optimizer_recommendation_strategy is being deprecated use oci_optimizer_recommendation_strategies instead  
- Datasource oci_osp_gateway_invoices_invoice_line is being deprecated use oci_osp_gateway_invoices_invoice_lines instead  
- Datasource oci_usage_proxy_subscription_product is being deprecated use oci_usage_proxy_subscription_products instead  
- Datasource oci_usage_proxy_subscription_redemption is being deprecated use oci_usage_proxy_subscription_redemptions instead  
- Datasource oci_usage_proxy_subscription_reward in favour of deprecated use usage_proxy_subscription_rewards instead
### Bug Fix
- Container Instances Tests and Example
- filters fix for computed list/set type
- fixed md conflicts

## 4.102.0 (December 14, 2022)

### Added
- Poll for workrequest and not workrequest and resource state due to infrequent get requests
- Support for OMA Integration with FAaaS
- Support for Launch Queue Service in OCI
- Support for Allow users to cancel work requests in Service Mesh
- Support for Database Management Support for PDB for Metrics and Perfhub
- Support for UDX Standards : Support egress only services
- Support for availability_configuration, maintenance_window_schedule
- Support for DBCS | Support X9 (Intel) for VM DB
### Bug Fix
- Appmgmt Control Service federated tests fix
- Unified agent config provider
- Autonomous Database Test Fixed

## 4.101.0 (December 07, 2022)

### Added
- Support for Golden Gate Deployment and Connection Type.
- Support for Token Authentication in API Gateway
- Support for Container Instances
- Support for Complete Terraform testing for Diagnostics using TFACTL feature
- Support for Report Scheduling Support in Data Safe audit
- Support for Devops Deployment Stage Level Parameters
- Support for Add BackupSummary compartmentId in API
- Support for Managed Read Replicas - Load Balancing
- Support for Managed Read Replicas
- Support for OPSI: ExaCS Support
- Support for MySQL Inbound replication support for filters and sources without transaction identifiers
- Support for ADBD multi-vm
- Support for Java Management Service 6.0
- Missing is_default field for API Gateway
- Support for Update Service Override for Public Logging
- Golang upgrade to 1.18.8
### Bug Fix
- Fix bug of not being able to update nodepool which uses quantityPerSubnet
- Fixing incorrect state mappings in Operator Control
- oci_datascience_model Terraform Code Documentation correction
- Empty check for optional values
- Delay in updating network firewall

## 4.100.0 (November 16, 2022)

### Added
- Support for mTLS and Scan port configuration of AVM Clusters on ExaCC
- Support for Dev and Deployment of Site Guard as Service in OCI
### Bug Fix
- auto_backup_window field is not updated for dbSystem / database resource

## 4.99.0 (November 09, 2022)

### Added
- Edge Node Support for BDS
- Support for ScanProxy in Data Flow
- [ADM-Detect] UX/API improvements
- Updated resource discovery document
- Support for ADB-S: Cross-Region Refreshable Clones
- multi vm support manual updates
### Bug Fix
- APMDomainGeneratedTests: replace deprecated map() function with tomap()

## 4.98.0 (November 02, 2022)

### Added
- Support for Oracle Process Automation (OPA) - Customer Facing Release
- Support for Logging Analytics Customer-Provided Encryption Keys
- Support for ADB-S: Restore / Clone from backup from last available timestamp
- Support for third-party scanner
- Support for filtering in resource discovery
### Bug Fix
- Update failures with SCH terraform provider

## 4.97.0 (October 28, 2022)

### Added
- Resource discovery find resources for individual step in parallel
- FoundResource variable declaration
- Concurrecy control for discovery
- maxparallel variables based on number of available cores
- Support for OCI Digital Media Services
- Support for Dev and Deployment of Site Guard as Service in OCI
- Support for Data Flow Studio support

### Bug Fix
- Document Category Fix
- removed unused/duplicate resource files
- Deprecate resource file for discoveryJobResults resource as it should not have been there
- Documentaion fix for datascience modeldeployment
- oci_mysql_mysql_configuration is missing resource discovery

## 4.96.0 (October 05, 2022)

### Added
- resource discovery for private DNS zones and rrsets
- Support for BDS - Start/Stop Cluster
- Support for OPSI Windows/Solaris support
- Support for OCI Bastions - DNS Support
- Generate terraform config for services with non zero resource only
- Id based RD without resourceType
- Support for EXACC Elastic Compute
### Bug Fix
- Support for repeated Deployments on each apply
- canaryStrategy code added to fix the issue

## 4.95.0 (September 28, 2022)

### Added
- Support for NoSQL - Add functionality in OCI console
- BDS - Support for New Compute Shapes
- Information about required policy for OpenSearch operations.
- Support for Stack Monitoring: Home page for OCI compute and Monitoring Support for TCPS
### Bug Fix
- [mysql] Terraform support DbSystem change shape without ForceNew
- Removed Computed schema struct from field is_active_data_guard_enabled for database data guard association resource

## 4.94.0 (September 21, 2022)

### Added
- Support for Data Integration Service (DIS) Feature/Enhancement Release - 22b removing one check in test
- Improve Resource discovery error messaging
- Support for Cost Management: Scheduled Reports 2.0
- Terraform support for Activate and Deactivate actions of Model Deployment
- Support for GoldenGate Display Trails and Size
- Support for VBS integration in CDTS
- Support for Oracle Cloud Bridge
- Support for Ingest Time Rules and new optional attributes in Object Collection Rule
- Support for Oracle Cloud Migrations
### Bug Fix
- update the load balancer ports
- Resource discovery bug for export drg route distribution
- Remove Rrset from resource discovery to fix duplicate resource in config

## 4.93.0 (September 14, 2022)

### Added
- Support for API Gateway Dynamic Routing
- Support for API Gateway Dynamic Authentication
- Support for API Gateway Request Based Authorization
- Import Export Artifact Datascience
### Bug Fix
- resource discovery deadlocks and improve error handling

## 4.92.0 (September 07, 2022)

### Added
- Support for preferred credentials
- Support for Exacc allow prior versions infra maintenance
- Support for Notification Per Dimension
- Support Message Entity for entity shape Support data preview for derived entity, Deprecated deleteConnectionValidation, listConnectionValidations, getConnectionValidation
- Support for new Logging integration apis for Cloudguard
- Support for resource discovery for private dns resources
- Support for export attribute as variables in Resource Discovery

## 4.91.0 (August 31, 2022)

### Added
- Support for FAAAS Service
changed for per-based autotune for block volumes
- Changes for Data Plane Events for VM/BM DBCS
- Capability to Add a SCAN Data Source as a Private DataSource to PAC, Added - Support of Network Security Groups, Added - Support Public ACL to whitelist OCI Services, Added - OAC access to Github
- Support for In-place Upgrade support

## 4.90.0 (August 24, 2022)

### Added
- Support for EM Warehouse resourceUsage API Addendum
- Support for File Filter Devops
- Support for Cloud Advisor - Organizations Support
- Changes for usage proxy service
- Support for Add Configuration variables to MDS

## 4.89.0 (August 17, 2022)

### Added
- OCI Connector Hub supports support for Logging Analytics as a target for Streaming Source
- Customer Managed Encryption Key for BDS cluster
- Data Flow - add applicationLogConfig support
- Support for Single Node SDDC
- support for E3, E4, Standard3, and Optimized3 flexible compute shapes for Data Science Jobs, Model Deployment, and Jobs

## 4.88.1 (August 11, 2022)

### Bug Fix
Fix provider registry for oracle/oci 

## 4.88.0 (August 10, 2022)

### Added
- Optimizer stats feature added
- Support for Round Robin Alerting to monitors
- ETags support for load balancer
- Support for [Terraform] OCI ElasticSearch Service OCI ElasticSearch Service
support for - ExaCC Historical MR
- Support for OIC: Instance Migration with FAaaS
- OCI Compute Support for OPSI service
- Support for Java Management Service 5.0
- Support for data science notebook session runtime configuration
- Support of Announcements Service Subscriptions
- support for rack SN as a system tag
- Support for ExaCS - Monthly Security Patching
- Support patch management
- Support for Private Access Connection in Devops Build Service
- Support for new data source TimeMaintenanceRebootDueMax
- Support for Exacc Monthly Security Patching
- support for Child Tables for NoSQL Database Cloud
- Support for listing volumes/replicas by group/replica group id. Also support to view volume group membership status
- Support for ExaCS in Opctl
### Bug Fix
supporting terraform version 0.12+ and ignoring systemTags for security zone and recipe
- enabled preserve_data_volumes in oci_core_instance delete API and host_type in opsi_host_insights_data_source list api

## 4.87.0 (August 10, 2022)

### Added
- Support of Announcements Service Subscriptions
- support for rack SN as a system tag
- Support for ExaCS - Monthly Security Patching
- Support patch management
- Support for Private Access Connection in Devops Build Service
- Support for new data source TimeMaintenanceRebootDueMax
- Support for Exacc Monthly Security Patching
- support for Child Tables for NoSQL Database Cloud
- Support for listing volumes/replicas by group/replica group id. Also support to view volume group membership status
- Support for ExaCS in Opctl

### Bug Fix
- Enabled preserve_data_volumes in oci_core_instance delete API
- Enabled host_type in opsi_host_insights_data_source list api

## 4.86.1 (July 28, 2022)

### Bug Fix
- Fix module name in go.mod

## 4.86.0 (July 26, 2022)

### Added
- Support for Standby lifecyclestate to created target for ADBS resource
- Support for new fields port, protocol, role, and ssl secret id to enable/modify database management service
- Support for Data Science - Model Deploy Omnivorous Compute/Flex shape support
- management_agents compartment_id_in_subtree and agent in pluginlist
### Bug Fix
- fix for test error logging output

## 4.85.0 (July 20, 2022)

### Added
- Support for Network Firewall
- Support for Autonomous Shared Database service wallet with GracePeriod feature during wallet rotation. Added - Support for Autonomous Shared Database service wallet with GracePeriod feature during wallet rotation.
- Support for Operations Insights VMBM API Updates
- routeTable support for IVR
- Automated default description for service examples
- Fix for rm warning in create zips script
### Bug Fix
Fixed UpdateIpsecTunnel API Default Params

## 4.84.0 (July 13, 2022)

### Added
- Support for Native Pod Networking
- Support for Point-in-time Recovery for non-HA MySQL Database System
- Support for database/db system tags, fault domains, license model, node count, private ip, and time-zone to creating data guard association (with new db system) service

## 4.83.0 (July 07, 2022)

### Added
- Support for BackupPolicy to the DBSystemSummary

## 4.82.0 (June 28, 2022)

### Added
- Data Plane Guest VM Events
- Support for safe delete
- Support for character sets for Autonomous Database on Shared Infrastructure
- Support VSS app scan settings
- Parameter `bootVolumeVpusPerGB` to Launch Instance API
- VN Path Analyzer Resource
- Operations Insights EM DataWarehouse

## 4.81.0 (June 22, 2022)

### Added
- Support for APM Configuration Options
- Support for DBM: Database Diagnostics - Alert & Attention Log, OnDemand Run ADDM
Data Labeling Service [DLS] FY22Q4 v3 Release
### Bug Fix
: Regression introduced database server datasource
- New Datasource DevopsRepoFileLineDataSource

## 4.80.1 (June 16, 2022)
### Bug Fix
- Fixed terraform crash for oci_core_route_table resource

## 4.80.0 (June 15, 2022)

### Added
- duplicate resource for backendSet with the support of list of backend
- database tools - add mysql connection support
- support for Web Application Acceleration service
- Support for onesubscription service
- quota resource locking
- ADBD time zone for database service
### Bug Fix
- Mysql - Add return body to UpdateBackup api call

## 4.79.0 (June 08, 2022)

### Added
- BM Platform Config Support
- Support for private endpoint in resource manager
### Bug Fix
- Resolve terraform not dropping resolver rules and view and async polling

## 4.78.0 (June 01, 2022)

### Added
- Support for License Manager service
- Support for Customizable realm name
- Support for ExaCC CPS offline diagnostic report
- support for flexible shapes
- support for optional Kubernetes version when creating a node pool
- Support for OKE Fault domain placement
- Changes for list dbusers and sql tuning recommendations
- Support for Auto Attach iSCSI Volumes through OCA
- Support for Capacity Reservation for OCVP
### Bug Fix
- Add nsgIds, tags and etc in updateNodePool request
- Updated description for base64encoded_content in documentation for oci_devops_deploy_artifact

## 4.77.0 (May 25, 2022)

### Added
- Support for customer managed encryption keys in Oracle Analytics Cloud
- Increase lsInventory size when creating db software image for VMBM.
- Support for Oracle Linux 8 Application Streams to the OS Management Service
- Supporting Usage plan and Subscriber in API Gateway
### Bug Fix
- Fix defaults and backwards compatibility tests
- Fix for configurationId and dataStorageSizeGB update in DbSystem

## 4.76.0 (May 19, 2022)

### Added
- Support for AMD E4 shape for VMDB
- Helm chart Support in OCI DevOps
- support for ADBD CharacterSet
- support for Service Mesh
- Terraform Changes for ADM Support in DLC Build Service
- New ADBS fields to distinguish between cross-region and local dg
- Support for Bitbucket as Source Code repository
- Data plane events ExaCC V1
### Bug Fix
- Improve description of isHighlyAvailable option for updateDbSystem operation

## 4.75.0 (May 11, 2022)

### Added
- Support for securityzones
- Updating state of closed ADG Standby to not show as Available
- Support for Resource Usage Tracking
### Bug Fix
- Fixed the test cases for APIGateway Client mTLS feature

## 4.74.0 (May 04, 2022)

### Added
- E4 Dense Availability for OCVS
- Nvme variable to LaunchInstanceShapeConfigDetails & UpdateInstanceShapeConfigDetails
- Provisioned Concurrency for Oracle Functions
- Support for App Dependency Management service
- support for rename database, added tests for extending database-name length.

## 4.73.0 (April 27, 2022)

### Added
- Support for budget organization feature
- WAF request body inspection
- VM DB Operating System & GI Upgrade
- Support for Datbase External TCPS
- Support for metering computation
- Support for dedicated Vantage points
- Support for VTAP feature in vcn service
- Support for E4 Dense - 32 and 128 Core
- Support for Stack Monitoring feature for External Database
- Support for Monitoring source feature for Service Connector Hub
### Bug Fix
- fix failing TestStackMonitoringDiscoveryJobResource_basic
- fix cloud vm cluster polling for work request.
- Add compute_nodes field to Update cloud vm cluster.

## 4.72.0 (April 20, 2022)

### Added
- Support for Stack Monitoring service
- Support for apm traces
- Support IORM operation on CloudVmCluster
- Support for Redemption Code in Oracle Support Rewards

## 4.71.0 (April 14, 2022)

### Added
- Support for cross region ADG on ADB-Shared Databases
- Support for BYOIPv6
- Support for OCPU limit for BYOL

### Bug Fix
- updated vcn_route_type documentation in drg attachment
- Data Safe Target Database lifecycle state``

## 4.70.0 (April 07, 2022)

### Added
- TF Samples for devops deployment service realated to B/G and Private Oke
- Support for osp_gateway saas invoices
- New APIs - GetRepoFileDiff and GetRepoFileLine
- Compute List Shapes API returns number of network ports
- Support for Marketplace Expansion
- Support for KMS integration with VM
- Support for JMS life cycle management
- Support for private OKE environments and blue-green/canary stages
- Support for BGP disable and BFD feature in Fastconnect service
- Support for diagnostic reboot for compute VM instances
- Alarms, Top Processes, zLinux support

### Bug Fix
- updating certificates in load balancer SSL configuration
- Data Safe test failure and resource discovery fixes

## 4.69.0 (March 23, 2022)

### Added
- Support for MySQL Database Service Deletion Policy on Db Systems
- Support for GGS Storage Utilization properties
- Support for Resource Principle Auth
- Support for shielded instance SDDC
- Support for OPSI service supporting DBCS featuer
- Support for Multi Autonomous VM Clusters in ExaCC
- Support for Data Safe Discovery and Masking
### Bug Fix
- Update kmskey and vault id separately.

## 4.68.0 (March 16, 2022)

### Added
- Support for Multi Autonomous VM Clusters in ExaCC
- Management Agent Support for Unlimited key and package types
- NLB IPv6 examples
- Support for Data Safe Discovery and Masking
- Support for DBM Storage_Management
- Support for Data Safe audit and alert
- Routing tags for database_tools tests
### Bug Fix
- Handle timeout for oke create request
- AutoScaling documentation update

## 4.67.0 (March 10, 2022)

### Added
- Support for Ignore Oracle Tags on demand from the provider
- Account Management - Finance Data (Subscriptions and Usage) osub_billing_schedule
- Account Management - Finance Data (Subscriptions and Usage) osub_organization_subscription
- Account Management - Finance Data (Subscriptions and Usage) osub_subscription
- Remove Admin user credentials from required fields during restore for Mysql service
- Account Management - Finance Data (Subscriptions and Usage) osub_usage
- Support for addOnFeatures for OCM
- Support for deployments to private clusters via build service for OKE
- Support for Auto Increment (Auto-Scale) for Storage
### Bug Fix
- Fix tests and examples for GoldenGate
- Remove system tags from oke request

## 4.66.0 (March 02, 2022)

### Added
- vcn-route-type option to drg attachment
- match_type MATCH_ALL for drg route distribution statements.
- support for Managed Egress in Notebooks and Jobs
- DBAAS EXACC - Infra Patching V2
- Support for enabling and disable High Availability in active DbSystems (MDS)
- Logging Analytics - Common Scope Filter in Dashboard

## 4.65.0 (February 23, 2022)

### Added
- Support for ShapeConfig in List Shape in Core service
- Support for DataConnectivity Service
- Support for Terraform changes for LLDP
- Support for MySQL service - Add ability to Disable Crash Recovery
- Support for Get secret content
- Support for darwin_arm64

### Bug Fix
- Missing issue routing tags for database tests
- Fix devops build service create buildRun test

## 4.64.0 (February 16, 2022)

### Added
- Support for NoSQL service supporting auto scaling pricing model
- Support for BDS instance metastore config resource and data sources
- Support for Vision service

### Bug Fix
- IPA instance pools 409 conflict issue and pool ignore size issue
- core service - fix agent_config section in core instance resource for updates

## 4.63.0 (February 09, 2022)

### Added
- Support for osp_gateway service supporting invoices and subscriptions
- Support for data science service to list fast launch job configs
- Get Secret content support

### Fixed
- Adding missing visualbuilder service code
## 4.62.0 (February 02, 2022)

### Added
- Support for Marketplace API to Get Listing id from Image id
- Supoort for ADBS cross region clone
- Update document for `devops` service
- Support for Capacity Reservation
### Bug Fix
- Failed Nodepool work requests clean up the resources created

## 4.61.0 (January 26, 2022)

### Added
support for - Cluster Network: new optional parameter to Update API
- Support for EM managed host support for Solaris/SunOS in OPSI
- Support for structured streaming for Data Flow
- Documention change for Cross Region ADG

## 4.60.0 (January 19, 2022)

### Added
- Autonomous Data Guard v2-Observer Support
- Support for Visual Builder Runtime
- Support for container engine boot volume encryption
- Support for - OCI - Data Labeling Servic
- Support For - Cross Region Volume Group Replication
- Support Scale Storage separately for DATA and RECO for VMDB
- Support for ADBS refreshable clone reconnect
- Support For - Standard Tags
- Support for allow customer to choose Dataguard type
- Support for - DevOps Project Service - fixed defined tags assertion test case fix

## 4.59.0 (January 12, 2022)

### Added
- Support for allow customer to choose Dataguard type
- Support For - Standard Tags
- Support for - DevOps Project Service - fixed defined tags assertion test case fix
- Support for BDS - Object Store Integration
- Support for IPv6 support on Network Load Balancer
- Support for NLB Support Multiple Protocol on Same Listener

## 4.58.0 (January 05, 2022)

### Bug Fix
- Reverting `ocpu_count` to be `optional` in `oci_database_cloud_vm_cluster`

## 4.57.0 (December 15, 2021)

### Added
- Support Node Replacement
- Client mTLS Support
- Support for Cloud VM cluster resource
- Support for Identity IAM DB password
- Support for OPSI AWR Hub
- Support for Data Catalog 2.2
- Support for dimensions in monitoring target
- Support for auto-stop on autonomous database

### Bug Fix
- Support for Service Manager Proxy API

## 4.56.0 (December 08, 2021)

### Added
- Support for APP MGMT : API to Discover Ebusiness suite
- Support for security baseline improvements for Java Management Service
- Support for database_db_nodes_data_source to include the attribute db_node_id
- Support for Logging Analytics Categories and Entity Topology
- Support for KMS key version in ADB-D
- Support for Golden Gate RAC databases

### Bug Fix
- Change target resource id to optional for bastion session creation

## 4.55.0 (December 01, 2021)

### Added
- Support for C3: Customer Experience Enhancements
- Support Advanced Management of ADB-S
- Support for Blockchain Platform API enhancements
- Support for cross compartment in OPSI service
- Support for DBM SQL Tuning Advisor
- Support for APM Domain termination Workflow
- Support for Advanced Management of ADB-S
- Support for Golden Gate backup size
- Support for database management users added

## 4.54.0 (November 30, 2021)

### Fixed
- Recovery from panic in getResourceOCID
- NLB Resource Discovery - Avoiding duplication for backend sets

## 4.53.0 (November 18, 2021)

### Added
- Support for Service Manager Proxy service
- Support for Oracle Cloud Advisor v2
- Support for TDE Wallet Password Optional for ExaCS and DBCS
- Support for Encrypted FastConnect

## 4.52.0 (November 10, 2021)

### Added
- Support for Operator Access Control Service

## 4.51.0 (November 03, 2021)

### Added
- Support for Identity domains
- Support for Oracle support reward service
- Database Migration data sources added
- Support for ExaCS Scan listener port customization
- Support for Database tool project

## 4.50.0 (October 27, 2021)

### Added
- Support for devops build and repository
- Support for Multi AD deployments for oci_ocvp_esxi_host
- Support for OPSI Exadata Insights add EM Managed external host support
– Support for OCI Certificates Integration with Load Balancer

## 4.49.0 (October 20, 2021)

### Added
- Support for Non-CDB to PDB Conversion
- support to provide database software image as user input while creating db system from backup
- Support for db_unique_name and SID for primary and standby in DG association
- Support for Logging Analytics Cedar Release
- Support for VM Node Subsetting

## 4.48.0 (October 13, 2021)

### Added
- Support for APM Configuration Service
- Support for network_configuration in oci_apm_synthetics_monitor resource
- Support for WAF service
- Support for Log Analytics Scheduled Tasks
- Support for Data Labeling Service
- Support for oci_log_analytics_log_sets_count data_source
- Support for Server side encryption using object specific KMS key

## 4.47.0 (October 06, 2021)

### Added
- Support for MySQL MDS Outbound replication added
- Support for GoldenGate deployment upgrades
- Support for scheduled job status in database management
- Operator driven backup
- Gateway plugin support for Management Agent

## 4.46.0 (September 29, 2021)

### Added
- Support for oneWay TLS support for ADBS
- Support for Functions Network Security Group
- Support for Signed Image Functions
- Support for NSGs in API Gateway
- Migrate Data Safe service console to OCI console
- Publisher Map feature Monitoring added to Email

### Deprecated
-  Database Migration service will be deprecated

## 4.45.0 (September 22, 2021)

### Added
- Support for source path based upload in `oci_generic_artifacts_content_artifact_by_path` 

## 4.44.0 (September 15, 2021)

### Added
- Support InstanceConsoleConnection API with new serviceHostKeyFingerprint Property 
- Support for Data science ML jobs added
- Support for Logging Analytics Import Custom Content

### Notes
- Disabled resource discovery on resource `oci_core_drg_route_distribution_statement`
- Support for Shielded instances added to `core` resources

## 4.43.0 (September 08, 2021)

### Added
- Support change compartment using lifecycle state
- Support retry for Eventually consistency failure
- Support for Count API added to `os_management` resource
- Support for cloud databases in Database Management
- Support for Metrics and Perfhub for BM/VM and ExaCS 

## 4.42.0 (September 01, 2021)

### Added
- Support for reporting in osmanagement

## 4.41.0 (August 25, 2021)

### Added
- Support for Custom Listener Port added to `database`
- Support ignore API key when using InstancePrincipal authentication

## 4.40.0 (August 18, 2021)

### Added
- Support for service AI Anomaly detection added
- Support for container scan recipe and target for vulnerability scanning.

## 4.39.0 (August 11, 2021)

### Added
- Support for network error retry
- Documentation updated for Log Analytics Management Dashboard

### Fixed
- Removed default value for `assign_private_dns_record` in `oci_core_vnic_attachment`

## 4.38.0 (August 04, 2021)

### Added
- Support for metastore integration added to `dataflow`
- Support for Cross-Region Copy of Volume Group Backups in `core` added
- Support for Network Bonding added to `ExaCS`
- Support for ODSC - Model Store V2	
- Support for `oci_log_analytics_log_analytics_object_collection_rule` resource

## 4.37.0 (July 28, 2021)

### Added
- Support for oci_metering_computation_custom_table
- Support for ExaCS Customer Contact
- Support for Email Authentication: DKIM API

### Fixed
- Update issue in `oci_database_autonomous_database` - Issue [1417](https://github.com/oracle/terraform-provider-oci/issues/1417)

## 4.36.0 (July 21, 2021)

### Added
- Support for Data Guard Protection Modes
- Support for ExaCC GI upgrade
- Support for ExaCC DOMU OS Update

## 4.35.0 (July 14, 2021)

### Added
- Support for Oracle distribution of Hadoop with Big Data service
- Support for APM Synthetics service added
- Support for Regional VLANs added to `core`
- Support added for VCN DNS Namespace Collision Remediation

### Deprecated
- Field `tsig` has been removed from `oci_dns_zone` resource and will be a breaking change for customers who have it defined in their Terraform configuration file

## 4.34.0 (July 07, 2021)

### Added
- Support for Starter license type for OCE

## 4.33.0 (June 30, 2021)

### Added
- Support for OKE Network Security Group (NSG)
- Support for Metastore in Data Catalog
- Support for ATP-D: Fractional OCPUs
- Support for Developer Lifecycle CD Service

## 4.32.0 (June 23, 2021)

### Added
- Support for Pluggable Database added
- Support for APM Domain service added
- Support for Database Migration service added

## 4.31.0 (June 16, 2021)

### Added
- Support for Data Safe target database registration
- Support for Elastic storage for ExaCC
- Support for Migrate VCN status added to container engine
- Support for Spark 3.0 added in data flow

## 4.30.0 (June 09, 2021)

### Added
- Support for Higher performance volumes added to `core`
- Support for End-to-end encryption for Bare Metal hosts to `core`
- Support for Java Management Service

### Fixed
- Removed `oci_artifacts_container_configuration` from resource discovery due to its non-applicability.
- Fix documentation for `oci_mysql_heat_wave_cluster` and `oci_core_drg_attachment`

## 4.29.0 (June 02, 2021)

### Added
- Support create an endpoint for listing fully hydrated NSGs attached to a given VLAN
- Support ADBS: Customer Managed Keys (Integration Key Management System)
- Support for Operations Insights External Databases added
- Support for Custom Images in Databases resource

### Fixed
- Doc update for `export_set` resource in `file_storage`
- Fixed skewed doc rendering for `analytics` resources
- Fixed functions to send `traceConfig` only when updated in update request
- Doc update for `oci_core_ipsec_connection_tunnel_management` examples

## 4.28.0 (May 26, 2021)

### Added
- Support API Gateway Request Validation policies
- Support HCX Enterprise Add-on for `OCVP` service
- Support for Dynamic Limits
- Support for Bastion Service
- Support charge for Container Images and Generic Artifacts 
- Support for Generic Artifacts Service
- Support Update `DrgAttachment` of types `Virtual_Circuit`, `RPC` and `IPSec`
- Support for E3 Flex Notebooks added to `datascience`
- Support for Non-Rolling patch mode added to `database_maintenance_run_resource`
- Support for update compartment for `oci_core_default_security_list`, `oci_core_default_dhcp_options`, `oci_core_default_route_table`
- Support for Charge for Custom Images in core resource

## 4.27.0 (May 19, 2021)

### Added
- Support for `OPSI` service
- Support for Spark Submit added in Data Flow

## 4.26.0 (May 12, 2021)

### Added
- Support for ADB on ExaCC | Infra Patching (DOMU-GI)

## 4.25.0 (May 05, 2021)

### Added
- Support for Marketplace-Service Catalog
- Support for Extending DRG with local and cross-tenancy peering added
- Support for Response Caching to API Gateway

### Fixed
- Fixed update and destroy operations for management resources for external databases
- Fixed retry behavior for database and db_home resources to honor user timeouts 
- Added Operations Insights doc update to `autonomous_database` resource
- Fixed backward incompatibility of vcn resource caused due to `is_ipv6enabled` field

## 4.24.0 (April 29, 2021)

### Added
- Support for opting out of DNS when launching `core_instance` 
- Support for Cluster Network Resize
- Support for Intelligent Tiering in added to `Object Storage`
- Support for Relax Parameters for VLAN and make vcnId as optional for LIST VLAN API
- Support for CloudGuard features release
- Support for RAC External Database for DB Management
- Support for Application Performance Monitoring for `functions` 
- Support for database parameters for external databases

### Notes
- Due to [Terraform Updates for HCSEC-2021-12](https://discuss.hashicorp.com/t/terraform-updates-for-hcsec-2021-12/23570), some Terraform CLI versions may fail GPG checks with errors as new providers are released.

## 4.23.0 (April 21, 2021)

### Added
- Support for customer option for live migration added to `core_instance` and `core_shape` resources
- Support for `customer_contacts` in autonomous database - shared
- Support for graph_studio_url in `oci_database_autonomous_database`

## 4.22.0 (April 14, 2021)

### Added
- Support for VCN API: include OCID of Local Peering Gateway in return model
- Support for Streaming analytics in OCI Connector Hub
- Support for IPv6
- Support for IPv6 with fastconnect
- Support for Compute preemptible Instances
- Support for MDS High Availability
- Support for Micro VM shapes added to `core_instance` and `core_instance_configuration` resources
- Support for WAF legacy DNS naming scheme migration
- Support for fractional usage in limits
- Support for Oracle Cloud VMware Solution Flexible Billing

### Fixed
- Fixed functions resource to sync `image_digest` with `image` appropriately
- Removed incorrect document for `oci_data_safe_on_prem_connectors_configuration`. Issue [1344](https://github.com/oracle/terraform-provider-oci/issues/1344)
- Property `ipv6cidr_block` and `ipv6public_cidr_block` are removed from `oci_core_vcn`
- Property `ipv6public_cidr_block` is removed from `oci_core_subnet`

## 4.21.0 (April 07, 2021)

### Added
- Support for Container Image Signing
- Support for Scheduled Compute Instance Suspension
- Support for KMS Cross Region Replication
- Support for Casper - Enhancing PARs
- Support for ExaCC | Software Images
- Support for Cross-region asynchronous volume replication
- Support for Compute DVH E3 shape added
- Support for Container Engine Image Signing and Deploy Authorization
- Support for `routing_policy` added to `virtual_circuit` resource

### Notes
- The OCI Terraform provider no longer automatically retries operations after receiving an HTTP 404 error. If your Terraform configurations expect automatic retries in this scenario, you should update them accordingly.

## 4.20.0 (March 31, 2021)

### Added
- Support for VMware vSphere 7.x to Oracle Cloud VMware Solution added
- Support for Cost Analysis: Forecasting added
- Support for OCI Vulnerability Scanning Service
- Support for artifacts container image datasource

### Fixed
- Fixed `image_digest` field update behavior causing issues in `functions` resource

## 4.19.0 (March 24, 2021)

### Added
- Support for Maintenance Windows History in `database`
- Support save report in cost analysis
- Support for Capacity Reservations
- Support for Renaming Analytics Service to HeatWave
- Support for Marketplace-Community Catalog
- Support for Network Load Balancer

### Fixed
- Doc update for `image_digest` and `image` fields in `functions` resource

## 4.18.0 (March 17, 2021)

### Added
- Support for updating instance type in `oci_oce_oce_instance`
- Support for private native vcn clusters to `container_engine`
- Support for HTTP2 and Advance Rules Sets added to `load_balancer`
- Support for Data Science - Model Deployment

## 4.17.0 (March 10, 2021)

### Added
- Support for SMS notifications for ONS
- Support for publisher maps for service connector
- Support to attach and detach instances to `oci_core_instance_pool` 
- Support for GoldenGate service
- Support for unified agent configuration added to `oci_logging` service
- Support for Big Data Auto Scaling

## 4.16.0 (March 03, 2021)

### Added
- Support for File storage file system clones
- Support for Log Analytics Entities
- Support for Log Analytics Log Groups

## 4.15.0 (February 24, 2021)

### Added
- Support for New compute shape E4-Dense
- Support for Cloud Advisor Fix It actions for V1 recommendations
- Support for Cloud Advisor customization at resource/compartment level
- Support for `artifacts` service

## 4.14.0 (February 17, 2021)

### Added
- Support for customer self-service allow-listing for service ingress through the load balancer added to `integration` service
- Support for DNS api added to `database`

## 4.13.0 (February 10, 2021)

### Added
- Add list to existing API (Erratum) to OS Management Service
- Support for Database Performance and Management DB Admin
- Support for instance agent plugin configuration
- Support for DBaaS One-off Patching
- Support for `options` in `oci_database_database_upgrade`
- Support for Adjustable Time Periods added to `Budgets` service
- Support new error format

### Fixed
- Fixed Terraform init failure for resource discovery

## 4.12.0 (February 03, 2021)

### Added
- Support for Infrequent Access object storage tier added
- Support for NG-VPN Multiple Encryption Domain and Public Logging
- Support for ExaCC Customer Contacts Phase 2 added
- Support for OnPrem database

### Notes
- Update Resource discovery Partial Success Exit status from 2 to 64

## 4.11.0 (January 27, 2021)

### Added
- Support Asymmetric Keys in KMS
- Support for Blockchain API improvements
- EXaCC ADBD Data Guard + ACL Support
- Support for Cross-Region Copy for Volume Group Backups
- Support Private Endpoints Reverse Connection and Vanity URL for analytics instances

## 4.10.0 (January 20, 2021)

### Added
- Support for Log Analytics as a destination

### Fixed
- Pending lifecycle state polling elimination fixed

## 4.9.0 (January 13, 2021)

### Added
- Support update of cidr_blocks for core vcn resource`cidr_blocks` - The list of IPv4 CIDR blocks the VCN will use. 

## 4.8.0 (January 06, 2021)

### Fixed
- Fixed typo in load balancer shape. Issue [#1252](https://github.com/oracle/terraform-provider-oci/issues/1252)

## 4.7.0 (December 16, 2020)

### Added
- Update document for service `audit`
- Support for Flexible Load Balancer
- Support for KMS filter listKeys based on KeyShape added
- Support for ADBS Apex added
- Support for Platform Integration: KMS Integration-Exadata (Phase 1)
- Support for Management Dashboards Import

### Deprecated
- Data source `oci_database_autonomous_database_wallet` is being deprecated in favor of resource `oci_database_autonomous_database_wallet` 

### Fixed
- Fix `idcs_access_token` as `required` now. Note that this will break current import scenario, user need to add `idcs_access_token` to Terraform config.
[Github issue 1264](https://github.com/oracle/terraform-provider-oci/issues/1264)

## 4.6.0 (December 09, 2020)

### Added
- Support for `metadata` field added to `identity_provider` datasources in `identity` service
- Support for vanity hostnames in `oci_integration_integration_instance`
- Support for Exacc infrastructure patching operation
- Support for Flex components added in database

## 4.5.0 (December 02, 2020)

### Added
- Support for management agent availability histories and status
- Support for MySQL `db_system_snapshot` added
- Support for Blockchain Platforms API updates
- Support for MySQL Inbound Replication
- Data Safe support for On-Premise Oracle Databases
- Support for VM DB Upgrade

## 4.4.0 (November 18, 2020)

### Added
- Support for Autonomous DG on ExaCC
- Support for UX Enhancements to Backup,restore,clone
- Support for returning email verification and login time information for identity users
- Support for Flexible memory in `oci_containerengine_node_pool`

### Deprecated
- The `mysql_version` attribute in `oci_mysql_mysql_db_system` is now deprecated

## 4.3.0 (November 12, 2020)

### Added
- Support for ADBS free DB version details
- Support for MySQL Analytics added
- Support for Private DNS Names added
- Support for feature of expanding and shrinking of Subnet and VCN
- Support for Network ACLs for ExaCC ADB
- Support for `reserved_ips` in `oci_load_balancer`
- Support for `Resource Discovery` added for `management_agent` service
- Support for ExaCS - DB Software Images
- Support for `TDE Wallet Password management` added for `database` service
- Support `Resource Discovery` for `apigateway certificate` resource added

### Fixed
- Fix ExaCS cloud VM cluster as source of `oci_database_db_home` resource creation. ExaCS cloud VM clusters can be specified
as source using `vm_cluster_id` and `SOURCE=VM_CLUSTER_NEW`.
[Github issue 1218](https://github.com/oracle/terraform-provider-oci/issues/1218)

## 4.2.0 (November 04, 2020)

### Added
- Support for `syslog_url` in `oci_functions_application` resource
- Support for OCI Optimizer service
- Support for metering subscription sharing
- Support for Free Tier in NoSQL Database Cloud Service
- Support for lifecycle policy for object versions
- Support for `memory_in_gbs` in `oci_core_instance_configuration`

## 4.1.0 (October 28, 2020)

### Added
- Support for reading OBO token from local file
- Support for Oracle Key Vault with ExaCC

### Fixed
- Fix an issue where identity user resource panics if an invalid API key configuration is given
- Allow `~` home directories to be specified in private_key_path of provider oci blocks 

## 4.0.0 (October 21, 2020)

### Added
- HCX Support for Oracle Cloud VMware Solution
- Support for Operations insights added to `autonomous_database` resource
- Support for SCH doc link update

### Fixed
- Updated id for data sources to deterministic value compatible with v0.13

### Deprecated
- `oci_dns_record` resource and datasource is deprecated in favor of  `oci_dns_rrset` resource and datasource

### Notes
- Upgrade to Terraform Plugin SDK v1.15.0
- Resource discovery now requires Terraform CLI. For more details on how to provide the CLI, refer to [resource discovery prerequisites](https://registry.terraform.io/providers/oracle/oci/latest/docs/guides/resource_discovery#prerequisites) 

## 3.97.0 (October 14, 2020)

### Added
- Support for Setting up standby in an existing DB home
- Support for logging saved search added
- OpenAPI Support in API Gateway
- Support for Autonomous Database with Dedicated Infrastructure - Autonomous Data Guard
- Support for `Resource Discovery` added for `Logging` service

## 3.96.0 (October 07, 2020)

### Added
- Support for ExaCS: X8M RoCE
- Support for Instance Metadata Service Security Header added
- Support added for KMS Integration in Dedicated Autonomous Database
- Updated `core_instance_configuration` resource to support instance options
- Support for NRI Japan Changes for Consumer Marketplace

## 3.95.0 (September 30, 2020)
- Support for query parameters added to `object_storage` `object` resource
- Support for custom certificates added to `apigateway` `certificate` resource
- Support added for update Instance Console Connections
- Support added for `oci_core_public_ip_pool` resource and `byoip` data source

### Fixed
- Fix resizing of boot_volume in `oci_core_instance` resource for `source_type` bootVolume

## 3.94.0 (September 23, 2020)

### Added
- Support for ExaCC Customer Contacts
- Support for KMS Software Keys added
- Open mode and Permission level added to autonomous database resource
- Support for Flexible Infrastructure - Flexible Memory
- Support for resizing of boot_volume in `oci_core_instance` resource

### Fixed
- Fix logging to provide better feedback to the user to contact service when there are 401 and 500 status codes as response

## 3.93.0 (September 16, 2020)

### Added
- Support for load balancer shape update added
- Support for DBaaS Custom DB Image
- Support for consumption_model in `oci_integration_integration_instance` resource
- Support for CloudGuard

### Notes
- Examples updated to Terraform v0.12 syntax

## 3.92.0 (September 09, 2020)

### Added
- Support for patching in ADB-D: datasource `oci_database_autonomous_container_patches` for autonomous container databases
- Support for patching in ADB-D: Retrieving patch info from patchId
- Support for Policy based Request/Response transformation
- Support for Management agent service
- Support for Public logging service
- Support for logging in API Gateway Service
- Support for Service Connector Hub
- Support resource discovery for `Compute Image Capability Schema `
- Support to configure automatic retries to `core_instance` resource 

### Deprecated
- The `delete_object_in_destination_bucket` attribute in `oci_objectstorage_replication_policy` is now deprecated

## 3.91.0 (September 02, 2020)

### Added
- Support for Network Source Restrictions
- OKE Support for the AMD ROME Adoption
- Support for VM DB System Cloning
- Support for DBAAS ADB Serverless Refreshable Clone
- Support for LBaaS Cipher Suite Configuration

### Fixed
- Fix imports when oci_database_db_system is missing a primary db_home. Previous behavior resulted in unusable state file after 
importing such db_systems. New behavior will put an empty placeholder in the state file to allow comparison with configs.

## 3.90.1 (August 26, 2020)

### Fixed
- Fix nil panic error in oci_database_backups data source, which results in discovery errors

## 3.90.0 (August 19, 2020)

### Added
- Support to export the allowed values for `services` argument for Resource Discovery in json format
- Support for DataGuard -Gen 2 Exadata Cloud at Customer (ExaCC)-V2
- Support for customer choice to not recover VM on hypervisor reboot
- Support for OKE Node Pool Boot Volume Sizing
- Support for data flow private endpoints added
- Support for change node shape for Big Data Service

### Fixed
- Fix lifecyclestate logging to provide better feedback to the user with the OCID of the resource

### Discontinued
- Discontinuing deprecated Autonomous Data Warehouse resources / datasources `oci_database_autonomous_data_warehouse`, `oci_database_autonomous_data_warehouse_backup`

## 3.89.0 (August 12, 2020)

### Added
- Object Lifecycle Management support for Multipart Uploads Cleanup
- Support for Autonomous JSON database added
- Support resource discovery for Blockchain resources
- Support Data Catalog 1.0.3 Release
- Support for change network access in Autonomous Database private endpoint 

### Fixed
- Fix cross-region copy work request lookup for `oci_objectstorage_object`

## 3.88.0 (August 05, 2020)

### Added
- Support for version fields to `cluster_details` in `bds_instance`
- Support for `waas_protection_rule` resource

### Fixed
- Fix `lifecycle_details` in datasource `blockchain_platforms`

## 3.87.0 (July 29, 2020)
### Added
- Support for Automatic performance/cost tuning - Phase 1: Detach/attach optimization
- Support for ADB-D | Patching - Patch Now
- Support for making `launch_options` and `fault_domain` updatable in `oci_core_instance`
- Support for resource `oci_core_compute_image_capability_schema` and datasources `oci_core_compute_global_image_capability_schema` and `oci_core_compute_global_image_capability_schemas_version`

## 3.86.0 (July 22, 2020)

### Added
- Support for BYOL in `oci_oce_oce_instance`

## 3.85.0 (July 15, 2020)

### Added
- Support for DBaaS -  ADB - Serverless Extreme Availibility
- Support for Switchover action in autonomous database added
- Support for datasource of `core` with optional `vcn_id`
- Support for Oracle Blockchain Platform service
- Support for resource discovery of vlan resource

## 3.84.0 (July 08, 2020)

### Added
- Support `name` field to Identity Provider Group Summary response
- Support for ADB-S: Private Endpoint
- Support for `register` and `reregister` to `datasafe` in `Autonomous database - Dedicated` resources
- Support for `network_endpoint_details` in `oci_analytics_analytics_instance` resource

## 3.83.1 (July 03, 2020)

### Fixed
- Reverted the default value to `true` for `assign_public_ip` in `oci_core_instance` resource

## 3.83.0 (July 01, 2020)

### Added
- Support for Metering Computation service
- Support for Oracle Cloud VmWare Provisioning service
- Support for Virtual LAN in core service
- Support for HTTP Header in load balancer rule set
- Support for new optional parameters in `oci_core_instance_configuration`
- Support for DBaaS One-off patching
- Support resource discovery and import for `ons_subscriptions` resource
- Support resource discovery for `oci_objectstorage_replication_policy` resource
- Support for specifying the retry timeout duration for API errors in resource discovery using argument `retry_timeout` in the export command. The default retry duration is 15s.
- Support for `MySQL` resource discovery

## 3.82.0 (June 24, 2020)

### Added
- Support for MySQL service added
- Support harvesting sources with Private IPs for resource `datacatalog`
- Support `dataflow_archive_uri` for service `dataflow`
- Support for Data Integration Service
- Support for Tags in Shared DB Home resource
- Support `oci_database_autonomous_vm_cluster` for service `database`
- Support for `mount_type_details`, `mount_type`, `nfs_server` and `nfs_server_export` attributes in `oci_database_backup_destination` resource
- Support resource discovery for `ons` resources
- Support resource discovery for `analytics` resources
- Support resource discovery for `dns` resources
- Support datasource for `oci_dns_rrset`
- Support resource discovery for `oci_dataintegration_workspace` resources

### Fixed
- Fix issue where discovering object storage buckets without lifecycle policies, results in an error

### Notes
- `mount_type_details` attribute needs to be set when `type` attribute is set to `NFS` in `oci_database_backup_destination` resource

## 3.81.0 (June 17, 2020)

### Added
- Support Token base security authentication
- Support for Scheduled Autoscaling
- Support for `dbVersion` field in Autonomous databases Container database resources
- Support for Archive Log Backup and Point in time restore
- Support resource discovery for `datacatalog` resources
- Support resource discovery for `dataSafe` resources
- Support resource discovery for `integration` resources
- Support resource discovery for `marketplace` resources
- Added resource discovery support for `oce` resources
- Support resource discovery for `oda` resources
- Support resource discovery for `datascience` resources
- Support resource discovery for `oci_objectstorage_object`, `oci_objectstorage_object_lifecycle_policy`, `oci_objectstorage_preauthrequest` resources
- Support restore from file for `kms` resources

### Fixed
- Fixed plan failure in case of missing required attributes in resource discovery. Placeholder values will be added for missing required attributes and the attributes will be added to `lifecycle ignore_changes`
 
## 3.80.0 (June 10, 2020)

### Added
- Support resource discovery for `waas` resources
- Support resource discovery for `database` resources: exadata infrastructures, vm clusters, backup destinations, databases, database backups
- Support resource discovery for `dns` resources
- Support addition of File Server capability to `oci_integration_integration_instance`
- Support for MultiVM-Gen 2 Exadata Cloud at Customer
- Support for `dbVersion` field added to Autonomous Database back resource
- Support for patch and patch history in `database_vm_cluster`
- Support resource discovery for `monitoring` resources
- Support resource discovery for `identity` resources
- Support resource discovery for `dataflow` resources
- Added `oci_dns_rrset` resource to support DNS RRSet

### Fixed
- updated `static_routes` attribute to be empty in `oci_core_ipsec` resource

## 3.79.0 (June 03, 2020)

### Added
- Support resource discovery for `budget` resources
- Support resource discovery for `file storage` resources
- Support resource discovery for `core` resources
- Support resource discovery for `nosql` resources
- Support resource discovery for `osmanagement` resources
- Support Expansion: US customers can launch in all regions
- Support for Enhance Marketplace Get Package API

### Fixed
- Fixed the state for NSG rule tcp options, tcp options were not getting written to state
- case insensitivity for domain in `oci_dns_record` and `oci_dns_steering_policy_attachment`
- Fixed the documentation in resource `oci_bds_bds_instance`

## 3.78.0 (May 27, 2020)

### Added
- Support resource discovery for `streaming` resources
- Support resource discovery for `healthChecks` resources
- Support resource discovery for `events` resources

### Fixed
- Fixed DNS outage causing problems for DNS records
- Fixed string values to escape TF characters in resource discovery
- Fixed backwards-compatibility issue in multi-provider (i.e. multi-region) scenario with Terraform v0.11 

## 3.76.0 (May 19, 2020)

### Added
- Support resource discovery for autoScaling resources
- Support for exposing `private_endpoint` in `oci_database_autonomous_database`
- Support for JWT Validation in API Gateway Service
- Support for `os_family` attribute in `oci_osmanagement_managed_instance_group` resource
- Support for `os_family` and `is_reboot_required` attributes in `oci_osmanagement_managed_instance` datasource
- Support for oci core image datasource
- Support resource discovery for `containerengine` service

### Fixed
- Fixed the delegation support in resource `oci_file_storage_mount_target`

## 3.75.0 (May 13, 2020)

### Added
- Support resource discovery for limits resources
- Support Terraform v0.12 syntax for resource discovery. Default is now v0.12 for generated configurations. 
- Support resource discovery for functions resources

### Fixed
- Add missing attributes for `oci_file_storage_mount_target` import [Github issue #1037](https://github.com/oracle/terraform-provider-oci/issues/1037)
- Fixed the diff for `whitelisted_ips` arguments order in `oci_database_autonomous_database` resource [Issue #1050](https://github.com/oracle/terraform-provider-oci/issues/1050)
- Fixed the `placement_configs` order mismatch in `oci_containerengine_node_pool` [GitHub issue #1045](https://github.com/oracle/terraform-provider-oci/issues/1045)
- Fixed Instance Metadata examples to use the Instance Metadata Service version 2

## 3.74.0 (May 06, 2020)

### Added
- Support for update `license_model` in `oci_database_db_system`
- Support for ADB-S Version Upgrade 19c (manual)
- Support restore feature for key and vault

### Fixed
- Fix `streaming_stream_pool_resource` send empty key

## 3.73.0 (April 29, 2020)

### Added
- Support for Start/Stop `oci_integration_integration_instance`
- Support compartmentId query for service marketplace
- Support for Oracle Data Safe Service

## 3.72.0 (April 22, 2020)

### Added
- Support for resource discovery in Big Data service
- Support for Scheduled Cross-Region Backups in `oci_core_volume_backup_policy`
- Support Closing InstanceConfigurationLaunchInstanceDetails parity gaps with LaunchInstanceDetails 
- Support Flexible Infrastructure - Flexible VM Instance
- Support for object versioning in Object Storage 
- Support for `is_free_tier_enabled` attribute in `oci_database_autonomous_db_versions` data source
- Support for `maintenance_window` in `oci_database_db_system` resource for ExaCS infrastructure

### Fixed
- Update `cpu_core_count` with the other attributes in `oci_database_db_system` resource [Github issue #1026](https://github.com/oracle/terraform-provider-oci/issues/1026)

### Notes
`oci_streaming_stream_archiver` data source and resource were not supported by the service and removed from the provider since v3.72.0

## 3.71.0 (April 16, 2020)

### Added
- Support for private customer onboarding and delayed upgrade in `oci_oce_oce_instance`
- Support private stream pools and custom KMS key integration in streaming service

## 3.70.0 (April 08, 2020)

### Added
- Support for non-default profiles for credentials
- Support for limits and usage data source in KMS
- Support for Allowing resources to be moved between compartments in dataflow application
- Support for `InstancePrincipal` and `InstancePrincipalWithCerts` auth mode in Resource discovery

## 3.69.0 (April 01, 2020)

### Added
- Support for pod security policy in kubernetes
- Support for Oracle Big Data Service
- Support for application definition parameters update in dataflow application
- Support for Cross Region Replication
- Support for Secrets Management Service's `oci_vault_secret` and `oci_vault_secret_version` datasources
- Support for Retention Rules that control object immutability

## 3.68.0 (March 25, 2020)

### Added
- Support for creating DB from backup in DBAAS
- Support for OCI WAF version 1.2
- Support for WAF URL in `oci_oce_oce_instance` for disaster recovery

## 3.67.0 (March 19, 2020)

### Added
- Support for Handling the VM (hypervisor) reboots info shared with the customer
- Support for VM 20c Preview in DBAAS
- Support for console connection for db nodes in BM and VM db systems

## 3.66.0 (March 11, 2020)

### Added
- Support for budget alerts service integration with events service

## 3.65.0 (March 04, 2020)

### Added
- Support for updating `shape` attribute in `oci_database_db_system` resource
- Support for CPE builder on IPSec console
- Support for exposing `private_ip` and `fault_domain` for OKE cluster node 

## 3.64.0 (February 26, 2020)

### Added
- Support Functions integration for ONS service
- Support IP-based policy for Identity Service
- Support Extensions to Tenancy, User, Group entities in IAM
- Support private access in `oci_database_autonomous_database` resource

## 3.63.0 (February 19, 2020)

### Added
- Support update DNS name for Events
- Support for Oracle NoSQL Database Cloud
- Support for exporting `pay_go_strategy` and `package_type` attributes in `oci_marketplace_listing_package`, `oci_marketplace_listing_packages` datasources
- Support for `storage_management` attribute in `oci_database_db_versions` datasource
- Support for `instance_usage_type` attribute in `oci_oce_oce_instance` resource

## 3.62.0 (February 12, 2020)

### Added
- Support for Proxy Protocol for `oci_load_balancer_listener`
- Support for specifying db version while creating a database for ADB Serverless

## 3.61.0 (February 05, 2020)

### Added
- Support for Data Science service
- Support for Data Catalog Cloud Service
- Support for Data Flow Service

### Fixed
- Address issue where budget resource `time_spend_computed` attribute results in error [Github issue #966](https://github.com/oracle/terraform-provider-oci/issues/966)

## 3.60.0 (January 29, 2020)

### Added
- Support `shape` property as customer input for `oci_database_data_guard_association`.

## 3.59.0 (January 22, 2020)

### Added
- Support for creating `oci_database_autonomous_database` resource by cloning from a backup of an existing Autonomous Database.
- Support for a new field `redundancy_status` in resource `core_drg_resource`.

## 3.58.0 (January 15, 2020)

### Added
- Support for `description` field in networking routing rules in `oci_core_route_table` and `oci_core_security_list`
- Support for Stop/Start Digital Assistant Instance
- Support for `oci_database_database` resource for exadata infrastructure

## 3.57.0 (January 09, 2020)

### Added
- Support for change in `corporate_proxy` parameter in `oci_database_exadata_infrastructure`
- Support for `maintenance_window_details` attribute in `database_autonomous_container_database` resource and datasource

### Fixed
- Support of the deprecated `node_image_id`, `node_image_name` attributes in `oci_containerengine_node_pool` resource for Terraform v0.11

## 3.56.0 (December 18, 2019)

### Added
- Support VM Instance resizing with reboot in `oci_core_instance` resource
- Support for improved custom image support in  `oci_containerengine_node_pool` resource
- Support for Kafka compatibility in Oracle Streaming Service
- Support for Cross-region boot volume backups
- Support for `is_management_disabled` attribute in `oci_core_instance` and `oci_core_image` resources and datasources
- Support for `dns_tsig_key` resource and datasources
- Support for Economy vaults in Key management service
- Support for API Gateway Service
- Support for Marketplace
- Support for OS management service
- Support for delete OCE instance without IDCS token 

### Notes
Starting with this version, the terraform-provider-oci supports VM Instance resizing with reboot. Resizing can only happen within the shapes of same family. The shapes much be compatible with the image and the instance should not be associated to any `dedicated_vm_host_id`.

## 3.55.0 (December 11, 2019)

### Added
- Support Etag in `oci_objectstorage_objects` resource
- Support for Network Security Groups in `oci_file_storage_mount_target` resource
- Support for multi-attach for block storage
- Support for cache control and control-disposition headers in `oci_objectstorage_object`
- Support for OCID in Bucket Resource

## 3.54.0 (November 27, 2019)

### Added
- Support for Autonomous Database maintenance window
- Support for `oci_database_autonomous_exadata_infrastructure_ocpu` datasource to get details of the OCPUs for the specified Autonomous Exadata Infrastructure instance

### Fixed
- Fixes an issue in resource discovery when duplicates of the same service are specified to the `-services` argument
- Support and validation for the `ike_version`, `routing` attributes in `oci_core_ipsec_connection_tunnel_management` resource

## 3.53.0 (November 20, 2019)

### Added
- Support for creating `oci_database_autonomous_database` resource with the specified `whitelisted_ips`
- Support for `customer_asn` attribute in `core_virtual_circuit` resource
- Support for fault domains in `core_instance_pool` resource 
- Support for URL Redirect Feature in `oci_load_balancer_rule_set` resource

### Deprecated
- Virtual Circuit resource: The `customer_bgp_asn` attribute is now deprecated. Please use the `customer_asn` instead.

## 3.52.0 (November 13, 2019)

### Added
- Support for specifying compartment ID for container engine options APIs
- Support for console access to APEX and SQL Dev in autonomous databases
- Support for Volume Performance Units in `oci_core_boot_volume` and `oci_core_volume` resources
- Support for data safe integration in `oci_database_autonomous_database` resource

### Fixed
- Fixed `time_deletion_of_free_autonomous_database` and `time_reclamation_of_free_autonomous_database`attributes in `oci_database_autonomous_database` resource
- Fix `ssh_public_keys` for DB systems and vm clusters, so that they are TypeSet. Otherwise, the service may return SSH keys out of order, which could result in plan diffs.
- Extend the default operation timeout for DB backups to 1 hour, as current default of 15 minutes could possibly lead to early timeout.

## 3.51.0 (November 06, 2019)

### Added
- Support for updating `assign_public_ip` attribute in `oci_core_instance` resource
- Support for Oracle Analytics cloud
- Support for Oracle Integration cloud
- Support for IKE version selections for IPSec connection in VPN
- Support for `operating_system` and `operating_system_version` attributes in `oci_core_image` resource's `image_source_details`
- Resource Manager data sources  

### Fixed
- Fixed `auto_backup_window` attribute in `database_db_system` and `database_db_home` resources

## 3.50.0 (October 30, 2019)

### Added
- Support for Wallet Management.
- Support for Add/Remove Compatible Shape from Custom Images
- Support for HTTP Redirects
- Support for OCI Resource Discovery to generate configurations and state files from existing compartments

### Fixed
- `extended_metadata` fields should be imported as part of instances and instance configurations

### Notes
Starting with this version, the terraform-provider-oci supports resource discovery.

## 3.49.0 (October 23, 2019)

### Added
- Support for Oracle Content and Experience

## 3.48.0 (October 16, 2019)

### Added
- Support for Oracle Digital Assistant

### Deprecated
- Instances: The `hostname_label` and `subnet_id` attributes are now deprecated. Please use the `hostname_label` and `subnet_id` attributes under `create_vnic_details`.

### Fixed
- Update for whitelisted ips in `oci_autonomous_database`

## 3.47.0 (October 09, 2019)

### Added
- Support for Audit v2 enhancements. Note: `oci_audit_events` data source schema is updated
- Support for specifying network_type in `launch_options` for the `core_instance` resource
- Support for `home_region` and `time_created` attributes in health_checks resources and datasources
- Support for custom scheduled backup policies in Block Storage 
- Support for importing `oci_load_balancer_certificate` resource

### Notes
Starting with this version, newly created load balancer certificates will have an `id` in the form of `loadBalancers/{loadBalancerId}/certificates/{certificateName}`.
Load balancer certificates created with previous versions and upgrading to this version will continue to store `id` in the form of `{certificateName}`.

## 3.46.0 (October 02, 2019)

### Added
- Support DBaaS VM DB Fast Provisioning
- Support for required default tags
- Support for moving `oci_core_drg` resources across compartments
- Support for enumerated tag values

### Fixed

- Fix compositeId parsing for pre-authenticated requests in object storage [Issue #867](https://github.com/oracle/terraform-provider-oci/issues/867)
- Fixed ssl_configuration is optional only in `oci_load_balancer_backend_set` resource

## 3.45.0 (September 25, 2019)

### Added

- Support for Event Notifications on `oci_objectstorage_bucket`

## 3.44.0 (September 18, 2019)

### Added

- Support for `oci_database_exadata_infrastructure`, `oci_database_vm_cluster_network`, `oci_database_vm_cluster` resources for Exadata Cloud at Customer
- Support for backups in Exadata Cloud at Customer
- Support for free tier resources and system tags in the Load Balancing service
- Support for free tier resources and system tags in the Compute service
- Support for free tier resources and system tags in the Block Storage service
- Support for free tier and system tags on autonomous databases in the Database service

## 3.43.0 (September 11, 2019)

### Added
- Support for Granular security lists in Autonomous Database - Dedicated
- Support for regional subnet integration for Oracle Kubernetes Container engine
- Support Kubernetes secret encryption for clusters using `kms_key_id`
- Support for allowing user selected Autobackup start time window using `auto_backup_window` 
- Support for system tags in core instances, block storage, load balancer and autonomous transaction processing

## 3.41.0 (September 04, 2019)

### Added
- Support for Cluster Network in the Compute service

## 3.40.0 (August 28, 2019)

### Added
- Add `resource_group` optional field for metrics
- Support for dedicated virtual machine hosts

## 3.39.0 (August 21, 2019)

### Added
- Support for creating and updating `oci_file_storage_file_system` resource with KMS key
- Support for Stream Archiving
- Support for moving `oci_core_dhcp_options`,`oci_core_internet_gateway`,`oci_core_local_peering_gateway`,`oci_core_network_security_group`, `oci_core_public_ip` resources across compartments
- Support for evaluating quotas and limits
- Support for Web Application Firewall 1.1 features

### Fixed
- Fixed initialization of nsg_ids in `oci_database_db_system`, `oci_database_data_guard_association` and `oci_load_balancer_load_balancer`

## 3.38.0 (August 14, 2019)

### Added
- Documentation update for `oci_waas_waas_policy` and `oci_waas_certificate` with the latest WAF API change

### Fixed
- Fixed the invalid parameter issue on provisioning `oci_core_network_security_group_security_rule` with `icmp_options` without optional attribute `code`

## 3.37.0 (August 07, 2019)

### Added
- Support for ipv6 in `oci_core_vcn`, `oci_core_subnet` and `oci_load_balancer` resources.
- Support for ipv6 in `oci_core_virtual_circuit` resources.

### Fixed
- Fixed the diff for `options` arguments order in `oci_core_dhcp_options` resource [Issue #829](https://github.com/oracle/terraform-provider-oci/issues/829)
- Fixed typo in docs for `source_type` in `oci_core_network_security_group_security_rule` and docs updated
- Fixed `listing_id` reference in docs for App Catalog
- Removing `compartment_id` from `oci_core_volume_attachment` as the service does not accept that parameter. The compartment_id of the volume is the one used by the service.
- Fixed the nil pointer error for `oci_core_ipsec` on compartment update
 
## 3.36.0 (July 31, 2019)

### Added
- Support for moving `oci_core_cpe`, `oci_core_cross_connect_group`, `oci_core_cross_connect`, `oci_core_ipsec`, `oci_core_remote_peering_connection` and `oci_core_virtual_circuit` resources across compartments
- Support for moving `oci_streaming_stream` resources across compartments
- Support for `defined_tags` and `freeform_tags` attributes in `oci_core_cross_connect_group`, `oci_core_cross_connect`, `oci_core_remote_peering_connection` and `oci_core_virtual_circuit` resources
- Support for moving `oci_waas_waas_policy` and `oci_waas_certificate` resources across compartments
- Support for specifying rules for Events service via `oci_events_rule` resource

## 3.35.0 (July 24, 2019)

### Added
- Support for creating `instance_configuration` resource from the specified instance
- Support for Budget Alerts for Cost Tracking Tags
- Support for moving `oci_monitoring_alarm` across compartments
- Support for moving `health_checks_http_monitor` and `health_checks_ping_monitor` resources across compartments
- Support for moving `database_autonomous_database` and `database_db_system` resources across compartments
- Support for moving `database_autonomous_container_database` and `database_autonomous_exadata_infrastructure` resources across compartments
- Support for scheduling KMS vault deletion by specified time

### Fixed
- Fixed `oci_load_balancer_backend_set` by explicitly making `session_persistence_configuration` and `lb_cookie_session_persistence_configuration` mutually exclusive [Issue #825](https://github.com/oracle/terraform-provider-oci/issues/825)
- Fixed use case of `oci_load_balancer_backend_set` with `lb_cookie_session_persistence_configuration` update operation without setting optional parameters `max_age_in_seconds` and `domain`
- Fixed `oci_identity_user_capabilities_management` to correctly set `can_use_auth_tokens` field

## 3.34.0 (July 17, 2019)

### Added
- Support for Functions as a service
- Support for adding resource limits to compartments
- Support for KMS encryption key for Cross-region backup copy in Block Storage.
- Support for exposing KmsKeyId on backups in Block Storage.
- Support for Permitted Methods feature in LBaaS
- Support for VCN access control lists via `load_balancer_rule_set`
- Support for LBaaS Cookie Insertion (Sticky Cookie) 
- Support for VCN Transit Routing to Oracle Services via Service Gateways
- Support for moving `ons_notification_topic`, `ons_subscription` resources across compartments
- Support for moving `oci_load_balancer` resources across compartments
- Support for moving `oci_kms_key` and `oci_kms_vault` resources across compartments
- Support for moving `core_instance` resources across compartments
- Support for moving `identity_compartment` resource tree across compartments
- Support for moving `dns_zone` and `dns_steering_policy` resources across compartments

### Fixed
- Removing deprecated fields that have no current valid use
    - We are removing page and limit in list operations that are obsolete in terraform because of our pagination logic
    - We are also removing deprecated "time_modified" fields that are not being populated from the following resources:
        - core_internet_gateway
        - core_route_table
        - identity_compartment
        - identity_group
        - identity_policy
        - identity_user
- Removing deprecated field `time_state_modifed` from data source `oci_core_ip_sec_connection_device_status`.  `time_state_modified` should be used instead
- Removing deprecated fields `content-length` and `content-type` from data source `oci_objectstorage_object_head`. `content_length` and `content_type` should be used instead
- Removing `compartment_id` from resource `oci_core_drg_attachment` as an Optional field as the service does not accept it. The compartment of the VCN is the one used by the service. Keeping it as a computed field. 
- Removing deprecated field `db_data_size_in_mbs` from resource `oci_database_backup`. `database_size_in_gbs` should be used instead
- Fixed `extended_metadata` field in `oci_core_instance` to correctly handle JSON [Issue #817](https://github.com/oracle/terraform-provider-oci/issues/817)
- Consistently use the new `oci_core_vcn` rather than the legacy `oci_core_virtual_network` resource for VCN in examples

## 3.33.0 (July 10, 2019)

### Added
- Support autonomous transaction processing preview mode
- Support load balancer attachment data source for instance pools
- Support moving `core_route_table`, `core_security_list`, `core_subnet`, `core_vcn` resources across compartments
- Support for Granular Security Lists using Network Security Group
- Support for Granular Security Lists in Load Balancer
- Support for Network Security Groups in databases
- Support in autonomous database and object data sources for encoding downloaded binary content as base64. This works around behavior in Terraform v0.12 that could cause binary content to be corrupted if written directly to state.

### Fixed
- Address panics caused by invalid type assertions in object map conversion. This could potentially affect attributes
that are maps of string values.

## 3.32.0 (July 03, 2019)

### Added
- Support for moving Images across compartments
- Support for moving Instance Pools and Instance Configurations across compartments
- Support for compartment move of auto-scaling configuration resource

### Fixed
- We were throwing an error for some resources if the resource no longer existed during refresh. This is fixed now. 
- Change to prevent "has conflicting state of UPDATING" error in multiple dbHomes case

## 3.31.0 (June 26, 2019)

### Added
- Support for moving `email sender` resource between compartments. 
- Support for moving NAT Gateway resource across Compartments.

### Fixed
- Fix for `defined_tags` property deletion bug

## Notes
- This release upgrades the Terraform plugin SDK to v0.12.3-0.20190619193004-2ab2796c932c, which fixes 
how null/empty values are stored in state during import and fixes unnecessary diffs caused by omission of
Optional/Computed fields.

## 3.30.0 (June 19, 2019)

### Added
- Support for scheduling KMS key deletion
- Support for moving Volumes, Volume groups, Boot Volumes and corresponding Backups across compartments
- Support for moving Service Gateway resource across Compartments

### Fixed
- Instance `create_vnic_details` will be fetched for all applicable instance lifecycle states.

## 3.29.0 (June 12, 2019)

### Added
- Support for autonomous transaction database-dedicated, autonomous exadata infrastructures, autonomous container databases and maintenance runs.
- Support for `boot_volume_size_in_gbs` argument in the `oci_instance_configuration` resource 

## 3.28.2 (June 07, 2019)

### Added
- `oci_core_ipsec_connection_tunnel_management` resource to manage IPSec tunnel connection
### Fixed
- `oci_core_ipsec` backward compatibility issue by removing `tunnel_configuration` property, which is reported by https://github.com/oracle/terraform-provider-oci/issues/779

## 3.28.1 (June 05, 2019)

## Notes

- This is a Terraform 0.12 compatible release of this provider.

## 3.28.0 (June 05, 2019)

### Added
- Support for ATP-S autoscaling
- Support for specifying Fault Domains in `launch_details` for `oci_core_instance_configuration` resource
- Support for defined tags and tag namespace deletion

## 3.27.0 (May 29, 2019)

### Added
- Support for moving File Systems and Mount Targets across compartments
- Support for filtering File Storage resources by tags
- Support for getting UI password information

### Notes
- This is the first provider version that supports Terraform v0.12.

## 3.26.0 (May 22, 2019)

### Added
- Support for setting `compartment_id` argument in `object_storage_namespace` data source
- Support BGP dynamic routing and allow customer to input PSK for IPSec tunnels
- ListInstanceConfig/Pools and ListAutoScalingConfiguration return tags

### Fixed
- Fix for dbSystem `db_version` causing unnecessary diffs on subsequent applies
- Fix for database `db_backup_config` causing unnecessary diffs on subsequent applies.

## 3.25.0 (May 15, 2019)

### Added
- Support for recovery window in backup config for Database DbSystem and DbHome resources
- Support for KMS throttling and audit logs

## 3.24.1 (May 07, 2019)

### Fixed
- Fix unhandled error when Security Lists are altered outside Terraform
- Updated `availability_domain` property to be case insensitive

## 3.24.0 (April 24, 2019)

### Added
- Support data source for cost tracking tags
- Singular data sources will reuse resource schema

## 3.23.0 (April 17, 2019)

### Added
- Support for updating `license_model` for `oci_autonomous_database` resource
- Support for updating `static_routes` and new `cpe_local_identifier` in `oci_core_ipsec` resource for improved VPN service usability
- Support for updating `whitelisted_ips` in `autonomous_database`. Note: Cannot be used during creation.
- Support tagging for Dynamic Groups in Identity

## 3.22.0 (April 10, 2019)

### Added
- Support for `compartment_id` filter in `email_senders` and `email_suppressions` data sources
- Support for import in dbHomes and dbSystems

### Fixed
- Backward compatibility for compositeId in Object Storage - Objects and PARs

## 3.21.0 (April 03, 2019)

### Added
- Support for additional dbHomes/databases in a BM Db System
- Support for tags in databases
- Support for updates to database auto_backup_enabled
- Support for provider service keys in Fast Connect Provider Services
- Singular data sources for User, Group, File Storage Snapshot, Private IP and Virtual Cloud Network (VCN).
- Support for authentication policy introduced in v3.18.0 is now generally available.

### Fixed
- Virtual Circuit update failures by handling default values
- Importing `assign_public_ip` for Core vnic attachment

## 3.20.0 (March 27, 2019)

### Added
- Support for importing Buckets and Pre-authenticated requests in Object Storage
- Support glob inclusion and exclusion patterns for object names allowed in Object Storage Lifecycle
- Support for sorting for resources returned in `oci_core_images` data source
- Support for Web Application Acceleration and Security service

### Fixed
- Import functionality for Objects in Object Storage
- Import functionality for Identity Policy

## 3.19.0 (March 20, 2019)

### Added
- Support for cloning of Autonomous Databases
- Support for node metadata in container engine node pool
- Support for Data Guard Associations for databases

## 3.18.0 (March 13, 2019)

### Added
- Add Budget and Alert Rules resources
- Support starting and stopping instances
- Support to create Containerengine Node Pool with Image Id
- Support for customer specified timezone in Database Systems
- Support for creating Autonomous Data Warehouses through Autonomous Database resource `oci_database_autonomous_database` using the field `db_workload`
- Support for Defined Tag defaults through the `oci_identity_tag_default` resource
- Support for updating the compartment on a Tag Namespace
- Support for exadata io resource management config for DB system
- Support `email` attribute for `oci_identity_user` resource
- Support for authentication policy

### Fixed
- Marked oci_identity_ui_password resource as not importable

### Deprecated
- Deprecated Autonomous Data Warehouse resources `oci_database_autonomous_data_warehouse`, the API is now unified with Autonomous Database

## 3.17.0 (March 05, 2019)

### Added
- Add singular Availability Domain data source with related example updates
- Support for Monitoring service
- Adding ability to disable monitoring in instances
- Adding support for Metrics-based Dynamic Auto-scaling
- Support for listing and specifying Fault Domains in Database resources
- Support for Notification service

## 3.16.0 (February 26, 2019)

### Added
- Adding description property to rules in Steering Policies in DNS
- Enable regional Subnets by making Availability Domain optional when creating a Subnet
- Support for Streaming service
- Support for the tagging of applicable KMS resources

### Fixed
- DNS Record now requires domain and rtype as mandatory arguments. Managing DNS record resources now requires DNS_RECORD* level policy entitlements instead of DNS_ZONE*. [Permissions List](https://docs.cloud.oracle.com/iaas/Content/Identity/Reference/dnspolicyreference.htm)

## 3.15.0 (February 12, 2019)

### Added
- Adding support for the tagging of Email Delivery service approved senders
- Support for Health Check Service
- Adding database connection information to the `oci_database_database` and `oci_database_databases` data sources
- Adding support for Steering Policies in DNS

## 3.14.1 (February 05, 2019)

### Fixed
- Timeout should be updatable for the `oci_containerengine_cluster` and `oci_containerengine_node_pool` resources
- Virtual Circuit `public_prefixes` to be updatable and importable. [Issue #700](https://github.com/oracle/terraform-provider-oci/issues/700)

## 3.14.0 (January 29, 2019)

### Added
- Adding support for the database renaming during restore from incremental backup

## 3.13.0 (January 23, 2019)

### Added
- Added singular data source for Object Storage objects

### Fixed
- Fixed an issue where the default retry timeout is zero seconds if `retry_duration_seconds` isn't specified
- Modifying immutable `metadata` fields such as `ssh_authorized_keys` and `user_data` should result in new instances. [Issue #673](https://github.com/oracle/terraform-provider-oci/issues/673)
- Vendored Terraform helper/schema SDK to return matching data type for maps in case of empty state. [Issue #685](https://github.com/oracle/terraform-provider-oci/issues/685)

## 3.12.0 (January 15, 2019)

### Added
- Support for `retry_duration_seconds` option to configure length of retry in the face of HTTP 429 and 500 errors
- Support for custom header insertion, extension, and removal for Load Balancer listener resource
- Support for consistent volume names in the Block Volume attachments

### Fixed
- Retried SDK calls are now jittered to avoid herding of retry requests in high parallelism scenarios
- Fail the initialization of the provider if either of `user_ocid`, `fingerprint`, `private_key`, `private_key_path` or `private_key_password` are specified for `InstancePrincipal` or `InstancePrincipalWithCerts` auth mode.

### Note
- Examples and test updated to use VM.Standard2.1
- Windows example image updated to Windows-Server-2012-R2-Standard-Edition-VM-Gen2-2018.12.12-0

## 3.11.2 (January 10, 2019)

### Fixed
- Reverted previous fix for immutable `metadata` fields `ssh_authorized_keys` and `user_data` that results in new instances due to a crash when using interpolations in TypeMap with customdiff (Issue #685)

## 3.11.1 (January 08, 2019)

### Changed
- LoadBalancer BackendSets to have TypeSet for Backends to avoid out of order diffs

### Fixed
- Regression in handling of failed work-requests to pass the errors to the user and fail the apply
- Removing certificates from load balancer listeners can be done by omitting `ssl_configuration`
- Load balancer resources that are stuck in failed state during deletion can now be deleted after upgrading
- Modifying immutable `metadata` fields such as `ssh_authorized_keys` and `user_data` should result in new instances

## 3.11.0 (December 18, 2018)

### Added
- Support for tagging in `oci_dns_zone`
- New attribute `nameservers` is added to `oci_dns_zone`
- Support for in-transit encryption for paravirtualized boot and data attachment
- Identify latest database version with `oci_databse_db_versions` data source using `is_latest_for_major_version` property
- Support for importing tag. Note tag uses custom Id(import only) format (tagNamespaces/{tagNamespaceId}/tags/{tagName}) to support import.
- Support for provisioning user capabilities for native and federation shadow users
- Support `id` attribute for `oci_identity_availability_domains`
- Support `freeform_attributes` attribute for the `oci_identity_identity_provider`
- Support for `sparse_diskgroup` for Exadata dbsystem

## 3.10.0 (December 11, 2018)

### Added
- Support for attaching Route Table to Subnet. Issue [#270](https://github.com/oracle/terraform-provider-oci/issues/270)

## 3.9.0 (December 04, 2018)

### Added
- Support for the Instance Pools & Instance Configurations
- Support for the Block Volume cross-region backups
- Support for 'approximate_count' and 'approximate_size' for bucket resource

## 3.8.0 (November 28, 2018)

### Added
- Support VCN Transit

## 3.7.0 (November 14, 2018)

### Added
- New parameter `is_hydrated` in `oci_core_volume_groups` resource and data source
- Support for public IP prefixes (CIDRs) up to 31
- Support for tagging in `oci_file_storage_file_system`, `oci_file_storage_mount_target`, and `oci_file_storage_snapshot`

### Changed
- Make `route_table_id`, `dhcp_options_id` in `oci_core_subnet` updatable
- Make `security_list_ids` in `oci_core_subnet` optional and updatable

### Deprecated
- Volumes: The `backup_policy_id` attribute is now deprecated. Backup policy should be assigned through `volume_backup_policy_assignments` resource instead.
- BootVolumes: The `backup_policy_id` attribute is now deprecated. Backup policy should be assigned through `volume_backup_policy_assignments` resource instead.

## 3.6.0 (November 01, 2018)

### Added
- New parameters `db_name` and `state` in `oci_database_database` data source
- New parameters `display_name` and `state` in `oci_database_db_homes` data source
- New parameter `state` parameter in `oci_database_db_nodes` data source
- New parameters `availability_domain`, `display_name`, and `state` in `oci_database_db_systems` data source
- Support for Partner Image Catalog
- Support for Key Management Service
- Support for encrypting the contents of an Object Storage bucket using a Key Management Service key
- Support for specifying a Key Management Service key when launching a compute instance in the Compute service
- Support for specifying a Key Management Service key when backing up or restoring a block storage volume in the Block Volume service
- Support enabling cost tracking for tags using `is_cost_tracking` field
- Support returning maintenance reboot time for compute instances using `time_maintenance_reboot_due` field
- Support nesting and deleting compartments. Compartment delete requires opt in, see compartment documentation

### Fixed
- Data type for properties with type as TypeSet to TypeList in following datasources: `oci_core_route_tables`, `oci_core_security_lists`, `oci_core_volume`, and `oci_core_service_gateways` to allow referencing by indexes in Terraform configs.

## 3.5.0 (October 19, 2018)

### Added
- Support for [Cross Region Copy](https://docs.cloud.oracle.com/iaas/Content/Object/Tasks/copyingobjects.htm) of objects
- Support for object lifecycle policies on a bucket on object storage. See [Using Object Lifecycle Management](https://docs.cloud.oracle.com/iaas/Content/Object/Tasks/usinglifecyclepolicies.htm)
- Support for singular data source for a bucket
- Additional nested field in `oci_database_backups` data source and `oci_database_backup` resource, under the `backups` property called `database_size_in_gbs`
- Support for generating and downloading wallets for Autonomous Database and Autonomous Data Warehouse. See [Connecting to Autonomous Data Warehouse](https://docs.cloud.oracle.com/iaas/Content/Database/Tasks/adwconnecting.htm) for more details.

### Changed
- Nested field in `oci_database_backups` data source and `oci_database_backup` resource, under the `backups` property called `db_data_size_in_mbs` marked as deprecated

## 3.4.0 (October 11, 2018)

### Added
- Support for clone and resize of Boot Volume
- Support for specifying a backup policy at the time of creating a Boot Volume
- Support for offline resizing of Boot Volume
- Support for tagging of Boot Volume
- Support for NAT Gateways
- Support for singular data sources that can query individual Volumes, Subnets, and Instances
- Fields "assigned_entity_id" and "assigned_entity_type" to Public IPs to allow distinguishing Public IPs of the NAT Gateway.

### Fixed
- Importing of volumes with backup policies. Issue [#590](https://github.com/oracle/terraform-provider-oci/issues/590)
- Updating of Virtual Circuits fails with field bgpMd5AuthKey is not supported

## 3.3.0 (October 04, 2018)

### Added
- Support for new Image launch mode: paravirtualization

### Fixed
- Fix logic to prevent unexpected diffs related to numbers. Issue [#607](https://github.com/oracle/terraform-provider-oci/issues/607)

## 3.2.0 (September 28, 2018)

### Added
- Support updating size of offline volumes

### Fixed
- Specifying lifecycle state in container engine cluster datasource properly filters. Issue [#600](https://github.com/oracle/terraform-provider-oci/issues/600)
- Importing the assign_public_ip attribute for instances has the correct default. Issue [#593](https://github.com/oracle/terraform-provider-oci/issues/593)
- ADW and ATP resources destruction still succeeds if the database lifecycle state becomes `Unavailable`

## 3.1.1 (September 21, 2018)

### Fixed
- Fixed bug with load balancer compositeId. Issue [#612](https://github.com/oracle/terraform-provider-oci/issues/612)

## 3.1.0 (September 20, 2018)

### Added
- Support for importing load balancer related resources such as backend, backend set, hostname, listeners, and path route sets
- Support for updating an instance's metadata and extended metadata

## 3.0.0 (September 17, 2018)

### Fixed
- Fixed bug with DNS Records when the user specified more than 50 records in a terraform config. Issue [#581](https://github.com/oracle/terraform-provider-oci/issues/581)

### Notes
- This is the first provider version that can be automatically downloaded and installed with the `terraform init` command.

## 2.2.4 - 2018-09-11

### Added
- Support for Autonomous Data Warehouse and manual backups
- Support for Autonomous Transaction Processing (a.k.a Autonomous Database) and manual backups

## 2.2.3 - 2018-09-06

### Added
- Support for specifying a backup policy at the time of creating a Volume

## 2.2.2 - 2018-08-30

### Added
- Support for listing Fault Domains in an AD and specifying them when launching an Instance


## 2.2.1 - 2018-08-23

### Added
- Support for Boot Volume Backups. See [Boot Volume Backup Resources](https://github.com/oracle/terraform-provider-oci/blob/master/docs/core/boot_volume_backups.md) and [Backing Up a Boot Volume](https://docs.cloud.oracle.com/iaas/Content/Block/Tasks/backingupabootvolume.htm)
- Support for efficient large file uploads in Object Storage using multi-part API by providing `source` path. See [Object Resources](https://github.com/oracle/terraform-provider-oci/blob/master/docs/object_storage/objects.md) and [Using Multipart Uploads](https://docs.cloud.oracle.com/iaas/Content/Object/Tasks/usingmultipartuploads.htm)

## 2.2.0 - 2018-08-09

### Fixed
- Fix to security lists to avoid diffs after an apply in certain cases (#565)

### Added
- Support Audit Events Data Source
- Support for export options in the File Storage service for improved access controls
- Support for tagging on Load Balancer Resource. See [Tagging Resources](https://github.com/oracle/terraform-provider-oci/blob/master/docs/Tagging%20Resources.md)
- Support for large integers (int64) on `oci_core_volume.size_in_gbs`, `load_balancer_listener.idle_timeout_in_seconds`, `oci_file_storage_export_set.max_fs_stat_bytes`, and `oci_file_storage_export_set.max_fs_stat_files` inputs
- Include additional exported attributes related to computed sizes in [VolumeGroup](https://github.com/oracle/terraform-provider-oci/blob/master/docs/core/volume_groups.md) and [VolumeGroupBackup](https://github.com/oracle/terraform-provider-oci/blob/master/docs/core/volume_group_backups.md)

### Notes
- This release updates the OCI Provider code dependencies to Terraform v0.11.7, the result is that users with Terraform binary versions earlier than v0.10.1 will need to update--we recommend using the latest 0.11.x binary

## 2.1.17 - 2018-08-02

### Fixed
- Fix bug that was causing creation of tags and tagging namespaces to fail (#562)

## 2.1.16 - 2018-07-19

### Added
- Support for [Container Engine for Kubernetes](https://docs.cloud.oracle.com/iaas/Content/ContEng/Concepts/contengoverview.htm), adding resources for clusters, node pools, and data source for [kubeconfig](https://docs.cloud.oracle.com/iaas/Content/ContEng/Tasks/contengdownloadkubeconfigfile.htm)
- Support for [FastConnect](https://docs.cloud.oracle.com/iaas/Content/Network/Concepts/fastconnect.htm), cross-connect group and virtual circuits resources and data sources

## 2.1.15 - 2018-07-13

### Fixed
- Fix bug introduced in v2.1.14 (#558), failure updating a Route Table's Route Rules when they contain a rule that includes a Service Gateway ID

## 2.1.14 - 2018-07-13

###Notes
_This build contains a known issue where updates to a Route Table's Route Rules (when they contain a rule that includes a Service Gateway ID) fail with a 400 service error code (#558). The issue is fixed in v2.1.15._

### Added
- Ability to create and manage email approved senders, suppressions, and SMTP credentials
- Adding Service Gateway resource and data source, update Route Table and Security List
- Add Audit service configuration resource
- Support Identity Federation

### Changed
- Users may notice larger diffs for Security List's `ingress_security_rules`, `egress_security_rules` and Route Table's `route_rules`. The internal representation has been changed from Lists to Sets, which results in unexpected but innocuous Terraform behavior. See this issue for discussion: https://github.com/hashicorp/terraform/issues/15180
- Default timeout changed from 5 minutes to 15 minutes to accommodate some resources that may take longer to succeed
- Ability to update compartment of an Object Storage Bucket
- Updated Database data source to support tags

### Fixed
- Delete behavior fixed on Load Balancer resources for failed work requests

## 2.1.13 - 2018-07-02

### Added
- Add defined and freeform tags to applicable resources, see [Tagging Resources](https://github.com/oracle/terraform-provider-oci/blob/master/docs/Tagging%20Resources.md)
- Manage defined tags
- Filter by tags in data sources
- Support health status datasources for load balancer, backends, and backend sets
- Object Storage Buckets supports [storage tier](https://docs.cloud.oracle.com/iaas/Content/Object/Tasks/managingbuckets.htm) settings.
- Object Storage Objects can be renamed.
- Object Storage Objects data source supports specifying a `delimiter`.
- DBsystems supports update. This allows scaling up the cpu_core_count in and the data_storage_size_in_gb.
- Create backups from a database.
- Support creating a DBSystem from a Database backup.
- Support db_system_id for db_versions data source.
- The db_system_shapes data source results now include information about max/min node count, and min core count supported by the relevant shape.
- Assign backup policies to volumes.
- Support additional ways of finding a Public IP via custom Public IP data source.
- Ability to create and manage console connections.

### Changed
- Object Storage Object's attributes other than `name` are now marked `forceNew`. This is consistent with the behavior of the service as defined [here](https://docs.cloud.oracle.com/iaas/api/#/en/objectstorage/20160918/Object/PutObject).

### Fixed
- Multiple updates on Object Storage Object's metadata used to cause contents of the file to get overwritten by its md5 value.
- DBSystems cpu_core_count was made optional as the service ignores it when you provide a VM shape. [#517](https://github.com/oracle/terraform-provider-oci/issues/517), [#539](https://github.com/oracle/terraform-provider-oci/issues/539).


## 2.1.12 - 2018-06-14

### Added
- Support importing images from object store or external sources.
- Updated Terraform Provider to use LaunchDbSystemDetails to provision DbSystem resource.
- Fix orphaned load balancer backend on port change [#519](https://github.com/oracle/terraform-provider-oci/issues/519).
- Fix to example in Route Tables documentation file.
- Added support for AuthToken Resource (replacement of deprecated SwiftPasswords) in Identity Service.
- Added support for Volume Group and Volume Group Backup.
- HCL syntax highlighting in docs
- Nil checks for time properties to avoid panic

## 2.1.10 - 2018-05-24

### Added
- Support for dynamic group resources and data sources
- Support for object storage namespace metadata resources and data sources
- Support for region subscription data sources

## 2.1.9 - 2018-05-17

### Added
- Added support for customer secret keys. More details can be found [here](https://github.com/oracle/terraform-provider-oci/tree/master/docs/identity/customer_secret_keys.md).
- Added boot volume attachments data source. More details can be found [here](https://github.com/oracle/terraform-provider-oci/tree/master/docs/core/boot_volume_attachments.md).
- Added region data source. More details can be found [here](https://github.com/oracle/terraform-provider-oci/tree/master/docs/identity/regions.md).
- Added tenancy data source. More details can be found [here](https://github.com/oracle/terraform-provider-oci/tree/master/docs/identity/tenancies.md).


## 2.1.8 - 2018-05-10

### Added
- Added support for remote VCN peering. More details can be found [here](https://github.com/oracle/terraform-provider-oci/blob/master/docs/core/remote_peering_connections.md), and an example [here](https://github.com/oracle/terraform-provider-oci/blob/master/examples/networking/remote_vcn_peering_full).
- Added a data source for boot volumes. More details can be found [here](https://github.com/oracle/terraform-provider-oci/blob/master/docs/core/boot_volumes.md).

### Fixed
- Fixed a crash that can occur when using the `oci_identity_api_key` resource and editing the API key outside of Terraform.


## 2.1.7 - 2018-05-03

### Added
- Added support for virtual host names for Load balancer listeners. See [listeners](https://github.com/oracle/terraform-provider-oci/blob/master/docs/load_balancer/listeners.md), [hostnames](https://github.com/oracle/terraform-provider-oci/blob/master/docs/load_balancer/hostnames.md) for more details.

## 2.1.6 - 2018-04-26

### Added
- New features for images -
     - Image launch mode can be specified when creating an image
     - The image size can be read from image resources and data sources
     - Image data sources can query using a “shape” filter
- New features for boot volumes -     
     - Custom instance boot volume sizes can be specified at launch time
     - Launch options can be read from instance and image resources and data sources
- New features for block volumes -
     - Volume attachments can enable CHAP authentication for iSCSI attachments
     - Volume attachments can be specified as read-only
     - Paravirtualized volume attachments can be created
     - Volume backups can specify whether a full or incremental backup type should be created
 - Filters support all Terraform primitives (string, bool, int, float)
 - Imports for Load Balancer resource are now enabled

### Fixed
- Fixed policy version_date bug (#508)

## 2.1.5 - 2018-04-12

### Added
- New features for Instances
    - Add “preserve_boot_volume” attribute for preserving attached boot volume on destroy.
    - Add “source_details” attribute for specifying either an image or an existing boot volume when launching.
    - More details can be found [here](https://github.com/oracle/terraform-provider-oci/blob/master/docs/core/instances.md).
- Added support for Local VCN Peering. More details can be found [here](https://github.com/oracle/terraform-provider-oci/blob/master/docs/core/local_peering_gateways.md).
- DNS service integration: adds Zone and Record resources, datasources, documentation and basic examples. More details can be found [here](https://github.com/oracle/terraform-provider-oci/tree/master/docs/dns).

### Deprecated
- Instances: The “image” attribute is now deprecated. Please use the “source_details” with “source_type” set to “image” instead.

## 2.1.4 - 2018-04-09

### Added
- Add support for Public IPs. More details can be found [here](https://github.com/oracle/terraform-provider-oci/blob/master/docs/core/public_ips.md).

## 2.1.3 - 2018-03-29

### Added
- Added export set resource to File Storage Service. Users can now update FSSTAT related parameters on the export set resource.

### Notes
- Support a new resource name for load balancer backend set that is consistent with other resources. The new name is 'oci_load_balancer_backend_set'. The previous usage of 'oci_load_balancer_backendset' is still supported.

## 2.1.2 - 2018-03-26

### Added
- File Storage Service: Allows management of NFS filesystems, mount targets, exports, and snapshots. (#440)
More details can be found [here](https://github.com/oracle/terraform-provider-oci/blob/master/docs/file_storage).
- Load Balancer PathRouteSets: Added support for load balancer request routing using [path route sets](https://github.com/oracle/terraform-provider-oci/blob/master/docs/load_balancer/path_route_sets.md). (#434)
- Load Balancer Listeners: Added [connection_configuration](https://github.com/oracle/terraform-provider-oci/blob/master/docs/load_balancer/listeners.md) attribute for specifying idle timeouts. (#425)
- Instance Principals: Allows Terraform OCI provider running within an authorized instance to reach Oracle Cloud Infrastructure services.
More details can be found [here](https://github.com/oracle/terraform-provider-oci/blob/master/docs/Writing%20Terraform%20configurations%20for%20OCI.md).

### Fixed
- Load Balancer Certificates: `passphrase` and `private_key` attributes are now marked as Sensitive. (#447)
- Load Balancer work request failures now include extra error details from the service.

## 2.1.1 - 2018-03-14

### Fixed
- VolumeAttachment: Handle unsupported attachment types. If an unsupported attachment type is returned by the service, the SDK's base interface is used to populate common fields.
- Instances: Add missing state field to datasource.

## 2.1.0 - 2018-03-08
More details for the changes introduced in 2.1.0 can be found [here](https://github.com/oracle/terraform-provider-oci/wiki/Details-for-v2.1.0-Release)

### Added
- [Client side filtering](https://github.com/oracle/terraform-provider-oci/blob/master/docs/Filters.md) is now enabled for all data sources that return a list.
- Some Core data sources now support server side filtering by `display_name` and `state`.
- New optional parameters and fields have been added to existing resources and data sources to support new functionality added by the services.
- Documentation files have been updated and improved. Documentation files for resources and data sources of the same entity have now been consolidated into one file.

### Deprecated
- `limit` and `page` parameters in data sources have been deprecated. All list data sources loop through all the pages and return one aggregated list.  
- The `time_modified` field was deprecated from a few resources as it is no longer set by the service.

### Fixed
- Updates to fields in `oci_objectstorage_preauthrequest` resource will force the destruction and recreation of the resource. Updates to fields in this resource had no effect earlier.
- Updating some fields resulted in nothing happening. This has been fixed.
- Unexpected destruction and recreation of `oci_objectstorage_object` was fixed by constraining all keys in the `metadata` map to be lower case.

### Notes
- With this release we started using the new official [OCI Go SDK](https://github.com/oracle/oci-go-sdk). Widespread changes to the source code were needed to make this happen.
- Removing optional parameters from a created resource will not result in a difference and the value for that field will remain as it was. If you want to reset the field to the default value returned by the service for that field you will have to taint the resource to destroy it and recreate it.
- If upgrading the OCI provider from v1.x.x, see [this wiki](https://github.com/oracle/terraform-provider-oci/wiki/Oracle-Terraform-Provider-Name-Change) for migration steps.
- See docs for this version [here](https://github.com/oracle/terraform-provider-oci/tree/v2.1.0).

## 2.0.7 - 2018-02-08

### Added
- NA

### Fixed
- Correctly resolve Load Balancer and Listener creation failures so plans can be reapplied (#414 and #430).
- Allow Object Storage Buckets to be renamed in plans by implementing the correct ForceNew behavior (#424).

### Notes
- If upgrading from v1, see [this wiki](https://github.com/oracle/terraform-provider-oci/wiki/Oracle-Terraform-Provider-Name-Change) for migration steps.
- See docs for this version [here](https://github.com/oracle/terraform-provider-oci/tree/v2.0.7).

## 2.0.6 - 2018-01-08

### Added
- A minimum of TLS 1.2 is now enforced by the provider (#394)

### Fixed
- Fixed an issue where importing a default resource would leave the manage_default_resource_id empty in the state file during import of default resources (#393, #379)

### Notes
- If upgrading from v1, see [this wiki](https://github.com/oracle/terraform-provider-oci/wiki/Oracle-Terraform-Provider-Name-Change) for migration steps.
- See docs for this version [here](https://github.com/oracle/terraform-provider-oci/tree/v2.0.6).

## 2.0.5 - 2017-12-14

### Added
- Enhanced security options by adding support for source port range under security list rules. This can be specified in "tcp_options" and "udp_options" (#340).
- Allow configuration of default resources under VCNs (#374). See more details about this feature [here](https://github.com/oracle/terraform-provider-oci/blob/master/docs/Managing%20Default%20Resources.md).

### Fixed
- Fixed bug wherein policy was not destroyed and recreated when compartment is changed (#389)
- Fixed errors with terraform import because of missing vcn_id in `*.tfstate` files (internet_gateway, route_tables, dhcp_options) (#388, #379)
- Fixed error where same retry token was being used for multiple requests in some development environments when auto retries were activated (Issue #170)

### Notes
- Code refactoring was done as part of this release. Go source file names have changed, the `provider` directory has been added. Should not impact the users in any way.
- If upgrading from v1, see [this wiki](https://github.com/oracle/terraform-provider-oci/wiki/Oracle-Terraform-Provider-Name-Change) for migration steps.
- See docs for this version [here](https://github.com/oracle/terraform-provider-oci/tree/v2.0.5).

## 2.0.4 - 2017-11-2

### Added
- Host header and version to signing (#340)
- Support for block volume fast clones (#347)

### Fixed
- Examples of "oci_core_images" data source now filter on "display_name" to accommodate changes to available images (#342 and #345)

### Notes
- If upgrading from v1, see [this wiki](https://github.com/oracle/terraform-provider-oci/wiki/Oracle-Terraform-Provider-Name-Change) for migration steps.
- See docs for this version [here](https://github.com/oracle/terraform-provider-oci/tree/v2.0.4).

## 2.0.3 - 2017-10-26

### Added
- Filters for most core, IAM, and Load Balancer data sources. See [docs/Filters.md](https://github.com/oracle/terraform-provider-oci/blob/master/docs/Filters.md) for details.
- Support for Virtual Machine (VM) DB Systems
- Support for Bring Your Own License (BYOL) licensing model for DB Systems

### Notes
- If upgrading from v1, see [this wiki](https://github.com/oracle/terraform-provider-oci/wiki/Oracle-Terraform-Provider-Name-Change) for migration steps.
- See docs for this version [here](https://github.com/oracle/terraform-provider-oci/tree/v2.0.3).

## 2.0.2 - 2017-10-12

### Fixed
- Optimize service error retry behavior (#179)
- Object store fixes (#225)
- Properly handle version date in policies, ignore format changes when diffing (#230)
- Ignore case for DNS Labels (#279)
- Oci-tool migration tool fixes (#298) (#292)

### Added
- Support update and refresh on Instance and Vnic details
- File upload example
- Block volumes support for size in gigabytes (#297)
- Support for compartment renaming (#250)

### Changed
- Handle and log URL parsing errors (#277)
- Minor update to bmcs-go-sdk license
- Acceptance test refinements

### Notes
- If upgrading from v1, see [this wiki](https://github.com/oracle/terraform-provider-oci/wiki/Oracle-Terraform-Provider-Name-Change) for migration steps.
- See docs for this version [here](https://github.com/oracle/terraform-provider-oci/tree/2.0.2).

## 2.0.1 - 2017-9-26

### Fixed
- Resources are now removed from the state file if in a "terminated" state so that it is recreated on an apply (#113)
- Enable empty route rules (#68)
- Fix import of Subnet prohibit_public_ip_on_vnic
- Adds pagination to all IAM data sources
- General fixes for plans including compartments as a resource

### Added
- VNIC skip_source_dest_check property

### Notes
- If upgrading from v1, see [this wiki](https://github.com/oracle/terraform-provider-oci/wiki/Oracle-Terraform-Provider-Name-Change) for migration steps.
- See docs for this version [here](https://github.com/oracle/terraform-provider-oci/tree/v2.0.1).

## 2.0.0 - 2017-9-13

### Changed
- Changes name from terraform-provider-baremetal to terraform-provider-oci. See [this wiki](https://github.com/oracle/terraform-provider-oci/wiki/Oracle-Terraform-Provider-Name-Change) on migration steps and associated migration tool usage instructions.

### Added
* Support for Secondary Private IPs

### Notes
- If upgrading from v1, see [this wiki](https://github.com/oracle/terraform-provider-oci/wiki/Oracle-Terraform-Provider-Name-Change) for migration steps.
- See docs for this version [here](https://github.com/oracle/terraform-provider-oci/tree/v2.0.0).

## Earlier Versions
- For earlier versions, see [releases](https://github.com/oracle/terraform-provider-oci/releases).
