package awswisdom


// An object that can be used to specify tag conditions.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   const tagConditionProperty: wisdom.CfnAIAgentPropsMixin.TagConditionProperty = {
//     key: 'key',
//     value: 'value',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-tagcondition.html
//
type CfnAIAgentPropsMixin_TagConditionProperty struct {
	// The tag key in the tag condition.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-tagcondition.html#cfn-wisdom-aiagent-tagcondition-key
	//
	Key *string `field:"optional" json:"key" yaml:"key"`
	// The tag value in the tag condition.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-tagcondition.html#cfn-wisdom-aiagent-tagcondition-value
	//
	Value *string `field:"optional" json:"value" yaml:"value"`
}

