package interfacesawsodb


// A reference to a AutonomousDatabase resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   autonomousDatabaseReference := &AutonomousDatabaseReference{
//   	AutonomousDatabaseArn: jsii.String("autonomousDatabaseArn"),
//   }
//
type AutonomousDatabaseReference struct {
	// The AutonomousDatabaseArn of the AutonomousDatabase resource.
	AutonomousDatabaseArn *string `field:"required" json:"autonomousDatabaseArn" yaml:"autonomousDatabaseArn"`
}

