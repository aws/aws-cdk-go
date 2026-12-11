package interfacesawsapiportal


// A reference to a OrganizationDiscoveryConfiguration resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   organizationDiscoveryConfigurationReference := &OrganizationDiscoveryConfigurationReference{
//   	OrganizationDiscoveryConfigurationArn: jsii.String("organizationDiscoveryConfigurationArn"),
//   }
//
type OrganizationDiscoveryConfigurationReference struct {
	// The Arn of the OrganizationDiscoveryConfiguration resource.
	OrganizationDiscoveryConfigurationArn *string `field:"required" json:"organizationDiscoveryConfigurationArn" yaml:"organizationDiscoveryConfigurationArn"`
}

