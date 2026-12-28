package awsbackupexternal

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsbackupexternal/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Resource Type definition for AWS::BackupExternal::ResourceTarget.
//
// An individual backup target (e.g. a VMware VM, database, or filesystem) discovered under a resource provider. Targets are discovered by a provider, not created directly; this type adopts an existing target by its Arn to manage its configuration and tags through CloudFormation.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnResourceTargetPropsMixin := awscdkcfnpropertymixins.Aws_backupexternal.NewCfnResourceTargetPropsMixin(&CfnResourceTargetMixinProps{
//   	Arn: jsii.String("arn"),
//   	Name: jsii.String("name"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	TargetConfiguration: &ResourceTargetConfigurationProperty{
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
//   	TargetConfigurationSource: jsii.String("targetConfigurationSource"),
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-backupexternal-resourcetarget.html
//
type CfnResourceTargetPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnResourceTargetMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnResourceTargetPropsMixin
type jsiiProxy_CfnResourceTargetPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnResourceTargetPropsMixin) Props() *CfnResourceTargetMixinProps {
	var returns *CfnResourceTargetMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnResourceTargetPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::BackupExternal::ResourceTarget`.
func NewCfnResourceTargetPropsMixin(props *CfnResourceTargetMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnResourceTargetPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnResourceTargetPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnResourceTargetPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnResourceTargetPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::BackupExternal::ResourceTarget`.
func NewCfnResourceTargetPropsMixin_Override(c CfnResourceTargetPropsMixin, props *CfnResourceTargetMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnResourceTargetPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnResourceTargetPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnResourceTargetPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnResourceTargetPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnResourceTargetPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnResourceTargetPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnResourceTargetPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnResourceTargetPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

