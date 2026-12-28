package awswisdom


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   const handoffAgentConfigurationProperty: wisdom.CfnAIAgentPropsMixin.HandoffAgentConfigurationProperty = {
//     agentTarget: {
//       aiAgentId: 'aiAgentId',
//       applicationId: 'applicationId',
//     },
//     audioStreamingEnabled: false,
//     immediateHandoff: false,
//     instruction: {
//       examples: ['examples'],
//       instruction: 'instruction',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-handoffagentconfiguration.html
//
type CfnAIAgentPropsMixin_HandoffAgentConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-handoffagentconfiguration.html#cfn-wisdom-aiagent-handoffagentconfiguration-agenttarget
	//
	AgentTarget interface{} `field:"optional" json:"agentTarget" yaml:"agentTarget"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-handoffagentconfiguration.html#cfn-wisdom-aiagent-handoffagentconfiguration-audiostreamingenabled
	//
	AudioStreamingEnabled interface{} `field:"optional" json:"audioStreamingEnabled" yaml:"audioStreamingEnabled"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-handoffagentconfiguration.html#cfn-wisdom-aiagent-handoffagentconfiguration-immediatehandoff
	//
	ImmediateHandoff interface{} `field:"optional" json:"immediateHandoff" yaml:"immediateHandoff"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-handoffagentconfiguration.html#cfn-wisdom-aiagent-handoffagentconfiguration-instruction
	//
	Instruction interface{} `field:"optional" json:"instruction" yaml:"instruction"`
}

