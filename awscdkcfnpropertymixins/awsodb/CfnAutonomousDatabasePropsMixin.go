package awsodb

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsodb/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// The AWS::ODB::AutonomousDatabase resource creates an Oracle Database@AWS Autonomous Database.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnAutonomousDatabasePropsMixin := awscdkcfnpropertymixins.Aws_odb.NewCfnAutonomousDatabasePropsMixin(&CfnAutonomousDatabaseMixinProps{
//   	AdminPasswordSource: jsii.String("adminPasswordSource"),
//   	AdminPasswordSourceConfiguration: &AdminPasswordSourceConfigurationProperty{
//   		ExternalIdType: jsii.String("externalIdType"),
//   		IamRoleArn: jsii.String("iamRoleArn"),
//   		SecretArn: jsii.String("secretArn"),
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
//   			ScheduledStartTime: jsii.String("scheduledStartTime"),
//   			ScheduledStopTime: jsii.String("scheduledStopTime"),
//   		},
//   	},
//   	Source: jsii.String("source"),
//   	SourceConfiguration: &SourceConfigurationProperty{
//   		CloneToRefreshable: &CloneToRefreshableConfigurationProperty{
//   			AutoRefreshFrequencyInSeconds: jsii.Number(123),
//   			AutoRefreshPointLagInSeconds: jsii.Number(123),
//   			CloneType: jsii.String("cloneType"),
//   			OpenMode: jsii.String("openMode"),
//   			RefreshableMode: jsii.String("refreshableMode"),
//   			SourceAutonomousDatabaseId: jsii.String("sourceAutonomousDatabaseId"),
//   			TimeOfAutoRefreshStart: jsii.String("timeOfAutoRefreshStart"),
//   		},
//   		CrossRegionDataGuard: &CrossRegionDataGuardConfigurationProperty{
//   			SourceAutonomousDatabaseArn: jsii.String("sourceAutonomousDatabaseArn"),
//   		},
//   		CrossRegionDisasterRecovery: &CrossRegionDisasterRecoveryConfigurationProperty{
//   			IsReplicateAutomaticBackups: jsii.Boolean(false),
//   			RemoteDisasterRecoveryType: jsii.String("remoteDisasterRecoveryType"),
//   			SourceAutonomousDatabaseArn: jsii.String("sourceAutonomousDatabaseArn"),
//   		},
//   		DatabaseClone: &DatabaseCloneConfigurationProperty{
//   			CloneType: jsii.String("cloneType"),
//   			SourceAutonomousDatabaseId: jsii.String("sourceAutonomousDatabaseId"),
//   		},
//   		PointInTimeRestore: &PointInTimeRestoreConfigurationProperty{
//   			CloneTableSpaceList: &[]interface{}{
//   				jsii.Number(123),
//   			},
//   			CloneType: jsii.String("cloneType"),
//   			SourceAutonomousDatabaseId: jsii.String("sourceAutonomousDatabaseId"),
//   			Timestamp: jsii.String("timestamp"),
//   			UseLatestAvailableBackupTimestamp: jsii.Boolean(false),
//   		},
//   		RestoreFromBackup: &RestoreFromBackupConfigurationProperty{
//   			AutonomousDatabaseBackupId: jsii.String("autonomousDatabaseBackupId"),
//   			CloneTableSpaceList: &[]interface{}{
//   				jsii.Number(123),
//   			},
//   			CloneType: jsii.String("cloneType"),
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
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html
//
type CfnAutonomousDatabasePropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnAutonomousDatabaseMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnAutonomousDatabasePropsMixin
type jsiiProxy_CfnAutonomousDatabasePropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnAutonomousDatabasePropsMixin) Props() *CfnAutonomousDatabaseMixinProps {
	var returns *CfnAutonomousDatabaseMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabasePropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::ODB::AutonomousDatabase`.
func NewCfnAutonomousDatabasePropsMixin(props *CfnAutonomousDatabaseMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnAutonomousDatabasePropsMixin {
	_init_.Initialize()

	if err := validateNewCfnAutonomousDatabasePropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnAutonomousDatabasePropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnAutonomousDatabasePropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::ODB::AutonomousDatabase`.
func NewCfnAutonomousDatabasePropsMixin_Override(c CfnAutonomousDatabasePropsMixin, props *CfnAutonomousDatabaseMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnAutonomousDatabasePropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnAutonomousDatabasePropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnAutonomousDatabasePropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnAutonomousDatabasePropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnAutonomousDatabasePropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnAutonomousDatabasePropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnAutonomousDatabasePropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnAutonomousDatabasePropsMixin) Supports(construct constructs.IConstruct) *bool {
	if err := c.validateSupportsParameters(construct); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.Invoke(
		c,
		"supports",
		[]interface{}{construct},
		&returns,
	)

	return returns
}

