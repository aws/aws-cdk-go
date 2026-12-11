package awscloudextensions


// The defaults the entry inherits from its profile.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var runtimeCredentials interface{}
//
//   inheritedProperty := &InheritedProperty{
//   	ExecutionRole: jsii.String("executionRole"),
//   	InterfaceDefaults: &InterfaceDefaultsProperty{
//   		Http: &InheritedHttpProperty{
//   			Authentication: &InheritedAuthenticationProperty{
//   				ExtensionKey: &InheritedExtensionKeyProperty{
//   					AccessKeyId: jsii.String("accessKeyId"),
//   				},
//   				None: jsii.Boolean(false),
//   				RuntimeCredentials: runtimeCredentials,
//   			},
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-inherited.html
//
type CfnProfileEntryPropsMixin_InheritedProperty struct {
	// The execution role inherited from the profile.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-inherited.html#cfn-cloudextensions-profileentry-inherited-executionrole
	//
	ExecutionRole *string `field:"optional" json:"executionRole" yaml:"executionRole"`
	// The interface defaults inherited from the profile.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-inherited.html#cfn-cloudextensions-profileentry-inherited-interfacedefaults
	//
	InterfaceDefaults interface{} `field:"optional" json:"interfaceDefaults" yaml:"interfaceDefaults"`
}

