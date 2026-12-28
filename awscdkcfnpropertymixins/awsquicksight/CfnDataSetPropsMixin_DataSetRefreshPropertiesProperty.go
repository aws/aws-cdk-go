package awsquicksight


// The refresh properties of a dataset.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const dataSetRefreshPropertiesProperty: quicksight.CfnDataSetPropsMixin.DataSetRefreshPropertiesProperty = {
//     failureConfiguration: {
//       emailAlert: {
//         alertStatus: 'alertStatus',
//       },
//     },
//     refreshConfiguration: {
//       incrementalRefresh: {
//         lookbackWindow: {
//           columnName: 'columnName',
//           size: 123,
//           sizeUnit: 'sizeUnit',
//         },
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-datasetrefreshproperties.html
//
type CfnDataSetPropsMixin_DataSetRefreshPropertiesProperty struct {
	// The failure configuration for a dataset.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-datasetrefreshproperties.html#cfn-quicksight-dataset-datasetrefreshproperties-failureconfiguration
	//
	FailureConfiguration interface{} `field:"optional" json:"failureConfiguration" yaml:"failureConfiguration"`
	// The refresh configuration for a dataset.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-datasetrefreshproperties.html#cfn-quicksight-dataset-datasetrefreshproperties-refreshconfiguration
	//
	RefreshConfiguration interface{} `field:"optional" json:"refreshConfiguration" yaml:"refreshConfiguration"`
}

