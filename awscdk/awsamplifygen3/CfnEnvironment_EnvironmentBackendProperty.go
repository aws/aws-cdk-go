package awsamplifygen3


// Backend settings for the environment.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var auth interface{}
//
//   environmentBackendProperty := &EnvironmentBackendProperty{
//   	Auth: auth,
//   	Database: &DatabaseConfigProperty{
//   		BackupRetentionDays: jsii.Number(123),
//   		MaxBackendCapacityUnits: jsii.Number(123),
//   	},
//   	DatabaseLogConfig: &DatabaseLogConfigProperty{
//   		CloudWatchLogsConfig: &DatabaseCloudWatchLogsConfigProperty{
//   			Status: jsii.String("status"),
//
//   			// the properties below are optional
//   			LogGroupArn: jsii.String("logGroupArn"),
//   			SamplingRate: jsii.Number(123),
//   		},
//   		S3Config: &DatabaseS3ConfigProperty{
//   			Status: jsii.String("status"),
//
//   			// the properties below are optional
//   			BucketArn: jsii.String("bucketArn"),
//   			SamplingRate: jsii.Number(123),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-environmentbackend.html
//
type CfnEnvironment_EnvironmentBackendProperty struct {
	// The authentication configuration document.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-environmentbackend.html#cfn-amplifygen3-environment-environmentbackend-auth
	//
	Auth interface{} `field:"optional" json:"auth" yaml:"auth"`
	// Database settings for the environment's backend.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-environmentbackend.html#cfn-amplifygen3-environment-environmentbackend-database
	//
	Database interface{} `field:"optional" json:"database" yaml:"database"`
	// Database log delivery settings.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-environmentbackend.html#cfn-amplifygen3-environment-environmentbackend-databaselogconfig
	//
	DatabaseLogConfig interface{} `field:"optional" json:"databaseLogConfig" yaml:"databaseLogConfig"`
}

