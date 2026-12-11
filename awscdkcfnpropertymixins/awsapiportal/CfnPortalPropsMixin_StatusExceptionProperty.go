package awsapiportal


// Failure detail for the portal's publish status.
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-portal-statusexception.html
//
type CfnPortalPropsMixin_StatusExceptionProperty struct {
	// The reason the portal's last publish or disable failed.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-portal-statusexception.html#cfn-apiportal-portal-statusexception-exception
	//
	Exception *string `field:"optional" json:"exception" yaml:"exception"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-portal-statusexception.html#cfn-apiportal-portal-statusexception-message
	//
	Message *string `field:"optional" json:"message" yaml:"message"`
}

