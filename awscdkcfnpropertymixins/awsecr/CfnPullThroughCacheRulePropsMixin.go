package awsecr

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsecr/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// The `AWS::ECR::PullThroughCacheRule` resource creates or updates a pull through cache rule.
//
// A pull through cache rule provides a way to cache images from an upstream registry in your Amazon ECR private registry.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnPullThroughCacheRulePropsMixin := awscdkcfnpropertymixins.Aws_ecr.NewCfnPullThroughCacheRulePropsMixin(&CfnPullThroughCacheRuleMixinProps{
//   	CredentialArn: jsii.String("credentialArn"),
//   	CustomRoleArn: jsii.String("customRoleArn"),
//   	EcrRepositoryPrefix: jsii.String("ecrRepositoryPrefix"),
//   	UpstreamRegistry: jsii.String("upstreamRegistry"),
//   	UpstreamRegistryUrl: jsii.String("upstreamRegistryUrl"),
//   	UpstreamRepositoryPrefix: jsii.String("upstreamRepositoryPrefix"),
//   	UpstreamRoleArn: jsii.String("upstreamRoleArn"),
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ecr-pullthroughcacherule.html
//
type CfnPullThroughCacheRulePropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnPullThroughCacheRuleMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnPullThroughCacheRulePropsMixin
type jsiiProxy_CfnPullThroughCacheRulePropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnPullThroughCacheRulePropsMixin) Props() *CfnPullThroughCacheRuleMixinProps {
	var returns *CfnPullThroughCacheRuleMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPullThroughCacheRulePropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::ECR::PullThroughCacheRule`.
func NewCfnPullThroughCacheRulePropsMixin(props *CfnPullThroughCacheRuleMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnPullThroughCacheRulePropsMixin {
	_init_.Initialize()

	if err := validateNewCfnPullThroughCacheRulePropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnPullThroughCacheRulePropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_ecr.CfnPullThroughCacheRulePropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::ECR::PullThroughCacheRule`.
func NewCfnPullThroughCacheRulePropsMixin_Override(c CfnPullThroughCacheRulePropsMixin, props *CfnPullThroughCacheRuleMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_ecr.CfnPullThroughCacheRulePropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnPullThroughCacheRulePropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnPullThroughCacheRulePropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_ecr.CfnPullThroughCacheRulePropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnPullThroughCacheRulePropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_ecr.CfnPullThroughCacheRulePropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnPullThroughCacheRulePropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnPullThroughCacheRulePropsMixin) Supports(construct constructs.IConstruct) *bool {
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

