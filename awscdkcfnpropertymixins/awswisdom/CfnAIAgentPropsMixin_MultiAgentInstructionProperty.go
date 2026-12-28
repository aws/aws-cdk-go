package awswisdom


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   const multiAgentInstructionProperty: wisdom.CfnAIAgentPropsMixin.MultiAgentInstructionProperty = {
//     examples: ['examples'],
//     instruction: 'instruction',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-multiagentinstruction.html
//
type CfnAIAgentPropsMixin_MultiAgentInstructionProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-multiagentinstruction.html#cfn-wisdom-aiagent-multiagentinstruction-examples
	//
	Examples *[]*string `field:"optional" json:"examples" yaml:"examples"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-multiagentinstruction.html#cfn-wisdom-aiagent-multiagentinstruction-instruction
	//
	Instruction *string `field:"optional" json:"instruction" yaml:"instruction"`
}

