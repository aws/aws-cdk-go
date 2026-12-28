package awsservicecatalog

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsservicecatalog/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Provisions the specified product.
//
// A provisioned product is a resourced instance of a product. For example, provisioning a product based on a AWS CloudFormation template launches a AWS CloudFormation stack and its underlying resources. You can check the status of this request using [DescribeRecord](https://docs.aws.amazon.com/servicecatalog/latest/dg/API_DescribeRecord.html) .
//
// If the request contains a tag key with an empty list of values, there is a tag conflict for that key. Do not include conflicted keys as tags, or this causes the error "Parameter validation failed: Missing required parameter in Tags[ *N* ]: *Value* ".
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_servicecatalog as servicecatalog } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnCloudFormationProvisionedProductPropsMixin = new servicecatalog.CfnCloudFormationProvisionedProductPropsMixin({
//     acceptLanguage: 'acceptLanguage',
//     notificationArns: ['notificationArns'],
//     pathId: 'pathId',
//     pathName: 'pathName',
//     productId: 'productId',
//     productName: 'productName',
//     provisionedProductName: 'provisionedProductName',
//     provisioningArtifactId: 'provisioningArtifactId',
//     provisioningArtifactName: 'provisioningArtifactName',
//     provisioningParameters: [{
//       key: 'key',
//       value: 'value',
//     }],
//     provisioningPreferences: {
//       stackSetAccounts: ['stackSetAccounts'],
//       stackSetFailureToleranceCount: 123,
//       stackSetFailureTolerancePercentage: 123,
//       stackSetMaxConcurrencyCount: 123,
//       stackSetMaxConcurrencyPercentage: 123,
//       stackSetOperationType: 'stackSetOperationType',
//       stackSetRegions: ['stackSetRegions'],
//     },
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-servicecatalog-cloudformationprovisionedproduct.html
//
type CfnCloudFormationProvisionedProductPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnCloudFormationProvisionedProductMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnCloudFormationProvisionedProductPropsMixin
type jsiiProxy_CfnCloudFormationProvisionedProductPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnCloudFormationProvisionedProductPropsMixin) Props() *CfnCloudFormationProvisionedProductMixinProps {
	var returns *CfnCloudFormationProvisionedProductMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCloudFormationProvisionedProductPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::ServiceCatalog::CloudFormationProvisionedProduct`.
func NewCfnCloudFormationProvisionedProductPropsMixin(props *CfnCloudFormationProvisionedProductMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnCloudFormationProvisionedProductPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnCloudFormationProvisionedProductPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnCloudFormationProvisionedProductPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_servicecatalog.CfnCloudFormationProvisionedProductPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::ServiceCatalog::CloudFormationProvisionedProduct`.
func NewCfnCloudFormationProvisionedProductPropsMixin_Override(c CfnCloudFormationProvisionedProductPropsMixin, props *CfnCloudFormationProvisionedProductMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_servicecatalog.CfnCloudFormationProvisionedProductPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnCloudFormationProvisionedProductPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnCloudFormationProvisionedProductPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_servicecatalog.CfnCloudFormationProvisionedProductPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnCloudFormationProvisionedProductPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_servicecatalog.CfnCloudFormationProvisionedProductPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnCloudFormationProvisionedProductPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnCloudFormationProvisionedProductPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

