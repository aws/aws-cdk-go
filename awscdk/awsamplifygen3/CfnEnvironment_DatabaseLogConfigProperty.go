package awsamplifygen3


// Database log delivery settings.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   databaseLogConfigProperty := &DatabaseLogConfigProperty{
//   	CloudWatchLogsConfig: &DatabaseCloudWatchLogsConfigProperty{
//   		Status: jsii.String("status"),
//
//   		// the properties below are optional
//   		LogGroupArn: jsii.String("logGroupArn"),
//   		SamplingRate: jsii.Number(123),
//   	},
//   	S3Config: &DatabaseS3ConfigProperty{
//   		Status: jsii.String("status"),
//
//   		// the properties below are optional
//   		BucketArn: jsii.String("bucketArn"),
//   		SamplingRate: jsii.Number(123),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-databaselogconfig.html
//
type CfnEnvironment_DatabaseLogConfigProperty struct {
	// Delivery of database logs to CloudWatch Logs.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-databaselogconfig.html#cfn-amplifygen3-environment-databaselogconfig-cloudwatchlogsconfig
	//
	CloudWatchLogsConfig interface{} `field:"optional" json:"cloudWatchLogsConfig" yaml:"cloudWatchLogsConfig"`
	// Delivery of database logs to Amazon S3.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-databaselogconfig.html#cfn-amplifygen3-environment-databaselogconfig-s3config
	//
	S3Config interface{} `field:"optional" json:"s3Config" yaml:"s3Config"`
}

