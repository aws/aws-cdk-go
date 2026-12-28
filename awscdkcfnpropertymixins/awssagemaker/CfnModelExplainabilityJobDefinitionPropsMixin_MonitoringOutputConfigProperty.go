package awssagemaker


// The output configuration for monitoring jobs.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const monitoringOutputConfigProperty: sagemaker.CfnModelExplainabilityJobDefinitionPropsMixin.MonitoringOutputConfigProperty = {
//     kmsKeyId: 'kmsKeyId',
//     monitoringOutputs: [{
//       s3Output: {
//         localPath: 'localPath',
//         s3UploadMode: 's3UploadMode',
//         s3Uri: 's3Uri',
//       },
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelexplainabilityjobdefinition-monitoringoutputconfig.html
//
type CfnModelExplainabilityJobDefinitionPropsMixin_MonitoringOutputConfigProperty struct {
	// The AWS Key Management Service ( AWS  ) key that Amazon SageMaker AI uses to encrypt the model artifacts at rest using Amazon S3 server-side encryption.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelexplainabilityjobdefinition-monitoringoutputconfig.html#cfn-sagemaker-modelexplainabilityjobdefinition-monitoringoutputconfig-kmskeyid
	//
	KmsKeyId *string `field:"optional" json:"kmsKeyId" yaml:"kmsKeyId"`
	// Monitoring outputs for monitoring jobs.
	//
	// This is where the output of the periodic monitoring jobs is uploaded.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelexplainabilityjobdefinition-monitoringoutputconfig.html#cfn-sagemaker-modelexplainabilityjobdefinition-monitoringoutputconfig-monitoringoutputs
	//
	MonitoringOutputs interface{} `field:"optional" json:"monitoringOutputs" yaml:"monitoringOutputs"`
}

