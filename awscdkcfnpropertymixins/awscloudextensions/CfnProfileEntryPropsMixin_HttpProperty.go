package awscloudextensions


// Options for an HTTP interface.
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
//   	BasePath: jsii.String("basePath"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-http.html
//
type CfnProfileEntryPropsMixin_HttpProperty struct {
	// Controls how clients identify themselves when interacting with an extension interface.
	//
	// Exactly one member is set.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-http.html#cfn-cloudextensions-profileentry-http-authentication
	//
	Authentication interface{} `field:"optional" json:"authentication" yaml:"authentication"`
	// The base path the service serves the interface under, one path segment without a slash.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-http.html#cfn-cloudextensions-profileentry-http-basepath
	//
	BasePath *string `field:"optional" json:"basePath" yaml:"basePath"`
}

