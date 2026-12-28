package awsservicecatalog

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsservicecatalog/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Specifies a product.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_servicecatalog as servicecatalog } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const info: any;
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnCloudFormationProductPropsMixin = new servicecatalog.CfnCloudFormationProductPropsMixin({
//     acceptLanguage: 'acceptLanguage',
//     description: 'description',
//     distributor: 'distributor',
//     name: 'name',
//     owner: 'owner',
//     productType: 'productType',
//     provisioningArtifactParameters: [{
//       description: 'description',
//       disableTemplateValidation: false,
//       info: info,
//       name: 'name',
//       type: 'type',
//     }],
//     replaceProvisioningArtifacts: false,
//     sourceConnection: {
//       connectionParameters: {
//         codeStar: {
//           artifactPath: 'artifactPath',
//           branch: 'branch',
//           connectionArn: 'connectionArn',
//           repository: 'repository',
//         },
//       },
//       type: 'type',
//     },
//     supportDescription: 'supportDescription',
//     supportEmail: 'supportEmail',
//     supportUrl: 'supportUrl',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-servicecatalog-cloudformationproduct.html
//
type CfnCloudFormationProductPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnCloudFormationProductMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnCloudFormationProductPropsMixin
type jsiiProxy_CfnCloudFormationProductPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnCloudFormationProductPropsMixin) Props() *CfnCloudFormationProductMixinProps {
	var returns *CfnCloudFormationProductMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCloudFormationProductPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::ServiceCatalog::CloudFormationProduct`.
func NewCfnCloudFormationProductPropsMixin(props *CfnCloudFormationProductMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnCloudFormationProductPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnCloudFormationProductPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnCloudFormationProductPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_servicecatalog.CfnCloudFormationProductPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::ServiceCatalog::CloudFormationProduct`.
func NewCfnCloudFormationProductPropsMixin_Override(c CfnCloudFormationProductPropsMixin, props *CfnCloudFormationProductMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_servicecatalog.CfnCloudFormationProductPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnCloudFormationProductPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnCloudFormationProductPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_servicecatalog.CfnCloudFormationProductPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnCloudFormationProductPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_servicecatalog.CfnCloudFormationProductPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnCloudFormationProductPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnCloudFormationProductPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

