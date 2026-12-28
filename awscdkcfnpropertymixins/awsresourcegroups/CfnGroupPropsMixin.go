package awsresourcegroups

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsresourcegroups/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates a resource group with the specified name and description.
//
// You can optionally include either a resource query or a service configuration. For more information about constructing a resource query, see [Build queries and groups in Resource Groups](https://docs.aws.amazon.com//ARG/latest/userguide/getting_started-query.html) in the *Resource Groups User Guide* . For more information about service-linked groups and service configurations, see [Service configurations for Resource Groups](https://docs.aws.amazon.com//ARG/latest/APIReference/about-slg.html) .
//
// *Minimum permissions*
//
// To run this command, you must have the following permissions:
//
// - `resource-groups:CreateGroup`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_resourcegroups as resourcegroups } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnGroupPropsMixin = new resourcegroups.CfnGroupPropsMixin({
//     configuration: [{
//       parameters: [{
//         name: 'name',
//         values: ['values'],
//       }],
//       type: 'type',
//     }],
//     description: 'description',
//     name: 'name',
//     resourceQuery: {
//       query: {
//         resourceTypeFilters: ['resourceTypeFilters'],
//         stackIdentifier: 'stackIdentifier',
//         tagFilters: [{
//           key: 'key',
//           values: ['values'],
//         }],
//       },
//       type: 'type',
//     },
//     resources: ['resources'],
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-resourcegroups-group.html
//
type CfnGroupPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnGroupMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnGroupPropsMixin
type jsiiProxy_CfnGroupPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnGroupPropsMixin) Props() *CfnGroupMixinProps {
	var returns *CfnGroupMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnGroupPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::ResourceGroups::Group`.
func NewCfnGroupPropsMixin(props *CfnGroupMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnGroupPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnGroupPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnGroupPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_resourcegroups.CfnGroupPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::ResourceGroups::Group`.
func NewCfnGroupPropsMixin_Override(c CfnGroupPropsMixin, props *CfnGroupMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_resourcegroups.CfnGroupPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnGroupPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnGroupPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_resourcegroups.CfnGroupPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnGroupPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_resourcegroups.CfnGroupPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnGroupPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnGroupPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

