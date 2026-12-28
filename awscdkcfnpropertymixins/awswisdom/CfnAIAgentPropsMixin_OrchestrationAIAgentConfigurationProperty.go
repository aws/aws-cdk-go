package awswisdom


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
//   const orchestrationAIAgentConfigurationProperty: wisdom.CfnAIAgentPropsMixin.OrchestrationAIAgentConfigurationProperty = {
//     connectInstanceArn: 'connectInstanceArn',
//     inputSchemas: [inputSchemas],
//     locale: 'locale',
//     multiAgentConfigurations: [{
//       delegateAgentConfiguration: {
//         agentTarget: {
//           aiAgentId: 'aiAgentId',
//           applicationId: 'applicationId',
//         },
//         instruction: {
//           examples: ['examples'],
//           instruction: 'instruction',
//         },
//       },
//       handoffAgentConfiguration: {
//         agentTarget: {
//           aiAgentId: 'aiAgentId',
//           applicationId: 'applicationId',
//         },
//         audioStreamingEnabled: false,
//         immediateHandoff: false,
//         instruction: {
//           examples: ['examples'],
//           instruction: 'instruction',
//         },
//       },
//     }],
//     orchestrationAiGuardrailId: 'orchestrationAiGuardrailId',
//     orchestrationAiPromptId: 'orchestrationAiPromptId',
//     outputSchemas: [outputSchemas],
//     toolConfigurations: [{
//       annotations: annotations,
//       description: 'description',
//       inputSchema: inputSchema,
//       instruction: {
//         examples: ['examples'],
//         instruction: 'instruction',
//       },
//       outputFilters: [{
//         jsonPath: 'jsonPath',
//         outputConfiguration: {
//           outputVariableNameOverride: 'outputVariableNameOverride',
//           sessionDataNamespace: 'sessionDataNamespace',
//         },
//       }],
//       outputSchema: outputSchema,
//       overrideInputValues: [{
//         jsonPath: 'jsonPath',
//         value: {
//           constant: {
//             type: 'type',
//             value: 'value',
//           },
//         },
//       }],
//       title: 'title',
//       toolId: 'toolId',
//       toolName: 'toolName',
//       toolType: 'toolType',
//       userInteractionConfiguration: {
//         isUserConfirmationRequired: false,
//       },
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-orchestrationaiagentconfiguration.html
//
type CfnAIAgentPropsMixin_OrchestrationAIAgentConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-orchestrationaiagentconfiguration.html#cfn-wisdom-aiagent-orchestrationaiagentconfiguration-connectinstancearn
	//
	ConnectInstanceArn *string `field:"optional" json:"connectInstanceArn" yaml:"connectInstanceArn"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-orchestrationaiagentconfiguration.html#cfn-wisdom-aiagent-orchestrationaiagentconfiguration-inputschemas
	//
	InputSchemas interface{} `field:"optional" json:"inputSchemas" yaml:"inputSchemas"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-orchestrationaiagentconfiguration.html#cfn-wisdom-aiagent-orchestrationaiagentconfiguration-locale
	//
	Locale *string `field:"optional" json:"locale" yaml:"locale"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-orchestrationaiagentconfiguration.html#cfn-wisdom-aiagent-orchestrationaiagentconfiguration-multiagentconfigurations
	//
	MultiAgentConfigurations interface{} `field:"optional" json:"multiAgentConfigurations" yaml:"multiAgentConfigurations"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-orchestrationaiagentconfiguration.html#cfn-wisdom-aiagent-orchestrationaiagentconfiguration-orchestrationaiguardrailid
	//
	OrchestrationAiGuardrailId *string `field:"optional" json:"orchestrationAiGuardrailId" yaml:"orchestrationAiGuardrailId"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-orchestrationaiagentconfiguration.html#cfn-wisdom-aiagent-orchestrationaiagentconfiguration-orchestrationaipromptid
	//
	OrchestrationAiPromptId *string `field:"optional" json:"orchestrationAiPromptId" yaml:"orchestrationAiPromptId"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-orchestrationaiagentconfiguration.html#cfn-wisdom-aiagent-orchestrationaiagentconfiguration-outputschemas
	//
	OutputSchemas interface{} `field:"optional" json:"outputSchemas" yaml:"outputSchemas"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-orchestrationaiagentconfiguration.html#cfn-wisdom-aiagent-orchestrationaiagentconfiguration-toolconfigurations
	//
	ToolConfigurations interface{} `field:"optional" json:"toolConfigurations" yaml:"toolConfigurations"`
}

