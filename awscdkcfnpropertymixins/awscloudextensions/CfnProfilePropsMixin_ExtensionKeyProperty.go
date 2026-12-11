package awscloudextensions


// Clients sign their requests with SigV4 using a key the service issues for the interface.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   extensionKeyProperty := &ExtensionKeyProperty{
//   	AccessKeyId: jsii.String("accessKeyId"),
//   	SecretKey: &SecretKeyProperty{
//   		Literal: jsii.String("literal"),
//   		Reference: jsii.String("reference"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profile-extensionkey.html
//
type CfnProfilePropsMixin_ExtensionKeyProperty struct {
	// The service-generated access key id.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profile-extensionkey.html#cfn-cloudextensions-profile-extensionkey-accesskeyid
	//
	AccessKeyId *string `field:"optional" json:"accessKeyId" yaml:"accessKeyId"`
	// The secret key, supplied inline or by reference to a Secrets Manager secret.
	//
	// Omit it to have the service generate one.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profile-extensionkey.html#cfn-cloudextensions-profile-extensionkey-secretkey
	//
	SecretKey interface{} `field:"optional" json:"secretKey" yaml:"secretKey"`
}

