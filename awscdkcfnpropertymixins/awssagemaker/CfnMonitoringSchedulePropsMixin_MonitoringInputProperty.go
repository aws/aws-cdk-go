package awssagemaker


// The inputs for a monitoring job.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const monitoringInputProperty: sagemaker.CfnMonitoringSchedulePropsMixin.MonitoringInputProperty = {
//     batchTransformInput: {
//       dataCapturedDestinationS3Uri: 'dataCapturedDestinationS3Uri',
//       datasetFormat: {
//         csv: {
//           header: false,
//         },
//         json: {
//           line: false,
//         },
//         parquet: false,
//       },
//       excludeFeaturesAttribute: 'excludeFeaturesAttribute',
//       localPath: 'localPath',
//       s3DataDistributionType: 's3DataDistributionType',
//       s3InputMode: 's3InputMode',
//     },
//     endpointInput: {
//       endpointName: 'endpointName',
//       excludeFeaturesAttribute: 'excludeFeaturesAttribute',
//       localPath: 'localPath',
//       s3DataDistributionType: 's3DataDistributionType',
//       s3InputMode: 's3InputMode',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-monitoringschedule-monitoringinput.html
//
type CfnMonitoringSchedulePropsMixin_MonitoringInputProperty struct {
	// Input object for the batch transform job.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-monitoringschedule-monitoringinput.html#cfn-sagemaker-monitoringschedule-monitoringinput-batchtransforminput
	//
	BatchTransformInput interface{} `field:"optional" json:"batchTransformInput" yaml:"batchTransformInput"`
	// The endpoint for a monitoring job.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-monitoringschedule-monitoringinput.html#cfn-sagemaker-monitoringschedule-monitoringinput-endpointinput
	//
	EndpointInput interface{} `field:"optional" json:"endpointInput" yaml:"endpointInput"`
}

