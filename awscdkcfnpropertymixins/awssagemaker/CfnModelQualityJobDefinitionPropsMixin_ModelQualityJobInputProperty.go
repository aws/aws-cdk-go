package awssagemaker


// The input for the model quality monitoring job.
//
// Currently endpoints are supported for input for model quality monitoring jobs.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const modelQualityJobInputProperty: sagemaker.CfnModelQualityJobDefinitionPropsMixin.ModelQualityJobInputProperty = {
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
//       endTimeOffset: 'endTimeOffset',
//       inferenceAttribute: 'inferenceAttribute',
//       localPath: 'localPath',
//       probabilityAttribute: 'probabilityAttribute',
//       probabilityThresholdAttribute: 123,
//       s3DataDistributionType: 's3DataDistributionType',
//       s3InputMode: 's3InputMode',
//       startTimeOffset: 'startTimeOffset',
//     },
//     endpointInput: {
//       endpointName: 'endpointName',
//       endTimeOffset: 'endTimeOffset',
//       inferenceAttribute: 'inferenceAttribute',
//       localPath: 'localPath',
//       probabilityAttribute: 'probabilityAttribute',
//       probabilityThresholdAttribute: 123,
//       s3DataDistributionType: 's3DataDistributionType',
//       s3InputMode: 's3InputMode',
//       startTimeOffset: 'startTimeOffset',
//     },
//     groundTruthS3Input: {
//       s3Uri: 's3Uri',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelqualityjobdefinition-modelqualityjobinput.html
//
type CfnModelQualityJobDefinitionPropsMixin_ModelQualityJobInputProperty struct {
	// Input object for the batch transform job.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelqualityjobdefinition-modelqualityjobinput.html#cfn-sagemaker-modelqualityjobdefinition-modelqualityjobinput-batchtransforminput
	//
	BatchTransformInput interface{} `field:"optional" json:"batchTransformInput" yaml:"batchTransformInput"`
	// Input object for the endpoint.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelqualityjobdefinition-modelqualityjobinput.html#cfn-sagemaker-modelqualityjobdefinition-modelqualityjobinput-endpointinput
	//
	EndpointInput interface{} `field:"optional" json:"endpointInput" yaml:"endpointInput"`
	// The ground truth label provided for the model.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelqualityjobdefinition-modelqualityjobinput.html#cfn-sagemaker-modelqualityjobdefinition-modelqualityjobinput-groundtruths3input
	//
	GroundTruthS3Input interface{} `field:"optional" json:"groundTruthS3Input" yaml:"groundTruthS3Input"`
}

