package awscloudextensions


// Options for one interface the extension declares.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var runtimeCredentials interface{}
//
//   interfaceProperty := &InterfaceProperty{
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
//   		BasePath: jsii.String("basePath"),
//   	},
//   	InterfaceId: jsii.String("interfaceId"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-interface.html
//
type CfnProfileEntryPropsMixin_InterfaceProperty struct {
	// Options for an HTTP interface.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-interface.html#cfn-cloudextensions-profileentry-interface-http
	//
	Http interface{} `field:"optional" json:"http" yaml:"http"`
	// The id of an interface the extension declares.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-interface.html#cfn-cloudextensions-profileentry-interface-interfaceid
	//
	InterfaceId *string `field:"optional" json:"interfaceId" yaml:"interfaceId"`
}

