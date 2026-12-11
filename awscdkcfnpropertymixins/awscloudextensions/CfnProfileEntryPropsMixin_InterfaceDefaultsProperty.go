package awscloudextensions


// The interface defaults inherited from the profile.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var runtimeCredentials interface{}
//
//   interfaceDefaultsProperty := &InterfaceDefaultsProperty{
//   	Http: &InheritedHttpProperty{
//   		Authentication: &InheritedAuthenticationProperty{
//   			ExtensionKey: &InheritedExtensionKeyProperty{
//   				AccessKeyId: jsii.String("accessKeyId"),
//   			},
//   			None: jsii.Boolean(false),
//   			RuntimeCredentials: runtimeCredentials,
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-interfacedefaults.html
//
type CfnProfileEntryPropsMixin_InterfaceDefaultsProperty struct {
	// The defaults for HTTP interfaces.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-interfacedefaults.html#cfn-cloudextensions-profileentry-interfacedefaults-http
	//
	Http interface{} `field:"optional" json:"http" yaml:"http"`
}

