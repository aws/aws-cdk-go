package awsapiportal


// The route (Path + Method) on the source-service resource, resolved from the Managed API's signature.
//
// One ResourceArn covers API Gateway, ALB, and CloudFront.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   apiIdProperty := &ApiIdProperty{
//   	IdentifierParts: &IdentifierPartsProperty{
//   		Method: jsii.String("method"),
//   		Path: jsii.String("path"),
//   		ResourceArn: jsii.String("resourceArn"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-productapipage-apiid.html
//
type CfnProductApiPagePropsMixin_ApiIdProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-productapipage-apiid.html#cfn-apiportal-productapipage-apiid-identifierparts
	//
	IdentifierParts interface{} `field:"optional" json:"identifierParts" yaml:"identifierParts"`
}

