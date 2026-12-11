package awscloudextensions


// Defaults for the entries in this profile.
//
// An entry inherits each default it does not set.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var runtimeCredentials interface{}
//
//   extensionDefaultsProperty := &ExtensionDefaultsProperty{
//   	ExecutionRole: jsii.String("executionRole"),
//   	InterfaceDefaults: &InterfaceDefaultsProperty{
//   		Http: &HttpProperty{
//   			Authentication: &AuthenticationProperty{
//   				ExtensionKey: &ExtensionKeyProperty{
//   					AccessKeyId: jsii.String("accessKeyId"),
//   					SecretKey: &SecretKeyProperty{
//   						Literal: jsii.String("literal"),
//   						Reference: jsii.String("reference"),
//   					},
//   				},
//   				None: jsii.Boolean(false),
//   				RuntimeCredentials: runtimeCredentials,
//   			},
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profile-extensiondefaults.html
//
type CfnProfilePropsMixin_ExtensionDefaultsProperty struct {
	// The IAM role an extension assumes when calling AWS services.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profile-extensiondefaults.html#cfn-cloudextensions-profile-extensiondefaults-executionrole
	//
	ExecutionRole *string `field:"optional" json:"executionRole" yaml:"executionRole"`
	// Defaults for the interfaces of the profile's entries, by interface type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profile-extensiondefaults.html#cfn-cloudextensions-profile-extensiondefaults-interfacedefaults
	//
	InterfaceDefaults interface{} `field:"optional" json:"interfaceDefaults" yaml:"interfaceDefaults"`
}

