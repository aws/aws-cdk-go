package awsamplifygen3


// Delivery of database logs to CloudWatch Logs.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   databaseCloudWatchLogsConfigProperty := &DatabaseCloudWatchLogsConfigProperty{
//   	LogGroupArn: jsii.String("logGroupArn"),
//   	SamplingRate: jsii.Number(123),
//   	Status: jsii.String("status"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-databasecloudwatchlogsconfig.html
//
type CfnEnvironmentPropsMixin_DatabaseCloudWatchLogsConfigProperty struct {
	// The ARN of the log group that receives the logs.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-databasecloudwatchlogsconfig.html#cfn-amplifygen3-environment-databasecloudwatchlogsconfig-loggrouparn
	//
	LogGroupArn *string `field:"optional" json:"logGroupArn" yaml:"logGroupArn"`
	// The percentage of requests to log, from 0 to 100.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-databasecloudwatchlogsconfig.html#cfn-amplifygen3-environment-databasecloudwatchlogsconfig-samplingrate
	//
	SamplingRate *float64 `field:"optional" json:"samplingRate" yaml:"samplingRate"`
	// Whether delivery is enabled.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-databasecloudwatchlogsconfig.html#cfn-amplifygen3-environment-databasecloudwatchlogsconfig-status
	//
	Status *string `field:"optional" json:"status" yaml:"status"`
}

