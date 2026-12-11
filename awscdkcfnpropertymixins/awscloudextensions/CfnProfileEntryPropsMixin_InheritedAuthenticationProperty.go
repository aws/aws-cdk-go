package awscloudextensions


// The authentication an entry inherits.
//
// Exactly one member is set.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var runtimeCredentials interface{}
//
//   inheritedAuthenticationProperty := &InheritedAuthenticationProperty{
//   	ExtensionKey: &InheritedExtensionKeyProperty{
//   		AccessKeyId: jsii.String("accessKeyId"),
//   	},
//   	None: jsii.Boolean(false),
//   	RuntimeCredentials: runtimeCredentials,
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-inheritedauthentication.html
//
type CfnProfileEntryPropsMixin_InheritedAuthenticationProperty struct {
	// Clients sign their requests with SigV4 using a key the service issued for the profile.
	//
	// The secret key is never returned.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-inheritedauthentication.html#cfn-cloudextensions-profileentry-inheritedauthentication-extensionkey
	//
	ExtensionKey interface{} `field:"optional" json:"extensionKey" yaml:"extensionKey"`
	// Whether clients may interact with the extension interface without authenticating.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-inheritedauthentication.html#cfn-cloudextensions-profileentry-inheritedauthentication-none
	//
	None interface{} `field:"optional" json:"none" yaml:"none"`
	// Clients sign their requests with SigV4 using the AWS credentials the runtime holds.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-inheritedauthentication.html#cfn-cloudextensions-profileentry-inheritedauthentication-runtimecredentials
	//
	RuntimeCredentials interface{} `field:"optional" json:"runtimeCredentials" yaml:"runtimeCredentials"`
}

