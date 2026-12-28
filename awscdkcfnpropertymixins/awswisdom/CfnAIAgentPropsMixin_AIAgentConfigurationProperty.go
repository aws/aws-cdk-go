package awswisdom


// A typed union that specifies the configuration based on the type of AI Agent.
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
//   const aIAgentConfigurationProperty: wisdom.CfnAIAgentPropsMixin.AIAgentConfigurationProperty = {
//     answerRecommendationAiAgentConfiguration: {
//       answerGenerationAiGuardrailId: 'answerGenerationAiGuardrailId',
//       answerGenerationAiPromptId: 'answerGenerationAiPromptId',
//       associationConfigurations: [{
//         associationConfigurationData: {
//           knowledgeBaseAssociationConfigurationData: {
//             contentTagFilter: {
//               andConditions: [{
//                 key: 'key',
//                 value: 'value',
//               }],
//               orConditions: [{
//                 andConditions: [{
//                   key: 'key',
//                   value: 'value',
//                 }],
//                 tagCondition: {
//                   key: 'key',
//                   value: 'value',
//                 },
//               }],
//               tagCondition: {
//                 key: 'key',
//                 value: 'value',
//               },
//             },
//             maxResults: 123,
//             overrideKnowledgeBaseSearchType: 'overrideKnowledgeBaseSearchType',
//           },
//         },
//         associationId: 'associationId',
//         associationType: 'associationType',
//       }],
//       intentLabelingGenerationAiPromptId: 'intentLabelingGenerationAiPromptId',
//       locale: 'locale',
//       queryReformulationAiPromptId: 'queryReformulationAiPromptId',
//     },
//     caseSummarizationAiAgentConfiguration: {
//       caseSummarizationAiGuardrailId: 'caseSummarizationAiGuardrailId',
//       caseSummarizationAiPromptId: 'caseSummarizationAiPromptId',
//       locale: 'locale',
//     },
//     emailGenerativeAnswerAiAgentConfiguration: {
//       associationConfigurations: [{
//         associationConfigurationData: {
//           knowledgeBaseAssociationConfigurationData: {
//             contentTagFilter: {
//               andConditions: [{
//                 key: 'key',
//                 value: 'value',
//               }],
//               orConditions: [{
//                 andConditions: [{
//                   key: 'key',
//                   value: 'value',
//                 }],
//                 tagCondition: {
//                   key: 'key',
//                   value: 'value',
//                 },
//               }],
//               tagCondition: {
//                 key: 'key',
//                 value: 'value',
//               },
//             },
//             maxResults: 123,
//             overrideKnowledgeBaseSearchType: 'overrideKnowledgeBaseSearchType',
//           },
//         },
//         associationId: 'associationId',
//         associationType: 'associationType',
//       }],
//       emailGenerativeAnswerAiPromptId: 'emailGenerativeAnswerAiPromptId',
//       emailQueryReformulationAiPromptId: 'emailQueryReformulationAiPromptId',
//       locale: 'locale',
//     },
//     emailOverviewAiAgentConfiguration: {
//       emailOverviewAiPromptId: 'emailOverviewAiPromptId',
//       locale: 'locale',
//     },
//     emailResponseAiAgentConfiguration: {
//       associationConfigurations: [{
//         associationConfigurationData: {
//           knowledgeBaseAssociationConfigurationData: {
//             contentTagFilter: {
//               andConditions: [{
//                 key: 'key',
//                 value: 'value',
//               }],
//               orConditions: [{
//                 andConditions: [{
//                   key: 'key',
//                   value: 'value',
//                 }],
//                 tagCondition: {
//                   key: 'key',
//                   value: 'value',
//                 },
//               }],
//               tagCondition: {
//                 key: 'key',
//                 value: 'value',
//               },
//             },
//             maxResults: 123,
//             overrideKnowledgeBaseSearchType: 'overrideKnowledgeBaseSearchType',
//           },
//         },
//         associationId: 'associationId',
//         associationType: 'associationType',
//       }],
//       emailQueryReformulationAiPromptId: 'emailQueryReformulationAiPromptId',
//       emailResponseAiPromptId: 'emailResponseAiPromptId',
//       locale: 'locale',
//     },
//     manualSearchAiAgentConfiguration: {
//       answerGenerationAiGuardrailId: 'answerGenerationAiGuardrailId',
//       answerGenerationAiPromptId: 'answerGenerationAiPromptId',
//       associationConfigurations: [{
//         associationConfigurationData: {
//           knowledgeBaseAssociationConfigurationData: {
//             contentTagFilter: {
//               andConditions: [{
//                 key: 'key',
//                 value: 'value',
//               }],
//               orConditions: [{
//                 andConditions: [{
//                   key: 'key',
//                   value: 'value',
//                 }],
//                 tagCondition: {
//                   key: 'key',
//                   value: 'value',
//                 },
//               }],
//               tagCondition: {
//                 key: 'key',
//                 value: 'value',
//               },
//             },
//             maxResults: 123,
//             overrideKnowledgeBaseSearchType: 'overrideKnowledgeBaseSearchType',
//           },
//         },
//         associationId: 'associationId',
//         associationType: 'associationType',
//       }],
//       locale: 'locale',
//     },
//     noteTakingAiAgentConfiguration: {
//       locale: 'locale',
//       noteTakingAiGuardrailId: 'noteTakingAiGuardrailId',
//       noteTakingAiPromptId: 'noteTakingAiPromptId',
//     },
//     orchestrationAiAgentConfiguration: {
//       connectInstanceArn: 'connectInstanceArn',
//       inputSchemas: [inputSchemas],
//       locale: 'locale',
//       multiAgentConfigurations: [{
//         delegateAgentConfiguration: {
//           agentTarget: {
//             aiAgentId: 'aiAgentId',
//             applicationId: 'applicationId',
//           },
//           instruction: {
//             examples: ['examples'],
//             instruction: 'instruction',
//           },
//         },
//         handoffAgentConfiguration: {
//           agentTarget: {
//             aiAgentId: 'aiAgentId',
//             applicationId: 'applicationId',
//           },
//           audioStreamingEnabled: false,
//           immediateHandoff: false,
//           instruction: {
//             examples: ['examples'],
//             instruction: 'instruction',
//           },
//         },
//       }],
//       orchestrationAiGuardrailId: 'orchestrationAiGuardrailId',
//       orchestrationAiPromptId: 'orchestrationAiPromptId',
//       outputSchemas: [outputSchemas],
//       toolConfigurations: [{
//         annotations: annotations,
//         description: 'description',
//         inputSchema: inputSchema,
//         instruction: {
//           examples: ['examples'],
//           instruction: 'instruction',
//         },
//         outputFilters: [{
//           jsonPath: 'jsonPath',
//           outputConfiguration: {
//             outputVariableNameOverride: 'outputVariableNameOverride',
//             sessionDataNamespace: 'sessionDataNamespace',
//           },
//         }],
//         outputSchema: outputSchema,
//         overrideInputValues: [{
//           jsonPath: 'jsonPath',
//           value: {
//             constant: {
//               type: 'type',
//               value: 'value',
//             },
//           },
//         }],
//         title: 'title',
//         toolId: 'toolId',
//         toolName: 'toolName',
//         toolType: 'toolType',
//         userInteractionConfiguration: {
//           isUserConfirmationRequired: false,
//         },
//       }],
//     },
//     selfServiceAiAgentConfiguration: {
//       associationConfigurations: [{
//         associationConfigurationData: {
//           knowledgeBaseAssociationConfigurationData: {
//             contentTagFilter: {
//               andConditions: [{
//                 key: 'key',
//                 value: 'value',
//               }],
//               orConditions: [{
//                 andConditions: [{
//                   key: 'key',
//                   value: 'value',
//                 }],
//                 tagCondition: {
//                   key: 'key',
//                   value: 'value',
//                 },
//               }],
//               tagCondition: {
//                 key: 'key',
//                 value: 'value',
//               },
//             },
//             maxResults: 123,
//             overrideKnowledgeBaseSearchType: 'overrideKnowledgeBaseSearchType',
//           },
//         },
//         associationId: 'associationId',
//         associationType: 'associationType',
//       }],
//       selfServiceAiGuardrailId: 'selfServiceAiGuardrailId',
//       selfServiceAnswerGenerationAiPromptId: 'selfServiceAnswerGenerationAiPromptId',
//       selfServicePreProcessingAiPromptId: 'selfServicePreProcessingAiPromptId',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-aiagentconfiguration.html
//
type CfnAIAgentPropsMixin_AIAgentConfigurationProperty struct {
	// The configuration for AI Agents of type `ANSWER_RECOMMENDATION` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-aiagentconfiguration.html#cfn-wisdom-aiagent-aiagentconfiguration-answerrecommendationaiagentconfiguration
	//
	AnswerRecommendationAiAgentConfiguration interface{} `field:"optional" json:"answerRecommendationAiAgentConfiguration" yaml:"answerRecommendationAiAgentConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-aiagentconfiguration.html#cfn-wisdom-aiagent-aiagentconfiguration-casesummarizationaiagentconfiguration
	//
	CaseSummarizationAiAgentConfiguration interface{} `field:"optional" json:"caseSummarizationAiAgentConfiguration" yaml:"caseSummarizationAiAgentConfiguration"`
	// Configuration for the EMAIL_GENERATIVE_ANSWER AI agent that provides comprehensive knowledge-based answers for customer queries.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-aiagentconfiguration.html#cfn-wisdom-aiagent-aiagentconfiguration-emailgenerativeansweraiagentconfiguration
	//
	EmailGenerativeAnswerAiAgentConfiguration interface{} `field:"optional" json:"emailGenerativeAnswerAiAgentConfiguration" yaml:"emailGenerativeAnswerAiAgentConfiguration"`
	// Configuration for the EMAIL_OVERVIEW AI agent that generates structured overview of email conversations.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-aiagentconfiguration.html#cfn-wisdom-aiagent-aiagentconfiguration-emailoverviewaiagentconfiguration
	//
	EmailOverviewAiAgentConfiguration interface{} `field:"optional" json:"emailOverviewAiAgentConfiguration" yaml:"emailOverviewAiAgentConfiguration"`
	// Configuration for the EMAIL_RESPONSE AI agent that generates professional email responses using knowledge base content.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-aiagentconfiguration.html#cfn-wisdom-aiagent-aiagentconfiguration-emailresponseaiagentconfiguration
	//
	EmailResponseAiAgentConfiguration interface{} `field:"optional" json:"emailResponseAiAgentConfiguration" yaml:"emailResponseAiAgentConfiguration"`
	// The configuration for AI Agents of type `MANUAL_SEARCH` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-aiagentconfiguration.html#cfn-wisdom-aiagent-aiagentconfiguration-manualsearchaiagentconfiguration
	//
	ManualSearchAiAgentConfiguration interface{} `field:"optional" json:"manualSearchAiAgentConfiguration" yaml:"manualSearchAiAgentConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-aiagentconfiguration.html#cfn-wisdom-aiagent-aiagentconfiguration-notetakingaiagentconfiguration
	//
	NoteTakingAiAgentConfiguration interface{} `field:"optional" json:"noteTakingAiAgentConfiguration" yaml:"noteTakingAiAgentConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-aiagentconfiguration.html#cfn-wisdom-aiagent-aiagentconfiguration-orchestrationaiagentconfiguration
	//
	OrchestrationAiAgentConfiguration interface{} `field:"optional" json:"orchestrationAiAgentConfiguration" yaml:"orchestrationAiAgentConfiguration"`
	// The self-service AI agent configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-aiagentconfiguration.html#cfn-wisdom-aiagent-aiagentconfiguration-selfserviceaiagentconfiguration
	//
	SelfServiceAiAgentConfiguration interface{} `field:"optional" json:"selfServiceAiAgentConfiguration" yaml:"selfServiceAiAgentConfiguration"`
}

