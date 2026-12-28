package awssagemaker


// Inputs for the model explainability job.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const modelExplainabilityJobInputProperty: sagemaker.CfnModelExplainabilityJobDefinitionPropsMixin.ModelExplainabilityJobInputProperty = {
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
//       featuresAttribute: 'featuresAttribute',
//       inferenceAttribute: 'inferenceAttribute',
//       localPath: 'localPath',
//       probabilityAttribute: 'probabilityAttribute',
//       s3DataDistributionType: 's3DataDistributionType',
//       s3InputMode: 's3InputMode',
//     },
//     endpointInput: {
//       endpointName: 'endpointName',
//       featuresAttribute: 'featuresAttribute',
//       inferenceAttribute: 'inferenceAttribute',
//       localPath: 'localPath',
//       probabilityAttribute: 'probabilityAttribute',
//       s3DataDistributionType: 's3DataDistributionType',
//       s3InputMode: 's3InputMode',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelexplainabilityjobdefinition-modelexplainabilityjobinput.html
//
type CfnModelExplainabilityJobDefinitionPropsMixin_ModelExplainabilityJobInputProperty struct {
	// Input object for the batch transform job.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelexplainabilityjobdefinition-modelexplainabilityjobinput.html#cfn-sagemaker-modelexplainabilityjobdefinition-modelexplainabilityjobinput-batchtransforminput
	//
	BatchTransformInput interface{} `field:"optional" json:"batchTransformInput" yaml:"batchTransformInput"`
	// Input object for the endpoint.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelexplainabilityjobdefinition-modelexplainabilityjobinput.html#cfn-sagemaker-modelexplainabilityjobdefinition-modelexplainabilityjobinput-endpointinput
	//
	EndpointInput interface{} `field:"optional" json:"endpointInput" yaml:"endpointInput"`
}

