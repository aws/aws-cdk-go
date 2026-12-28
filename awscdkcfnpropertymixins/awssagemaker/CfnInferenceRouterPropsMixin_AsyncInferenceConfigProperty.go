package awssagemaker


// Set this when the routing target's destinations are asynchronous inference endpoints.
//
// A routing target without it serves real-time requests.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const asyncInferenceConfigProperty: sagemaker.CfnInferenceRouterPropsMixin.AsyncInferenceConfigProperty = {
//     clientConfig: {
//       maxTimeInBacklogSeconds: 123,
//     },
//     outputConfig: {
//       kmsKeyId: 'kmsKeyId',
//       notificationConfig: {
//         errorTopic: 'errorTopic',
//         successTopic: 'successTopic',
//       },
//       s3FailurePath: 's3FailurePath',
//       s3OutputPath: 's3OutputPath',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferencerouter-asyncinferenceconfig.html
//
type CfnInferenceRouterPropsMixin_AsyncInferenceConfigProperty struct {
	// How the Inference Router submits a request to a destination.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferencerouter-asyncinferenceconfig.html#cfn-sagemaker-inferencerouter-asyncinferenceconfig-clientconfig
	//
	ClientConfig interface{} `field:"optional" json:"clientConfig" yaml:"clientConfig"`
	// Where the results of asynchronous requests are written.
	//
	// Every destination of the routing target writes to these paths.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferencerouter-asyncinferenceconfig.html#cfn-sagemaker-inferencerouter-asyncinferenceconfig-outputconfig
	//
	OutputConfig interface{} `field:"optional" json:"outputConfig" yaml:"outputConfig"`
}

