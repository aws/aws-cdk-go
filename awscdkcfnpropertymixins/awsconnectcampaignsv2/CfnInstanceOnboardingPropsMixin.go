package awsconnectcampaignsv2

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsconnectcampaignsv2/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Resource Type definition for AWS::ConnectCampaignsV2::InstanceOnboarding.
//
// Onboards an Amazon Connect instance to Outbound Campaigns, making it ready to host campaigns.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnInstanceOnboardingPropsMixin := awscdkcfnpropertymixins.Aws_connectcampaignsv2.NewCfnInstanceOnboardingPropsMixin(&CfnInstanceOnboardingMixinProps{
//   	ConnectInstanceId: jsii.String("connectInstanceId"),
//   	EncryptionConfig: &EncryptionConfigProperty{
//   		Enabled: jsii.Boolean(false),
//   		EncryptionType: jsii.String("encryptionType"),
//   		KeyArn: jsii.String("keyArn"),
//   	},
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-connectcampaignsv2-instanceonboarding.html
//
type CfnInstanceOnboardingPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnInstanceOnboardingMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnInstanceOnboardingPropsMixin
type jsiiProxy_CfnInstanceOnboardingPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnInstanceOnboardingPropsMixin) Props() *CfnInstanceOnboardingMixinProps {
	var returns *CfnInstanceOnboardingMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnInstanceOnboardingPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::ConnectCampaignsV2::InstanceOnboarding`.
func NewCfnInstanceOnboardingPropsMixin(props *CfnInstanceOnboardingMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnInstanceOnboardingPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnInstanceOnboardingPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnInstanceOnboardingPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_connectcampaignsv2.CfnInstanceOnboardingPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::ConnectCampaignsV2::InstanceOnboarding`.
func NewCfnInstanceOnboardingPropsMixin_Override(c CfnInstanceOnboardingPropsMixin, props *CfnInstanceOnboardingMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_connectcampaignsv2.CfnInstanceOnboardingPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnInstanceOnboardingPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnInstanceOnboardingPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_connectcampaignsv2.CfnInstanceOnboardingPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnInstanceOnboardingPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_connectcampaignsv2.CfnInstanceOnboardingPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnInstanceOnboardingPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnInstanceOnboardingPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

