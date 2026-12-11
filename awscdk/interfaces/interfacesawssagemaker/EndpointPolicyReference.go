package interfacesawssagemaker


// A reference to a EndpointPolicy resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   endpointPolicyReference := &EndpointPolicyReference{
//   	EndpointArn: jsii.String("endpointArn"),
//   }
//
type EndpointPolicyReference struct {
	// The EndpointArn of the EndpointPolicy resource.
	EndpointArn *string `field:"required" json:"endpointArn" yaml:"endpointArn"`
}

