package awssagemaker


// Specifies configuration for how an endpoint performs asynchronous inference.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const asyncInferenceConfigProperty: sagemaker.CfnEndpointConfigPropsMixin.AsyncInferenceConfigProperty = {
//     clientConfig: {
//       maxConcurrentInvocationsPerInstance: 123,
//     },
//     outputConfig: {
//       kmsKeyId: 'kmsKeyId',
//       notificationConfig: {
//         errorTopic: 'errorTopic',
//         includeInferenceResponseIn: ['includeInferenceResponseIn'],
//         successTopic: 'successTopic',
//       },
//       s3FailurePath: 's3FailurePath',
//       s3OutputPath: 's3OutputPath',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-endpointconfig-asyncinferenceconfig.html
//
type CfnEndpointConfigPropsMixin_AsyncInferenceConfigProperty struct {
	// Configures the behavior of the client used by SageMaker to interact with the model container during asynchronous inference.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-endpointconfig-asyncinferenceconfig.html#cfn-sagemaker-endpointconfig-asyncinferenceconfig-clientconfig
	//
	ClientConfig interface{} `field:"optional" json:"clientConfig" yaml:"clientConfig"`
	// Specifies the configuration for asynchronous inference invocation outputs.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-endpointconfig-asyncinferenceconfig.html#cfn-sagemaker-endpointconfig-asyncinferenceconfig-outputconfig
	//
	OutputConfig interface{} `field:"optional" json:"outputConfig" yaml:"outputConfig"`
}

