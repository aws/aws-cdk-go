package awscloudextensions


// Controls how clients identify themselves when interacting with an extension interface.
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
//   authenticationProperty := &AuthenticationProperty{
//   	ExtensionKey: &ExtensionKeyProperty{
//   		AccessKeyId: jsii.String("accessKeyId"),
//   		SecretKey: &SecretKeyProperty{
//   			Literal: jsii.String("literal"),
//   			Reference: jsii.String("reference"),
//   		},
//   	},
//   	None: jsii.Boolean(false),
//   	RuntimeCredentials: runtimeCredentials,
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-authentication.html
//
type CfnProfileEntryPropsMixin_AuthenticationProperty struct {
	// Clients sign their requests with SigV4 using a key the service issues for the interface.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-authentication.html#cfn-cloudextensions-profileentry-authentication-extensionkey
	//
	ExtensionKey interface{} `field:"optional" json:"extensionKey" yaml:"extensionKey"`
	// Whether clients may interact with the extension interface without authenticating.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-authentication.html#cfn-cloudextensions-profileentry-authentication-none
	//
	None interface{} `field:"optional" json:"none" yaml:"none"`
	// Clients sign their requests with SigV4 using the AWS credentials the runtime holds.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-authentication.html#cfn-cloudextensions-profileentry-authentication-runtimecredentials
	//
	RuntimeCredentials interface{} `field:"optional" json:"runtimeCredentials" yaml:"runtimeCredentials"`
}

