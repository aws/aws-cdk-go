package awss3tables


// Specifies the AWS Organization for an organization-level Storage Lens configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   awsOrgProperty := &AwsOrgProperty{
//   	Arn: jsii.String("arn"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-storagelens-awsorg.html
//
type CfnStorageLensPropsMixin_AwsOrgProperty struct {
	// The ARN of the AWS Organization.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-s3tables-storagelens-awsorg.html#cfn-s3tables-storagelens-awsorg-arn
	//
	Arn *string `field:"optional" json:"arn" yaml:"arn"`
}

