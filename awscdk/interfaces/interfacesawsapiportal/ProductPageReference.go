package interfacesawsapiportal


// A reference to a ProductPage resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   productPageReference := &ProductPageReference{
//   	ProductPageArn: jsii.String("productPageArn"),
//   }
//
type ProductPageReference struct {
	// The ProductPageArn of the ProductPage resource.
	ProductPageArn *string `field:"required" json:"productPageArn" yaml:"productPageArn"`
}

