package awssagemaker


// Inputs for the model bias job.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const modelBiasJobInputProperty: sagemaker.CfnModelBiasJobDefinitionPropsMixin.ModelBiasJobInputProperty = {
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
//       featuresAttribute: 'featuresAttribute',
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
//       featuresAttribute: 'featuresAttribute',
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelbiasjobdefinition-modelbiasjobinput.html
//
type CfnModelBiasJobDefinitionPropsMixin_ModelBiasJobInputProperty struct {
	// Input object for the batch transform job.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelbiasjobdefinition-modelbiasjobinput.html#cfn-sagemaker-modelbiasjobdefinition-modelbiasjobinput-batchtransforminput
	//
	BatchTransformInput interface{} `field:"optional" json:"batchTransformInput" yaml:"batchTransformInput"`
	// Input object for the endpoint.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelbiasjobdefinition-modelbiasjobinput.html#cfn-sagemaker-modelbiasjobdefinition-modelbiasjobinput-endpointinput
	//
	EndpointInput interface{} `field:"optional" json:"endpointInput" yaml:"endpointInput"`
	// Location of ground truth labels to use in model bias job.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelbiasjobdefinition-modelbiasjobinput.html#cfn-sagemaker-modelbiasjobdefinition-modelbiasjobinput-groundtruths3input
	//
	GroundTruthS3Input interface{} `field:"optional" json:"groundTruthS3Input" yaml:"groundTruthS3Input"`
}

