package awsamplifygen3


// Delivery of database logs to CloudWatch Logs.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   databaseCloudWatchLogsConfigProperty := &DatabaseCloudWatchLogsConfigProperty{
//   	Status: jsii.String("status"),
//
//   	// the properties below are optional
//   	LogGroupArn: jsii.String("logGroupArn"),
//   	SamplingRate: jsii.Number(123),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-databasecloudwatchlogsconfig.html
//
type CfnEnvironment_DatabaseCloudWatchLogsConfigProperty struct {
	// Whether delivery is enabled.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-databasecloudwatchlogsconfig.html#cfn-amplifygen3-environment-databasecloudwatchlogsconfig-status
	//
	Status *string `field:"required" json:"status" yaml:"status"`
	// The ARN of the log group that receives the logs.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-databasecloudwatchlogsconfig.html#cfn-amplifygen3-environment-databasecloudwatchlogsconfig-loggrouparn
	//
	LogGroupArn *string `field:"optional" json:"logGroupArn" yaml:"logGroupArn"`
	// The percentage of requests to log, from 0 to 100.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-databasecloudwatchlogsconfig.html#cfn-amplifygen3-environment-databasecloudwatchlogsconfig-samplingrate
	//
	SamplingRate *float64 `field:"optional" json:"samplingRate" yaml:"samplingRate"`
}

