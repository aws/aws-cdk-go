package awswisdom


// Properties for CfnAIAgentPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//
//   declare const annotations: any;
//   declare const inputSchema: any;
//   declare const inputSchemas: any;
//   declare const outputSchema: any;
//   declare const outputSchemas: any;
//   const cfnAIAgentMixinProps: wisdom.CfnAIAgentMixinProps = {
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
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wisdom-aiagent.html
//
type CfnAIAgentMixinProps struct {
	// The identifier of the Amazon Q in Connect assistant.
	//
	// Can be either the ID or the ARN. URLs cannot contain the ARN.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wisdom-aiagent.html#cfn-wisdom-aiagent-assistantid
	//
	AssistantId *string `field:"optional" json:"assistantId" yaml:"assistantId"`
	// Configuration for the AI Agent.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wisdom-aiagent.html#cfn-wisdom-aiagent-configuration
	//
	Configuration interface{} `field:"optional" json:"configuration" yaml:"configuration"`
	// The description of the AI Agent.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wisdom-aiagent.html#cfn-wisdom-aiagent-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// The name of the AI Agent.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wisdom-aiagent.html#cfn-wisdom-aiagent-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The tags used to organize, track, or control access for this resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wisdom-aiagent.html#cfn-wisdom-aiagent-tags
	//
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// The type of the AI Agent.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-wisdom-aiagent.html#cfn-wisdom-aiagent-type
	//
	Type *string `field:"optional" json:"type" yaml:"type"`
}

