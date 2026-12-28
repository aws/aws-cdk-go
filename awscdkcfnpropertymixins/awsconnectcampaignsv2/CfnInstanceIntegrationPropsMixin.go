package awsconnectcampaignsv2

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsconnectcampaignsv2/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Resource Type definition for AWS::ConnectCampaignsV2::InstanceIntegration.
//
// Associates a single integration (Customer Profiles, Q in Connect, or Lambda) with an Amazon Connect instance for Outbound Campaigns. One resource models one integration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnInstanceIntegrationPropsMixin := awscdkcfnpropertymixins.Aws_connectcampaignsv2.NewCfnInstanceIntegrationPropsMixin(&CfnInstanceIntegrationMixinProps{
//   	ConnectInstanceId: jsii.String("connectInstanceId"),
//   	IntegrationArn: jsii.String("integrationArn"),
//   	IntegrationType: jsii.String("integrationType"),
//   	ObjectTypeNames: map[string]*string{
//   		"objectTypeNamesKey": jsii.String("objectTypeNames"),
//   	},
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-connectcampaignsv2-instanceintegration.html
//
type CfnInstanceIntegrationPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnInstanceIntegrationMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnInstanceIntegrationPropsMixin
type jsiiProxy_CfnInstanceIntegrationPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnInstanceIntegrationPropsMixin) Props() *CfnInstanceIntegrationMixinProps {
	var returns *CfnInstanceIntegrationMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnInstanceIntegrationPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::ConnectCampaignsV2::InstanceIntegration`.
func NewCfnInstanceIntegrationPropsMixin(props *CfnInstanceIntegrationMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnInstanceIntegrationPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnInstanceIntegrationPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnInstanceIntegrationPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_connectcampaignsv2.CfnInstanceIntegrationPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::ConnectCampaignsV2::InstanceIntegration`.
func NewCfnInstanceIntegrationPropsMixin_Override(c CfnInstanceIntegrationPropsMixin, props *CfnInstanceIntegrationMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_connectcampaignsv2.CfnInstanceIntegrationPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnInstanceIntegrationPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnInstanceIntegrationPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_connectcampaignsv2.CfnInstanceIntegrationPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnInstanceIntegrationPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_connectcampaignsv2.CfnInstanceIntegrationPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnInstanceIntegrationPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnInstanceIntegrationPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

