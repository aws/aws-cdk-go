package awswisdom

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awswisdom/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates an Amazon Q in Connect AI Guardrail.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnAIGuardrailPropsMixin = new wisdom.CfnAIGuardrailPropsMixin({
//     assistantId: 'assistantId',
//     blockedInputMessaging: 'blockedInputMessaging',
//     blockedOutputsMessaging: 'blockedOutputsMessaging',
//     contentPolicyConfig: {
//       filtersConfig: [{
//         inputStrength: 'inputStrength',
//         outputStrength: 'outputStrength',
//         type: 'type',
//       }],
//     },
//     contextualGroundingPolicyConfig: {
//       filtersConfig: [{
//         threshold: 123,
//         type: 'type',
//       }],
//     },
//     description: 'description',
//     name: 'name',
//     sensitiveInformationPolicyConfig: {
//       piiEntitiesConfig: [{
//         action: 'action',
//         type: 'type',
//       }],
//       regexesConfig: [{
//         action: 'action',
//         description: 'description',
//         name: 'name',
//         pattern: 'pattern',
//       }],
//     },
//     tags: {
//       tagsKey: 'tags',
//     },
//     topicPolicyConfig: {
//       topicsConfig: [{
//         definition: 'definition',
//         examples: ['examples'],
//         name: 'name',
//         type: 'type',
//       }],
//     },
//     wordPolicyConfig: {
//       managedWordListsConfig: [{
//         type: 'type',
//       }],
//       wordsConfig: [{
//         text: 'text',
//       }],
//     },
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wisdom-aiguardrail.html
//
type CfnAIGuardrailPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnAIGuardrailMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnAIGuardrailPropsMixin
type jsiiProxy_CfnAIGuardrailPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnAIGuardrailPropsMixin) Props() *CfnAIGuardrailMixinProps {
	var returns *CfnAIGuardrailMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAIGuardrailPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::Wisdom::AIGuardrail`.
func NewCfnAIGuardrailPropsMixin(props *CfnAIGuardrailMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnAIGuardrailPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnAIGuardrailPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnAIGuardrailPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_wisdom.CfnAIGuardrailPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::Wisdom::AIGuardrail`.
func NewCfnAIGuardrailPropsMixin_Override(c CfnAIGuardrailPropsMixin, props *CfnAIGuardrailMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_wisdom.CfnAIGuardrailPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnAIGuardrailPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnAIGuardrailPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_wisdom.CfnAIGuardrailPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnAIGuardrailPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_wisdom.CfnAIGuardrailPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnAIGuardrailPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnAIGuardrailPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

