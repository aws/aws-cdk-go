package awswisdom


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   const delegateAgentConfigurationProperty: wisdom.CfnAIAgentPropsMixin.DelegateAgentConfigurationProperty = {
//     agentTarget: {
//       aiAgentId: 'aiAgentId',
//       applicationId: 'applicationId',
//     },
//     instruction: {
//       examples: ['examples'],
//       instruction: 'instruction',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-delegateagentconfiguration.html
//
type CfnAIAgentPropsMixin_DelegateAgentConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-delegateagentconfiguration.html#cfn-wisdom-aiagent-delegateagentconfiguration-agenttarget
	//
	AgentTarget interface{} `field:"optional" json:"agentTarget" yaml:"agentTarget"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-delegateagentconfiguration.html#cfn-wisdom-aiagent-delegateagentconfiguration-instruction
	//
	Instruction interface{} `field:"optional" json:"instruction" yaml:"instruction"`
}

