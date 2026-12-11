package awsapiportal


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   identifierPartsProperty := &IdentifierPartsProperty{
//   	Method: jsii.String("method"),
//   	Path: jsii.String("path"),
//   	ResourceArn: jsii.String("resourceArn"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-productapipage-identifierparts.html
//
type CfnProductApiPagePropsMixin_IdentifierPartsProperty struct {
	// The HTTP method of the route.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-productapipage-identifierparts.html#cfn-apiportal-productapipage-identifierparts-method
	//
	Method *string `field:"optional" json:"method" yaml:"method"`
	// The route path within the source-service resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-productapipage-identifierparts.html#cfn-apiportal-productapipage-identifierparts-path
	//
	Path *string `field:"optional" json:"path" yaml:"path"`
	// ARN of the source-service resource (API Gateway RestApi+Stage, ALB, or CloudFront distribution).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-productapipage-identifierparts.html#cfn-apiportal-productapipage-identifierparts-resourcearn
	//
	ResourceArn *string `field:"optional" json:"resourceArn" yaml:"resourceArn"`
}

