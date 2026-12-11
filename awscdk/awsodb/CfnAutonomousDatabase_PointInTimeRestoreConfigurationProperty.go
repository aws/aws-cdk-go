package awsodb


// Configuration for creating an Autonomous Database from a point in time.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   pointInTimeRestoreConfigurationProperty := &PointInTimeRestoreConfigurationProperty{
//   	CloneType: jsii.String("cloneType"),
//   	SourceAutonomousDatabaseId: jsii.String("sourceAutonomousDatabaseId"),
//
//   	// the properties below are optional
//   	CloneTableSpaceList: &[]interface{}{
//   		jsii.Number(123),
//   	},
//   	Timestamp: jsii.String("timestamp"),
//   	UseLatestAvailableBackupTimestamp: jsii.Boolean(false),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-pointintimerestoreconfiguration.html
//
type CfnAutonomousDatabase_PointInTimeRestoreConfigurationProperty struct {
	// The type of clone to create.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-pointintimerestoreconfiguration.html#cfn-odb-autonomousdatabase-pointintimerestoreconfiguration-clonetype
	//
	CloneType *string `field:"required" json:"cloneType" yaml:"cloneType"`
	// The ID or ARN of the source Autonomous Database.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-pointintimerestoreconfiguration.html#cfn-odb-autonomousdatabase-pointintimerestoreconfiguration-sourceautonomousdatabaseid
	//
	SourceAutonomousDatabaseId *string `field:"required" json:"sourceAutonomousDatabaseId" yaml:"sourceAutonomousDatabaseId"`
	// The list of tablespace numbers to clone.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-pointintimerestoreconfiguration.html#cfn-odb-autonomousdatabase-pointintimerestoreconfiguration-clonetablespacelist
	//
	CloneTableSpaceList interface{} `field:"optional" json:"cloneTableSpaceList" yaml:"cloneTableSpaceList"`
	// The point in time to which the Autonomous Database is restored.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-pointintimerestoreconfiguration.html#cfn-odb-autonomousdatabase-pointintimerestoreconfiguration-timestamp
	//
	Timestamp *string `field:"optional" json:"timestamp" yaml:"timestamp"`
	// Indicates whether to restore to the latest available backup timestamp.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-pointintimerestoreconfiguration.html#cfn-odb-autonomousdatabase-pointintimerestoreconfiguration-uselatestavailablebackuptimestamp
	//
	UseLatestAvailableBackupTimestamp interface{} `field:"optional" json:"useLatestAvailableBackupTimestamp" yaml:"useLatestAvailableBackupTimestamp"`
}

