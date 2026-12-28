package awsquicksight


// The refresh configuration of a dataset.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const refreshConfigurationProperty: quicksight.CfnDataSetPropsMixin.RefreshConfigurationProperty = {
//     incrementalRefresh: {
//       lookbackWindow: {
//         columnName: 'columnName',
//         size: 123,
//         sizeUnit: 'sizeUnit',
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-refreshconfiguration.html
//
type CfnDataSetPropsMixin_RefreshConfigurationProperty struct {
	// The incremental refresh for the dataset.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-refreshconfiguration.html#cfn-quicksight-dataset-refreshconfiguration-incrementalrefresh
	//
	IncrementalRefresh interface{} `field:"optional" json:"incrementalRefresh" yaml:"incrementalRefresh"`
}

