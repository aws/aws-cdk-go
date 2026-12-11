package awsapiportal

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsapiportal/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Resource Type definition for AWS::APIPortal::PortalPublication.
//
// Drives the publish/unpublish lifecycle of an AWS::APIPortal::Portal. A separate resource keyed on PortalArn with a customer-controlled ChangeToken as the change-trigger. Customers may set ChangeToken to a literal value, a CFN parameter (manual republish), or a Fn::Sub-composed string referencing dependent resources' UpdatedAt attributes (auto-republish through CFN's dependency graph).
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnPortalPublicationPropsMixin := awscdkcfnpropertymixins.Aws_apiportal.NewCfnPortalPublicationPropsMixin(&CfnPortalPublicationMixinProps{
//   	ChangeToken: jsii.String("changeToken"),
//   	Description: jsii.String("description"),
//   	PortalArn: jsii.String("portalArn"),
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-portalpublication.html
//
type CfnPortalPublicationPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnPortalPublicationMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnPortalPublicationPropsMixin
type jsiiProxy_CfnPortalPublicationPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnPortalPublicationPropsMixin) Props() *CfnPortalPublicationMixinProps {
	var returns *CfnPortalPublicationMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPortalPublicationPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::APIPortal::PortalPublication`.
func NewCfnPortalPublicationPropsMixin(props *CfnPortalPublicationMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnPortalPublicationPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnPortalPublicationPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnPortalPublicationPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_apiportal.CfnPortalPublicationPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::APIPortal::PortalPublication`.
func NewCfnPortalPublicationPropsMixin_Override(c CfnPortalPublicationPropsMixin, props *CfnPortalPublicationMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_apiportal.CfnPortalPublicationPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnPortalPublicationPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnPortalPublicationPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_apiportal.CfnPortalPublicationPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnPortalPublicationPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_apiportal.CfnPortalPublicationPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnPortalPublicationPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnPortalPublicationPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

