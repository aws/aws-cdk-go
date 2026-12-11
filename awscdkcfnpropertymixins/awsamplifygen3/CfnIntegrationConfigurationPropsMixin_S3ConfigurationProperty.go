package awsamplifygen3


// An Amazon S3 bucket integration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   s3ConfigurationProperty := &S3ConfigurationProperty{
//   	BucketArn: jsii.String("bucketArn"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-integrationconfiguration-s3configuration.html
//
type CfnIntegrationConfigurationPropsMixin_S3ConfigurationProperty struct {
	// The ARN of the Amazon S3 bucket.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-integrationconfiguration-s3configuration.html#cfn-amplifygen3-integrationconfiguration-s3configuration-bucketarn
	//
	BucketArn *string `field:"optional" json:"bucketArn" yaml:"bucketArn"`
}

