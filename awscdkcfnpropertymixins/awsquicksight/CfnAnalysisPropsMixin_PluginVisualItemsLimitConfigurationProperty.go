package awsquicksight


// A query limits configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const pluginVisualItemsLimitConfigurationProperty: quicksight.CfnAnalysisPropsMixin.PluginVisualItemsLimitConfigurationProperty = {
//     itemsLimit: 123,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-pluginvisualitemslimitconfiguration.html
//
type CfnAnalysisPropsMixin_PluginVisualItemsLimitConfigurationProperty struct {
	// Determines how many values are be fetched at once.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-pluginvisualitemslimitconfiguration.html#cfn-quicksight-analysis-pluginvisualitemslimitconfiguration-itemslimit
	//
	ItemsLimit *float64 `field:"optional" json:"itemsLimit" yaml:"itemsLimit"`
}

