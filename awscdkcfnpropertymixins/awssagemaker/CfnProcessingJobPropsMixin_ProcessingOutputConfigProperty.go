package awssagemaker


// Configuration for uploading output from the processing container.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const processingOutputConfigProperty: sagemaker.CfnProcessingJobPropsMixin.ProcessingOutputConfigProperty = {
//     kmsKeyId: 'kmsKeyId',
//     outputs: [{
//       appManaged: false,
//       featureStoreOutput: {
//         featureGroupName: 'featureGroupName',
//       },
//       outputName: 'outputName',
//       s3Output: {
//         localPath: 'localPath',
//         s3UploadMode: 's3UploadMode',
//         s3Uri: 's3Uri',
//       },
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-processingjob-processingoutputconfig.html
//
type CfnProcessingJobPropsMixin_ProcessingOutputConfigProperty struct {
	// The AWS Key Management Service ( AWS KMS) key that Amazon SageMaker uses to encrypt the processing job output.
	//
	// `KmsKeyId` can be an ID of a KMS key, ARN of a KMS key, or alias of a KMS key. The `KmsKeyId` is applied to all outputs.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-processingjob-processingoutputconfig.html#cfn-sagemaker-processingjob-processingoutputconfig-kmskeyid
	//
	KmsKeyId *string `field:"optional" json:"kmsKeyId" yaml:"kmsKeyId"`
	// An array of outputs configuring the data to upload from the processing container.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-processingjob-processingoutputconfig.html#cfn-sagemaker-processingjob-processingoutputconfig-outputs
	//
	Outputs interface{} `field:"optional" json:"outputs" yaml:"outputs"`
}

