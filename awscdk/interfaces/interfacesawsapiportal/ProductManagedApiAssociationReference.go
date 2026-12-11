package interfacesawsapiportal


// A reference to a ProductManagedApiAssociation resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   productManagedApiAssociationReference := &ProductManagedApiAssociationReference{
//   	ProductId: jsii.String("productId"),
//   }
//
type ProductManagedApiAssociationReference struct {
	// The ProductId of the ProductManagedApiAssociation resource.
	ProductId *string `field:"required" json:"productId" yaml:"productId"`
}

