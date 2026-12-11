package awsecr

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsecr/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Resource Type definition for AWS::ECR::PublicPremiumRepository, which specifies an Amazon ECR Public premium repository.
//
// Premium repositories sell access to container images through AWS Marketplace products, and only buyers entitled to one of the repository's products can pull from it. For more information, see https://docs.aws.amazon.com/AmazonECR/latest/public/what-is-ecr.html in the Amazon ECR Public User Guide.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//   var repositoryPolicyText interface{}
//
//   cfnPublicPremiumRepositoryPropsMixin := awscdkcfnpropertymixins.Aws_ecr.NewCfnPublicPremiumRepositoryPropsMixin(&CfnPublicPremiumRepositoryMixinProps{
//   	MarketplaceProducts: &[]*string{
//   		jsii.String("marketplaceProducts"),
//   	},
//   	RepositoryCatalogData: &RepositoryCatalogDataProperty{
//   		AboutText: jsii.String("aboutText"),
//   		Architectures: &[]*string{
//   			jsii.String("architectures"),
//   		},
//   		Categories: &[]*string{
//   			jsii.String("categories"),
//   		},
//   		OperatingSystems: &[]*string{
//   			jsii.String("operatingSystems"),
//   		},
//   		RepositoryDescription: jsii.String("repositoryDescription"),
//   		UsageText: jsii.String("usageText"),
//   	},
//   	RepositoryName: jsii.String("repositoryName"),
//   	RepositoryPolicyText: repositoryPolicyText,
//   	State: jsii.String("state"),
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ecr-publicpremiumrepository.html
//
type CfnPublicPremiumRepositoryPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnPublicPremiumRepositoryMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnPublicPremiumRepositoryPropsMixin
type jsiiProxy_CfnPublicPremiumRepositoryPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnPublicPremiumRepositoryPropsMixin) Props() *CfnPublicPremiumRepositoryMixinProps {
	var returns *CfnPublicPremiumRepositoryMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPublicPremiumRepositoryPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::ECR::PublicPremiumRepository`.
func NewCfnPublicPremiumRepositoryPropsMixin(props *CfnPublicPremiumRepositoryMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnPublicPremiumRepositoryPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnPublicPremiumRepositoryPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnPublicPremiumRepositoryPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_ecr.CfnPublicPremiumRepositoryPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::ECR::PublicPremiumRepository`.
func NewCfnPublicPremiumRepositoryPropsMixin_Override(c CfnPublicPremiumRepositoryPropsMixin, props *CfnPublicPremiumRepositoryMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_ecr.CfnPublicPremiumRepositoryPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnPublicPremiumRepositoryPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnPublicPremiumRepositoryPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_ecr.CfnPublicPremiumRepositoryPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnPublicPremiumRepositoryPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_ecr.CfnPublicPremiumRepositoryPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnPublicPremiumRepositoryPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnPublicPremiumRepositoryPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

