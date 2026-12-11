package interfacesawsapiportal


// A reference to a ProductApiPage resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   productApiPageReference := &ProductApiPageReference{
//   	ProductApiPageArn: jsii.String("productApiPageArn"),
//   }
//
type ProductApiPageReference struct {
	// The ProductApiPageArn of the ProductApiPage resource.
	ProductApiPageArn *string `field:"required" json:"productApiPageArn" yaml:"productApiPageArn"`
}

