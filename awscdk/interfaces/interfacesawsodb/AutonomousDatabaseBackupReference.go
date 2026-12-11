package interfacesawsodb


// A reference to a AutonomousDatabaseBackup resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   autonomousDatabaseBackupReference := &AutonomousDatabaseBackupReference{
//   	AutonomousDatabaseBackupArn: jsii.String("autonomousDatabaseBackupArn"),
//   }
//
type AutonomousDatabaseBackupReference struct {
	// The AutonomousDatabaseBackupArn of the AutonomousDatabaseBackup resource.
	AutonomousDatabaseBackupArn *string `field:"required" json:"autonomousDatabaseBackupArn" yaml:"autonomousDatabaseBackupArn"`
}

