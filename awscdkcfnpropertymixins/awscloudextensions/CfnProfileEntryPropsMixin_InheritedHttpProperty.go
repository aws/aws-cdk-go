package awscloudextensions


// The defaults for HTTP interfaces.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var runtimeCredentials interface{}
//
//   inheritedHttpProperty := &InheritedHttpProperty{
//   	Authentication: &InheritedAuthenticationProperty{
//   		ExtensionKey: &InheritedExtensionKeyProperty{
//   			AccessKeyId: jsii.String("accessKeyId"),
//   		},
//   		None: jsii.Boolean(false),
//   		RuntimeCredentials: runtimeCredentials,
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-inheritedhttp.html
//
type CfnProfileEntryPropsMixin_InheritedHttpProperty struct {
	// The authentication an entry inherits.
	//
	// Exactly one member is set.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-inheritedhttp.html#cfn-cloudextensions-profileentry-inheritedhttp-authentication
	//
	Authentication interface{} `field:"optional" json:"authentication" yaml:"authentication"`
}

