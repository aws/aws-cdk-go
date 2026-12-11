package awsiot

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsiot/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// A topic rule destination.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnTopicRuleDestinationPropsMixin := awscdkcfnpropertymixins.Aws_iot.NewCfnTopicRuleDestinationPropsMixin(&CfnTopicRuleDestinationMixinProps{
//   	HttpUrlProperties: &HttpUrlDestinationSummaryProperty{
//   		ConfirmationUrl: jsii.String("confirmationUrl"),
//   	},
//   	InfluxDbProperties: &InfluxDBDestinationPropertiesProperty{
//   		Endpoint: jsii.String("endpoint"),
//   		InfluxDbVersion: jsii.String("influxDbVersion"),
//   		SecretId: jsii.String("secretId"),
//   		SecretKey: jsii.String("secretKey"),
//   		SecretType: jsii.String("secretType"),
//   	},
//   	Status: jsii.String("status"),
//   	VpcProperties: &VpcDestinationPropertiesProperty{
//   		RoleArn: jsii.String("roleArn"),
//   		SecurityGroups: &[]*string{
//   			jsii.String("securityGroups"),
//   		},
//   		SubnetIds: &[]*string{
//   			jsii.String("subnetIds"),
//   		},
//   		VpcId: jsii.String("vpcId"),
//   	},
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-iot-topicruledestination.html
//
type CfnTopicRuleDestinationPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnTopicRuleDestinationMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnTopicRuleDestinationPropsMixin
type jsiiProxy_CfnTopicRuleDestinationPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnTopicRuleDestinationPropsMixin) Props() *CfnTopicRuleDestinationMixinProps {
	var returns *CfnTopicRuleDestinationMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnTopicRuleDestinationPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::IoT::TopicRuleDestination`.
func NewCfnTopicRuleDestinationPropsMixin(props *CfnTopicRuleDestinationMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnTopicRuleDestinationPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnTopicRuleDestinationPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnTopicRuleDestinationPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_iot.CfnTopicRuleDestinationPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::IoT::TopicRuleDestination`.
func NewCfnTopicRuleDestinationPropsMixin_Override(c CfnTopicRuleDestinationPropsMixin, props *CfnTopicRuleDestinationMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_iot.CfnTopicRuleDestinationPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnTopicRuleDestinationPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnTopicRuleDestinationPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_iot.CfnTopicRuleDestinationPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnTopicRuleDestinationPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_iot.CfnTopicRuleDestinationPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnTopicRuleDestinationPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnTopicRuleDestinationPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

