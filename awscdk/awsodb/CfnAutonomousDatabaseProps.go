package awsodb

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnAutonomousDatabase`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnAutonomousDatabaseProps := &CfnAutonomousDatabaseProps{
//   	AdminPasswordSource: jsii.String("adminPasswordSource"),
//   	AdminPasswordSourceConfiguration: &AdminPasswordSourceConfigurationProperty{
//   		SecretArn: jsii.String("secretArn"),
//
//   		// the properties below are optional
//   		ExternalIdType: jsii.String("externalIdType"),
//   		IamRoleArn: jsii.String("iamRoleArn"),
//   	},
//   	AllowlistedIps: &[]*string{
//   		jsii.String("allowlistedIps"),
//   	},
//   	AutonomousMaintenanceScheduleType: jsii.String("autonomousMaintenanceScheduleType"),
//   	BackupRetentionPeriodInDays: jsii.Number(123),
//   	ByolComputeCountLimit: jsii.Number(123),
//   	CharacterSet: jsii.String("characterSet"),
//   	ComputeCount: jsii.Number(123),
//   	CpuCoreCount: jsii.Number(123),
//   	CustomerContactsToSendToOci: &[]interface{}{
//   		&CustomerContactProperty{
//   			Email: jsii.String("email"),
//   		},
//   	},
//   	DatabaseEdition: jsii.String("databaseEdition"),
//   	DataStorageSizeInGBs: jsii.Number(123),
//   	DataStorageSizeInTBs: jsii.Number(123),
//   	DbName: jsii.String("dbName"),
//   	DbToolsDetails: &[]interface{}{
//   		&DatabaseToolProperty{
//   			ComputeCount: jsii.Number(123),
//   			IsEnabled: jsii.Boolean(false),
//   			MaxIdleTimeInMinutes: jsii.Number(123),
//   			Name: jsii.String("name"),
//   		},
//   	},
//   	DbVersion: jsii.String("dbVersion"),
//   	DbWorkload: jsii.String("dbWorkload"),
//   	DisplayName: jsii.String("displayName"),
//   	EncryptionKeyConfiguration: &EncryptionKeyConfigurationProperty{
//   		AwsEncryptionKey: &AwsEncryptionKeyConfigurationProperty{
//   			ExternalIdType: jsii.String("externalIdType"),
//   			IamRoleArn: jsii.String("iamRoleArn"),
//   			KmsKeyId: jsii.String("kmsKeyId"),
//   		},
//   	},
//   	EncryptionKeyProvider: jsii.String("encryptionKeyProvider"),
//   	IsAutoScalingEnabled: jsii.Boolean(false),
//   	IsAutoScalingForStorageEnabled: jsii.Boolean(false),
//   	IsBackupRetentionLocked: jsii.Boolean(false),
//   	IsLocalDataGuardEnabled: jsii.Boolean(false),
//   	IsMtlsConnectionRequired: jsii.Boolean(false),
//   	LicenseModel: jsii.String("licenseModel"),
//   	LocalAdgAutoFailoverMaxDataLossLimit: jsii.Number(123),
//   	LongTermBackupSchedule: &LongTermBackupScheduleProperty{
//   		IsDisabled: jsii.Boolean(false),
//   		RepeatCadence: jsii.String("repeatCadence"),
//   		RetentionPeriodInDays: jsii.Number(123),
//   		TimeOfBackup: jsii.String("timeOfBackup"),
//   	},
//   	NcharacterSet: jsii.String("ncharacterSet"),
//   	OdbNetworkId: jsii.String("odbNetworkId"),
//   	OpenMode: jsii.String("openMode"),
//   	PermissionLevel: jsii.String("permissionLevel"),
//   	PrivateEndpointIp: jsii.String("privateEndpointIp"),
//   	PrivateEndpointLabel: jsii.String("privateEndpointLabel"),
//   	ResourcePoolLeaderId: jsii.String("resourcePoolLeaderId"),
//   	ResourcePoolSummary: &ResourcePoolSummaryProperty{
//   		IsDisabled: jsii.Boolean(false),
//   		PoolSize: jsii.Number(123),
//   	},
//   	ScheduledOperations: &[]interface{}{
//   		&ScheduledOperationDetailsProperty{
//   			DayOfWeek: jsii.String("dayOfWeek"),
//
//   			// the properties below are optional
//   			ScheduledStartTime: jsii.String("scheduledStartTime"),
//   			ScheduledStopTime: jsii.String("scheduledStopTime"),
//   		},
//   	},
//   	Source: jsii.String("source"),
//   	SourceConfiguration: &SourceConfigurationProperty{
//   		CloneToRefreshable: &CloneToRefreshableConfigurationProperty{
//   			SourceAutonomousDatabaseId: jsii.String("sourceAutonomousDatabaseId"),
//
//   			// the properties below are optional
//   			AutoRefreshFrequencyInSeconds: jsii.Number(123),
//   			AutoRefreshPointLagInSeconds: jsii.Number(123),
//   			CloneType: jsii.String("cloneType"),
//   			OpenMode: jsii.String("openMode"),
//   			RefreshableMode: jsii.String("refreshableMode"),
//   			TimeOfAutoRefreshStart: jsii.String("timeOfAutoRefreshStart"),
//   		},
//   		CrossRegionDataGuard: &CrossRegionDataGuardConfigurationProperty{
//   			SourceAutonomousDatabaseArn: jsii.String("sourceAutonomousDatabaseArn"),
//   		},
//   		CrossRegionDisasterRecovery: &CrossRegionDisasterRecoveryConfigurationProperty{
//   			RemoteDisasterRecoveryType: jsii.String("remoteDisasterRecoveryType"),
//   			SourceAutonomousDatabaseArn: jsii.String("sourceAutonomousDatabaseArn"),
//
//   			// the properties below are optional
//   			IsReplicateAutomaticBackups: jsii.Boolean(false),
//   		},
//   		DatabaseClone: &DatabaseCloneConfigurationProperty{
//   			CloneType: jsii.String("cloneType"),
//   			SourceAutonomousDatabaseId: jsii.String("sourceAutonomousDatabaseId"),
//   		},
//   		PointInTimeRestore: &PointInTimeRestoreConfigurationProperty{
//   			CloneType: jsii.String("cloneType"),
//   			SourceAutonomousDatabaseId: jsii.String("sourceAutonomousDatabaseId"),
//
//   			// the properties below are optional
//   			CloneTableSpaceList: &[]interface{}{
//   				jsii.Number(123),
//   			},
//   			Timestamp: jsii.String("timestamp"),
//   			UseLatestAvailableBackupTimestamp: jsii.Boolean(false),
//   		},
//   		RestoreFromBackup: &RestoreFromBackupConfigurationProperty{
//   			AutonomousDatabaseBackupId: jsii.String("autonomousDatabaseBackupId"),
//   			CloneType: jsii.String("cloneType"),
//
//   			// the properties below are optional
//   			CloneTableSpaceList: &[]interface{}{
//   				jsii.Number(123),
//   			},
//   		},
//   	},
//   	StandbyAllowlistedIps: &[]*string{
//   		jsii.String("standbyAllowlistedIps"),
//   	},
//   	StandbyAllowlistedIpsSource: jsii.String("standbyAllowlistedIpsSource"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html
//
type CfnAutonomousDatabaseProps struct {
	// The source of the ADMIN password.
	//
	// Only passwords stored in AWS Secrets Manager are supported through CloudFormation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-adminpasswordsource
	//
	AdminPasswordSource *string `field:"optional" json:"adminPasswordSource" yaml:"adminPasswordSource"`
	// The AWS Secrets Manager configuration for the ADMIN password.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-adminpasswordsourceconfiguration
	//
	AdminPasswordSourceConfiguration interface{} `field:"optional" json:"adminPasswordSourceConfiguration" yaml:"adminPasswordSourceConfiguration"`
	// The client IP access control list (ACL).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-allowlistedips
	//
	AllowlistedIps *[]*string `field:"optional" json:"allowlistedIps" yaml:"allowlistedIps"`
	// The maintenance schedule type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-autonomousmaintenancescheduletype
	//
	AutonomousMaintenanceScheduleType *string `field:"optional" json:"autonomousMaintenanceScheduleType" yaml:"autonomousMaintenanceScheduleType"`
	// The retention period for automatic backups, in days.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-backupretentionperiodindays
	//
	BackupRetentionPeriodInDays *float64 `field:"optional" json:"backupRetentionPeriodInDays" yaml:"backupRetentionPeriodInDays"`
	// The maximum compute count that can be used with a bring-your-own-license model.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-byolcomputecountlimit
	//
	ByolComputeCountLimit *float64 `field:"optional" json:"byolComputeCountLimit" yaml:"byolComputeCountLimit"`
	// The character set for the Autonomous Database.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-characterset
	//
	CharacterSet *string `field:"optional" json:"characterSet" yaml:"characterSet"`
	// The compute amount (ECPUs) available to the database.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-computecount
	//
	ComputeCount *float64 `field:"optional" json:"computeCount" yaml:"computeCount"`
	// The number of CPU cores (OCPUs) available to the database.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-cpucorecount
	//
	CpuCoreCount *float64 `field:"optional" json:"cpuCoreCount" yaml:"cpuCoreCount"`
	// The contacts that receive maintenance notifications from Oracle.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-customercontactstosendtooci
	//
	CustomerContactsToSendToOci interface{} `field:"optional" json:"customerContactsToSendToOci" yaml:"customerContactsToSendToOci"`
	// The Oracle Database edition that applies to the Autonomous Database.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-databaseedition
	//
	DatabaseEdition *string `field:"optional" json:"databaseEdition" yaml:"databaseEdition"`
	// The quantity of data in the database, in gigabytes.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-datastoragesizeingbs
	//
	DataStorageSizeInGBs *float64 `field:"optional" json:"dataStorageSizeInGBs" yaml:"dataStorageSizeInGBs"`
	// The quantity of data in the database, in terabytes.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-datastoragesizeintbs
	//
	DataStorageSizeInTBs *float64 `field:"optional" json:"dataStorageSizeInTBs" yaml:"dataStorageSizeInTBs"`
	// The database name.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-dbname
	//
	DbName *string `field:"optional" json:"dbName" yaml:"dbName"`
	// The database tools configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-dbtoolsdetails
	//
	DbToolsDetails interface{} `field:"optional" json:"dbToolsDetails" yaml:"dbToolsDetails"`
	// A valid Oracle Database version for Autonomous Database.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-dbversion
	//
	DbVersion *string `field:"optional" json:"dbVersion" yaml:"dbVersion"`
	// The Autonomous Database workload type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-dbworkload
	//
	DbWorkload *string `field:"optional" json:"dbWorkload" yaml:"dbWorkload"`
	// The user-friendly name for the Autonomous Database.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-displayname
	//
	DisplayName *string `field:"optional" json:"displayName" yaml:"displayName"`
	// The customer-managed encryption key configuration for the Autonomous Database.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-encryptionkeyconfiguration
	//
	EncryptionKeyConfiguration interface{} `field:"optional" json:"encryptionKeyConfiguration" yaml:"encryptionKeyConfiguration"`
	// The provider of the encryption key for the Autonomous Database.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-encryptionkeyprovider
	//
	EncryptionKeyProvider *string `field:"optional" json:"encryptionKeyProvider" yaml:"encryptionKeyProvider"`
	// Indicates whether compute auto scaling is enabled.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-isautoscalingenabled
	//
	IsAutoScalingEnabled interface{} `field:"optional" json:"isAutoScalingEnabled" yaml:"isAutoScalingEnabled"`
	// Indicates whether storage auto scaling is enabled.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-isautoscalingforstorageenabled
	//
	IsAutoScalingForStorageEnabled interface{} `field:"optional" json:"isAutoScalingForStorageEnabled" yaml:"isAutoScalingForStorageEnabled"`
	// Indicates whether the backup retention period is locked.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-isbackupretentionlocked
	//
	IsBackupRetentionLocked interface{} `field:"optional" json:"isBackupRetentionLocked" yaml:"isBackupRetentionLocked"`
	// Indicates whether local Autonomous Data Guard is enabled.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-islocaldataguardenabled
	//
	IsLocalDataGuardEnabled interface{} `field:"optional" json:"isLocalDataGuardEnabled" yaml:"isLocalDataGuardEnabled"`
	// Indicates whether the Autonomous Database requires mTLS connections.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-ismtlsconnectionrequired
	//
	IsMtlsConnectionRequired interface{} `field:"optional" json:"isMtlsConnectionRequired" yaml:"isMtlsConnectionRequired"`
	// The Oracle license model that applies to the Autonomous Database.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-licensemodel
	//
	LicenseModel *string `field:"optional" json:"licenseModel" yaml:"licenseModel"`
	// The maximum data loss limit, in seconds, for local Autonomous Data Guard automatic failover.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-localadgautofailovermaxdatalosslimit
	//
	LocalAdgAutoFailoverMaxDataLossLimit *float64 `field:"optional" json:"localAdgAutoFailoverMaxDataLossLimit" yaml:"localAdgAutoFailoverMaxDataLossLimit"`
	// The long-term backup schedule configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-longtermbackupschedule
	//
	LongTermBackupSchedule interface{} `field:"optional" json:"longTermBackupSchedule" yaml:"longTermBackupSchedule"`
	// The national character set for the Autonomous Database.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-ncharacterset
	//
	NcharacterSet *string `field:"optional" json:"ncharacterSet" yaml:"ncharacterSet"`
	// The ID or ARN of the ODB network for the Autonomous Database.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-odbnetworkid
	//
	OdbNetworkId *string `field:"optional" json:"odbNetworkId" yaml:"odbNetworkId"`
	// The open mode of the Autonomous Database.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-openmode
	//
	OpenMode *string `field:"optional" json:"openMode" yaml:"openMode"`
	// The permission level of the Autonomous Database.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-permissionlevel
	//
	PermissionLevel *string `field:"optional" json:"permissionLevel" yaml:"permissionLevel"`
	// The private endpoint IP address for the Autonomous Database.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-privateendpointip
	//
	PrivateEndpointIp *string `field:"optional" json:"privateEndpointIp" yaml:"privateEndpointIp"`
	// The private endpoint label for the Autonomous Database.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-privateendpointlabel
	//
	PrivateEndpointLabel *string `field:"optional" json:"privateEndpointLabel" yaml:"privateEndpointLabel"`
	// The ID or ARN of the elastic resource pool leader.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-resourcepoolleaderid
	//
	ResourcePoolLeaderId *string `field:"optional" json:"resourcePoolLeaderId" yaml:"resourcePoolLeaderId"`
	// Summary information about the elastic resource pool.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-resourcepoolsummary
	//
	ResourcePoolSummary interface{} `field:"optional" json:"resourcePoolSummary" yaml:"resourcePoolSummary"`
	// The scheduled start and stop times for the Autonomous Database.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-scheduledoperations
	//
	ScheduledOperations interface{} `field:"optional" json:"scheduledOperations" yaml:"scheduledOperations"`
	// The source from which to create the Autonomous Database.
	//
	// NONE creates an empty database.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-source
	//
	Source *string `field:"optional" json:"source" yaml:"source"`
	// The source configuration used to create the Autonomous Database from an existing database, a backup, or a cross-Region peer.
	//
	// Specify exactly one member, matching the Source property.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-sourceconfiguration
	//
	SourceConfiguration interface{} `field:"optional" json:"sourceConfiguration" yaml:"sourceConfiguration"`
	// The client IP access control list for the standby database.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-standbyallowlistedips
	//
	StandbyAllowlistedIps *[]*string `field:"optional" json:"standbyAllowlistedIps" yaml:"standbyAllowlistedIps"`
	// The source of the standby access control list.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-standbyallowlistedipssource
	//
	StandbyAllowlistedIpsSource *string `field:"optional" json:"standbyAllowlistedIpsSource" yaml:"standbyAllowlistedIpsSource"`
	// The list of resource tags applied to the Autonomous Database.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-odb-autonomousdatabase.html#cfn-odb-autonomousdatabase-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

