package interfacesawsapiportal


// A reference to a ProductSharingPolicy resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   productSharingPolicyReference := &ProductSharingPolicyReference{
//   	ProductId: jsii.String("productId"),
//   }
//
type ProductSharingPolicyReference struct {
	// The ProductId of the ProductSharingPolicy resource.
	ProductId *string `field:"required" json:"productId" yaml:"productId"`
}

