package awssagemaker


// The dataset format of the data to monitor.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const datasetFormatProperty: sagemaker.CfnMonitoringSchedulePropsMixin.DatasetFormatProperty = {
//     csv: {
//       header: false,
//     },
//     json: {
//       line: false,
//     },
//     parquet: false,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-monitoringschedule-datasetformat.html
//
type CfnMonitoringSchedulePropsMixin_DatasetFormatProperty struct {
	// The CSV format.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-monitoringschedule-datasetformat.html#cfn-sagemaker-monitoringschedule-datasetformat-csv
	//
	Csv interface{} `field:"optional" json:"csv" yaml:"csv"`
	// The Json format.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-monitoringschedule-datasetformat.html#cfn-sagemaker-monitoringschedule-datasetformat-json
	//
	Json interface{} `field:"optional" json:"json" yaml:"json"`
	// A flag indicating if the dataset format is Parquet.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-monitoringschedule-datasetformat.html#cfn-sagemaker-monitoringschedule-datasetformat-parquet
	//
	Parquet interface{} `field:"optional" json:"parquet" yaml:"parquet"`
}

