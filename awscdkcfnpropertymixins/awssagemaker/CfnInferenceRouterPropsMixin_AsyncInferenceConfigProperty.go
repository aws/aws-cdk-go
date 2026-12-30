package awssagemaker


// Set this when the routing target's destinations are asynchronous inference endpoints.
//
// A routing target without it serves real-time requests.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   asyncInferenceConfigProperty := &AsyncInferenceConfigProperty{
//   	ClientConfig: &AsyncInferenceClientConfigProperty{
//   		MaxTimeInBacklogSeconds: jsii.Number(123),
//   	},
//   	OutputConfig: &AsyncInferenceOutputConfigProperty{
//   		KmsKeyId: jsii.String("kmsKeyId"),
//   		NotificationConfig: &AsyncInferenceNotificationConfigProperty{
//   			ErrorTopic: jsii.String("errorTopic"),
//   			SuccessTopic: jsii.String("successTopic"),
//   		},
//   		S3FailurePath: jsii.String("s3FailurePath"),
//   		S3OutputPath: jsii.String("s3OutputPath"),
//   	},
//   }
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

