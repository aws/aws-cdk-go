package awsbackupexternal

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsbackupexternal/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Resource Type definition for AWS::BackupExternal::ResourceProvider.
//
// An AWS Backup external resource provider: a resource (e.g. a VMware vCenter) that an appliance connects to in order to discover and back up resource targets.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnResourceProviderPropsMixin := awscdkcfnpropertymixins.Aws_backupexternal.NewCfnResourceProviderPropsMixin(&CfnResourceProviderMixinProps{
//   	ApplianceArn: jsii.String("applianceArn"),
//   	AutoDeleteNotFoundTargetsAfterDays: jsii.Number(123),
//   	Name: jsii.String("name"),
//   	ProviderConfiguration: &ResourceProviderConfigurationProperty{
//   		MssqlServer: &MssqlServerConfigurationProperty{
//   			Endpoint: jsii.String("endpoint"),
//   		},
//   		NasShare: &NasShareConfigurationProperty{
//   			Protocol: jsii.String("protocol"),
//   			SharePath: jsii.String("sharePath"),
//   		},
//   		OracledbCluster: &OracledbClusterConfigurationProperty{
//   			AlternativeEndpoint: jsii.String("alternativeEndpoint"),
//   			Endpoint: jsii.String("endpoint"),
//   		},
//   		OracledbServer: &OracledbServerConfigurationProperty{
//   			Endpoint: jsii.String("endpoint"),
//   		},
//   		ServerHost: &ServerHostConfigurationProperty{
//   			Endpoint: jsii.String("endpoint"),
//   		},
//   		VmwareEsxi: &VmwareEsxiConfigurationProperty{
//   			Endpoint: jsii.String("endpoint"),
//   			MaxConcurrentStreamsPerDatastore: jsii.Number(123),
//   			MinFreeDatastoreSpaceForBackupGb: jsii.Number(123),
//   			MinFreeDatastoreSpaceForBackupPercentage: jsii.Number(123),
//   		},
//   		VmwareVcenter: &VmwareVcenterConfigurationProperty{
//   			Endpoint: jsii.String("endpoint"),
//   			MaxConcurrentStreamsPerDatastore: jsii.Number(123),
//   			MaxConcurrentVmBackups: jsii.Number(123),
//   			MinFreeDatastoreSpaceForBackupGb: jsii.Number(123),
//   			MinFreeDatastoreSpaceForBackupPercentage: jsii.Number(123),
//   		},
//   	},
//   	ProviderType: jsii.String("providerType"),
//   	SecretConfigurationArn: jsii.String("secretConfigurationArn"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	TargetConfiguration: &ResourceTargetConfigurationsProperty{
//   		MssqlDatabase: &MssqlDatabaseTargetConfigurationProperty{
//   			BackupStreamCount: jsii.Number(123),
//   			FullBackupAfterDays: jsii.Number(123),
//   			FullBackupAfterScheduleExpression: jsii.String("fullBackupAfterScheduleExpression"),
//   			IsCopyOnlyFull: jsii.Boolean(false),
//   			LogBackupFrequencyInMinutes: jsii.Number(123),
//   		},
//   		NasFilesystem: &NasFilesystemTargetConfigurationProperty{
//   			AllowUnencryptedDataTransfer: jsii.Boolean(false),
//   		},
//   		OracledbDatabase: &OracledbDatabaseTargetConfigurationProperty{
//   			BackupChannelCount: jsii.Number(123),
//   			BackupNodeHostName: jsii.String("backupNodeHostName"),
//   			FullBackupAfterDays: jsii.Number(123),
//   			FullBackupAfterScheduleExpression: jsii.String("fullBackupAfterScheduleExpression"),
//   			LogBackupFrequencyInMinutes: jsii.Number(123),
//   			LogRetentionOnHostInHours: jsii.Number(123),
//   		},
//   		ServerFilesystem: &ServerFilesystemTargetConfigurationProperty{
//   			BackupConsistency: jsii.String("backupConsistency"),
//   			PostBackupScript: &PostBackupScriptProperty{
//   				ScriptParams: jsii.String("scriptParams"),
//   				ScriptPath: jsii.String("scriptPath"),
//   				TimeoutInMinutes: jsii.Number(123),
//   			},
//   			PreBackupScript: &PreBackupScriptProperty{
//   				ContinueBackupOnScriptFailure: jsii.Boolean(false),
//   				ScriptParams: jsii.String("scriptParams"),
//   				ScriptPath: jsii.String("scriptPath"),
//   				TimeoutInMinutes: jsii.Number(123),
//   			},
//   		},
//   		VmwareVm: &VmwareVmTargetConfigurationProperty{
//   			BackupConsistency: jsii.String("backupConsistency"),
//   		},
//   	},
//   	TargetTagKeysToSync: &[]*string{
//   		jsii.String("targetTagKeysToSync"),
//   	},
//   	TargetTagsOnCreate: &[]interface{}{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-backupexternal-resourceprovider.html
//
type CfnResourceProviderPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnResourceProviderMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnResourceProviderPropsMixin
type jsiiProxy_CfnResourceProviderPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnResourceProviderPropsMixin) Props() *CfnResourceProviderMixinProps {
	var returns *CfnResourceProviderMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnResourceProviderPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::BackupExternal::ResourceProvider`.
func NewCfnResourceProviderPropsMixin(props *CfnResourceProviderMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnResourceProviderPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnResourceProviderPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnResourceProviderPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnResourceProviderPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::BackupExternal::ResourceProvider`.
func NewCfnResourceProviderPropsMixin_Override(c CfnResourceProviderPropsMixin, props *CfnResourceProviderMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnResourceProviderPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnResourceProviderPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnResourceProviderPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnResourceProviderPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnResourceProviderPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnResourceProviderPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnResourceProviderPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnResourceProviderPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

