package awsiotsitewise

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsiotsitewise/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Resource schema for AWS::IoTSiteWise::Task.
//
// A task defines a reusable containerized compute workload that can be referenced by one or more pipeline compute nodes.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnTaskPropsMixin := awscdkcfnpropertymixins.Aws_iotsitewise.NewCfnTaskPropsMixin(&CfnTaskMixinProps{
//   	Description: jsii.String("description"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	TaskConfiguration: &TaskConfigurationProperty{
//   		ContainerTaskConfiguration: &ContainerTaskConfigurationProperty{
//   			Command: &[]*string{
//   				jsii.String("command"),
//   			},
//   			EcrUri: jsii.String("ecrUri"),
//   			EnvironmentVariables: map[string]*string{
//   				"environmentVariablesKey": jsii.String("environmentVariables"),
//   			},
//   			EphemeralStorageConfiguration: &EphemeralStorageConfigurationProperty{
//   				StorageClass: jsii.String("storageClass"),
//   				StorageSizeInGiB: jsii.Number(123),
//   			},
//   			Mounts: &[]interface{}{
//   				&MountProperty{
//   					Name: jsii.String("name"),
//   					RelativePath: jsii.String("relativePath"),
//   					Source: &MountSourceProperty{
//   						S3AccessPoint: &S3AccessPointSourceProperty{
//   							AccessPointArn: jsii.String("accessPointArn"),
//   							Prefix: jsii.String("prefix"),
//   						},
//   					},
//   					StorageType: jsii.String("storageType"),
//   				},
//   			},
//   			ProcessingType: jsii.String("processingType"),
//   			ProcessingUnit: jsii.String("processingUnit"),
//   			TaskExecutionRole: jsii.String("taskExecutionRole"),
//   			TimeoutSeconds: jsii.Number(123),
//   		},
//   	},
//   	TaskName: jsii.String("taskName"),
//   	WorkspaceName: jsii.String("workspaceName"),
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-iotsitewise-task.html
//
type CfnTaskPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnTaskMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnTaskPropsMixin
type jsiiProxy_CfnTaskPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnTaskPropsMixin) Props() *CfnTaskMixinProps {
	var returns *CfnTaskMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnTaskPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::IoTSiteWise::Task`.
func NewCfnTaskPropsMixin(props *CfnTaskMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnTaskPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnTaskPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnTaskPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_iotsitewise.CfnTaskPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::IoTSiteWise::Task`.
func NewCfnTaskPropsMixin_Override(c CfnTaskPropsMixin, props *CfnTaskMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_iotsitewise.CfnTaskPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnTaskPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnTaskPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_iotsitewise.CfnTaskPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnTaskPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_iotsitewise.CfnTaskPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnTaskPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnTaskPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

