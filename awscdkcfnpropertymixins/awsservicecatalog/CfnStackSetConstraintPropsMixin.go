package awsservicecatalog

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsservicecatalog/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Specifies a StackSet constraint.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnStackSetConstraintPropsMixin := awscdkcfnpropertymixins.Aws_servicecatalog.NewCfnStackSetConstraintPropsMixin(&CfnStackSetConstraintMixinProps{
//   	AcceptLanguage: jsii.String("acceptLanguage"),
//   	AccountList: &[]*string{
//   		jsii.String("accountList"),
//   	},
//   	AdminRole: jsii.String("adminRole"),
//   	Description: jsii.String("description"),
//   	ExecutionRole: jsii.String("executionRole"),
//   	PortfolioId: jsii.String("portfolioId"),
//   	ProductId: jsii.String("productId"),
//   	RegionList: &[]*string{
//   		jsii.String("regionList"),
//   	},
//   	StackInstanceControl: jsii.String("stackInstanceControl"),
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-servicecatalog-stacksetconstraint.html
//
type CfnStackSetConstraintPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnStackSetConstraintMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnStackSetConstraintPropsMixin
type jsiiProxy_CfnStackSetConstraintPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnStackSetConstraintPropsMixin) Props() *CfnStackSetConstraintMixinProps {
	var returns *CfnStackSetConstraintMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnStackSetConstraintPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::ServiceCatalog::StackSetConstraint`.
func NewCfnStackSetConstraintPropsMixin(props *CfnStackSetConstraintMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnStackSetConstraintPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnStackSetConstraintPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnStackSetConstraintPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_servicecatalog.CfnStackSetConstraintPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::ServiceCatalog::StackSetConstraint`.
func NewCfnStackSetConstraintPropsMixin_Override(c CfnStackSetConstraintPropsMixin, props *CfnStackSetConstraintMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_servicecatalog.CfnStackSetConstraintPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnStackSetConstraintPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnStackSetConstraintPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_servicecatalog.CfnStackSetConstraintPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnStackSetConstraintPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_servicecatalog.CfnStackSetConstraintPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnStackSetConstraintPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnStackSetConstraintPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

