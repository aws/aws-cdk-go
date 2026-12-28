package awsquicksight


// The key value pair of the persisted property.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const pluginVisualPropertyProperty: quicksight.CfnAnalysisPropsMixin.PluginVisualPropertyProperty = {
//     name: 'name',
//     value: 'value',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-pluginvisualproperty.html
//
type CfnAnalysisPropsMixin_PluginVisualPropertyProperty struct {
	// The name of the plugin visual property.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-pluginvisualproperty.html#cfn-quicksight-analysis-pluginvisualproperty-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The value of the plugin visual property.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-pluginvisualproperty.html#cfn-quicksight-analysis-pluginvisualproperty-value
	//
	Value *string `field:"optional" json:"value" yaml:"value"`
}

