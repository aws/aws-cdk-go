package awscloudextensions


// Clients sign their requests with SigV4 using a key the service issued for the profile.
//
// The secret key is never returned.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   inheritedExtensionKeyProperty := &InheritedExtensionKeyProperty{
//   	AccessKeyId: jsii.String("accessKeyId"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-inheritedextensionkey.html
//
type CfnProfileEntryPropsMixin_InheritedExtensionKeyProperty struct {
	// The service-generated access key id.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-inheritedextensionkey.html#cfn-cloudextensions-profileentry-inheritedextensionkey-accesskeyid
	//
	AccessKeyId *string `field:"optional" json:"accessKeyId" yaml:"accessKeyId"`
}

