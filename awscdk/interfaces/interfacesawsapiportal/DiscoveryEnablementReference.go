package interfacesawsapiportal


// A reference to a DiscoveryEnablement resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   discoveryEnablementReference := &DiscoveryEnablementReference{
//   	DiscoveryEnablementId: jsii.String("discoveryEnablementId"),
//   }
//
type DiscoveryEnablementReference struct {
	// The Id of the DiscoveryEnablement resource.
	DiscoveryEnablementId *string `field:"required" json:"discoveryEnablementId" yaml:"discoveryEnablementId"`
}

