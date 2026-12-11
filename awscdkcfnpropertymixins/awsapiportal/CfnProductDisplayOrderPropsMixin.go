package awsapiportal

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsapiportal/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Resource Type definition for AWS::APIPortal::ProductDisplayOrder.
//
// Singleton sub-property of an AWS::APIPortal::Product capturing its display layout (overview page, top-level ProductPage ordering, and sectioned ProductApiPage arrangement).
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnProductDisplayOrderPropsMixin := awscdkcfnpropertymixins.Aws_apiportal.NewCfnProductDisplayOrderPropsMixin(&CfnProductDisplayOrderMixinProps{
//   	Contents: &[]interface{}{
//   		&SectionProperty{
//   			ProductApiPageArns: &[]*string{
//   				jsii.String("productApiPageArns"),
//   			},
//   			SectionName: jsii.String("sectionName"),
//   		},
//   	},
//   	OverviewPageArn: jsii.String("overviewPageArn"),
//   	ProductId: jsii.String("productId"),
//   	ProductPageArns: &[]*string{
//   		jsii.String("productPageArns"),
//   	},
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-productdisplayorder.html
//
type CfnProductDisplayOrderPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnProductDisplayOrderMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnProductDisplayOrderPropsMixin
type jsiiProxy_CfnProductDisplayOrderPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnProductDisplayOrderPropsMixin) Props() *CfnProductDisplayOrderMixinProps {
	var returns *CfnProductDisplayOrderMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProductDisplayOrderPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::APIPortal::ProductDisplayOrder`.
func NewCfnProductDisplayOrderPropsMixin(props *CfnProductDisplayOrderMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnProductDisplayOrderPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnProductDisplayOrderPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnProductDisplayOrderPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_apiportal.CfnProductDisplayOrderPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::APIPortal::ProductDisplayOrder`.
func NewCfnProductDisplayOrderPropsMixin_Override(c CfnProductDisplayOrderPropsMixin, props *CfnProductDisplayOrderMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_apiportal.CfnProductDisplayOrderPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnProductDisplayOrderPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnProductDisplayOrderPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_apiportal.CfnProductDisplayOrderPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnProductDisplayOrderPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_apiportal.CfnProductDisplayOrderPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnProductDisplayOrderPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnProductDisplayOrderPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

