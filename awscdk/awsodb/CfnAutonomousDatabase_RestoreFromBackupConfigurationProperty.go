package awsodb


// Configuration for creating an Autonomous Database from a backup.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   restoreFromBackupConfigurationProperty := &RestoreFromBackupConfigurationProperty{
//   	AutonomousDatabaseBackupId: jsii.String("autonomousDatabaseBackupId"),
//   	CloneType: jsii.String("cloneType"),
//
//   	// the properties below are optional
//   	CloneTableSpaceList: &[]interface{}{
//   		jsii.Number(123),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-restorefrombackupconfiguration.html
//
type CfnAutonomousDatabase_RestoreFromBackupConfigurationProperty struct {
	// The ID or ARN of the Autonomous Database backup to restore from.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-restorefrombackupconfiguration.html#cfn-odb-autonomousdatabase-restorefrombackupconfiguration-autonomousdatabasebackupid
	//
	AutonomousDatabaseBackupId *string `field:"required" json:"autonomousDatabaseBackupId" yaml:"autonomousDatabaseBackupId"`
	// The type of clone to create.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-restorefrombackupconfiguration.html#cfn-odb-autonomousdatabase-restorefrombackupconfiguration-clonetype
	//
	CloneType *string `field:"required" json:"cloneType" yaml:"cloneType"`
	// The list of tablespace numbers to clone.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-restorefrombackupconfiguration.html#cfn-odb-autonomousdatabase-restorefrombackupconfiguration-clonetablespacelist
	//
	CloneTableSpaceList interface{} `field:"optional" json:"cloneTableSpaceList" yaml:"cloneTableSpaceList"`
}

