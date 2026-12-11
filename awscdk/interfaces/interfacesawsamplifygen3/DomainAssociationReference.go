package interfacesawsamplifygen3


// A reference to a DomainAssociation resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   domainAssociationReference := &DomainAssociationReference{
//   	DomainAssociationArn: jsii.String("domainAssociationArn"),
//   }
//
type DomainAssociationReference struct {
	// The DomainAssociationArn of the DomainAssociation resource.
	DomainAssociationArn *string `field:"required" json:"domainAssociationArn" yaml:"domainAssociationArn"`
}

