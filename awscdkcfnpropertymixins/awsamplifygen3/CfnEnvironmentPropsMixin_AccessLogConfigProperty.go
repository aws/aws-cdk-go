package awsamplifygen3


// Access log delivery settings.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   accessLogConfigProperty := &AccessLogConfigProperty{
//   	CloudWatchLogsConfig: &AccessLogCloudWatchLogsConfigProperty{
//   		LogGroupArn: jsii.String("logGroupArn"),
//   		SamplingRate: jsii.Number(123),
//   		Status: jsii.String("status"),
//   	},
//   	S3Config: &AccessLogS3ConfigProperty{
//   		BucketArn: jsii.String("bucketArn"),
//   		SamplingRate: jsii.Number(123),
//   		Status: jsii.String("status"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-accesslogconfig.html
//
type CfnEnvironmentPropsMixin_AccessLogConfigProperty struct {
	// Delivery of access logs to CloudWatch Logs.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-accesslogconfig.html#cfn-amplifygen3-environment-accesslogconfig-cloudwatchlogsconfig
	//
	CloudWatchLogsConfig interface{} `field:"optional" json:"cloudWatchLogsConfig" yaml:"cloudWatchLogsConfig"`
	// Delivery of access logs to Amazon S3.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-accesslogconfig.html#cfn-amplifygen3-environment-accesslogconfig-s3config
	//
	S3Config interface{} `field:"optional" json:"s3Config" yaml:"s3Config"`
}

