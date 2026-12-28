package interfacesawsbackupexternal


// A reference to a Appliance resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   applianceReference := &ApplianceReference{
//   	ApplianceArn: jsii.String("applianceArn"),
//   }
//
type ApplianceReference struct {
	// The ApplianceArn of the Appliance resource.
	ApplianceArn *string `field:"required" json:"applianceArn" yaml:"applianceArn"`
}

