package awscloudextensions


// Defaults for the interfaces of the profile's entries, by interface type.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var runtimeCredentials interface{}
//
//   interfaceDefaultsProperty := &InterfaceDefaultsProperty{
//   	Http: &HttpProperty{
//   		Authentication: &AuthenticationProperty{
//   			ExtensionKey: &ExtensionKeyProperty{
//   				AccessKeyId: jsii.String("accessKeyId"),
//   				SecretKey: &SecretKeyProperty{
//   					Literal: jsii.String("literal"),
//   					Reference: jsii.String("reference"),
//   				},
//   			},
//   			None: jsii.Boolean(false),
//   			RuntimeCredentials: runtimeCredentials,
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profile-interfacedefaults.html
//
type CfnProfilePropsMixin_InterfaceDefaultsProperty struct {
	// Defaults for HTTP interfaces.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profile-interfacedefaults.html#cfn-cloudextensions-profile-interfacedefaults-http
	//
	Http interface{} `field:"optional" json:"http" yaml:"http"`
}

