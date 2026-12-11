package interfacesawsamplifygen3


// A reference to a IntegrationConnection resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   integrationConnectionReference := &IntegrationConnectionReference{
//   	ConnectionId: jsii.String("connectionId"),
//   }
//
type IntegrationConnectionReference struct {
	// The ConnectionId of the IntegrationConnection resource.
	ConnectionId *string `field:"required" json:"connectionId" yaml:"connectionId"`
}

