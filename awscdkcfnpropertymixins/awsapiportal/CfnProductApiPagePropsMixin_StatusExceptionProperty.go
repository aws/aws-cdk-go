package awsapiportal


// Reported when Status is FAILED.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   statusExceptionProperty := &StatusExceptionProperty{
//   	Exception: jsii.String("exception"),
//   	Message: jsii.String("message"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-productapipage-statusexception.html
//
type CfnProductApiPagePropsMixin_StatusExceptionProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-productapipage-statusexception.html#cfn-apiportal-productapipage-statusexception-exception
	//
	Exception *string `field:"optional" json:"exception" yaml:"exception"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-productapipage-statusexception.html#cfn-apiportal-productapipage-statusexception-message
	//
	Message *string `field:"optional" json:"message" yaml:"message"`
}

