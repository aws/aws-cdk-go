package awsssm

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsssm/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// The `AWS::SSM::PatchBaseline` resource defines the basic information for an AWS Systems Manager patch baseline.
//
// A patch baseline defines which patches are approved for installation on your instances.
//
// For more information, see [CreatePatchBaseline](https://docs.aws.amazon.com/systems-manager/latest/APIReference/API_CreatePatchBaseline.html) in the *AWS Systems Manager API Reference* .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ssm as ssm } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnPatchBaselinePropsMixin = new ssm.CfnPatchBaselinePropsMixin({
//     approvalRules: {
//       patchRules: [{
//         approveAfterDays: 123,
//         approveUntilDate: 'approveUntilDate',
//         complianceLevel: 'complianceLevel',
//         enableNonSecurity: false,
//         patchFilterGroup: {
//           patchFilters: [{
//             key: 'key',
//             values: ['values'],
//           }],
//         },
//       }],
//     },
//     approvedPatches: ['approvedPatches'],
//     approvedPatchesComplianceLevel: 'approvedPatchesComplianceLevel',
//     approvedPatchesEnableNonSecurity: false,
//     availableSecurityUpdatesComplianceStatus: 'availableSecurityUpdatesComplianceStatus',
//     defaultBaseline: false,
//     description: 'description',
//     globalFilters: {
//       patchFilters: [{
//         key: 'key',
//         values: ['values'],
//       }],
//     },
//     name: 'name',
//     operatingSystem: 'operatingSystem',
//     patchGroups: ['patchGroups'],
//     rejectedPatches: ['rejectedPatches'],
//     rejectedPatchesAction: 'rejectedPatchesAction',
//     sources: [{
//       configuration: 'configuration',
//       name: 'name',
//       products: ['products'],
//     }],
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssm-patchbaseline.html
//
type CfnPatchBaselinePropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnPatchBaselineMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnPatchBaselinePropsMixin
type jsiiProxy_CfnPatchBaselinePropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnPatchBaselinePropsMixin) Props() *CfnPatchBaselineMixinProps {
	var returns *CfnPatchBaselineMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnPatchBaselinePropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::SSM::PatchBaseline`.
func NewCfnPatchBaselinePropsMixin(props *CfnPatchBaselineMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnPatchBaselinePropsMixin {
	_init_.Initialize()

	if err := validateNewCfnPatchBaselinePropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnPatchBaselinePropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_ssm.CfnPatchBaselinePropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::SSM::PatchBaseline`.
func NewCfnPatchBaselinePropsMixin_Override(c CfnPatchBaselinePropsMixin, props *CfnPatchBaselineMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_ssm.CfnPatchBaselinePropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnPatchBaselinePropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnPatchBaselinePropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_ssm.CfnPatchBaselinePropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnPatchBaselinePropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_ssm.CfnPatchBaselinePropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnPatchBaselinePropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnPatchBaselinePropsMixin) Supports(construct constructs.IConstruct) *bool {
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

