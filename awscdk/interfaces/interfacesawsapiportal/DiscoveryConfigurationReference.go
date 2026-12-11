package interfacesawsapiportal


// A reference to a DiscoveryConfiguration resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   discoveryConfigurationReference := &DiscoveryConfigurationReference{
//   	DiscoveryConfigurationArn: jsii.String("discoveryConfigurationArn"),
//   }
//
type DiscoveryConfigurationReference struct {
	// The Arn of the DiscoveryConfiguration resource.
	DiscoveryConfigurationArn *string `field:"required" json:"discoveryConfigurationArn" yaml:"discoveryConfigurationArn"`
}

