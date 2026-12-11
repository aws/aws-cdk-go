package awsodb

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnAutonomousDatabaseBackup`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnAutonomousDatabaseBackupProps := &CfnAutonomousDatabaseBackupProps{
//   	AutonomousDatabaseId: jsii.String("autonomousDatabaseId"),
//
//   	// the properties below are optional
//   	DisplayName: jsii.String("displayName"),
//   	RetentionPeriodInDays: jsii.Number(123),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabasebackup.html
//
type CfnAutonomousDatabaseBackupProps struct {
	// The unique identifier of the Autonomous Database that the backup was created from.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabasebackup.html#cfn-odb-autonomousdatabasebackup-autonomousdatabaseid
	//
	AutonomousDatabaseId *string `field:"required" json:"autonomousDatabaseId" yaml:"autonomousDatabaseId"`
	// The user-friendly name of the Autonomous Database backup.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabasebackup.html#cfn-odb-autonomousdatabasebackup-displayname
	//
	DisplayName *string `field:"optional" json:"displayName" yaml:"displayName"`
	// The retention period, in days, for the Autonomous Database backup.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabasebackup.html#cfn-odb-autonomousdatabasebackup-retentionperiodindays
	//
	RetentionPeriodInDays *float64 `field:"optional" json:"retentionPeriodInDays" yaml:"retentionPeriodInDays"`
	// The list of resource tags applied to the Autonomous Database backup.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabasebackup.html#cfn-odb-autonomousdatabasebackup-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

