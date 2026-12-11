package awsodb

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsodb/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// A backup of an Oracle Database@AWS Autonomous Database.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnAutonomousDatabaseBackupPropsMixin := awscdkcfnpropertymixins.Aws_odb.NewCfnAutonomousDatabaseBackupPropsMixin(&CfnAutonomousDatabaseBackupMixinProps{
//   	AutonomousDatabaseId: jsii.String("autonomousDatabaseId"),
//   	DisplayName: jsii.String("displayName"),
//   	RetentionPeriodInDays: jsii.Number(123),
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabasebackup.html
//
type CfnAutonomousDatabaseBackupPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnAutonomousDatabaseBackupMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnAutonomousDatabaseBackupPropsMixin
type jsiiProxy_CfnAutonomousDatabaseBackupPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnAutonomousDatabaseBackupPropsMixin) Props() *CfnAutonomousDatabaseBackupMixinProps {
	var returns *CfnAutonomousDatabaseBackupMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAutonomousDatabaseBackupPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::ODB::AutonomousDatabaseBackup`.
func NewCfnAutonomousDatabaseBackupPropsMixin(props *CfnAutonomousDatabaseBackupMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnAutonomousDatabaseBackupPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnAutonomousDatabaseBackupPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnAutonomousDatabaseBackupPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnAutonomousDatabaseBackupPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::ODB::AutonomousDatabaseBackup`.
func NewCfnAutonomousDatabaseBackupPropsMixin_Override(c CfnAutonomousDatabaseBackupPropsMixin, props *CfnAutonomousDatabaseBackupMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnAutonomousDatabaseBackupPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnAutonomousDatabaseBackupPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnAutonomousDatabaseBackupPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnAutonomousDatabaseBackupPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnAutonomousDatabaseBackupPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnAutonomousDatabaseBackupPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnAutonomousDatabaseBackupPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnAutonomousDatabaseBackupPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

