package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const performanceConfigurationProperty: quicksight.CfnDataSetPropsMixin.PerformanceConfigurationProperty = {
//     uniqueKeys: [{
//       columnNames: ['columnNames'],
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-performanceconfiguration.html
//
type CfnDataSetPropsMixin_PerformanceConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-performanceconfiguration.html#cfn-quicksight-dataset-performanceconfiguration-uniquekeys
	//
	UniqueKeys interface{} `field:"optional" json:"uniqueKeys" yaml:"uniqueKeys"`
}

