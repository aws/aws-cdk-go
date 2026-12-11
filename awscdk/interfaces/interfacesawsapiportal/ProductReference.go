package interfacesawsapiportal


// A reference to a Product resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   productReference := &ProductReference{
//   	ProductArn: jsii.String("productArn"),
//   }
//
type ProductReference struct {
	// The ProductArn of the Product resource.
	ProductArn *string `field:"required" json:"productArn" yaml:"productArn"`
}

