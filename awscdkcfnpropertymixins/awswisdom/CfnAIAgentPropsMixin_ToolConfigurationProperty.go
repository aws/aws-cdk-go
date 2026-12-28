package awswisdom


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//
//   declare const annotations: any;
//   declare const inputSchema: any;
//   declare const outputSchema: any;
//   const toolConfigurationProperty: wisdom.CfnAIAgentPropsMixin.ToolConfigurationProperty = {
//     annotations: annotations,
//     description: 'description',
//     inputSchema: inputSchema,
//     instruction: {
//       examples: ['examples'],
//       instruction: 'instruction',
//     },
//     outputFilters: [{
//       jsonPath: 'jsonPath',
//       outputConfiguration: {
//         outputVariableNameOverride: 'outputVariableNameOverride',
//         sessionDataNamespace: 'sessionDataNamespace',
//       },
//     }],
//     outputSchema: outputSchema,
//     overrideInputValues: [{
//       jsonPath: 'jsonPath',
//       value: {
//         constant: {
//           type: 'type',
//           value: 'value',
//         },
//       },
//     }],
//     title: 'title',
//     toolId: 'toolId',
//     toolName: 'toolName',
//     toolType: 'toolType',
//     userInteractionConfiguration: {
//       isUserConfirmationRequired: false,
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-toolconfiguration.html
//
type CfnAIAgentPropsMixin_ToolConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-toolconfiguration.html#cfn-wisdom-aiagent-toolconfiguration-annotations
	//
	Annotations interface{} `field:"optional" json:"annotations" yaml:"annotations"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-toolconfiguration.html#cfn-wisdom-aiagent-toolconfiguration-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-toolconfiguration.html#cfn-wisdom-aiagent-toolconfiguration-inputschema
	//
	InputSchema interface{} `field:"optional" json:"inputSchema" yaml:"inputSchema"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-toolconfiguration.html#cfn-wisdom-aiagent-toolconfiguration-instruction
	//
	Instruction interface{} `field:"optional" json:"instruction" yaml:"instruction"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-toolconfiguration.html#cfn-wisdom-aiagent-toolconfiguration-outputfilters
	//
	OutputFilters interface{} `field:"optional" json:"outputFilters" yaml:"outputFilters"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-toolconfiguration.html#cfn-wisdom-aiagent-toolconfiguration-outputschema
	//
	OutputSchema interface{} `field:"optional" json:"outputSchema" yaml:"outputSchema"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-toolconfiguration.html#cfn-wisdom-aiagent-toolconfiguration-overrideinputvalues
	//
	OverrideInputValues interface{} `field:"optional" json:"overrideInputValues" yaml:"overrideInputValues"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-toolconfiguration.html#cfn-wisdom-aiagent-toolconfiguration-title
	//
	Title *string `field:"optional" json:"title" yaml:"title"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-toolconfiguration.html#cfn-wisdom-aiagent-toolconfiguration-toolid
	//
	ToolId *string `field:"optional" json:"toolId" yaml:"toolId"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-toolconfiguration.html#cfn-wisdom-aiagent-toolconfiguration-toolname
	//
	ToolName *string `field:"optional" json:"toolName" yaml:"toolName"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-toolconfiguration.html#cfn-wisdom-aiagent-toolconfiguration-tooltype
	//
	ToolType *string `field:"optional" json:"toolType" yaml:"toolType"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-aiagent-toolconfiguration.html#cfn-wisdom-aiagent-toolconfiguration-userinteractionconfiguration
	//
	UserInteractionConfiguration interface{} `field:"optional" json:"userInteractionConfiguration" yaml:"userInteractionConfiguration"`
}

