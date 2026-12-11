package interfacesawsapiportal


// A reference to a PortalPublication resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   portalPublicationReference := &PortalPublicationReference{
//   	PortalArn: jsii.String("portalArn"),
//   }
//
type PortalPublicationReference struct {
	// The PortalArn of the PortalPublication resource.
	PortalArn *string `field:"required" json:"portalArn" yaml:"portalArn"`
}

