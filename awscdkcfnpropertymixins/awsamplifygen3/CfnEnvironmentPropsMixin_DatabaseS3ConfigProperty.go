package awsamplifygen3


// Delivery of database logs to Amazon S3.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   databaseS3ConfigProperty := &DatabaseS3ConfigProperty{
//   	BucketArn: jsii.String("bucketArn"),
//   	SamplingRate: jsii.Number(123),
//   	Status: jsii.String("status"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-databases3config.html
//
type CfnEnvironmentPropsMixin_DatabaseS3ConfigProperty struct {
	// The ARN of the bucket that receives the logs.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-databases3config.html#cfn-amplifygen3-environment-databases3config-bucketarn
	//
	BucketArn *string `field:"optional" json:"bucketArn" yaml:"bucketArn"`
	// The percentage of requests to log, from 0 to 100.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-databases3config.html#cfn-amplifygen3-environment-databases3config-samplingrate
	//
	SamplingRate *float64 `field:"optional" json:"samplingRate" yaml:"samplingRate"`
	// Whether delivery is enabled.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-environment-databases3config.html#cfn-amplifygen3-environment-databases3config-status
	//
	Status *string `field:"optional" json:"status" yaml:"status"`
}

