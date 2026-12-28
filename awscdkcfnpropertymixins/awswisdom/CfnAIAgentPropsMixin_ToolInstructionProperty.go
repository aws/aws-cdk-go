package awswisdom


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   const toolInstructionProperty: wisdom.CfnAIAgentPropsMixin.ToolInstructionProperty = {
//     examples: ['examples'],
//     instruction: 'instruction',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-toolinstruction.html
//
type CfnAIAgentPropsMixin_ToolInstructionProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-toolinstruction.html#cfn-wisdom-aiagent-toolinstruction-examples
	//
	Examples *[]*string `field:"optional" json:"examples" yaml:"examples"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-toolinstruction.html#cfn-wisdom-aiagent-toolinstruction-instruction
	//
	Instruction *string `field:"optional" json:"instruction" yaml:"instruction"`
}

