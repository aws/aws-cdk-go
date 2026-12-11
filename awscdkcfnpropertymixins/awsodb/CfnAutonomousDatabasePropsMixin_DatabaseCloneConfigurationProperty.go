package awsodb


// Configuration for cloning an existing Autonomous Database.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   databaseCloneConfigurationProperty := &DatabaseCloneConfigurationProperty{
//   	CloneType: jsii.String("cloneType"),
//   	SourceAutonomousDatabaseId: jsii.String("sourceAutonomousDatabaseId"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-databasecloneconfiguration.html
//
type CfnAutonomousDatabasePropsMixin_DatabaseCloneConfigurationProperty struct {
	// The type of clone to create.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-databasecloneconfiguration.html#cfn-odb-autonomousdatabase-databasecloneconfiguration-clonetype
	//
	CloneType *string `field:"optional" json:"cloneType" yaml:"cloneType"`
	// The ID or ARN of the source Autonomous Database to clone from.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-databasecloneconfiguration.html#cfn-odb-autonomousdatabase-databasecloneconfiguration-sourceautonomousdatabaseid
	//
	SourceAutonomousDatabaseId *string `field:"optional" json:"sourceAutonomousDatabaseId" yaml:"sourceAutonomousDatabaseId"`
}

