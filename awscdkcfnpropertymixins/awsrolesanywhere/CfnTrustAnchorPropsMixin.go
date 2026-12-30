package awsrolesanywhere

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsrolesanywhere/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates a TrustAnchor.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnTrustAnchorPropsMixin := awscdkcfnpropertymixins.Aws_rolesanywhere.NewCfnTrustAnchorPropsMixin(&CfnTrustAnchorMixinProps{
//   	AliasName: jsii.String("aliasName"),
//   	CrlDpRevocationEnabled: jsii.Boolean(false),
//   	Enabled: jsii.Boolean(false),
//   	Name: jsii.String("name"),
//   	NotificationSettings: &[]interface{}{
//   		&NotificationSettingProperty{
//   			Channel: jsii.String("channel"),
//   			Enabled: jsii.Boolean(false),
//   			Event: jsii.String("event"),
//   			Threshold: jsii.Number(123),
//   		},
//   	},
//   	Source: &SourceProperty{
//   		SourceData: &SourceDataProperty{
//   			AcmPcaArn: jsii.String("acmPcaArn"),
//   			X509CertificateData: jsii.String("x509CertificateData"),
//   		},
//   		SourceType: jsii.String("sourceType"),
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rolesanywhere-trustanchor.html
//
type CfnTrustAnchorPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnTrustAnchorMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnTrustAnchorPropsMixin
type jsiiProxy_CfnTrustAnchorPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnTrustAnchorPropsMixin) Props() *CfnTrustAnchorMixinProps {
	var returns *CfnTrustAnchorMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnTrustAnchorPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::RolesAnywhere::TrustAnchor`.
func NewCfnTrustAnchorPropsMixin(props *CfnTrustAnchorMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnTrustAnchorPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnTrustAnchorPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnTrustAnchorPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_rolesanywhere.CfnTrustAnchorPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::RolesAnywhere::TrustAnchor`.
func NewCfnTrustAnchorPropsMixin_Override(c CfnTrustAnchorPropsMixin, props *CfnTrustAnchorMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_rolesanywhere.CfnTrustAnchorPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnTrustAnchorPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnTrustAnchorPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_rolesanywhere.CfnTrustAnchorPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnTrustAnchorPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_rolesanywhere.CfnTrustAnchorPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnTrustAnchorPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnTrustAnchorPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

