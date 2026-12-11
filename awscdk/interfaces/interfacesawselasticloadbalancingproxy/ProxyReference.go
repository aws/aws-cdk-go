package interfacesawselasticloadbalancingproxy


// A reference to a Proxy resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   proxyReference := &ProxyReference{
//   	ProxyArn: jsii.String("proxyArn"),
//   }
//
type ProxyReference struct {
	// The Arn of the Proxy resource.
	ProxyArn *string `field:"required" json:"proxyArn" yaml:"proxyArn"`
}

