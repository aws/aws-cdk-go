package awsquicksight


// The incremental refresh configuration for a dataset.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const incrementalRefreshProperty: quicksight.CfnDataSetPropsMixin.IncrementalRefreshProperty = {
//     lookbackWindow: {
//       columnName: 'columnName',
//       size: 123,
//       sizeUnit: 'sizeUnit',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-incrementalrefresh.html
//
type CfnDataSetPropsMixin_IncrementalRefreshProperty struct {
	// The lookback window setup for an incremental refresh configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-incrementalrefresh.html#cfn-quicksight-dataset-incrementalrefresh-lookbackwindow
	//
	LookbackWindow interface{} `field:"optional" json:"lookbackWindow" yaml:"lookbackWindow"`
}

