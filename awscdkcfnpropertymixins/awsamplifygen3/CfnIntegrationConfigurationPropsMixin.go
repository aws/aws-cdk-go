package awsamplifygen3

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsamplifygen3/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Resource Type definition for AWS::AmplifyGen3::IntegrationConfiguration.
//
// An integration configuration describes a resource, such as an Amazon S3 bucket, an Amazon Aurora DSQL cluster or an Amazon Bedrock model, that AWS Amplify Gen 3 apps can connect to.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnIntegrationConfigurationPropsMixin := awscdkcfnpropertymixins.Aws_amplifygen3.NewCfnIntegrationConfigurationPropsMixin(&CfnIntegrationConfigurationMixinProps{
//   	EnvironmentVariables: &[]interface{}{
//   		&EnvironmentVariableProperty{
//   			Key: jsii.String("key"),
//   			KeyOverride: jsii.String("keyOverride"),
//   			Type: jsii.String("type"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	IntegrationName: jsii.String("integrationName"),
//   	IntegrationTypeId: jsii.String("integrationTypeId"),
//   	ResourceConfiguration: &ResourceConfigurationProperty{
//   		Bedrock: &BedrockConfigurationProperty{
//   			ModelId: jsii.String("modelId"),
//   			RegionName: jsii.String("regionName"),
//   		},
//   		Custom: &CustomConfigurationProperty{
//   			ResourceArn: jsii.String("resourceArn"),
//   		},
//   		Dsql: &DsqlConfigurationProperty{
//   			ClusterArn: jsii.String("clusterArn"),
//   			DatabaseUser: jsii.String("databaseUser"),
//   		},
//   		S3: &S3ConfigurationProperty{
//   			BucketArn: jsii.String("bucketArn"),
//   		},
//   	},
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-amplifygen3-integrationconfiguration.html
//
type CfnIntegrationConfigurationPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnIntegrationConfigurationMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnIntegrationConfigurationPropsMixin
type jsiiProxy_CfnIntegrationConfigurationPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnIntegrationConfigurationPropsMixin) Props() *CfnIntegrationConfigurationMixinProps {
	var returns *CfnIntegrationConfigurationMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnIntegrationConfigurationPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::AmplifyGen3::IntegrationConfiguration`.
func NewCfnIntegrationConfigurationPropsMixin(props *CfnIntegrationConfigurationMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnIntegrationConfigurationPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnIntegrationConfigurationPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnIntegrationConfigurationPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnIntegrationConfigurationPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::AmplifyGen3::IntegrationConfiguration`.
func NewCfnIntegrationConfigurationPropsMixin_Override(c CfnIntegrationConfigurationPropsMixin, props *CfnIntegrationConfigurationMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnIntegrationConfigurationPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnIntegrationConfigurationPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnIntegrationConfigurationPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnIntegrationConfigurationPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnIntegrationConfigurationPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnIntegrationConfigurationPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnIntegrationConfigurationPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnIntegrationConfigurationPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

