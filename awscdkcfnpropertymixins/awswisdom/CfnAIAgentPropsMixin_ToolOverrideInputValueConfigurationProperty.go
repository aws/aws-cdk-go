package awswisdom


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   const toolOverrideInputValueConfigurationProperty: wisdom.CfnAIAgentPropsMixin.ToolOverrideInputValueConfigurationProperty = {
//     constant: {
//       type: 'type',
//       value: 'value',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-tooloverrideinputvalueconfiguration.html
//
type CfnAIAgentPropsMixin_ToolOverrideInputValueConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-tooloverrideinputvalueconfiguration.html#cfn-wisdom-aiagent-tooloverrideinputvalueconfiguration-constant
	//
	Constant interface{} `field:"optional" json:"constant" yaml:"constant"`
}

