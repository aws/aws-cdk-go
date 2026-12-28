package awsconnectcampaignsv2


// Properties for CfnInstanceOnboardingPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   cfnInstanceOnboardingMixinProps := &CfnInstanceOnboardingMixinProps{
//   	ConnectInstanceId: jsii.String("connectInstanceId"),
//   	EncryptionConfig: &EncryptionConfigProperty{
//   		Enabled: jsii.Boolean(false),
//   		EncryptionType: jsii.String("encryptionType"),
//   		KeyArn: jsii.String("keyArn"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-connectcampaignsv2-instanceonboarding.html
//
type CfnInstanceOnboardingMixinProps struct {
	// Amazon Connect Instance Id.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-connectcampaignsv2-instanceonboarding.html#cfn-connectcampaignsv2-instanceonboarding-connectinstanceid
	//
	ConnectInstanceId *string `field:"optional" json:"connectInstanceId" yaml:"connectInstanceId"`
	// Encryption config for the Connect instance.
	//
	// Sensitive data is always encrypted; if disabled the service encrypts with its own key, if enabled a KMS key must be provided and KMS charges apply.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-connectcampaignsv2-instanceonboarding.html#cfn-connectcampaignsv2-instanceonboarding-encryptionconfig
	//
	EncryptionConfig interface{} `field:"optional" json:"encryptionConfig" yaml:"encryptionConfig"`
}

