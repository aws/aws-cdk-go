package awsodb


// Configuration for cloning an existing Autonomous Database.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   databaseCloneConfigurationProperty := &DatabaseCloneConfigurationProperty{
//   	CloneType: jsii.String("cloneType"),
//   	SourceAutonomousDatabaseId: jsii.String("sourceAutonomousDatabaseId"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-databasecloneconfiguration.html
//
type CfnAutonomousDatabase_DatabaseCloneConfigurationProperty struct {
	// The type of clone to create.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-databasecloneconfiguration.html#cfn-odb-autonomousdatabase-databasecloneconfiguration-clonetype
	//
	CloneType *string `field:"required" json:"cloneType" yaml:"cloneType"`
	// The ID or ARN of the source Autonomous Database to clone from.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-databasecloneconfiguration.html#cfn-odb-autonomousdatabase-databasecloneconfiguration-sourceautonomousdatabaseid
	//
	SourceAutonomousDatabaseId *string `field:"required" json:"sourceAutonomousDatabaseId" yaml:"sourceAutonomousDatabaseId"`
}

