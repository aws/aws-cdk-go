package awswisdom

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awswisdom/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Specifies a knowledge base.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnKnowledgeBasePropsMixin = new wisdom.CfnKnowledgeBasePropsMixin({
//     description: 'description',
//     knowledgeBaseType: 'knowledgeBaseType',
//     name: 'name',
//     renderingConfiguration: {
//       templateUri: 'templateUri',
//     },
//     serverSideEncryptionConfiguration: {
//       kmsKeyId: 'kmsKeyId',
//     },
//     sourceConfiguration: {
//       appIntegrations: {
//         appIntegrationArn: 'appIntegrationArn',
//         objectFields: ['objectFields'],
//       },
//       managedSourceConfiguration: {
//         webCrawlerConfiguration: {
//           crawlerLimits: {
//             rateLimit: 123,
//           },
//           exclusionFilters: ['exclusionFilters'],
//           inclusionFilters: ['inclusionFilters'],
//           scope: 'scope',
//           urlConfiguration: {
//             seedUrls: [{
//               url: 'url',
//             }],
//           },
//         },
//       },
//     },
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     vectorIngestionConfiguration: {
//       chunkingConfiguration: {
//         chunkingStrategy: 'chunkingStrategy',
//         fixedSizeChunkingConfiguration: {
//           maxTokens: 123,
//           overlapPercentage: 123,
//         },
//         hierarchicalChunkingConfiguration: {
//           levelConfigurations: [{
//             maxTokens: 123,
//           }],
//           overlapTokens: 123,
//         },
//         semanticChunkingConfiguration: {
//           breakpointPercentileThreshold: 123,
//           bufferSize: 123,
//           maxTokens: 123,
//         },
//       },
//       parsingConfiguration: {
//         bedrockFoundationModelConfiguration: {
//           modelArn: 'modelArn',
//           parsingPrompt: {
//             parsingPromptText: 'parsingPromptText',
//           },
//         },
//         parsingStrategy: 'parsingStrategy',
//       },
//     },
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wisdom-knowledgebase.html
//
type CfnKnowledgeBasePropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnKnowledgeBaseMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnKnowledgeBasePropsMixin
type jsiiProxy_CfnKnowledgeBasePropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnKnowledgeBasePropsMixin) Props() *CfnKnowledgeBaseMixinProps {
	var returns *CfnKnowledgeBaseMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnKnowledgeBasePropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::Wisdom::KnowledgeBase`.
func NewCfnKnowledgeBasePropsMixin(props *CfnKnowledgeBaseMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnKnowledgeBasePropsMixin {
	_init_.Initialize()

	if err := validateNewCfnKnowledgeBasePropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnKnowledgeBasePropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_wisdom.CfnKnowledgeBasePropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::Wisdom::KnowledgeBase`.
func NewCfnKnowledgeBasePropsMixin_Override(c CfnKnowledgeBasePropsMixin, props *CfnKnowledgeBaseMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_wisdom.CfnKnowledgeBasePropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnKnowledgeBasePropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnKnowledgeBasePropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_wisdom.CfnKnowledgeBasePropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnKnowledgeBasePropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_wisdom.CfnKnowledgeBasePropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnKnowledgeBasePropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnKnowledgeBasePropsMixin) Supports(construct constructs.IConstruct) *bool {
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

