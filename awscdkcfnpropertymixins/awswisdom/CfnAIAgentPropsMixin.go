package awswisdom

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awswisdom/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates an Amazon Q in Connect AI Agent.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const annotations: any;
//   declare const inputSchema: any;
//   declare const inputSchemas: any;
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   declare const outputSchema: any;
//   declare const outputSchemas: any;
//   const cfnAIAgentPropsMixin = new wisdom.CfnAIAgentPropsMixin({
//     assistantId: 'assistantId',
//     configuration: {
//       answerRecommendationAiAgentConfiguration: {
//         answerGenerationAiGuardrailId: 'answerGenerationAiGuardrailId',
//         answerGenerationAiPromptId: 'answerGenerationAiPromptId',
//         associationConfigurations: [{
//           associationConfigurationData: {
//             knowledgeBaseAssociationConfigurationData: {
//               contentTagFilter: {
//                 andConditions: [{
//                   key: 'key',
//                   value: 'value',
//                 }],
//                 orConditions: [{
//                   andConditions: [{
//                     key: 'key',
//                     value: 'value',
//                   }],
//                   tagCondition: {
//                     key: 'key',
//                     value: 'value',
//                   },
//                 }],
//                 tagCondition: {
//                   key: 'key',
//                   value: 'value',
//                 },
//               },
//               maxResults: 123,
//               overrideKnowledgeBaseSearchType: 'overrideKnowledgeBaseSearchType',
//             },
//           },
//           associationId: 'associationId',
//           associationType: 'associationType',
//         }],
//         intentLabelingGenerationAiPromptId: 'intentLabelingGenerationAiPromptId',
//         locale: 'locale',
//         queryReformulationAiPromptId: 'queryReformulationAiPromptId',
//       },
//       caseSummarizationAiAgentConfiguration: {
//         caseSummarizationAiGuardrailId: 'caseSummarizationAiGuardrailId',
//         caseSummarizationAiPromptId: 'caseSummarizationAiPromptId',
//         locale: 'locale',
//       },
//       emailGenerativeAnswerAiAgentConfiguration: {
//         associationConfigurations: [{
//           associationConfigurationData: {
//             knowledgeBaseAssociationConfigurationData: {
//               contentTagFilter: {
//                 andConditions: [{
//                   key: 'key',
//                   value: 'value',
//                 }],
//                 orConditions: [{
//                   andConditions: [{
//                     key: 'key',
//                     value: 'value',
//                   }],
//                   tagCondition: {
//                     key: 'key',
//                     value: 'value',
//                   },
//                 }],
//                 tagCondition: {
//                   key: 'key',
//                   value: 'value',
//                 },
//               },
//               maxResults: 123,
//               overrideKnowledgeBaseSearchType: 'overrideKnowledgeBaseSearchType',
//             },
//           },
//           associationId: 'associationId',
//           associationType: 'associationType',
//         }],
//         emailGenerativeAnswerAiPromptId: 'emailGenerativeAnswerAiPromptId',
//         emailQueryReformulationAiPromptId: 'emailQueryReformulationAiPromptId',
//         locale: 'locale',
//       },
//       emailOverviewAiAgentConfiguration: {
//         emailOverviewAiPromptId: 'emailOverviewAiPromptId',
//         locale: 'locale',
//       },
//       emailResponseAiAgentConfiguration: {
//         associationConfigurations: [{
//           associationConfigurationData: {
//             knowledgeBaseAssociationConfigurationData: {
//               contentTagFilter: {
//                 andConditions: [{
//                   key: 'key',
//                   value: 'value',
//                 }],
//                 orConditions: [{
//                   andConditions: [{
//                     key: 'key',
//                     value: 'value',
//                   }],
//                   tagCondition: {
//                     key: 'key',
//                     value: 'value',
//                   },
//                 }],
//                 tagCondition: {
//                   key: 'key',
//                   value: 'value',
//                 },
//               },
//               maxResults: 123,
//               overrideKnowledgeBaseSearchType: 'overrideKnowledgeBaseSearchType',
//             },
//           },
//           associationId: 'associationId',
//           associationType: 'associationType',
//         }],
//         emailQueryReformulationAiPromptId: 'emailQueryReformulationAiPromptId',
//         emailResponseAiPromptId: 'emailResponseAiPromptId',
//         locale: 'locale',
//       },
//       manualSearchAiAgentConfiguration: {
//         answerGenerationAiGuardrailId: 'answerGenerationAiGuardrailId',
//         answerGenerationAiPromptId: 'answerGenerationAiPromptId',
//         associationConfigurations: [{
//           associationConfigurationData: {
//             knowledgeBaseAssociationConfigurationData: {
//               contentTagFilter: {
//                 andConditions: [{
//                   key: 'key',
//                   value: 'value',
//                 }],
//                 orConditions: [{
//                   andConditions: [{
//                     key: 'key',
//                     value: 'value',
//                   }],
//                   tagCondition: {
//                     key: 'key',
//                     value: 'value',
//                   },
//                 }],
//                 tagCondition: {
//                   key: 'key',
//                   value: 'value',
//                 },
//               },
//               maxResults: 123,
//               overrideKnowledgeBaseSearchType: 'overrideKnowledgeBaseSearchType',
//             },
//           },
//           associationId: 'associationId',
//           associationType: 'associationType',
//         }],
//         locale: 'locale',
//       },
//       noteTakingAiAgentConfiguration: {
//         locale: 'locale',
//         noteTakingAiGuardrailId: 'noteTakingAiGuardrailId',
//         noteTakingAiPromptId: 'noteTakingAiPromptId',
//       },
//       orchestrationAiAgentConfiguration: {
//         connectInstanceArn: 'connectInstanceArn',
//         inputSchemas: [inputSchemas],
//         locale: 'locale',
//         multiAgentConfigurations: [{
//           delegateAgentConfiguration: {
//             agentTarget: {
//               aiAgentId: 'aiAgentId',
//               applicationId: 'applicationId',
//             },
//             instruction: {
//               examples: ['examples'],
//               instruction: 'instruction',
//             },
//           },
//           handoffAgentConfiguration: {
//             agentTarget: {
//               aiAgentId: 'aiAgentId',
//               applicationId: 'applicationId',
//             },
//             audioStreamingEnabled: false,
//             immediateHandoff: false,
//             instruction: {
//               examples: ['examples'],
//               instruction: 'instruction',
//             },
//           },
//         }],
//         orchestrationAiGuardrailId: 'orchestrationAiGuardrailId',
//         orchestrationAiPromptId: 'orchestrationAiPromptId',
//         outputSchemas: [outputSchemas],
//         toolConfigurations: [{
//           annotations: annotations,
//           description: 'description',
//           inputSchema: inputSchema,
//           instruction: {
//             examples: ['examples'],
//             instruction: 'instruction',
//           },
//           outputFilters: [{
//             jsonPath: 'jsonPath',
//             outputConfiguration: {
//               outputVariableNameOverride: 'outputVariableNameOverride',
//               sessionDataNamespace: 'sessionDataNamespace',
//             },
//           }],
//           outputSchema: outputSchema,
//           overrideInputValues: [{
//             jsonPath: 'jsonPath',
//             value: {
//               constant: {
//                 type: 'type',
//                 value: 'value',
//               },
//             },
//           }],
//           title: 'title',
//           toolId: 'toolId',
//           toolName: 'toolName',
//           toolType: 'toolType',
//           userInteractionConfiguration: {
//             isUserConfirmationRequired: false,
//           },
//         }],
//       },
//       selfServiceAiAgentConfiguration: {
//         associationConfigurations: [{
//           associationConfigurationData: {
//             knowledgeBaseAssociationConfigurationData: {
//               contentTagFilter: {
//                 andConditions: [{
//                   key: 'key',
//                   value: 'value',
//                 }],
//                 orConditions: [{
//                   andConditions: [{
//                     key: 'key',
//                     value: 'value',
//                   }],
//                   tagCondition: {
//                     key: 'key',
//                     value: 'value',
//                   },
//                 }],
//                 tagCondition: {
//                   key: 'key',
//                   value: 'value',
//                 },
//               },
//               maxResults: 123,
//               overrideKnowledgeBaseSearchType: 'overrideKnowledgeBaseSearchType',
//             },
//           },
//           associationId: 'associationId',
//           associationType: 'associationType',
//         }],
//         selfServiceAiGuardrailId: 'selfServiceAiGuardrailId',
//         selfServiceAnswerGenerationAiPromptId: 'selfServiceAnswerGenerationAiPromptId',
//         selfServicePreProcessingAiPromptId: 'selfServicePreProcessingAiPromptId',
//       },
//     },
//     description: 'description',
//     name: 'name',
//     tags: {
//       tagsKey: 'tags',
//     },
//     type: 'type',
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wisdom-aiagent.html
//
type CfnAIAgentPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnAIAgentMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnAIAgentPropsMixin
type jsiiProxy_CfnAIAgentPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnAIAgentPropsMixin) Props() *CfnAIAgentMixinProps {
	var returns *CfnAIAgentMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnAIAgentPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::Wisdom::AIAgent`.
func NewCfnAIAgentPropsMixin(props *CfnAIAgentMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnAIAgentPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnAIAgentPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnAIAgentPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_wisdom.CfnAIAgentPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::Wisdom::AIAgent`.
func NewCfnAIAgentPropsMixin_Override(c CfnAIAgentPropsMixin, props *CfnAIAgentMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_wisdom.CfnAIAgentPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnAIAgentPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnAIAgentPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_wisdom.CfnAIAgentPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnAIAgentPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_wisdom.CfnAIAgentPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnAIAgentPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnAIAgentPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

