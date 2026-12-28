package awswisdom


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   const toolOutputConfigurationProperty: wisdom.CfnAIAgentPropsMixin.ToolOutputConfigurationProperty = {
//     outputVariableNameOverride: 'outputVariableNameOverride',
//     sessionDataNamespace: 'sessionDataNamespace',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-tooloutputconfiguration.html
//
type CfnAIAgentPropsMixin_ToolOutputConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-tooloutputconfiguration.html#cfn-wisdom-aiagent-tooloutputconfiguration-outputvariablenameoverride
	//
	OutputVariableNameOverride *string `field:"optional" json:"outputVariableNameOverride" yaml:"outputVariableNameOverride"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-tooloutputconfiguration.html#cfn-wisdom-aiagent-tooloutputconfiguration-sessiondatanamespace
	//
	SessionDataNamespace *string `field:"optional" json:"sessionDataNamespace" yaml:"sessionDataNamespace"`
}

