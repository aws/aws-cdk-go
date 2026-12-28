package awswisdom


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   const toolOverrideInputValueProperty: wisdom.CfnAIAgentPropsMixin.ToolOverrideInputValueProperty = {
//     jsonPath: 'jsonPath',
//     value: {
//       constant: {
//         type: 'type',
//         value: 'value',
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-tooloverrideinputvalue.html
//
type CfnAIAgentPropsMixin_ToolOverrideInputValueProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-tooloverrideinputvalue.html#cfn-wisdom-aiagent-tooloverrideinputvalue-jsonpath
	//
	JsonPath *string `field:"optional" json:"jsonPath" yaml:"jsonPath"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-tooloverrideinputvalue.html#cfn-wisdom-aiagent-tooloverrideinputvalue-value
	//
	Value interface{} `field:"optional" json:"value" yaml:"value"`
}

