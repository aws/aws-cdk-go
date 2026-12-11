package awsodb

import (
	_init_ "github.com/aws/aws-cdk-go/awscdk/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsodb/internal"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawsodb"
	"github.com/aws/constructs-go/constructs/v10"
)

// The AWS::ODB::AutonomousDatabase resource creates an Oracle Database@AWS Autonomous Database.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnAutonomousDatabase := awscdk.Aws_odb.NewCfnAutonomousDatabase(this, jsii.String("MyCfnAutonomousDatabase"), &CfnAutonomousDatabaseProps{
//   	AdminPasswordSource: jsii.String("adminPasswordSource"),
//   	AdminPasswordSourceConfiguration: &AdminPasswordSourceConfigurationProperty{
//   		SecretArn: jsii.String("secretArn"),
//
//   		// the properties below are optional
//   		ExternalIdType: jsii.String("externalIdType"),
//   		IamRoleArn: jsii.String("iamRoleArn"),
//   	},
//   	AllowlistedIps: &[]*string{
//   		jsii.String("allowlistedIps"),
//   	},
//   	AutonomousMaintenanceScheduleType: jsii.String("autonomousMaintenanceScheduleType"),
//   	BackupRetentionPeriodInDays: jsii.Number(123),
//   	ByolComputeCountLimit: jsii.Number(123),
//   	CharacterSet: jsii.String("characterSet"),
//   	ComputeCount: jsii.Number(123),
//   	CpuCoreCount: jsii.Number(123),
//   	CustomerContactsToSendToOci: &[]interface{}{
//   		&CustomerContactProperty{
//   			Email: jsii.String("email"),
//   		},
//   	},
//   	DatabaseEdition: jsii.String("databaseEdition"),
//   	DataStorageSizeInGBs: jsii.Number(123),
//   	DataStorageSizeInTBs: jsii.Number(123),
//   	DbName: jsii.String("dbName"),
//   	DbToolsDetails: &[]interface{}{
//   		&DatabaseToolProperty{
//   			ComputeCount: jsii.Number(123),
//   			IsEnabled: jsii.Boolean(false),
//   			MaxIdleTimeInMinutes: jsii.Number(123),
//   			Name: jsii.String("name"),
//   		},
//   	},
//   	DbVersion: jsii.String("dbVersion"),
//   	DbWorkload: jsii.String("dbWorkload"),
//   	DisplayName: jsii.String("displayName"),
//   	EncryptionKeyConfiguration: &EncryptionKeyConfigurationProperty{
//   		AwsEncryptionKey: &AwsEncryptionKeyConfigurationProperty{
//   			ExternalIdType: jsii.String("externalIdType"),
//   			IamRoleArn: jsii.String("iamRoleArn"),
//   			KmsKeyId: jsii.String("kmsKeyId"),
//   		},
//   	},
//   	EncryptionKeyProvider: jsii.String("encryptionKeyProvider"),
//   	IsAutoScalingEnabled: jsii.Boolean(false),
//   	IsAutoScalingForStorageEnabled: jsii.Boolean(false),
//   	IsBackupRetentionLocked: jsii.Boolean(false),
//   	IsLocalDataGuardEnabled: jsii.Boolean(false),
//   	IsMtlsConnectionRequired: jsii.Boolean(false),
//   	LicenseModel: jsii.String("licenseModel"),
//   	LocalAdgAutoFailoverMaxDataLossLimit: jsii.Number(123),
//   	LongTermBackupSchedule: &LongTermBackupScheduleProperty{
//   		IsDisabled: jsii.Boolean(false),
//   		RepeatCadence: jsii.String("repeatCadence"),
//   		RetentionPeriodInDays: jsii.Number(123),
//   		TimeOfBackup: jsii.String("timeOfBackup"),
//   	},
//   	NcharacterSet: jsii.String("ncharacterSet"),
//   	OdbNetworkId: jsii.String("odbNetworkId"),
//   	OpenMode: jsii.String("openMode"),
//   	PermissionLevel: jsii.String("permissionLevel"),
//   	PrivateEndpointIp: jsii.String("privateEndpointIp"),
//   	PrivateEndpointLabel: jsii.String("privateEndpointLabel"),
//   	ResourcePoolLeaderId: jsii.String("resourcePoolLeaderId"),
//   	ResourcePoolSummary: &ResourcePoolSummaryProperty{
//   		IsDisabled: jsii.Boolean(false),
//   		PoolSize: jsii.Number(123),
//   	},
//   	ScheduledOperations: &[]interface{}{
//   		&ScheduledOperationDetailsProperty{
//   			DayOfWeek: jsii.String("dayOfWeek"),
//
//   			// the properties below are optional
//   			ScheduledStartTime: jsii.String("scheduledStartTime"),
//   			ScheduledStopTime: jsii.String("scheduledStopTime"),
//   		},
//   	},
//   	Source: jsii.String("source"),
//   	SourceConfiguration: &SourceConfigurationProperty{
//   		CloneToRefreshable: &CloneToRefreshableConfigurationProperty{
//   			SourceAutonomousDatabaseId: jsii.String("sourceAutonomousDatabaseId"),
//
//   			// the properties below are optional
//   			AutoRefreshFrequencyInSeconds: jsii.Number(123),
//   			AutoRefreshPointLagInSeconds: jsii.Number(123),
//   			CloneType: jsii.String("cloneType"),
//   			OpenMode: jsii.String("openMode"),
//   			RefreshableMode: jsii.String("refreshableMode"),
//   			TimeOfAutoRefreshStart: jsii.String("timeOfAutoRefreshStart"),
//   		},
//   		CrossRegionDataGuard: &CrossRegionDataGuardConfigurationProperty{
//   			SourceAutonomousDatabaseArn: jsii.String("sourceAutonomousDatabaseArn"),
//   		},
//   		CrossRegionDisasterRecovery: &CrossRegionDisasterRecoveryConfigurationProperty{
//   			RemoteDisasterRecoveryType: jsii.String("remoteDisasterRecoveryType"),
//   			SourceAutonomousDatabaseArn: jsii.String("sourceAutonomousDatabaseArn"),
//
//   			// the properties below are optional
//   			IsReplicateAutomaticBackups: jsii.Boolean(false),
//   		},
//   		DatabaseClone: &DatabaseCloneConfigurationProperty{
//   			CloneType: jsii.String("cloneType"),
//   			SourceAutonomousDatabaseId: jsii.String("sourceAutonomousDatabaseId"),
//   		},
//   		PointInTimeRestore: &PointInTimeRestoreConfigurationProperty{
//   			CloneType: jsii.String("cloneType"),
//   			SourceAutonomousDatabaseId: jsii.String("sourceAutonomousDatabaseId"),
//
//   			// the properties below are optional
//   			CloneTableSpaceList: &[]interface{}{
//   				jsii.Number(123),
//   			},
//   			Timestamp: jsii.String("timestamp"),
//   			UseLatestAvailableBackupTimestamp: jsii.Boolean(false),
//   		},
//   		RestoreFromBackup: &RestoreFromBackupConfigurationProperty{
//   			AutonomousDatabaseBackupId: jsii.String("autonomousDatabaseBackupId"),
//   			CloneType: jsii.String("cloneType"),
//
//   			// the properties below are optional
//   			CloneTableSpaceList: &[]interface{}{
//   				jsii.Number(123),
//   			},
//   		},
//   	},
//   	StandbyAllowlistedIps: &[]*string{
//   		jsii.String("standbyAllowlistedIps"),
//   	},
//   	StandbyAllowlistedIpsSource: jsii.String("standbyAllowlistedIpsSource"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html
//
type CfnAutonomousDatabase interface {
	awscdk.CfnResource
	awscdk.IInspectable
	interfacesawsodb.IAutonomousDatabaseRef
	awscdk.ITaggableV2
	// The source of the ADMIN password.
	AdminPasswordSource() *string
	SetAdminPasswordSource(val *string)
	// The AWS Secrets Manager configuration for the ADMIN password.
	AdminPasswordSourceConfiguration() interface{}
	SetAdminPasswordSourceConfiguration(val interface{})
	// The client IP access control list (ACL).
	AllowlistedIps() *[]*string
	SetAllowlistedIps(val *[]*string)
	// The actual amount of storage used, in terabytes.
	AttrActualUsedDataStorageSizeInTBs() awscdk.IResolvable
	// The amount of storage allocated, in terabytes.
	AttrAllocatedStorageSizeInTBs() awscdk.IResolvable
	// Oracle APEX Application Development details.
	AttrApexDetails() awscdk.IResolvable
	// The Amazon Resource Name (ARN) of the Autonomous Database.
	AttrAutonomousDatabaseArn() *string
	// The unique identifier of the Autonomous Database.
	AttrAutonomousDatabaseId() *string
	// The Availability Zone of the Autonomous Database.
	AttrAvailabilityZone() *string
	// The Availability Zone ID of the Autonomous Database.
	AttrAvailabilityZoneId() *string
	// The compute model of the Autonomous Database.
	AttrComputeModel() *string
	// The connection strings for the Autonomous Database.
	AttrConnectionStringDetails() awscdk.IResolvable
	// The connection URLs for the Autonomous Database.
	AttrConnectionUrls() awscdk.IResolvable
	// The date and time when the Autonomous Database was created.
	AttrCreatedAt() *string
	// The status of Database Management.
	AttrDatabaseManagementStatus() *string
	// The type of the Autonomous Database.
	AttrDatabaseType() *string
	// The status of the Data Safe registration.
	AttrDataSafeStatus() *string
	// The amount of data loss, in seconds, during the last failover.
	AttrFailedDataRecoveryInSeconds() *float64
	// The size of the in-memory area, in GB.
	AttrInMemoryAreaInGBs() *float64
	// Indicates whether the Autonomous Database is a refreshable clone.
	//
	// A refreshable clone is created with Source CLONE_TO_REFRESHABLE.
	AttrIsRefreshableClone() awscdk.IResolvable
	// Indicates whether remote Autonomous Data Guard is enabled.
	AttrIsRemoteDataGuardEnabled() awscdk.IResolvable
	// The local disaster recovery type.
	AttrLocalDisasterRecoveryType() *string
	// The amount of memory per Oracle Compute Unit, in GB.
	AttrMemoryPerOracleComputeUnitInGBs() *float64
	// The net services architecture.
	AttrNetServicesArchitecture() *string
	// The Oracle Cloud Identifier (OCID) of the Autonomous Database.
	AttrOcid() *string
	// The name of the OCI resource anchor.
	AttrOciResourceAnchorName() *string
	// The HTTPS link to the Autonomous Database in OCI.
	AttrOciUrl() *string
	// The ARN of the ODB network.
	AttrOdbNetworkArn() *string
	// The status of Operations Insights.
	AttrOperationsInsightsStatus() *string
	// The IDs of the peer databases.
	AttrPeerDbIds() *[]*string
	// The progress of the current operation, as a percentage.
	AttrPercentProgress() awscdk.IResolvable
	// The private endpoint of the Autonomous Database.
	AttrPrivateEndpoint() *string
	// The refresh mode of a refreshable clone, set through SourceConfiguration.CloneToRefreshable.
	AttrRefreshableMode() *string
	// The refresh status of a refreshable clone.
	AttrRefreshableStatus() *string
	// The disaster recovery configuration.
	AttrRemoteDisasterRecoveryConfiguration() awscdk.IResolvable
	// The Data Guard role of the Autonomous Database.
	AttrRole() *string
	// The URL of the Service Console for the Autonomous Database.
	AttrServiceConsoleUrl() *string
	// Summary information about the standby database.
	AttrStandbyDb() awscdk.IResolvable
	// The current status of the Autonomous Database.
	AttrStatus() *string
	// Additional information about the current status.
	AttrStatusReason() *string
	// The total backup storage used, in gigabytes.
	AttrTotalBackupStorageSizeInGBs() awscdk.IResolvable
	// The amount of storage used, in gigabytes.
	AttrUsedDataStorageSizeInGBs() *float64
	// The amount of storage used, in terabytes.
	AttrUsedDataStorageSizeInTBs() awscdk.IResolvable
	// A reference to a AutonomousDatabase resource.
	AutonomousDatabaseRef() *interfacesawsodb.AutonomousDatabaseReference
	// The maintenance schedule type.
	AutonomousMaintenanceScheduleType() *string
	SetAutonomousMaintenanceScheduleType(val *string)
	// The retention period for automatic backups, in days.
	BackupRetentionPeriodInDays() *float64
	SetBackupRetentionPeriodInDays(val *float64)
	// The maximum compute count that can be used with a bring-your-own-license model.
	ByolComputeCountLimit() *float64
	SetByolComputeCountLimit(val *float64)
	// Tag Manager which manages the tags for this resource.
	CdkTagManager() awscdk.TagManager
	// Options for this resource, such as condition, update policy etc.
	CfnOptions() awscdk.ICfnResourceOptions
	CfnProperties() *map[string]interface{}
	CfnPropertyNames() *map[string]*string
	// AWS resource type.
	CfnResourceType() *string
	// The character set for the Autonomous Database.
	CharacterSet() *string
	SetCharacterSet(val *string)
	// The compute amount (ECPUs) available to the database.
	ComputeCount() *float64
	SetComputeCount(val *float64)
	// The number of CPU cores (OCPUs) available to the database.
	CpuCoreCount() *float64
	SetCpuCoreCount(val *float64)
	// Returns: the stack trace of the point where this Resource was created from, sourced
	// from the +metadata+ entry typed +aws:cdk:logicalId+, and with the bottom-most
	// node +internal+ entries filtered.
	CreationStack() *[]*string
	// The contacts that receive maintenance notifications from Oracle.
	CustomerContactsToSendToOci() interface{}
	SetCustomerContactsToSendToOci(val interface{})
	// The Oracle Database edition that applies to the Autonomous Database.
	DatabaseEdition() *string
	SetDatabaseEdition(val *string)
	// The quantity of data in the database, in gigabytes.
	DataStorageSizeInGBs() *float64
	SetDataStorageSizeInGBs(val *float64)
	// The quantity of data in the database, in terabytes.
	DataStorageSizeInTBs() *float64
	SetDataStorageSizeInTBs(val *float64)
	// The database name.
	DbName() *string
	SetDbName(val *string)
	// The database tools configuration.
	DbToolsDetails() interface{}
	SetDbToolsDetails(val interface{})
	// A valid Oracle Database version for Autonomous Database.
	DbVersion() *string
	SetDbVersion(val *string)
	// The Autonomous Database workload type.
	DbWorkload() *string
	SetDbWorkload(val *string)
	// The user-friendly name for the Autonomous Database.
	DisplayName() *string
	SetDisplayName(val *string)
	// The customer-managed encryption key configuration for the Autonomous Database.
	EncryptionKeyConfiguration() interface{}
	SetEncryptionKeyConfiguration(val interface{})
	// The provider of the encryption key for the Autonomous Database.
	EncryptionKeyProvider() *string
	SetEncryptionKeyProvider(val *string)
	Env() *interfaces.ResourceEnvironment
	// Indicates whether compute auto scaling is enabled.
	IsAutoScalingEnabled() interface{}
	SetIsAutoScalingEnabled(val interface{})
	// Indicates whether storage auto scaling is enabled.
	IsAutoScalingForStorageEnabled() interface{}
	SetIsAutoScalingForStorageEnabled(val interface{})
	// Indicates whether the backup retention period is locked.
	IsBackupRetentionLocked() interface{}
	SetIsBackupRetentionLocked(val interface{})
	// Indicates whether local Autonomous Data Guard is enabled.
	IsLocalDataGuardEnabled() interface{}
	SetIsLocalDataGuardEnabled(val interface{})
	// Indicates whether the Autonomous Database requires mTLS connections.
	IsMtlsConnectionRequired() interface{}
	SetIsMtlsConnectionRequired(val interface{})
	// The Oracle license model that applies to the Autonomous Database.
	LicenseModel() *string
	SetLicenseModel(val *string)
	// The maximum data loss limit, in seconds, for local Autonomous Data Guard automatic failover.
	LocalAdgAutoFailoverMaxDataLossLimit() *float64
	SetLocalAdgAutoFailoverMaxDataLossLimit(val *float64)
	// The logical ID for this CloudFormation stack element.
	//
	// The logical ID of the element
	// is calculated from the path of the resource node in the construct tree.
	//
	// To override this value, use `overrideLogicalId(newLogicalId)`.
	//
	// Returns: the logical ID as a stringified token. This value will only get
	// resolved during synthesis.
	LogicalId() *string
	// The long-term backup schedule configuration.
	LongTermBackupSchedule() interface{}
	SetLongTermBackupSchedule(val interface{})
	// The national character set for the Autonomous Database.
	NcharacterSet() *string
	SetNcharacterSet(val *string)
	// The tree node.
	Node() constructs.Node
	// The ID or ARN of the ODB network for the Autonomous Database.
	OdbNetworkId() *string
	SetOdbNetworkId(val *string)
	// The open mode of the Autonomous Database.
	OpenMode() *string
	SetOpenMode(val *string)
	// The permission level of the Autonomous Database.
	PermissionLevel() *string
	SetPermissionLevel(val *string)
	// The private endpoint IP address for the Autonomous Database.
	PrivateEndpointIp() *string
	SetPrivateEndpointIp(val *string)
	// The private endpoint label for the Autonomous Database.
	PrivateEndpointLabel() *string
	SetPrivateEndpointLabel(val *string)
	// Return a string that will be resolved to a CloudFormation `{ Ref }` for this element.
	//
	// If, by any chance, the intrinsic reference of a resource is not a string, you could
	// coerce it to an IResolvable through `Lazy.any({ produce: resource.ref })`.
	Ref() *string
	// The ID or ARN of the elastic resource pool leader.
	ResourcePoolLeaderId() *string
	SetResourcePoolLeaderId(val *string)
	// Summary information about the elastic resource pool.
	ResourcePoolSummary() interface{}
	SetResourcePoolSummary(val interface{})
	// The scheduled start and stop times for the Autonomous Database.
	ScheduledOperations() interface{}
	SetScheduledOperations(val interface{})
	// The source from which to create the Autonomous Database.
	Source() *string
	SetSource(val *string)
	// The source configuration used to create the Autonomous Database from an existing database, a backup, or a cross-Region peer.
	SourceConfiguration() interface{}
	SetSourceConfiguration(val interface{})
	// The stack in which this element is defined.
	//
	// CfnElements must be defined within a stack scope (directly or indirectly).
	Stack() awscdk.Stack
	// The client IP access control list for the standby database.
	StandbyAllowlistedIps() *[]*string
	SetStandbyAllowlistedIps(val *[]*string)
	// The source of the standby access control list.
	StandbyAllowlistedIpsSource() *string
	SetStandbyAllowlistedIpsSource(val *string)
	// The list of resource tags applied to the Autonomous Database.
	Tags() *[]*awscdk.CfnTag
	SetTags(val *[]*awscdk.CfnTag)
	// Deprecated.
	// Deprecated: use `updatedProperties`
	//
	// Return properties modified after initiation
	//
	// Resources that expose mutable properties should override this function to
	// collect and return the properties object for this resource.
	UpdatedProperites() *map[string]interface{}
	// Return properties modified after initiation.
	//
	// Resources that expose mutable properties should override this function to
	// collect and return the properties object for this resource.
	UpdatedProperties() *map[string]interface{}
	// Syntactic sugar for `addOverride(path, undefined)`.
	AddDeletionOverride(path *string)
	// Indicates that this resource depends on another resource and cannot be provisioned unless the other resource has been successfully provisioned.
	//
	// This method has been renamed to `addResourceDependency` to more clearly
	// set it apart from `construct.node.addDependency`. See the documentation
	// of that function for more details.
	// Deprecated: Use `addResourceDependency` instead.
	AddDependency(target awscdk.CfnResource)
	// Indicates that this resource depends on another resource and cannot be provisioned unless the other resource has been successfully provisioned.
	//
	// This can be used for resources across stacks (or nested stack) boundaries
	// and the dependency will automatically be transferred to the relevant scope.
	//
	// This method has been renamed to `addResourceDependency`, which makes it
	// more clear that this method operates at a different level from the
	// construct-level `construct.node.addDependency()` mechanism.
	// Deprecated: Use `addResourceDependency` instead.
	AddDependsOn(target awscdk.CfnResource)
	// Add a value to the CloudFormation Resource Metadata.
	// See: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/metadata-section-structure.html
	//
	// Note that this is a different set of metadata from CDK node metadata; this
	// metadata ends up in the stack template under the resource, whereas CDK
	// node metadata ends up in the Cloud Assembly.
	//
	AddMetadata(key *string, value interface{})
	// Adds an override to the synthesized CloudFormation resource.
	//
	// To add a
	// property override, either use `addPropertyOverride` or prefix `path` with
	// "Properties." (i.e. `Properties.TopicName`).
	//
	// If the override is nested, separate each nested level using a dot (.) in the path parameter.
	// If there is an array as part of the nesting, specify the index in the path.
	//
	// To include a literal `.` in the property name, prefix with a `\`. In most
	// programming languages you will need to write this as `"\\."` because the
	// `\` itself will need to be escaped.
	//
	// For example,
	// ```typescript
	// cfnResource.addOverride('Properties.GlobalSecondaryIndexes.0.Projection.NonKeyAttributes', ['myattribute']);
	// cfnResource.addOverride('Properties.GlobalSecondaryIndexes.1.ProjectionType', 'INCLUDE');
	// ```
	// would add the overrides
	// ```json
	// "Properties": {
	//   "GlobalSecondaryIndexes": [
	//     {
	//       "Projection": {
	//         "NonKeyAttributes": [ "myattribute" ]
	//         ...
	//       }
	//       ...
	//     },
	//     {
	//       "ProjectionType": "INCLUDE"
	//       ...
	//     },
	//   ]
	//   ...
	// }
	// ```
	//
	// The `value` argument to `addOverride` will not be processed or translated
	// in any way. Pass raw JSON values in here with the correct capitalization
	// for CloudFormation. If you pass CDK classes or structs, they will be
	// rendered with lowercased key names, and CloudFormation will reject the
	// template.
	AddOverride(path *string, value interface{})
	// Adds an override that deletes the value of a property from the resource definition.
	AddPropertyDeletionOverride(propertyPath *string)
	// Adds an override to a resource property.
	//
	// Syntactic sugar for `addOverride("Properties.<...>", value)`.
	AddPropertyOverride(propertyPath *string, value interface{})
	// Indicates that this resource depends on another resource and cannot be provisioned unless the other resource has been successfully provisioned.
	//
	// This can be used for resources across stacks (or nested stack) boundaries
	// and the dependency will automatically be transferred to the relevant scope.
	//
	// This method only adds dependencies between L1 resources. If you are
	// looking for a generic construct-to-construct dependency mechanism that works
	// for all constructs including L2s, use `construct.node.addDependency` instead.
	AddResourceDependency(target awscdk.CfnResource, reason *string)
	// Sets the cross-stack reference strength for this resource.
	//
	// When set, any cross-stack reference to this resource will use the specified
	// strength instead of the global default from the consuming stack's context.
	ApplyCrossStackReferenceStrength(strength awscdk.ReferenceStrength)
	// Sets the deletion policy of the resource based on the removal policy specified.
	//
	// The Removal Policy controls what happens to this resource when it stops
	// being managed by CloudFormation, either because you've removed it from the
	// CDK application or because you've made a change that requires the resource
	// to be replaced.
	//
	// The resource can be deleted (`RemovalPolicy.DESTROY`), or left in your AWS
	// account for data recovery and cleanup later (`RemovalPolicy.RETAIN`). In some
	// cases, a snapshot can be taken of the resource prior to deletion
	// (`RemovalPolicy.SNAPSHOT`). A list of resources that support this policy
	// can be found in the following link:.
	// See: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-attribute-deletionpolicy.html#aws-attribute-deletionpolicy-options
	//
	ApplyRemovalPolicy(policy awscdk.RemovalPolicy, options *awscdk.RemovalPolicyOptions)
	CfnPropertyName(cdkPropertyName *string) *string
	// Returns a token for an runtime attribute of this resource.
	//
	// Ideally, use generated attribute accessors (e.g. `resource.arn`), but this can be used for future compatibility
	// in case there is no generated attribute.
	GetAtt(attributeName *string, typeHint awscdk.ResolutionTypeHint) awscdk.Reference
	// Retrieve a value value from the CloudFormation Resource Metadata.
	// See: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/metadata-section-structure.html
	//
	// Note that this is a different set of metadata from CDK node metadata; this
	// metadata ends up in the stack template under the resource, whereas CDK
	// node metadata ends up in the Cloud Assembly.
	//
	GetMetadata(key *string) interface{}
	// Examines the CloudFormation resource and discloses attributes.
	Inspect(inspector awscdk.TreeInspector)
	// Retrieves an array of resources and stacks this resource depends on.
	//
	// For resources depended on directly, returns the `CfnResource` object. For
	// dependencies on other stacks, returns the `Stack` object. The order of the
	// array is not guaranteed.
	ObtainDependencies() *[]interface{}
	// Overrides the auto-generated logical ID with a specific ID.
	OverrideLogicalId(newLogicalId *string)
	// Indicates that this resource no longer depends on another resource.
	//
	// This can be used for resources across stacks (including nested stacks)
	// and the dependency will automatically be removed from the relevant scope.
	// Deprecated: Use `removeResourceDependency` instead.
	RemoveDependency(target awscdk.CfnResource)
	// Indicates that this resource no longer depends on another resource.
	//
	// This can be used for resources across stacks (including nested stacks)
	// and the dependency will automatically be removed from the relevant scope.
	RemoveResourceDependency(target awscdk.CfnResource)
	RenderProperties(props *map[string]interface{}) *map[string]interface{}
	// Replaces one dependency with another.
	ReplaceDependency(target awscdk.CfnResource, newTarget awscdk.CfnResource)
	// Can be overridden by subclasses to determine if this resource will be rendered into the cloudformation template.
	//
	// Returns: `true` if the resource should be included or `false` is the resource
	// should be omitted.
	ShouldSynthesize() *bool
	// Returns a string representation of this construct.
	//
	// Returns: a string representation of this resource.
	ToString() *string
	ValidateProperties(_properties interface{})
	// Applies one or more mixins to this construct.
	//
	// Mixins are applied in order. The list of constructs is captured at the
	// start of the call, so constructs added by a mixin will not be visited.
	// Use multiple `with()` calls if subsequent mixins should apply to added
	// constructs.
	With(mixins ...constructs.IMixin) constructs.IConstruct
}

// The jsii proxy struct for CfnAutonomousDatabase
type jsiiProxy_CfnAutonomousDatabase struct {
	internal.Type__awscdkCfnResource
	internal.Type__awscdkIInspectable
	internal.Type__interfacesawsodbIAutonomousDatabaseRef
	internal.Type__awscdkITaggableV2
}

func (j *jsiiProxy_CfnAutonomousDatabase) AdminPasswordSource() *string {
	var returns *string
	_jsii_.Get(
		j,
		"adminPasswordSource",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AdminPasswordSourceConfiguration() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"adminPasswordSourceConfiguration",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AllowlistedIps() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"allowlistedIps",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrActualUsedDataStorageSizeInTBs() awscdk.IResolvable {
	var returns awscdk.IResolvable
	_jsii_.Get(
		j,
		"attrActualUsedDataStorageSizeInTBs",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrAllocatedStorageSizeInTBs() awscdk.IResolvable {
	var returns awscdk.IResolvable
	_jsii_.Get(
		j,
		"attrAllocatedStorageSizeInTBs",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrApexDetails() awscdk.IResolvable {
	var returns awscdk.IResolvable
	_jsii_.Get(
		j,
		"attrApexDetails",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrAutonomousDatabaseArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrAutonomousDatabaseArn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrAutonomousDatabaseId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrAutonomousDatabaseId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrAvailabilityZone() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrAvailabilityZone",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrAvailabilityZoneId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrAvailabilityZoneId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrComputeModel() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrComputeModel",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrConnectionStringDetails() awscdk.IResolvable {
	var returns awscdk.IResolvable
	_jsii_.Get(
		j,
		"attrConnectionStringDetails",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrConnectionUrls() awscdk.IResolvable {
	var returns awscdk.IResolvable
	_jsii_.Get(
		j,
		"attrConnectionUrls",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrCreatedAt() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrCreatedAt",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrDatabaseManagementStatus() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrDatabaseManagementStatus",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrDatabaseType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrDatabaseType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrDataSafeStatus() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrDataSafeStatus",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrFailedDataRecoveryInSeconds() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"attrFailedDataRecoveryInSeconds",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrInMemoryAreaInGBs() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"attrInMemoryAreaInGBs",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrIsRefreshableClone() awscdk.IResolvable {
	var returns awscdk.IResolvable
	_jsii_.Get(
		j,
		"attrIsRefreshableClone",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrIsRemoteDataGuardEnabled() awscdk.IResolvable {
	var returns awscdk.IResolvable
	_jsii_.Get(
		j,
		"attrIsRemoteDataGuardEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrLocalDisasterRecoveryType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrLocalDisasterRecoveryType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrMemoryPerOracleComputeUnitInGBs() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"attrMemoryPerOracleComputeUnitInGBs",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrNetServicesArchitecture() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrNetServicesArchitecture",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrOcid() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrOcid",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrOciResourceAnchorName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrOciResourceAnchorName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrOciUrl() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrOciUrl",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrOdbNetworkArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrOdbNetworkArn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrOperationsInsightsStatus() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrOperationsInsightsStatus",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrPeerDbIds() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"attrPeerDbIds",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrPercentProgress() awscdk.IResolvable {
	var returns awscdk.IResolvable
	_jsii_.Get(
		j,
		"attrPercentProgress",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrPrivateEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrPrivateEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrRefreshableMode() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrRefreshableMode",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrRefreshableStatus() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrRefreshableStatus",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrRemoteDisasterRecoveryConfiguration() awscdk.IResolvable {
	var returns awscdk.IResolvable
	_jsii_.Get(
		j,
		"attrRemoteDisasterRecoveryConfiguration",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrRole() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrRole",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrServiceConsoleUrl() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrServiceConsoleUrl",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrStandbyDb() awscdk.IResolvable {
	var returns awscdk.IResolvable
	_jsii_.Get(
		j,
		"attrStandbyDb",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrStatus() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrStatus",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrStatusReason() *string {
	var returns *string
	_jsii_.Get(
		j,
		"attrStatusReason",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrTotalBackupStorageSizeInGBs() awscdk.IResolvable {
	var returns awscdk.IResolvable
	_jsii_.Get(
		j,
		"attrTotalBackupStorageSizeInGBs",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrUsedDataStorageSizeInGBs() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"attrUsedDataStorageSizeInGBs",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AttrUsedDataStorageSizeInTBs() awscdk.IResolvable {
	var returns awscdk.IResolvable
	_jsii_.Get(
		j,
		"attrUsedDataStorageSizeInTBs",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AutonomousDatabaseRef() *interfacesawsodb.AutonomousDatabaseReference {
	var returns *interfacesawsodb.AutonomousDatabaseReference
	_jsii_.Get(
		j,
		"autonomousDatabaseRef",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) AutonomousMaintenanceScheduleType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"autonomousMaintenanceScheduleType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) BackupRetentionPeriodInDays() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"backupRetentionPeriodInDays",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) ByolComputeCountLimit() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"byolComputeCountLimit",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) CdkTagManager() awscdk.TagManager {
	var returns awscdk.TagManager
	_jsii_.Get(
		j,
		"cdkTagManager",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) CfnOptions() awscdk.ICfnResourceOptions {
	var returns awscdk.ICfnResourceOptions
	_jsii_.Get(
		j,
		"cfnOptions",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) CfnProperties() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"cfnProperties",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) CfnPropertyNames() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"cfnPropertyNames",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) CfnResourceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"cfnResourceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) CharacterSet() *string {
	var returns *string
	_jsii_.Get(
		j,
		"characterSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) ComputeCount() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"computeCount",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) CpuCoreCount() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"cpuCoreCount",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) CustomerContactsToSendToOci() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"customerContactsToSendToOci",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) DatabaseEdition() *string {
	var returns *string
	_jsii_.Get(
		j,
		"databaseEdition",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) DataStorageSizeInGBs() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"dataStorageSizeInGBs",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) DataStorageSizeInTBs() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"dataStorageSizeInTBs",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) DbName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"dbName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) DbToolsDetails() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"dbToolsDetails",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) DbVersion() *string {
	var returns *string
	_jsii_.Get(
		j,
		"dbVersion",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) DbWorkload() *string {
	var returns *string
	_jsii_.Get(
		j,
		"dbWorkload",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) DisplayName() *string {
	var returns *string
	_jsii_.Get(
		j,
		"displayName",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) EncryptionKeyConfiguration() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"encryptionKeyConfiguration",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) EncryptionKeyProvider() *string {
	var returns *string
	_jsii_.Get(
		j,
		"encryptionKeyProvider",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) Env() *interfaces.ResourceEnvironment {
	var returns *interfaces.ResourceEnvironment
	_jsii_.Get(
		j,
		"env",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) IsAutoScalingEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"isAutoScalingEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) IsAutoScalingForStorageEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"isAutoScalingForStorageEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) IsBackupRetentionLocked() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"isBackupRetentionLocked",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) IsLocalDataGuardEnabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"isLocalDataGuardEnabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) IsMtlsConnectionRequired() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"isMtlsConnectionRequired",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) LicenseModel() *string {
	var returns *string
	_jsii_.Get(
		j,
		"licenseModel",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) LocalAdgAutoFailoverMaxDataLossLimit() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"localAdgAutoFailoverMaxDataLossLimit",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) LogicalId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"logicalId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) LongTermBackupSchedule() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"longTermBackupSchedule",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) NcharacterSet() *string {
	var returns *string
	_jsii_.Get(
		j,
		"ncharacterSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) OdbNetworkId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"odbNetworkId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) OpenMode() *string {
	var returns *string
	_jsii_.Get(
		j,
		"openMode",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) PermissionLevel() *string {
	var returns *string
	_jsii_.Get(
		j,
		"permissionLevel",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) PrivateEndpointIp() *string {
	var returns *string
	_jsii_.Get(
		j,
		"privateEndpointIp",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) PrivateEndpointLabel() *string {
	var returns *string
	_jsii_.Get(
		j,
		"privateEndpointLabel",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) Ref() *string {
	var returns *string
	_jsii_.Get(
		j,
		"ref",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) ResourcePoolLeaderId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"resourcePoolLeaderId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) ResourcePoolSummary() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"resourcePoolSummary",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) ScheduledOperations() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"scheduledOperations",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) Source() *string {
	var returns *string
	_jsii_.Get(
		j,
		"source",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) SourceConfiguration() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"sourceConfiguration",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) Stack() awscdk.Stack {
	var returns awscdk.Stack
	_jsii_.Get(
		j,
		"stack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) StandbyAllowlistedIps() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"standbyAllowlistedIps",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) StandbyAllowlistedIpsSource() *string {
	var returns *string
	_jsii_.Get(
		j,
		"standbyAllowlistedIpsSource",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) Tags() *[]*awscdk.CfnTag {
	var returns *[]*awscdk.CfnTag
	_jsii_.Get(
		j,
		"tags",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) UpdatedProperites() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"updatedProperites",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabase) UpdatedProperties() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"updatedProperties",
		&returns,
	)
	return returns
}


// Create a new `AWS::ODB::AutonomousDatabase`.
func NewCfnAutonomousDatabase(scope constructs.Construct, id *string, props *CfnAutonomousDatabaseProps) CfnAutonomousDatabase {
	_init_.Initialize()

	if err := validateNewCfnAutonomousDatabaseParameters(scope, id, props); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnAutonomousDatabase{}

	_jsii_.Create(
		"aws-cdk-lib.aws_odb.CfnAutonomousDatabase",
		[]interface{}{scope, id, props},
		&j,
	)

	return &j
}

// Create a new `AWS::ODB::AutonomousDatabase`.
func NewCfnAutonomousDatabase_Override(c CfnAutonomousDatabase, scope constructs.Construct, id *string, props *CfnAutonomousDatabaseProps) {
	_init_.Initialize()

	_jsii_.Create(
		"aws-cdk-lib.aws_odb.CfnAutonomousDatabase",
		[]interface{}{scope, id, props},
		c,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetAdminPasswordSource(val *string) {
	_jsii_.Set(
		j,
		"adminPasswordSource",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetAdminPasswordSourceConfiguration(val interface{}) {
	if err := j.validateSetAdminPasswordSourceConfigurationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"adminPasswordSourceConfiguration",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetAllowlistedIps(val *[]*string) {
	_jsii_.Set(
		j,
		"allowlistedIps",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetAutonomousMaintenanceScheduleType(val *string) {
	_jsii_.Set(
		j,
		"autonomousMaintenanceScheduleType",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetBackupRetentionPeriodInDays(val *float64) {
	_jsii_.Set(
		j,
		"backupRetentionPeriodInDays",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetByolComputeCountLimit(val *float64) {
	_jsii_.Set(
		j,
		"byolComputeCountLimit",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetCharacterSet(val *string) {
	_jsii_.Set(
		j,
		"characterSet",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetComputeCount(val *float64) {
	_jsii_.Set(
		j,
		"computeCount",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetCpuCoreCount(val *float64) {
	_jsii_.Set(
		j,
		"cpuCoreCount",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetCustomerContactsToSendToOci(val interface{}) {
	if err := j.validateSetCustomerContactsToSendToOciParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"customerContactsToSendToOci",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetDatabaseEdition(val *string) {
	_jsii_.Set(
		j,
		"databaseEdition",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetDataStorageSizeInGBs(val *float64) {
	_jsii_.Set(
		j,
		"dataStorageSizeInGBs",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetDataStorageSizeInTBs(val *float64) {
	_jsii_.Set(
		j,
		"dataStorageSizeInTBs",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetDbName(val *string) {
	_jsii_.Set(
		j,
		"dbName",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetDbToolsDetails(val interface{}) {
	if err := j.validateSetDbToolsDetailsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"dbToolsDetails",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetDbVersion(val *string) {
	_jsii_.Set(
		j,
		"dbVersion",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetDbWorkload(val *string) {
	_jsii_.Set(
		j,
		"dbWorkload",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetDisplayName(val *string) {
	_jsii_.Set(
		j,
		"displayName",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetEncryptionKeyConfiguration(val interface{}) {
	if err := j.validateSetEncryptionKeyConfigurationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"encryptionKeyConfiguration",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetEncryptionKeyProvider(val *string) {
	_jsii_.Set(
		j,
		"encryptionKeyProvider",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetIsAutoScalingEnabled(val interface{}) {
	if err := j.validateSetIsAutoScalingEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"isAutoScalingEnabled",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetIsAutoScalingForStorageEnabled(val interface{}) {
	if err := j.validateSetIsAutoScalingForStorageEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"isAutoScalingForStorageEnabled",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetIsBackupRetentionLocked(val interface{}) {
	if err := j.validateSetIsBackupRetentionLockedParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"isBackupRetentionLocked",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetIsLocalDataGuardEnabled(val interface{}) {
	if err := j.validateSetIsLocalDataGuardEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"isLocalDataGuardEnabled",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetIsMtlsConnectionRequired(val interface{}) {
	if err := j.validateSetIsMtlsConnectionRequiredParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"isMtlsConnectionRequired",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetLicenseModel(val *string) {
	_jsii_.Set(
		j,
		"licenseModel",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetLocalAdgAutoFailoverMaxDataLossLimit(val *float64) {
	_jsii_.Set(
		j,
		"localAdgAutoFailoverMaxDataLossLimit",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetLongTermBackupSchedule(val interface{}) {
	if err := j.validateSetLongTermBackupScheduleParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"longTermBackupSchedule",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetNcharacterSet(val *string) {
	_jsii_.Set(
		j,
		"ncharacterSet",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetOdbNetworkId(val *string) {
	_jsii_.Set(
		j,
		"odbNetworkId",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetOpenMode(val *string) {
	_jsii_.Set(
		j,
		"openMode",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetPermissionLevel(val *string) {
	_jsii_.Set(
		j,
		"permissionLevel",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetPrivateEndpointIp(val *string) {
	_jsii_.Set(
		j,
		"privateEndpointIp",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetPrivateEndpointLabel(val *string) {
	_jsii_.Set(
		j,
		"privateEndpointLabel",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetResourcePoolLeaderId(val *string) {
	_jsii_.Set(
		j,
		"resourcePoolLeaderId",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetResourcePoolSummary(val interface{}) {
	if err := j.validateSetResourcePoolSummaryParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"resourcePoolSummary",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetScheduledOperations(val interface{}) {
	if err := j.validateSetScheduledOperationsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"scheduledOperations",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetSource(val *string) {
	_jsii_.Set(
		j,
		"source",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetSourceConfiguration(val interface{}) {
	if err := j.validateSetSourceConfigurationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"sourceConfiguration",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetStandbyAllowlistedIps(val *[]*string) {
	_jsii_.Set(
		j,
		"standbyAllowlistedIps",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetStandbyAllowlistedIpsSource(val *string) {
	_jsii_.Set(
		j,
		"standbyAllowlistedIpsSource",
		val,
	)
}

func (j *jsiiProxy_CfnAutonomousDatabase)SetTags(val *[]*awscdk.CfnTag) {
	if err := j.validateSetTagsParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"tags",
		val,
	)
}

func CfnAutonomousDatabase_ArnForAutonomousDatabase(resource interfacesawsodb.IAutonomousDatabaseRef) *string {
	_init_.Initialize()

	if err := validateCfnAutonomousDatabase_ArnForAutonomousDatabaseParameters(resource); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_odb.CfnAutonomousDatabase",
		"arnForAutonomousDatabase",
		[]interface{}{resource},
		&returns,
	)

	return returns
}

// Checks whether the given object is a CfnAutonomousDatabase.
func CfnAutonomousDatabase_IsCfnAutonomousDatabase(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnAutonomousDatabase_IsCfnAutonomousDatabaseParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_odb.CfnAutonomousDatabase",
		"isCfnAutonomousDatabase",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Returns `true` if a construct is a stack element (i.e. part of the synthesized cloudformation template).
//
// Uses duck-typing instead of `instanceof` to allow stack elements from different
// versions of this library to be included in the same stack.
//
// Returns: The construct as a stack element or undefined if it is not a stack element.
func CfnAutonomousDatabase_IsCfnElement(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnAutonomousDatabase_IsCfnElementParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_odb.CfnAutonomousDatabase",
		"isCfnElement",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Check whether the given object is a CfnResource.
func CfnAutonomousDatabase_IsCfnResource(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnAutonomousDatabase_IsCfnResourceParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_odb.CfnAutonomousDatabase",
		"isCfnResource",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Checks if `x` is a construct.
//
// Use this method instead of `instanceof` to properly detect `Construct`
// instances, even when the construct library is symlinked.
//
// Explanation: in JavaScript, multiple copies of the `constructs` library on
// disk are seen as independent, completely different libraries. As a
// consequence, the class `Construct` in each copy of the `constructs` library
// is seen as a different class, and an instance of one class will not test as
// `instanceof` the other class. `npm install` will not create installations
// like this, but users may manually symlink construct libraries together or
// use a monorepo tool: in those cases, multiple copies of the `constructs`
// library can be accidentally installed, and `instanceof` will behave
// unpredictably. It is safest to avoid using `instanceof`, and using
// this type-testing method instead.
//
// Returns: true if `x` is an object created from a class which extends `Construct`.
func CfnAutonomousDatabase_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnAutonomousDatabase_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_odb.CfnAutonomousDatabase",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnAutonomousDatabase_CFN_RESOURCE_TYPE_NAME() *string {
	_init_.Initialize()
	var returns *string
	_jsii_.StaticGet(
		"aws-cdk-lib.aws_odb.CfnAutonomousDatabase",
		"CFN_RESOURCE_TYPE_NAME",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnAutonomousDatabase) AddDeletionOverride(path *string) {
	if err := c.validateAddDeletionOverrideParameters(path); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDeletionOverride",
		[]interface{}{path},
	)
}

func (c *jsiiProxy_CfnAutonomousDatabase) AddDependency(target awscdk.CfnResource) {
	if err := c.validateAddDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnAutonomousDatabase) AddDependsOn(target awscdk.CfnResource) {
	if err := c.validateAddDependsOnParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addDependsOn",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnAutonomousDatabase) AddMetadata(key *string, value interface{}) {
	if err := c.validateAddMetadataParameters(key, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addMetadata",
		[]interface{}{key, value},
	)
}

func (c *jsiiProxy_CfnAutonomousDatabase) AddOverride(path *string, value interface{}) {
	if err := c.validateAddOverrideParameters(path, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addOverride",
		[]interface{}{path, value},
	)
}

func (c *jsiiProxy_CfnAutonomousDatabase) AddPropertyDeletionOverride(propertyPath *string) {
	if err := c.validateAddPropertyDeletionOverrideParameters(propertyPath); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addPropertyDeletionOverride",
		[]interface{}{propertyPath},
	)
}

func (c *jsiiProxy_CfnAutonomousDatabase) AddPropertyOverride(propertyPath *string, value interface{}) {
	if err := c.validateAddPropertyOverrideParameters(propertyPath, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addPropertyOverride",
		[]interface{}{propertyPath, value},
	)
}

func (c *jsiiProxy_CfnAutonomousDatabase) AddResourceDependency(target awscdk.CfnResource, reason *string) {
	if err := c.validateAddResourceDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"addResourceDependency",
		[]interface{}{target, reason},
	)
}

func (c *jsiiProxy_CfnAutonomousDatabase) ApplyCrossStackReferenceStrength(strength awscdk.ReferenceStrength) {
	if err := c.validateApplyCrossStackReferenceStrengthParameters(strength); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyCrossStackReferenceStrength",
		[]interface{}{strength},
	)
}

func (c *jsiiProxy_CfnAutonomousDatabase) ApplyRemovalPolicy(policy awscdk.RemovalPolicy, options *awscdk.RemovalPolicyOptions) {
	if err := c.validateApplyRemovalPolicyParameters(options); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyRemovalPolicy",
		[]interface{}{policy, options},
	)
}

func (c *jsiiProxy_CfnAutonomousDatabase) CfnPropertyName(cdkPropertyName *string) *string {
	if err := c.validateCfnPropertyNameParameters(cdkPropertyName); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		c,
		"cfnPropertyName",
		[]interface{}{cdkPropertyName},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnAutonomousDatabase) GetAtt(attributeName *string, typeHint awscdk.ResolutionTypeHint) awscdk.Reference {
	if err := c.validateGetAttParameters(attributeName); err != nil {
		panic(err)
	}
	var returns awscdk.Reference

	_jsii_.Invoke(
		c,
		"getAtt",
		[]interface{}{attributeName, typeHint},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnAutonomousDatabase) GetMetadata(key *string) interface{} {
	if err := c.validateGetMetadataParameters(key); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		c,
		"getMetadata",
		[]interface{}{key},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnAutonomousDatabase) Inspect(inspector awscdk.TreeInspector) {
	if err := c.validateInspectParameters(inspector); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"inspect",
		[]interface{}{inspector},
	)
}

func (c *jsiiProxy_CfnAutonomousDatabase) ObtainDependencies() *[]interface{} {
	var returns *[]interface{}

	_jsii_.Invoke(
		c,
		"obtainDependencies",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnAutonomousDatabase) OverrideLogicalId(newLogicalId *string) {
	if err := c.validateOverrideLogicalIdParameters(newLogicalId); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"overrideLogicalId",
		[]interface{}{newLogicalId},
	)
}

func (c *jsiiProxy_CfnAutonomousDatabase) RemoveDependency(target awscdk.CfnResource) {
	if err := c.validateRemoveDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"removeDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnAutonomousDatabase) RemoveResourceDependency(target awscdk.CfnResource) {
	if err := c.validateRemoveResourceDependencyParameters(target); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"removeResourceDependency",
		[]interface{}{target},
	)
}

func (c *jsiiProxy_CfnAutonomousDatabase) RenderProperties(props *map[string]interface{}) *map[string]interface{} {
	if err := c.validateRenderPropertiesParameters(props); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		c,
		"renderProperties",
		[]interface{}{props},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnAutonomousDatabase) ReplaceDependency(target awscdk.CfnResource, newTarget awscdk.CfnResource) {
	if err := c.validateReplaceDependencyParameters(target, newTarget); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"replaceDependency",
		[]interface{}{target, newTarget},
	)
}

func (c *jsiiProxy_CfnAutonomousDatabase) ShouldSynthesize() *bool {
	var returns *bool

	_jsii_.Invoke(
		c,
		"shouldSynthesize",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnAutonomousDatabase) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		c,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CfnAutonomousDatabase) ValidateProperties(_properties interface{}) {
	if err := c.validateValidatePropertiesParameters(_properties); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"validateProperties",
		[]interface{}{_properties},
	)
}

func (c *jsiiProxy_CfnAutonomousDatabase) With(mixins ...constructs.IMixin) constructs.IConstruct {
	args := []interface{}{}
	for _, a := range mixins {
		args = append(args, a)
	}

	var returns constructs.IConstruct

	_jsii_.Invoke(
		c,
		"with",
		args,
		&returns,
	)

	return returns
}

