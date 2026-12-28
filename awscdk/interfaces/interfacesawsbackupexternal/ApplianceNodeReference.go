package interfacesawsbackupexternal


// A reference to a ApplianceNode resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   applianceNodeReference := &ApplianceNodeReference{
//   	ApplianceArn: jsii.String("applianceArn"),
//   	NodeArn: jsii.String("nodeArn"),
//   }
//
type ApplianceNodeReference struct {
	// The ApplianceArn of the ApplianceNode resource.
	ApplianceArn *string `field:"required" json:"applianceArn" yaml:"applianceArn"`
	// The NodeArn of the ApplianceNode resource.
	NodeArn *string `field:"required" json:"nodeArn" yaml:"nodeArn"`
}

