package awswisdom


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   const multiAgentConfigurationProperty: wisdom.CfnAIAgentPropsMixin.MultiAgentConfigurationProperty = {
//     delegateAgentConfiguration: {
//       agentTarget: {
//         aiAgentId: 'aiAgentId',
//         applicationId: 'applicationId',
//       },
//       instruction: {
//         examples: ['examples'],
//         instruction: 'instruction',
//       },
//     },
//     handoffAgentConfiguration: {
//       agentTarget: {
//         aiAgentId: 'aiAgentId',
//         applicationId: 'applicationId',
//       },
//       audioStreamingEnabled: false,
//       immediateHandoff: false,
//       instruction: {
//         examples: ['examples'],
//         instruction: 'instruction',
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-multiagentconfiguration.html
//
type CfnAIAgentPropsMixin_MultiAgentConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-multiagentconfiguration.html#cfn-wisdom-aiagent-multiagentconfiguration-delegateagentconfiguration
	//
	DelegateAgentConfiguration interface{} `field:"optional" json:"delegateAgentConfiguration" yaml:"delegateAgentConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-multiagentconfiguration.html#cfn-wisdom-aiagent-multiagentconfiguration-handoffagentconfiguration
	//
	HandoffAgentConfiguration interface{} `field:"optional" json:"handoffAgentConfiguration" yaml:"handoffAgentConfiguration"`
}

