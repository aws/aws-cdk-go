package awsconnectcampaignsv2


// Properties for defining a `CfnInstanceOnboarding`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnInstanceOnboardingProps := &CfnInstanceOnboardingProps{
//   	ConnectInstanceId: jsii.String("connectInstanceId"),
//   	EncryptionConfig: &EncryptionConfigProperty{
//   		Enabled: jsii.Boolean(false),
//
//   		// the properties below are optional
//   		EncryptionType: jsii.String("encryptionType"),
//   		KeyArn: jsii.String("keyArn"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-connectcampaignsv2-instanceonboarding.html
//
type CfnInstanceOnboardingProps struct {
	// Amazon Connect Instance Id.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-connectcampaignsv2-instanceonboarding.html#cfn-connectcampaignsv2-instanceonboarding-connectinstanceid
	//
	ConnectInstanceId *string `field:"required" json:"connectInstanceId" yaml:"connectInstanceId"`
	// Encryption config for the Connect instance.
	//
	// Sensitive data is always encrypted; if disabled the service encrypts with its own key, if enabled a KMS key must be provided and KMS charges apply.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-connectcampaignsv2-instanceonboarding.html#cfn-connectcampaignsv2-instanceonboarding-encryptionconfig
	//
	EncryptionConfig interface{} `field:"required" json:"encryptionConfig" yaml:"encryptionConfig"`
}

