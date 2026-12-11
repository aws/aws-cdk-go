package awssagemaker


// Where the results of asynchronous requests are written.
//
// Every destination of the routing target writes to these paths.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   asyncInferenceOutputConfigProperty := &AsyncInferenceOutputConfigProperty{
//   	S3FailurePath: jsii.String("s3FailurePath"),
//   	S3OutputPath: jsii.String("s3OutputPath"),
//
//   	// the properties below are optional
//   	KmsKeyId: jsii.String("kmsKeyId"),
//   	NotificationConfig: &AsyncInferenceNotificationConfigProperty{
//   		ErrorTopic: jsii.String("errorTopic"),
//   		SuccessTopic: jsii.String("successTopic"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferencerouter-asyncinferenceoutputconfig.html
//
type CfnInferenceRouter_AsyncInferenceOutputConfigProperty struct {
	// The Amazon S3 location for failed requests.
	//
	// It can be in any Region and account.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferencerouter-asyncinferenceoutputconfig.html#cfn-sagemaker-inferencerouter-asyncinferenceoutputconfig-s3failurepath
	//
	S3FailurePath *string `field:"required" json:"s3FailurePath" yaml:"s3FailurePath"`
	// The Amazon S3 location for successful results.
	//
	// It can be in any Region and account.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferencerouter-asyncinferenceoutputconfig.html#cfn-sagemaker-inferencerouter-asyncinferenceoutputconfig-s3outputpath
	//
	S3OutputPath *string `field:"required" json:"s3OutputPath" yaml:"s3OutputPath"`
	// The AWS KMS key that encrypts the results.
	//
	// If any destination is in a different account or Region from the Inference Router, use a key ARN or an alias ARN.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferencerouter-asyncinferenceoutputconfig.html#cfn-sagemaker-inferencerouter-asyncinferenceoutputconfig-kmskeyid
	//
	KmsKeyId *string `field:"optional" json:"kmsKeyId" yaml:"kmsKeyId"`
	// The SNS topics the Inference Router publishes a completion to.
	//
	// The notification carries the location of the result, not the result.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-inferencerouter-asyncinferenceoutputconfig.html#cfn-sagemaker-inferencerouter-asyncinferenceoutputconfig-notificationconfig
	//
	NotificationConfig interface{} `field:"optional" json:"notificationConfig" yaml:"notificationConfig"`
}

