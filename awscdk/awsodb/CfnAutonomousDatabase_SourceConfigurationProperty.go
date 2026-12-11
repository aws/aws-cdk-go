package awsodb


// The source configuration used to create the Autonomous Database from an existing database, a backup, or a cross-Region peer.
//
// Specify exactly one member, matching the Source property.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   sourceConfigurationProperty := &SourceConfigurationProperty{
//   	CloneToRefreshable: &CloneToRefreshableConfigurationProperty{
//   		SourceAutonomousDatabaseId: jsii.String("sourceAutonomousDatabaseId"),
//
//   		// the properties below are optional
//   		AutoRefreshFrequencyInSeconds: jsii.Number(123),
//   		AutoRefreshPointLagInSeconds: jsii.Number(123),
//   		CloneType: jsii.String("cloneType"),
//   		OpenMode: jsii.String("openMode"),
//   		RefreshableMode: jsii.String("refreshableMode"),
//   		TimeOfAutoRefreshStart: jsii.String("timeOfAutoRefreshStart"),
//   	},
//   	CrossRegionDataGuard: &CrossRegionDataGuardConfigurationProperty{
//   		SourceAutonomousDatabaseArn: jsii.String("sourceAutonomousDatabaseArn"),
//   	},
//   	CrossRegionDisasterRecovery: &CrossRegionDisasterRecoveryConfigurationProperty{
//   		RemoteDisasterRecoveryType: jsii.String("remoteDisasterRecoveryType"),
//   		SourceAutonomousDatabaseArn: jsii.String("sourceAutonomousDatabaseArn"),
//
//   		// the properties below are optional
//   		IsReplicateAutomaticBackups: jsii.Boolean(false),
//   	},
//   	DatabaseClone: &DatabaseCloneConfigurationProperty{
//   		CloneType: jsii.String("cloneType"),
//   		SourceAutonomousDatabaseId: jsii.String("sourceAutonomousDatabaseId"),
//   	},
//   	PointInTimeRestore: &PointInTimeRestoreConfigurationProperty{
//   		CloneType: jsii.String("cloneType"),
//   		SourceAutonomousDatabaseId: jsii.String("sourceAutonomousDatabaseId"),
//
//   		// the properties below are optional
//   		CloneTableSpaceList: &[]interface{}{
//   			jsii.Number(123),
//   		},
//   		Timestamp: jsii.String("timestamp"),
//   		UseLatestAvailableBackupTimestamp: jsii.Boolean(false),
//   	},
//   	RestoreFromBackup: &RestoreFromBackupConfigurationProperty{
//   		AutonomousDatabaseBackupId: jsii.String("autonomousDatabaseBackupId"),
//   		CloneType: jsii.String("cloneType"),
//
//   		// the properties below are optional
//   		CloneTableSpaceList: &[]interface{}{
//   			jsii.Number(123),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-sourceconfiguration.html
//
type CfnAutonomousDatabase_SourceConfigurationProperty struct {
	// Configuration for creating a refreshable clone.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-sourceconfiguration.html#cfn-odb-autonomousdatabase-sourceconfiguration-clonetorefreshable
	//
	CloneToRefreshable interface{} `field:"optional" json:"cloneToRefreshable" yaml:"cloneToRefreshable"`
	// Configuration for creating a cross-Region Autonomous Data Guard standby.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-sourceconfiguration.html#cfn-odb-autonomousdatabase-sourceconfiguration-crossregiondataguard
	//
	CrossRegionDataGuard interface{} `field:"optional" json:"crossRegionDataGuard" yaml:"crossRegionDataGuard"`
	// Configuration for creating a cross-Region disaster recovery peer.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-sourceconfiguration.html#cfn-odb-autonomousdatabase-sourceconfiguration-crossregiondisasterrecovery
	//
	CrossRegionDisasterRecovery interface{} `field:"optional" json:"crossRegionDisasterRecovery" yaml:"crossRegionDisasterRecovery"`
	// Configuration for cloning an existing Autonomous Database.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-sourceconfiguration.html#cfn-odb-autonomousdatabase-sourceconfiguration-databaseclone
	//
	DatabaseClone interface{} `field:"optional" json:"databaseClone" yaml:"databaseClone"`
	// Configuration for creating an Autonomous Database from a point in time.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-sourceconfiguration.html#cfn-odb-autonomousdatabase-sourceconfiguration-pointintimerestore
	//
	PointInTimeRestore interface{} `field:"optional" json:"pointInTimeRestore" yaml:"pointInTimeRestore"`
	// Configuration for creating an Autonomous Database from a backup.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-odb-autonomousdatabase-sourceconfiguration.html#cfn-odb-autonomousdatabase-sourceconfiguration-restorefrombackup
	//
	RestoreFromBackup interface{} `field:"optional" json:"restoreFromBackup" yaml:"restoreFromBackup"`
}

