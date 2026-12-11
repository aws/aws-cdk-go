package interfacesawsapiportal


// A reference to a ProductDisplayOrder resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   productDisplayOrderReference := &ProductDisplayOrderReference{
//   	ProductId: jsii.String("productId"),
//   }
//
type ProductDisplayOrderReference struct {
	// The ProductId of the ProductDisplayOrder resource.
	ProductId *string `field:"required" json:"productId" yaml:"productId"`
}

