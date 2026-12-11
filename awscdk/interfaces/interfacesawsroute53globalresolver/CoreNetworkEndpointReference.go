package interfacesawsroute53globalresolver


// A reference to a CoreNetworkEndpoint resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   coreNetworkEndpointReference := &CoreNetworkEndpointReference{
//   	CoreNetworkEndpointArn: jsii.String("coreNetworkEndpointArn"),
//   	CoreNetworkEndpointId: jsii.String("coreNetworkEndpointId"),
//   }
//
type CoreNetworkEndpointReference struct {
	// The ARN of the CoreNetworkEndpoint resource.
	CoreNetworkEndpointArn *string `field:"required" json:"coreNetworkEndpointArn" yaml:"coreNetworkEndpointArn"`
	// The CoreNetworkEndpointId of the CoreNetworkEndpoint resource.
	CoreNetworkEndpointId *string `field:"required" json:"coreNetworkEndpointId" yaml:"coreNetworkEndpointId"`
}

