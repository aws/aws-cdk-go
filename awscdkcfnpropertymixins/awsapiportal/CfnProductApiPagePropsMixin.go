package awsapiportal

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsapiportal/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Resource Type definition for AWS::APIPortal::ProductApiPage.
//
// Per-API documentation page attached to an AWS::APIPortal::Product.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//   var none interface{}
//
//   cfnProductApiPagePropsMixin := awscdkcfnpropertymixins.Aws_apiportal.NewCfnProductApiPagePropsMixin(&CfnProductApiPageMixinProps{
//   	DisplayContent: &DisplayContentProperty{
//   		ApiUrl: jsii.String("apiUrl"),
//   		Body: jsii.String("body"),
//   		None: none,
//   		OperationName: jsii.String("operationName"),
//   		Overrides: &DisplayContentOverridesProperty{
//   			ApiUrl: jsii.String("apiUrl"),
//   			Body: jsii.String("body"),
//   			OperationName: jsii.String("operationName"),
//   		},
//   	},
//   	ManagedApiId: jsii.String("managedApiId"),
//   	ProductId: jsii.String("productId"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	TryItState: jsii.String("tryItState"),
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-productapipage.html
//
type CfnProductApiPagePropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnProductApiPageMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnProductApiPagePropsMixin
type jsiiProxy_CfnProductApiPagePropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnProductApiPagePropsMixin) Props() *CfnProductApiPageMixinProps {
	var returns *CfnProductApiPageMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProductApiPagePropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::APIPortal::ProductApiPage`.
func NewCfnProductApiPagePropsMixin(props *CfnProductApiPageMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnProductApiPagePropsMixin {
	_init_.Initialize()

	if err := validateNewCfnProductApiPagePropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnProductApiPagePropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_apiportal.CfnProductApiPagePropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::APIPortal::ProductApiPage`.
func NewCfnProductApiPagePropsMixin_Override(c CfnProductApiPagePropsMixin, props *CfnProductApiPageMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_apiportal.CfnProductApiPagePropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnProductApiPagePropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnProductApiPagePropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_apiportal.CfnProductApiPagePropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnProductApiPagePropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_apiportal.CfnProductApiPagePropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnProductApiPagePropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnProductApiPagePropsMixin) Supports(construct constructs.IConstruct) *bool {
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

