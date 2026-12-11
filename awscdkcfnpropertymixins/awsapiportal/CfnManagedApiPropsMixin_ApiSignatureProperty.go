package awsapiportal


// Identifies a discovered API by its source resource, method, hostname, port, and path.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   apiSignatureProperty := &ApiSignatureProperty{
//   	Hostname: jsii.String("hostname"),
//   	Method: jsii.String("method"),
//   	Path: jsii.String("path"),
//   	Port: jsii.Number(123),
//   	ResourceArn: jsii.String("resourceArn"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-managedapi-apisignature.html
//
type CfnManagedApiPropsMixin_ApiSignatureProperty struct {
	// The front-door hostname of the API.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-managedapi-apisignature.html#cfn-apiportal-managedapi-apisignature-hostname
	//
	Hostname *string `field:"optional" json:"hostname" yaml:"hostname"`
	// The HTTP method of the API.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-managedapi-apisignature.html#cfn-apiportal-managedapi-apisignature-method
	//
	Method *string `field:"optional" json:"method" yaml:"method"`
	// The route path of the API.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-managedapi-apisignature.html#cfn-apiportal-managedapi-apisignature-path
	//
	Path *string `field:"optional" json:"path" yaml:"path"`
	// The port the API is served on.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-managedapi-apisignature.html#cfn-apiportal-managedapi-apisignature-port
	//
	Port *float64 `field:"optional" json:"port" yaml:"port"`
	// ARN of the source-service resource (API Gateway stage, load balancer, or CloudFront distribution).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-managedapi-apisignature.html#cfn-apiportal-managedapi-apisignature-resourcearn
	//
	ResourceArn *string `field:"optional" json:"resourceArn" yaml:"resourceArn"`
}

