package awscloudextensions


// Defaults for HTTP interfaces.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var runtimeCredentials interface{}
//
//   httpProperty := &HttpProperty{
//   	Authentication: &AuthenticationProperty{
//   		ExtensionKey: &ExtensionKeyProperty{
//   			AccessKeyId: jsii.String("accessKeyId"),
//   			SecretKey: &SecretKeyProperty{
//   				Literal: jsii.String("literal"),
//   				Reference: jsii.String("reference"),
//   			},
//   		},
//   		None: jsii.Boolean(false),
//   		RuntimeCredentials: runtimeCredentials,
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profile-http.html
//
type CfnProfilePropsMixin_HttpProperty struct {
	// Controls how clients identify themselves when interacting with an extension interface.
	//
	// Exactly one member is set.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profile-http.html#cfn-cloudextensions-profile-http-authentication
	//
	Authentication interface{} `field:"optional" json:"authentication" yaml:"authentication"`
}

