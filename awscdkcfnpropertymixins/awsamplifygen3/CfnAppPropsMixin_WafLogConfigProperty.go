package awsamplifygen3


// WAF log delivery settings.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   wafLogConfigProperty := &WafLogConfigProperty{
//   	CloudWatchLogsConfig: &WafCloudWatchLogsConfigProperty{
//   		LogGroupArn: jsii.String("logGroupArn"),
//   		SamplingRate: jsii.Number(123),
//   		Scope: jsii.String("scope"),
//   		Status: jsii.String("status"),
//   	},
//   	S3Config: &WafS3ConfigProperty{
//   		BucketArn: jsii.String("bucketArn"),
//   		SamplingRate: jsii.Number(123),
//   		Scope: jsii.String("scope"),
//   		Status: jsii.String("status"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-waflogconfig.html
//
type CfnAppPropsMixin_WafLogConfigProperty struct {
	// Delivery of WAF logs to CloudWatch Logs.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-waflogconfig.html#cfn-amplifygen3-app-waflogconfig-cloudwatchlogsconfig
	//
	CloudWatchLogsConfig interface{} `field:"optional" json:"cloudWatchLogsConfig" yaml:"cloudWatchLogsConfig"`
	// Delivery of WAF logs to Amazon S3.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-waflogconfig.html#cfn-amplifygen3-app-waflogconfig-s3config
	//
	S3Config interface{} `field:"optional" json:"s3Config" yaml:"s3Config"`
}

