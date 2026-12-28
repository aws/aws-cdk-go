package awsconnectcampaignsv2


// Encryption config for the Connect instance.
//
// Sensitive data is always encrypted; if disabled the service encrypts with its own key, if enabled a KMS key must be provided and KMS charges apply.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   encryptionConfigProperty := &EncryptionConfigProperty{
//   	Enabled: jsii.Boolean(false),
//
//   	// the properties below are optional
//   	EncryptionType: jsii.String("encryptionType"),
//   	KeyArn: jsii.String("keyArn"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connectcampaignsv2-instanceonboarding-encryptionconfig.html
//
type CfnInstanceOnboarding_EncryptionConfigProperty struct {
	// Whether custom (KMS) encryption is enabled.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connectcampaignsv2-instanceonboarding-encryptionconfig.html#cfn-connectcampaignsv2-instanceonboarding-encryptionconfig-enabled
	//
	Enabled interface{} `field:"required" json:"enabled" yaml:"enabled"`
	// Server-side encryption type.
	//
	// KMS is the only supported type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connectcampaignsv2-instanceonboarding-encryptionconfig.html#cfn-connectcampaignsv2-instanceonboarding-encryptionconfig-encryptiontype
	//
	EncryptionType *string `field:"optional" json:"encryptionType" yaml:"encryptionType"`
	// The KMS key ARN used when custom encryption is enabled.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-connectcampaignsv2-instanceonboarding-encryptionconfig.html#cfn-connectcampaignsv2-instanceonboarding-encryptionconfig-keyarn
	//
	KeyArn *string `field:"optional" json:"keyArn" yaml:"keyArn"`
}

