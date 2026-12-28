package awssagemaker


// The input for the data quality monitoring job.
//
// Currently endpoints are supported for input.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const dataQualityJobInputProperty: sagemaker.CfnDataQualityJobDefinitionPropsMixin.DataQualityJobInputProperty = {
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-dataqualityjobdefinition-dataqualityjobinput.html
//
type CfnDataQualityJobDefinitionPropsMixin_DataQualityJobInputProperty struct {
	// Input object for the batch transform job.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-dataqualityjobdefinition-dataqualityjobinput.html#cfn-sagemaker-dataqualityjobdefinition-dataqualityjobinput-batchtransforminput
	//
	BatchTransformInput interface{} `field:"optional" json:"batchTransformInput" yaml:"batchTransformInput"`
	// Input object for the endpoint.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-dataqualityjobdefinition-dataqualityjobinput.html#cfn-sagemaker-dataqualityjobdefinition-dataqualityjobinput-endpointinput
	//
	EndpointInput interface{} `field:"optional" json:"endpointInput" yaml:"endpointInput"`
}

