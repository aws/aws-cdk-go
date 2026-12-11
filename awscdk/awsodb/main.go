package awsodb

import (
	"reflect"

	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
)

func init() {
	_jsii_.RegisterClass(
		"aws-cdk-lib.aws_odb.CfnAutonomousDatabase",
		reflect.TypeOf((*CfnAutonomousDatabase)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "addDeletionOverride", GoMethod: "AddDeletionOverride"},
			_jsii_.MemberMethod{JsiiMethod: "addDependency", GoMethod: "AddDependency"},
			_jsii_.MemberMethod{JsiiMethod: "addDependsOn", GoMethod: "AddDependsOn"},
			_jsii_.MemberMethod{JsiiMethod: "addMetadata", GoMethod: "AddMetadata"},
			_jsii_.MemberMethod{JsiiMethod: "addOverride", GoMethod: "AddOverride"},
			_jsii_.MemberMethod{JsiiMethod: "addPropertyDeletionOverride", GoMethod: "AddPropertyDeletionOverride"},
			_jsii_.MemberMethod{JsiiMethod: "addPropertyOverride", GoMethod: "AddPropertyOverride"},
			_jsii_.MemberMethod{JsiiMethod: "addResourceDependency", GoMethod: "AddResourceDependency"},
			_jsii_.MemberProperty{JsiiProperty: "adminPasswordSource", GoGetter: "AdminPasswordSource"},
			_jsii_.MemberProperty{JsiiProperty: "adminPasswordSourceConfiguration", GoGetter: "AdminPasswordSourceConfiguration"},
			_jsii_.MemberProperty{JsiiProperty: "allowlistedIps", GoGetter: "AllowlistedIps"},
			_jsii_.MemberMethod{JsiiMethod: "applyCrossStackReferenceStrength", GoMethod: "ApplyCrossStackReferenceStrength"},
			_jsii_.MemberMethod{JsiiMethod: "applyRemovalPolicy", GoMethod: "ApplyRemovalPolicy"},
			_jsii_.MemberProperty{JsiiProperty: "attrActualUsedDataStorageSizeInTBs", GoGetter: "AttrActualUsedDataStorageSizeInTBs"},
			_jsii_.MemberProperty{JsiiProperty: "attrAllocatedStorageSizeInTBs", GoGetter: "AttrAllocatedStorageSizeInTBs"},
			_jsii_.MemberProperty{JsiiProperty: "attrApexDetails", GoGetter: "AttrApexDetails"},
			_jsii_.MemberProperty{JsiiProperty: "attrAutonomousDatabaseArn", GoGetter: "AttrAutonomousDatabaseArn"},
			_jsii_.MemberProperty{JsiiProperty: "attrAutonomousDatabaseId", GoGetter: "AttrAutonomousDatabaseId"},
			_jsii_.MemberProperty{JsiiProperty: "attrAvailabilityZone", GoGetter: "AttrAvailabilityZone"},
			_jsii_.MemberProperty{JsiiProperty: "attrAvailabilityZoneId", GoGetter: "AttrAvailabilityZoneId"},
			_jsii_.MemberProperty{JsiiProperty: "attrComputeModel", GoGetter: "AttrComputeModel"},
			_jsii_.MemberProperty{JsiiProperty: "attrConnectionStringDetails", GoGetter: "AttrConnectionStringDetails"},
			_jsii_.MemberProperty{JsiiProperty: "attrConnectionUrls", GoGetter: "AttrConnectionUrls"},
			_jsii_.MemberProperty{JsiiProperty: "attrCreatedAt", GoGetter: "AttrCreatedAt"},
			_jsii_.MemberProperty{JsiiProperty: "attrDatabaseManagementStatus", GoGetter: "AttrDatabaseManagementStatus"},
			_jsii_.MemberProperty{JsiiProperty: "attrDatabaseType", GoGetter: "AttrDatabaseType"},
			_jsii_.MemberProperty{JsiiProperty: "attrDataSafeStatus", GoGetter: "AttrDataSafeStatus"},
			_jsii_.MemberProperty{JsiiProperty: "attrFailedDataRecoveryInSeconds", GoGetter: "AttrFailedDataRecoveryInSeconds"},
			_jsii_.MemberProperty{JsiiProperty: "attrInMemoryAreaInGBs", GoGetter: "AttrInMemoryAreaInGBs"},
			_jsii_.MemberProperty{JsiiProperty: "attrIsRefreshableClone", GoGetter: "AttrIsRefreshableClone"},
			_jsii_.MemberProperty{JsiiProperty: "attrIsRemoteDataGuardEnabled", GoGetter: "AttrIsRemoteDataGuardEnabled"},
			_jsii_.MemberProperty{JsiiProperty: "attrLocalDisasterRecoveryType", GoGetter: "AttrLocalDisasterRecoveryType"},
			_jsii_.MemberProperty{JsiiProperty: "attrMemoryPerOracleComputeUnitInGBs", GoGetter: "AttrMemoryPerOracleComputeUnitInGBs"},
			_jsii_.MemberProperty{JsiiProperty: "attrNetServicesArchitecture", GoGetter: "AttrNetServicesArchitecture"},
			_jsii_.MemberProperty{JsiiProperty: "attrOcid", GoGetter: "AttrOcid"},
			_jsii_.MemberProperty{JsiiProperty: "attrOciResourceAnchorName", GoGetter: "AttrOciResourceAnchorName"},
			_jsii_.MemberProperty{JsiiProperty: "attrOciUrl", GoGetter: "AttrOciUrl"},
			_jsii_.MemberProperty{JsiiProperty: "attrOdbNetworkArn", GoGetter: "AttrOdbNetworkArn"},
			_jsii_.MemberProperty{JsiiProperty: "attrOperationsInsightsStatus", GoGetter: "AttrOperationsInsightsStatus"},
			_jsii_.MemberProperty{JsiiProperty: "attrPeerDbIds", GoGetter: "AttrPeerDbIds"},
			_jsii_.MemberProperty{JsiiProperty: "attrPercentProgress", GoGetter: "AttrPercentProgress"},
			_jsii_.MemberProperty{JsiiProperty: "attrPrivateEndpoint", GoGetter: "AttrPrivateEndpoint"},
			_jsii_.MemberProperty{JsiiProperty: "attrRefreshableMode", GoGetter: "AttrRefreshableMode"},
			_jsii_.MemberProperty{JsiiProperty: "attrRefreshableStatus", GoGetter: "AttrRefreshableStatus"},
			_jsii_.MemberProperty{JsiiProperty: "attrRemoteDisasterRecoveryConfiguration", GoGetter: "AttrRemoteDisasterRecoveryConfiguration"},
			_jsii_.MemberProperty{JsiiProperty: "attrRole", GoGetter: "AttrRole"},
			_jsii_.MemberProperty{JsiiProperty: "attrServiceConsoleUrl", GoGetter: "AttrServiceConsoleUrl"},
			_jsii_.MemberProperty{JsiiProperty: "attrStandbyDb", GoGetter: "AttrStandbyDb"},
			_jsii_.MemberProperty{JsiiProperty: "attrStatus", GoGetter: "AttrStatus"},
			_jsii_.MemberProperty{JsiiProperty: "attrStatusReason", GoGetter: "AttrStatusReason"},
			_jsii_.MemberProperty{JsiiProperty: "attrTotalBackupStorageSizeInGBs", GoGetter: "AttrTotalBackupStorageSizeInGBs"},
			_jsii_.MemberProperty{JsiiProperty: "attrUsedDataStorageSizeInGBs", GoGetter: "AttrUsedDataStorageSizeInGBs"},
			_jsii_.MemberProperty{JsiiProperty: "attrUsedDataStorageSizeInTBs", GoGetter: "AttrUsedDataStorageSizeInTBs"},
			_jsii_.MemberProperty{JsiiProperty: "autonomousDatabaseRef", GoGetter: "AutonomousDatabaseRef"},
			_jsii_.MemberProperty{JsiiProperty: "autonomousMaintenanceScheduleType", GoGetter: "AutonomousMaintenanceScheduleType"},
			_jsii_.MemberProperty{JsiiProperty: "backupRetentionPeriodInDays", GoGetter: "BackupRetentionPeriodInDays"},
			_jsii_.MemberProperty{JsiiProperty: "byolComputeCountLimit", GoGetter: "ByolComputeCountLimit"},
			_jsii_.MemberProperty{JsiiProperty: "cdkTagManager", GoGetter: "CdkTagManager"},
			_jsii_.MemberProperty{JsiiProperty: "cfnOptions", GoGetter: "CfnOptions"},
			_jsii_.MemberProperty{JsiiProperty: "cfnProperties", GoGetter: "CfnProperties"},
			_jsii_.MemberMethod{JsiiMethod: "cfnPropertyName", GoMethod: "CfnPropertyName"},
			_jsii_.MemberProperty{JsiiProperty: "cfnPropertyNames", GoGetter: "CfnPropertyNames"},
			_jsii_.MemberProperty{JsiiProperty: "cfnResourceType", GoGetter: "CfnResourceType"},
			_jsii_.MemberProperty{JsiiProperty: "characterSet", GoGetter: "CharacterSet"},
			_jsii_.MemberProperty{JsiiProperty: "computeCount", GoGetter: "ComputeCount"},
			_jsii_.MemberProperty{JsiiProperty: "cpuCoreCount", GoGetter: "CpuCoreCount"},
			_jsii_.MemberProperty{JsiiProperty: "creationStack", GoGetter: "CreationStack"},
			_jsii_.MemberProperty{JsiiProperty: "customerContactsToSendToOci", GoGetter: "CustomerContactsToSendToOci"},
			_jsii_.MemberProperty{JsiiProperty: "databaseEdition", GoGetter: "DatabaseEdition"},
			_jsii_.MemberProperty{JsiiProperty: "dataStorageSizeInGBs", GoGetter: "DataStorageSizeInGBs"},
			_jsii_.MemberProperty{JsiiProperty: "dataStorageSizeInTBs", GoGetter: "DataStorageSizeInTBs"},
			_jsii_.MemberProperty{JsiiProperty: "dbName", GoGetter: "DbName"},
			_jsii_.MemberProperty{JsiiProperty: "dbToolsDetails", GoGetter: "DbToolsDetails"},
			_jsii_.MemberProperty{JsiiProperty: "dbVersion", GoGetter: "DbVersion"},
			_jsii_.MemberProperty{JsiiProperty: "dbWorkload", GoGetter: "DbWorkload"},
			_jsii_.MemberProperty{JsiiProperty: "displayName", GoGetter: "DisplayName"},
			_jsii_.MemberProperty{JsiiProperty: "encryptionKeyConfiguration", GoGetter: "EncryptionKeyConfiguration"},
			_jsii_.MemberProperty{JsiiProperty: "encryptionKeyProvider", GoGetter: "EncryptionKeyProvider"},
			_jsii_.MemberProperty{JsiiProperty: "env", GoGetter: "Env"},
			_jsii_.MemberMethod{JsiiMethod: "getAtt", GoMethod: "GetAtt"},
			_jsii_.MemberMethod{JsiiMethod: "getMetadata", GoMethod: "GetMetadata"},
			_jsii_.MemberMethod{JsiiMethod: "inspect", GoMethod: "Inspect"},
			_jsii_.MemberProperty{JsiiProperty: "isAutoScalingEnabled", GoGetter: "IsAutoScalingEnabled"},
			_jsii_.MemberProperty{JsiiProperty: "isAutoScalingForStorageEnabled", GoGetter: "IsAutoScalingForStorageEnabled"},
			_jsii_.MemberProperty{JsiiProperty: "isBackupRetentionLocked", GoGetter: "IsBackupRetentionLocked"},
			_jsii_.MemberProperty{JsiiProperty: "isLocalDataGuardEnabled", GoGetter: "IsLocalDataGuardEnabled"},
			_jsii_.MemberProperty{JsiiProperty: "isMtlsConnectionRequired", GoGetter: "IsMtlsConnectionRequired"},
			_jsii_.MemberProperty{JsiiProperty: "licenseModel", GoGetter: "LicenseModel"},
			_jsii_.MemberProperty{JsiiProperty: "localAdgAutoFailoverMaxDataLossLimit", GoGetter: "LocalAdgAutoFailoverMaxDataLossLimit"},
			_jsii_.MemberProperty{JsiiProperty: "logicalId", GoGetter: "LogicalId"},
			_jsii_.MemberProperty{JsiiProperty: "longTermBackupSchedule", GoGetter: "LongTermBackupSchedule"},
			_jsii_.MemberProperty{JsiiProperty: "ncharacterSet", GoGetter: "NcharacterSet"},
			_jsii_.MemberProperty{JsiiProperty: "node", GoGetter: "Node"},
			_jsii_.MemberMethod{JsiiMethod: "obtainDependencies", GoMethod: "ObtainDependencies"},
			_jsii_.MemberProperty{JsiiProperty: "odbNetworkId", GoGetter: "OdbNetworkId"},
			_jsii_.MemberProperty{JsiiProperty: "openMode", GoGetter: "OpenMode"},
			_jsii_.MemberMethod{JsiiMethod: "overrideLogicalId", GoMethod: "OverrideLogicalId"},
			_jsii_.MemberProperty{JsiiProperty: "permissionLevel", GoGetter: "PermissionLevel"},
			_jsii_.MemberProperty{JsiiProperty: "privateEndpointIp", GoGetter: "PrivateEndpointIp"},
			_jsii_.MemberProperty{JsiiProperty: "privateEndpointLabel", GoGetter: "PrivateEndpointLabel"},
			_jsii_.MemberProperty{JsiiProperty: "ref", GoGetter: "Ref"},
			_jsii_.MemberMethod{JsiiMethod: "removeDependency", GoMethod: "RemoveDependency"},
			_jsii_.MemberMethod{JsiiMethod: "removeResourceDependency", GoMethod: "RemoveResourceDependency"},
			_jsii_.MemberMethod{JsiiMethod: "renderProperties", GoMethod: "RenderProperties"},
			_jsii_.MemberMethod{JsiiMethod: "replaceDependency", GoMethod: "ReplaceDependency"},
			_jsii_.MemberProperty{JsiiProperty: "resourcePoolLeaderId", GoGetter: "ResourcePoolLeaderId"},
			_jsii_.MemberProperty{JsiiProperty: "resourcePoolSummary", GoGetter: "ResourcePoolSummary"},
			_jsii_.MemberProperty{JsiiProperty: "scheduledOperations", GoGetter: "ScheduledOperations"},
			_jsii_.MemberMethod{JsiiMethod: "shouldSynthesize", GoMethod: "ShouldSynthesize"},
			_jsii_.MemberProperty{JsiiProperty: "source", GoGetter: "Source"},
			_jsii_.MemberProperty{JsiiProperty: "sourceConfiguration", GoGetter: "SourceConfiguration"},
			_jsii_.MemberProperty{JsiiProperty: "stack", GoGetter: "Stack"},
			_jsii_.MemberProperty{JsiiProperty: "standbyAllowlistedIps", GoGetter: "StandbyAllowlistedIps"},
			_jsii_.MemberProperty{JsiiProperty: "standbyAllowlistedIpsSource", GoGetter: "StandbyAllowlistedIpsSource"},
			_jsii_.MemberProperty{JsiiProperty: "tags", GoGetter: "Tags"},
			_jsii_.MemberMethod{JsiiMethod: "toString", GoMethod: "ToString"},
			_jsii_.MemberProperty{JsiiProperty: "updatedProperites", GoGetter: "UpdatedProperites"},
			_jsii_.MemberProperty{JsiiProperty: "updatedProperties", GoGetter: "UpdatedProperties"},
			_jsii_.MemberMethod{JsiiMethod: "validateProperties", GoMethod: "ValidateProperties"},
			_jsii_.MemberMethod{JsiiMethod: "with", GoMethod: "With"},
		},
		func() interface{} {
			j := jsiiProxy_CfnAutonomousDatabase{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkCfnResource)
			_jsii_.InitJsiiProxy(&j.Type__awscdkIInspectable)
			_jsii_.InitJsiiProxy(&j.Type__interfacesawsodbIAutonomousDatabaseRef)
			_jsii_.InitJsiiProxy(&j.Type__awscdkITaggableV2)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnAutonomousDatabase.AdminPasswordSourceConfigurationProperty",
		reflect.TypeOf((*CfnAutonomousDatabase_AdminPasswordSourceConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnAutonomousDatabase.AutonomousDatabaseApexProperty",
		reflect.TypeOf((*CfnAutonomousDatabase_AutonomousDatabaseApexProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnAutonomousDatabase.AutonomousDatabaseConnectionStringsProperty",
		reflect.TypeOf((*CfnAutonomousDatabase_AutonomousDatabaseConnectionStringsProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnAutonomousDatabase.AutonomousDatabaseConnectionUrlsProperty",
		reflect.TypeOf((*CfnAutonomousDatabase_AutonomousDatabaseConnectionUrlsProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnAutonomousDatabase.AwsEncryptionKeyConfigurationProperty",
		reflect.TypeOf((*CfnAutonomousDatabase_AwsEncryptionKeyConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnAutonomousDatabase.CloneToRefreshableConfigurationProperty",
		reflect.TypeOf((*CfnAutonomousDatabase_CloneToRefreshableConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnAutonomousDatabase.CrossRegionDataGuardConfigurationProperty",
		reflect.TypeOf((*CfnAutonomousDatabase_CrossRegionDataGuardConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnAutonomousDatabase.CrossRegionDisasterRecoveryConfigurationProperty",
		reflect.TypeOf((*CfnAutonomousDatabase_CrossRegionDisasterRecoveryConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnAutonomousDatabase.CustomerContactProperty",
		reflect.TypeOf((*CfnAutonomousDatabase_CustomerContactProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnAutonomousDatabase.DatabaseCloneConfigurationProperty",
		reflect.TypeOf((*CfnAutonomousDatabase_DatabaseCloneConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnAutonomousDatabase.DatabaseStandbySummaryProperty",
		reflect.TypeOf((*CfnAutonomousDatabase_DatabaseStandbySummaryProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnAutonomousDatabase.DatabaseToolProperty",
		reflect.TypeOf((*CfnAutonomousDatabase_DatabaseToolProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnAutonomousDatabase.DisasterRecoveryConfigurationProperty",
		reflect.TypeOf((*CfnAutonomousDatabase_DisasterRecoveryConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnAutonomousDatabase.EncryptionKeyConfigurationProperty",
		reflect.TypeOf((*CfnAutonomousDatabase_EncryptionKeyConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnAutonomousDatabase.LongTermBackupScheduleProperty",
		reflect.TypeOf((*CfnAutonomousDatabase_LongTermBackupScheduleProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnAutonomousDatabase.PointInTimeRestoreConfigurationProperty",
		reflect.TypeOf((*CfnAutonomousDatabase_PointInTimeRestoreConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnAutonomousDatabase.ResourcePoolSummaryProperty",
		reflect.TypeOf((*CfnAutonomousDatabase_ResourcePoolSummaryProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnAutonomousDatabase.RestoreFromBackupConfigurationProperty",
		reflect.TypeOf((*CfnAutonomousDatabase_RestoreFromBackupConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnAutonomousDatabase.ScheduledOperationDetailsProperty",
		reflect.TypeOf((*CfnAutonomousDatabase_ScheduledOperationDetailsProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnAutonomousDatabase.SourceConfigurationProperty",
		reflect.TypeOf((*CfnAutonomousDatabase_SourceConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"aws-cdk-lib.aws_odb.CfnAutonomousDatabaseBackup",
		reflect.TypeOf((*CfnAutonomousDatabaseBackup)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "addDeletionOverride", GoMethod: "AddDeletionOverride"},
			_jsii_.MemberMethod{JsiiMethod: "addDependency", GoMethod: "AddDependency"},
			_jsii_.MemberMethod{JsiiMethod: "addDependsOn", GoMethod: "AddDependsOn"},
			_jsii_.MemberMethod{JsiiMethod: "addMetadata", GoMethod: "AddMetadata"},
			_jsii_.MemberMethod{JsiiMethod: "addOverride", GoMethod: "AddOverride"},
			_jsii_.MemberMethod{JsiiMethod: "addPropertyDeletionOverride", GoMethod: "AddPropertyDeletionOverride"},
			_jsii_.MemberMethod{JsiiMethod: "addPropertyOverride", GoMethod: "AddPropertyOverride"},
			_jsii_.MemberMethod{JsiiMethod: "addResourceDependency", GoMethod: "AddResourceDependency"},
			_jsii_.MemberMethod{JsiiMethod: "applyCrossStackReferenceStrength", GoMethod: "ApplyCrossStackReferenceStrength"},
			_jsii_.MemberMethod{JsiiMethod: "applyRemovalPolicy", GoMethod: "ApplyRemovalPolicy"},
			_jsii_.MemberProperty{JsiiProperty: "attrAutonomousDatabaseBackupArn", GoGetter: "AttrAutonomousDatabaseBackupArn"},
			_jsii_.MemberProperty{JsiiProperty: "attrAutonomousDatabaseBackupId", GoGetter: "AttrAutonomousDatabaseBackupId"},
			_jsii_.MemberProperty{JsiiProperty: "attrDbVersion", GoGetter: "AttrDbVersion"},
			_jsii_.MemberProperty{JsiiProperty: "attrIsAutomatic", GoGetter: "AttrIsAutomatic"},
			_jsii_.MemberProperty{JsiiProperty: "attrOcid", GoGetter: "AttrOcid"},
			_jsii_.MemberProperty{JsiiProperty: "attrSizeInTBs", GoGetter: "AttrSizeInTBs"},
			_jsii_.MemberProperty{JsiiProperty: "attrStatus", GoGetter: "AttrStatus"},
			_jsii_.MemberProperty{JsiiProperty: "attrTimeAvailableTill", GoGetter: "AttrTimeAvailableTill"},
			_jsii_.MemberProperty{JsiiProperty: "attrTimeEnded", GoGetter: "AttrTimeEnded"},
			_jsii_.MemberProperty{JsiiProperty: "attrTimeStarted", GoGetter: "AttrTimeStarted"},
			_jsii_.MemberProperty{JsiiProperty: "attrType", GoGetter: "AttrType"},
			_jsii_.MemberProperty{JsiiProperty: "autonomousDatabaseBackupRef", GoGetter: "AutonomousDatabaseBackupRef"},
			_jsii_.MemberProperty{JsiiProperty: "autonomousDatabaseId", GoGetter: "AutonomousDatabaseId"},
			_jsii_.MemberProperty{JsiiProperty: "cdkTagManager", GoGetter: "CdkTagManager"},
			_jsii_.MemberProperty{JsiiProperty: "cfnOptions", GoGetter: "CfnOptions"},
			_jsii_.MemberProperty{JsiiProperty: "cfnProperties", GoGetter: "CfnProperties"},
			_jsii_.MemberMethod{JsiiMethod: "cfnPropertyName", GoMethod: "CfnPropertyName"},
			_jsii_.MemberProperty{JsiiProperty: "cfnPropertyNames", GoGetter: "CfnPropertyNames"},
			_jsii_.MemberProperty{JsiiProperty: "cfnResourceType", GoGetter: "CfnResourceType"},
			_jsii_.MemberProperty{JsiiProperty: "creationStack", GoGetter: "CreationStack"},
			_jsii_.MemberProperty{JsiiProperty: "displayName", GoGetter: "DisplayName"},
			_jsii_.MemberProperty{JsiiProperty: "env", GoGetter: "Env"},
			_jsii_.MemberMethod{JsiiMethod: "getAtt", GoMethod: "GetAtt"},
			_jsii_.MemberMethod{JsiiMethod: "getMetadata", GoMethod: "GetMetadata"},
			_jsii_.MemberMethod{JsiiMethod: "inspect", GoMethod: "Inspect"},
			_jsii_.MemberProperty{JsiiProperty: "logicalId", GoGetter: "LogicalId"},
			_jsii_.MemberProperty{JsiiProperty: "node", GoGetter: "Node"},
			_jsii_.MemberMethod{JsiiMethod: "obtainDependencies", GoMethod: "ObtainDependencies"},
			_jsii_.MemberMethod{JsiiMethod: "overrideLogicalId", GoMethod: "OverrideLogicalId"},
			_jsii_.MemberProperty{JsiiProperty: "ref", GoGetter: "Ref"},
			_jsii_.MemberMethod{JsiiMethod: "removeDependency", GoMethod: "RemoveDependency"},
			_jsii_.MemberMethod{JsiiMethod: "removeResourceDependency", GoMethod: "RemoveResourceDependency"},
			_jsii_.MemberMethod{JsiiMethod: "renderProperties", GoMethod: "RenderProperties"},
			_jsii_.MemberMethod{JsiiMethod: "replaceDependency", GoMethod: "ReplaceDependency"},
			_jsii_.MemberProperty{JsiiProperty: "retentionPeriodInDays", GoGetter: "RetentionPeriodInDays"},
			_jsii_.MemberMethod{JsiiMethod: "shouldSynthesize", GoMethod: "ShouldSynthesize"},
			_jsii_.MemberProperty{JsiiProperty: "stack", GoGetter: "Stack"},
			_jsii_.MemberProperty{JsiiProperty: "tags", GoGetter: "Tags"},
			_jsii_.MemberMethod{JsiiMethod: "toString", GoMethod: "ToString"},
			_jsii_.MemberProperty{JsiiProperty: "updatedProperites", GoGetter: "UpdatedProperites"},
			_jsii_.MemberProperty{JsiiProperty: "updatedProperties", GoGetter: "UpdatedProperties"},
			_jsii_.MemberMethod{JsiiMethod: "validateProperties", GoMethod: "ValidateProperties"},
			_jsii_.MemberMethod{JsiiMethod: "with", GoMethod: "With"},
		},
		func() interface{} {
			j := jsiiProxy_CfnAutonomousDatabaseBackup{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkCfnResource)
			_jsii_.InitJsiiProxy(&j.Type__awscdkIInspectable)
			_jsii_.InitJsiiProxy(&j.Type__interfacesawsodbIAutonomousDatabaseBackupRef)
			_jsii_.InitJsiiProxy(&j.Type__awscdkITaggableV2)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnAutonomousDatabaseBackupProps",
		reflect.TypeOf((*CfnAutonomousDatabaseBackupProps)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnAutonomousDatabaseProps",
		reflect.TypeOf((*CfnAutonomousDatabaseProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"aws-cdk-lib.aws_odb.CfnCloudAutonomousVmCluster",
		reflect.TypeOf((*CfnCloudAutonomousVmCluster)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "addDeletionOverride", GoMethod: "AddDeletionOverride"},
			_jsii_.MemberMethod{JsiiMethod: "addDependency", GoMethod: "AddDependency"},
			_jsii_.MemberMethod{JsiiMethod: "addDependsOn", GoMethod: "AddDependsOn"},
			_jsii_.MemberMethod{JsiiMethod: "addMetadata", GoMethod: "AddMetadata"},
			_jsii_.MemberMethod{JsiiMethod: "addOverride", GoMethod: "AddOverride"},
			_jsii_.MemberMethod{JsiiMethod: "addPropertyDeletionOverride", GoMethod: "AddPropertyDeletionOverride"},
			_jsii_.MemberMethod{JsiiMethod: "addPropertyOverride", GoMethod: "AddPropertyOverride"},
			_jsii_.MemberMethod{JsiiMethod: "addResourceDependency", GoMethod: "AddResourceDependency"},
			_jsii_.MemberMethod{JsiiMethod: "applyCrossStackReferenceStrength", GoMethod: "ApplyCrossStackReferenceStrength"},
			_jsii_.MemberMethod{JsiiMethod: "applyRemovalPolicy", GoMethod: "ApplyRemovalPolicy"},
			_jsii_.MemberProperty{JsiiProperty: "attrAutonomousDataStoragePercentage", GoGetter: "AttrAutonomousDataStoragePercentage"},
			_jsii_.MemberProperty{JsiiProperty: "attrAvailableAutonomousDataStorageSizeInTBs", GoGetter: "AttrAvailableAutonomousDataStorageSizeInTBs"},
			_jsii_.MemberProperty{JsiiProperty: "attrAvailableContainerDatabases", GoGetter: "AttrAvailableContainerDatabases"},
			_jsii_.MemberProperty{JsiiProperty: "attrAvailableCpus", GoGetter: "AttrAvailableCpus"},
			_jsii_.MemberProperty{JsiiProperty: "attrCloudAutonomousVmClusterArn", GoGetter: "AttrCloudAutonomousVmClusterArn"},
			_jsii_.MemberProperty{JsiiProperty: "attrCloudAutonomousVmClusterId", GoGetter: "AttrCloudAutonomousVmClusterId"},
			_jsii_.MemberProperty{JsiiProperty: "attrComputeModel", GoGetter: "AttrComputeModel"},
			_jsii_.MemberProperty{JsiiProperty: "attrCpuCoreCount", GoGetter: "AttrCpuCoreCount"},
			_jsii_.MemberProperty{JsiiProperty: "attrCpuPercentage", GoGetter: "AttrCpuPercentage"},
			_jsii_.MemberProperty{JsiiProperty: "attrDataStorageSizeInGBs", GoGetter: "AttrDataStorageSizeInGBs"},
			_jsii_.MemberProperty{JsiiProperty: "attrDataStorageSizeInTBs", GoGetter: "AttrDataStorageSizeInTBs"},
			_jsii_.MemberProperty{JsiiProperty: "attrDbNodeStorageSizeInGBs", GoGetter: "AttrDbNodeStorageSizeInGBs"},
			_jsii_.MemberProperty{JsiiProperty: "attrDomain", GoGetter: "AttrDomain"},
			_jsii_.MemberProperty{JsiiProperty: "attrExadataStorageInTBsLowestScaledValue", GoGetter: "AttrExadataStorageInTBsLowestScaledValue"},
			_jsii_.MemberProperty{JsiiProperty: "attrHostname", GoGetter: "AttrHostname"},
			_jsii_.MemberProperty{JsiiProperty: "attrMaxAcdsLowestScaledValue", GoGetter: "AttrMaxAcdsLowestScaledValue"},
			_jsii_.MemberProperty{JsiiProperty: "attrMemorySizeInGBs", GoGetter: "AttrMemorySizeInGBs"},
			_jsii_.MemberProperty{JsiiProperty: "attrNodeCount", GoGetter: "AttrNodeCount"},
			_jsii_.MemberProperty{JsiiProperty: "attrNonProvisionableAutonomousContainerDatabases", GoGetter: "AttrNonProvisionableAutonomousContainerDatabases"},
			_jsii_.MemberProperty{JsiiProperty: "attrOcid", GoGetter: "AttrOcid"},
			_jsii_.MemberProperty{JsiiProperty: "attrOciResourceAnchorName", GoGetter: "AttrOciResourceAnchorName"},
			_jsii_.MemberProperty{JsiiProperty: "attrOciUrl", GoGetter: "AttrOciUrl"},
			_jsii_.MemberProperty{JsiiProperty: "attrProvisionableAutonomousContainerDatabases", GoGetter: "AttrProvisionableAutonomousContainerDatabases"},
			_jsii_.MemberProperty{JsiiProperty: "attrProvisionedAutonomousContainerDatabases", GoGetter: "AttrProvisionedAutonomousContainerDatabases"},
			_jsii_.MemberProperty{JsiiProperty: "attrProvisionedCpus", GoGetter: "AttrProvisionedCpus"},
			_jsii_.MemberProperty{JsiiProperty: "attrReclaimableCpus", GoGetter: "AttrReclaimableCpus"},
			_jsii_.MemberProperty{JsiiProperty: "attrReservedCpus", GoGetter: "AttrReservedCpus"},
			_jsii_.MemberProperty{JsiiProperty: "attrShape", GoGetter: "AttrShape"},
			_jsii_.MemberProperty{JsiiProperty: "autonomousDataStorageSizeInTBs", GoGetter: "AutonomousDataStorageSizeInTBs"},
			_jsii_.MemberProperty{JsiiProperty: "cdkTagManager", GoGetter: "CdkTagManager"},
			_jsii_.MemberProperty{JsiiProperty: "cfnOptions", GoGetter: "CfnOptions"},
			_jsii_.MemberProperty{JsiiProperty: "cfnProperties", GoGetter: "CfnProperties"},
			_jsii_.MemberMethod{JsiiMethod: "cfnPropertyName", GoMethod: "CfnPropertyName"},
			_jsii_.MemberProperty{JsiiProperty: "cfnPropertyNames", GoGetter: "CfnPropertyNames"},
			_jsii_.MemberProperty{JsiiProperty: "cfnResourceType", GoGetter: "CfnResourceType"},
			_jsii_.MemberProperty{JsiiProperty: "cloudAutonomousVmClusterRef", GoGetter: "CloudAutonomousVmClusterRef"},
			_jsii_.MemberProperty{JsiiProperty: "cloudExadataInfrastructureId", GoGetter: "CloudExadataInfrastructureId"},
			_jsii_.MemberProperty{JsiiProperty: "cpuCoreCountPerNode", GoGetter: "CpuCoreCountPerNode"},
			_jsii_.MemberProperty{JsiiProperty: "creationStack", GoGetter: "CreationStack"},
			_jsii_.MemberProperty{JsiiProperty: "dbServers", GoGetter: "DbServers"},
			_jsii_.MemberProperty{JsiiProperty: "description", GoGetter: "Description"},
			_jsii_.MemberProperty{JsiiProperty: "displayName", GoGetter: "DisplayName"},
			_jsii_.MemberProperty{JsiiProperty: "env", GoGetter: "Env"},
			_jsii_.MemberMethod{JsiiMethod: "getAtt", GoMethod: "GetAtt"},
			_jsii_.MemberMethod{JsiiMethod: "getMetadata", GoMethod: "GetMetadata"},
			_jsii_.MemberProperty{JsiiProperty: "iamRoles", GoGetter: "IamRoles"},
			_jsii_.MemberMethod{JsiiMethod: "inspect", GoMethod: "Inspect"},
			_jsii_.MemberProperty{JsiiProperty: "isMtlsEnabledVmCluster", GoGetter: "IsMtlsEnabledVmCluster"},
			_jsii_.MemberProperty{JsiiProperty: "licenseModel", GoGetter: "LicenseModel"},
			_jsii_.MemberProperty{JsiiProperty: "logicalId", GoGetter: "LogicalId"},
			_jsii_.MemberProperty{JsiiProperty: "maintenanceWindow", GoGetter: "MaintenanceWindow"},
			_jsii_.MemberProperty{JsiiProperty: "memoryPerOracleComputeUnitInGBs", GoGetter: "MemoryPerOracleComputeUnitInGBs"},
			_jsii_.MemberProperty{JsiiProperty: "node", GoGetter: "Node"},
			_jsii_.MemberMethod{JsiiMethod: "obtainDependencies", GoMethod: "ObtainDependencies"},
			_jsii_.MemberProperty{JsiiProperty: "odbNetworkId", GoGetter: "OdbNetworkId"},
			_jsii_.MemberMethod{JsiiMethod: "overrideLogicalId", GoMethod: "OverrideLogicalId"},
			_jsii_.MemberProperty{JsiiProperty: "ref", GoGetter: "Ref"},
			_jsii_.MemberMethod{JsiiMethod: "removeDependency", GoMethod: "RemoveDependency"},
			_jsii_.MemberMethod{JsiiMethod: "removeResourceDependency", GoMethod: "RemoveResourceDependency"},
			_jsii_.MemberMethod{JsiiMethod: "renderProperties", GoMethod: "RenderProperties"},
			_jsii_.MemberMethod{JsiiMethod: "replaceDependency", GoMethod: "ReplaceDependency"},
			_jsii_.MemberProperty{JsiiProperty: "scanListenerPortNonTls", GoGetter: "ScanListenerPortNonTls"},
			_jsii_.MemberProperty{JsiiProperty: "scanListenerPortTls", GoGetter: "ScanListenerPortTls"},
			_jsii_.MemberMethod{JsiiMethod: "shouldSynthesize", GoMethod: "ShouldSynthesize"},
			_jsii_.MemberProperty{JsiiProperty: "stack", GoGetter: "Stack"},
			_jsii_.MemberProperty{JsiiProperty: "tags", GoGetter: "Tags"},
			_jsii_.MemberProperty{JsiiProperty: "timeZone", GoGetter: "TimeZone"},
			_jsii_.MemberMethod{JsiiMethod: "toString", GoMethod: "ToString"},
			_jsii_.MemberProperty{JsiiProperty: "totalContainerDatabases", GoGetter: "TotalContainerDatabases"},
			_jsii_.MemberProperty{JsiiProperty: "updatedProperites", GoGetter: "UpdatedProperites"},
			_jsii_.MemberProperty{JsiiProperty: "updatedProperties", GoGetter: "UpdatedProperties"},
			_jsii_.MemberMethod{JsiiMethod: "validateProperties", GoMethod: "ValidateProperties"},
			_jsii_.MemberMethod{JsiiMethod: "with", GoMethod: "With"},
		},
		func() interface{} {
			j := jsiiProxy_CfnCloudAutonomousVmCluster{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkCfnResource)
			_jsii_.InitJsiiProxy(&j.Type__awscdkIInspectable)
			_jsii_.InitJsiiProxy(&j.Type__interfacesawsodbICloudAutonomousVmClusterRef)
			_jsii_.InitJsiiProxy(&j.Type__awscdkITaggableV2)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnCloudAutonomousVmCluster.IamRoleProperty",
		reflect.TypeOf((*CfnCloudAutonomousVmCluster_IamRoleProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnCloudAutonomousVmCluster.MaintenanceWindowProperty",
		reflect.TypeOf((*CfnCloudAutonomousVmCluster_MaintenanceWindowProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnCloudAutonomousVmClusterProps",
		reflect.TypeOf((*CfnCloudAutonomousVmClusterProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"aws-cdk-lib.aws_odb.CfnCloudExadataInfrastructure",
		reflect.TypeOf((*CfnCloudExadataInfrastructure)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "addDeletionOverride", GoMethod: "AddDeletionOverride"},
			_jsii_.MemberMethod{JsiiMethod: "addDependency", GoMethod: "AddDependency"},
			_jsii_.MemberMethod{JsiiMethod: "addDependsOn", GoMethod: "AddDependsOn"},
			_jsii_.MemberMethod{JsiiMethod: "addMetadata", GoMethod: "AddMetadata"},
			_jsii_.MemberMethod{JsiiMethod: "addOverride", GoMethod: "AddOverride"},
			_jsii_.MemberMethod{JsiiMethod: "addPropertyDeletionOverride", GoMethod: "AddPropertyDeletionOverride"},
			_jsii_.MemberMethod{JsiiMethod: "addPropertyOverride", GoMethod: "AddPropertyOverride"},
			_jsii_.MemberMethod{JsiiMethod: "addResourceDependency", GoMethod: "AddResourceDependency"},
			_jsii_.MemberMethod{JsiiMethod: "applyCrossStackReferenceStrength", GoMethod: "ApplyCrossStackReferenceStrength"},
			_jsii_.MemberMethod{JsiiMethod: "applyRemovalPolicy", GoMethod: "ApplyRemovalPolicy"},
			_jsii_.MemberProperty{JsiiProperty: "attrActivatedStorageCount", GoGetter: "AttrActivatedStorageCount"},
			_jsii_.MemberProperty{JsiiProperty: "attrAdditionalStorageCount", GoGetter: "AttrAdditionalStorageCount"},
			_jsii_.MemberProperty{JsiiProperty: "attrAvailableStorageSizeInGBs", GoGetter: "AttrAvailableStorageSizeInGBs"},
			_jsii_.MemberProperty{JsiiProperty: "attrCloudExadataInfrastructureArn", GoGetter: "AttrCloudExadataInfrastructureArn"},
			_jsii_.MemberProperty{JsiiProperty: "attrCloudExadataInfrastructureId", GoGetter: "AttrCloudExadataInfrastructureId"},
			_jsii_.MemberProperty{JsiiProperty: "attrComputeModel", GoGetter: "AttrComputeModel"},
			_jsii_.MemberProperty{JsiiProperty: "attrCpuCount", GoGetter: "AttrCpuCount"},
			_jsii_.MemberProperty{JsiiProperty: "attrDataStorageSizeInTBs", GoGetter: "AttrDataStorageSizeInTBs"},
			_jsii_.MemberProperty{JsiiProperty: "attrDbNodeStorageSizeInGBs", GoGetter: "AttrDbNodeStorageSizeInGBs"},
			_jsii_.MemberProperty{JsiiProperty: "attrDbServerIds", GoGetter: "AttrDbServerIds"},
			_jsii_.MemberProperty{JsiiProperty: "attrDbServerVersion", GoGetter: "AttrDbServerVersion"},
			_jsii_.MemberProperty{JsiiProperty: "attrMaxCpuCount", GoGetter: "AttrMaxCpuCount"},
			_jsii_.MemberProperty{JsiiProperty: "attrMaxDataStorageInTBs", GoGetter: "AttrMaxDataStorageInTBs"},
			_jsii_.MemberProperty{JsiiProperty: "attrMaxDbNodeStorageSizeInGBs", GoGetter: "AttrMaxDbNodeStorageSizeInGBs"},
			_jsii_.MemberProperty{JsiiProperty: "attrMaxMemoryInGBs", GoGetter: "AttrMaxMemoryInGBs"},
			_jsii_.MemberProperty{JsiiProperty: "attrMemorySizeInGBs", GoGetter: "AttrMemorySizeInGBs"},
			_jsii_.MemberProperty{JsiiProperty: "attrOcid", GoGetter: "AttrOcid"},
			_jsii_.MemberProperty{JsiiProperty: "attrOciResourceAnchorName", GoGetter: "AttrOciResourceAnchorName"},
			_jsii_.MemberProperty{JsiiProperty: "attrOciUrl", GoGetter: "AttrOciUrl"},
			_jsii_.MemberProperty{JsiiProperty: "attrStorageServerVersion", GoGetter: "AttrStorageServerVersion"},
			_jsii_.MemberProperty{JsiiProperty: "attrTotalStorageSizeInGBs", GoGetter: "AttrTotalStorageSizeInGBs"},
			_jsii_.MemberProperty{JsiiProperty: "availabilityZone", GoGetter: "AvailabilityZone"},
			_jsii_.MemberProperty{JsiiProperty: "availabilityZoneId", GoGetter: "AvailabilityZoneId"},
			_jsii_.MemberProperty{JsiiProperty: "cdkTagManager", GoGetter: "CdkTagManager"},
			_jsii_.MemberProperty{JsiiProperty: "cfnOptions", GoGetter: "CfnOptions"},
			_jsii_.MemberProperty{JsiiProperty: "cfnProperties", GoGetter: "CfnProperties"},
			_jsii_.MemberMethod{JsiiMethod: "cfnPropertyName", GoMethod: "CfnPropertyName"},
			_jsii_.MemberProperty{JsiiProperty: "cfnPropertyNames", GoGetter: "CfnPropertyNames"},
			_jsii_.MemberProperty{JsiiProperty: "cfnResourceType", GoGetter: "CfnResourceType"},
			_jsii_.MemberProperty{JsiiProperty: "cloudExadataInfrastructureRef", GoGetter: "CloudExadataInfrastructureRef"},
			_jsii_.MemberProperty{JsiiProperty: "computeCount", GoGetter: "ComputeCount"},
			_jsii_.MemberProperty{JsiiProperty: "creationStack", GoGetter: "CreationStack"},
			_jsii_.MemberProperty{JsiiProperty: "customerContactsToSendToOci", GoGetter: "CustomerContactsToSendToOci"},
			_jsii_.MemberProperty{JsiiProperty: "databaseServerType", GoGetter: "DatabaseServerType"},
			_jsii_.MemberProperty{JsiiProperty: "displayName", GoGetter: "DisplayName"},
			_jsii_.MemberProperty{JsiiProperty: "env", GoGetter: "Env"},
			_jsii_.MemberMethod{JsiiMethod: "getAtt", GoMethod: "GetAtt"},
			_jsii_.MemberMethod{JsiiMethod: "getMetadata", GoMethod: "GetMetadata"},
			_jsii_.MemberMethod{JsiiMethod: "inspect", GoMethod: "Inspect"},
			_jsii_.MemberProperty{JsiiProperty: "logicalId", GoGetter: "LogicalId"},
			_jsii_.MemberProperty{JsiiProperty: "maintenanceWindow", GoGetter: "MaintenanceWindow"},
			_jsii_.MemberProperty{JsiiProperty: "node", GoGetter: "Node"},
			_jsii_.MemberMethod{JsiiMethod: "obtainDependencies", GoMethod: "ObtainDependencies"},
			_jsii_.MemberMethod{JsiiMethod: "overrideLogicalId", GoMethod: "OverrideLogicalId"},
			_jsii_.MemberProperty{JsiiProperty: "ref", GoGetter: "Ref"},
			_jsii_.MemberMethod{JsiiMethod: "removeDependency", GoMethod: "RemoveDependency"},
			_jsii_.MemberMethod{JsiiMethod: "removeResourceDependency", GoMethod: "RemoveResourceDependency"},
			_jsii_.MemberMethod{JsiiMethod: "renderProperties", GoMethod: "RenderProperties"},
			_jsii_.MemberMethod{JsiiMethod: "replaceDependency", GoMethod: "ReplaceDependency"},
			_jsii_.MemberProperty{JsiiProperty: "shape", GoGetter: "Shape"},
			_jsii_.MemberMethod{JsiiMethod: "shouldSynthesize", GoMethod: "ShouldSynthesize"},
			_jsii_.MemberProperty{JsiiProperty: "stack", GoGetter: "Stack"},
			_jsii_.MemberProperty{JsiiProperty: "storageCount", GoGetter: "StorageCount"},
			_jsii_.MemberProperty{JsiiProperty: "storageServerType", GoGetter: "StorageServerType"},
			_jsii_.MemberProperty{JsiiProperty: "tags", GoGetter: "Tags"},
			_jsii_.MemberMethod{JsiiMethod: "toString", GoMethod: "ToString"},
			_jsii_.MemberProperty{JsiiProperty: "updatedProperites", GoGetter: "UpdatedProperites"},
			_jsii_.MemberProperty{JsiiProperty: "updatedProperties", GoGetter: "UpdatedProperties"},
			_jsii_.MemberMethod{JsiiMethod: "validateProperties", GoMethod: "ValidateProperties"},
			_jsii_.MemberMethod{JsiiMethod: "with", GoMethod: "With"},
		},
		func() interface{} {
			j := jsiiProxy_CfnCloudExadataInfrastructure{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkCfnResource)
			_jsii_.InitJsiiProxy(&j.Type__awscdkIInspectable)
			_jsii_.InitJsiiProxy(&j.Type__interfacesawsodbICloudExadataInfrastructureRef)
			_jsii_.InitJsiiProxy(&j.Type__awscdkITaggableV2)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnCloudExadataInfrastructure.CustomerContactProperty",
		reflect.TypeOf((*CfnCloudExadataInfrastructure_CustomerContactProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnCloudExadataInfrastructure.MaintenanceWindowProperty",
		reflect.TypeOf((*CfnCloudExadataInfrastructure_MaintenanceWindowProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnCloudExadataInfrastructureProps",
		reflect.TypeOf((*CfnCloudExadataInfrastructureProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"aws-cdk-lib.aws_odb.CfnCloudVmCluster",
		reflect.TypeOf((*CfnCloudVmCluster)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "addDeletionOverride", GoMethod: "AddDeletionOverride"},
			_jsii_.MemberMethod{JsiiMethod: "addDependency", GoMethod: "AddDependency"},
			_jsii_.MemberMethod{JsiiMethod: "addDependsOn", GoMethod: "AddDependsOn"},
			_jsii_.MemberMethod{JsiiMethod: "addMetadata", GoMethod: "AddMetadata"},
			_jsii_.MemberMethod{JsiiMethod: "addOverride", GoMethod: "AddOverride"},
			_jsii_.MemberMethod{JsiiMethod: "addPropertyDeletionOverride", GoMethod: "AddPropertyDeletionOverride"},
			_jsii_.MemberMethod{JsiiMethod: "addPropertyOverride", GoMethod: "AddPropertyOverride"},
			_jsii_.MemberMethod{JsiiMethod: "addResourceDependency", GoMethod: "AddResourceDependency"},
			_jsii_.MemberMethod{JsiiMethod: "applyCrossStackReferenceStrength", GoMethod: "ApplyCrossStackReferenceStrength"},
			_jsii_.MemberMethod{JsiiMethod: "applyRemovalPolicy", GoMethod: "ApplyRemovalPolicy"},
			_jsii_.MemberProperty{JsiiProperty: "attrCloudVmClusterArn", GoGetter: "AttrCloudVmClusterArn"},
			_jsii_.MemberProperty{JsiiProperty: "attrCloudVmClusterId", GoGetter: "AttrCloudVmClusterId"},
			_jsii_.MemberProperty{JsiiProperty: "attrComputeModel", GoGetter: "AttrComputeModel"},
			_jsii_.MemberProperty{JsiiProperty: "attrDiskRedundancy", GoGetter: "AttrDiskRedundancy"},
			_jsii_.MemberProperty{JsiiProperty: "attrDomain", GoGetter: "AttrDomain"},
			_jsii_.MemberProperty{JsiiProperty: "attrListenerPort", GoGetter: "AttrListenerPort"},
			_jsii_.MemberProperty{JsiiProperty: "attrNodeCount", GoGetter: "AttrNodeCount"},
			_jsii_.MemberProperty{JsiiProperty: "attrOcid", GoGetter: "AttrOcid"},
			_jsii_.MemberProperty{JsiiProperty: "attrOciResourceAnchorName", GoGetter: "AttrOciResourceAnchorName"},
			_jsii_.MemberProperty{JsiiProperty: "attrOciUrl", GoGetter: "AttrOciUrl"},
			_jsii_.MemberProperty{JsiiProperty: "attrScanDnsName", GoGetter: "AttrScanDnsName"},
			_jsii_.MemberProperty{JsiiProperty: "attrScanIpIds", GoGetter: "AttrScanIpIds"},
			_jsii_.MemberProperty{JsiiProperty: "attrShape", GoGetter: "AttrShape"},
			_jsii_.MemberProperty{JsiiProperty: "attrStorageSizeInGBs", GoGetter: "AttrStorageSizeInGBs"},
			_jsii_.MemberProperty{JsiiProperty: "attrVipIds", GoGetter: "AttrVipIds"},
			_jsii_.MemberProperty{JsiiProperty: "cdkTagManager", GoGetter: "CdkTagManager"},
			_jsii_.MemberProperty{JsiiProperty: "cfnOptions", GoGetter: "CfnOptions"},
			_jsii_.MemberProperty{JsiiProperty: "cfnProperties", GoGetter: "CfnProperties"},
			_jsii_.MemberMethod{JsiiMethod: "cfnPropertyName", GoMethod: "CfnPropertyName"},
			_jsii_.MemberProperty{JsiiProperty: "cfnPropertyNames", GoGetter: "CfnPropertyNames"},
			_jsii_.MemberProperty{JsiiProperty: "cfnResourceType", GoGetter: "CfnResourceType"},
			_jsii_.MemberProperty{JsiiProperty: "cloudExadataInfrastructureId", GoGetter: "CloudExadataInfrastructureId"},
			_jsii_.MemberProperty{JsiiProperty: "cloudVmClusterRef", GoGetter: "CloudVmClusterRef"},
			_jsii_.MemberProperty{JsiiProperty: "clusterName", GoGetter: "ClusterName"},
			_jsii_.MemberProperty{JsiiProperty: "cpuCoreCount", GoGetter: "CpuCoreCount"},
			_jsii_.MemberProperty{JsiiProperty: "creationStack", GoGetter: "CreationStack"},
			_jsii_.MemberProperty{JsiiProperty: "dataCollectionOptions", GoGetter: "DataCollectionOptions"},
			_jsii_.MemberProperty{JsiiProperty: "dataStorageSizeInTBs", GoGetter: "DataStorageSizeInTBs"},
			_jsii_.MemberProperty{JsiiProperty: "dbNodes", GoGetter: "DbNodes"},
			_jsii_.MemberProperty{JsiiProperty: "dbNodeStorageSizeInGBs", GoGetter: "DbNodeStorageSizeInGBs"},
			_jsii_.MemberProperty{JsiiProperty: "dbServers", GoGetter: "DbServers"},
			_jsii_.MemberProperty{JsiiProperty: "displayName", GoGetter: "DisplayName"},
			_jsii_.MemberProperty{JsiiProperty: "env", GoGetter: "Env"},
			_jsii_.MemberMethod{JsiiMethod: "getAtt", GoMethod: "GetAtt"},
			_jsii_.MemberMethod{JsiiMethod: "getMetadata", GoMethod: "GetMetadata"},
			_jsii_.MemberProperty{JsiiProperty: "giVersion", GoGetter: "GiVersion"},
			_jsii_.MemberProperty{JsiiProperty: "hostname", GoGetter: "Hostname"},
			_jsii_.MemberProperty{JsiiProperty: "iamRoles", GoGetter: "IamRoles"},
			_jsii_.MemberMethod{JsiiMethod: "inspect", GoMethod: "Inspect"},
			_jsii_.MemberProperty{JsiiProperty: "isLocalBackupEnabled", GoGetter: "IsLocalBackupEnabled"},
			_jsii_.MemberProperty{JsiiProperty: "isSparseDiskgroupEnabled", GoGetter: "IsSparseDiskgroupEnabled"},
			_jsii_.MemberProperty{JsiiProperty: "licenseModel", GoGetter: "LicenseModel"},
			_jsii_.MemberProperty{JsiiProperty: "logicalId", GoGetter: "LogicalId"},
			_jsii_.MemberProperty{JsiiProperty: "memorySizeInGBs", GoGetter: "MemorySizeInGBs"},
			_jsii_.MemberProperty{JsiiProperty: "node", GoGetter: "Node"},
			_jsii_.MemberMethod{JsiiMethod: "obtainDependencies", GoMethod: "ObtainDependencies"},
			_jsii_.MemberProperty{JsiiProperty: "odbNetworkId", GoGetter: "OdbNetworkId"},
			_jsii_.MemberMethod{JsiiMethod: "overrideLogicalId", GoMethod: "OverrideLogicalId"},
			_jsii_.MemberProperty{JsiiProperty: "ref", GoGetter: "Ref"},
			_jsii_.MemberMethod{JsiiMethod: "removeDependency", GoMethod: "RemoveDependency"},
			_jsii_.MemberMethod{JsiiMethod: "removeResourceDependency", GoMethod: "RemoveResourceDependency"},
			_jsii_.MemberMethod{JsiiMethod: "renderProperties", GoMethod: "RenderProperties"},
			_jsii_.MemberMethod{JsiiMethod: "replaceDependency", GoMethod: "ReplaceDependency"},
			_jsii_.MemberProperty{JsiiProperty: "scanListenerPortTcp", GoGetter: "ScanListenerPortTcp"},
			_jsii_.MemberMethod{JsiiMethod: "shouldSynthesize", GoMethod: "ShouldSynthesize"},
			_jsii_.MemberProperty{JsiiProperty: "sshPublicKeys", GoGetter: "SshPublicKeys"},
			_jsii_.MemberProperty{JsiiProperty: "stack", GoGetter: "Stack"},
			_jsii_.MemberProperty{JsiiProperty: "systemVersion", GoGetter: "SystemVersion"},
			_jsii_.MemberProperty{JsiiProperty: "tags", GoGetter: "Tags"},
			_jsii_.MemberProperty{JsiiProperty: "timeZone", GoGetter: "TimeZone"},
			_jsii_.MemberMethod{JsiiMethod: "toString", GoMethod: "ToString"},
			_jsii_.MemberProperty{JsiiProperty: "updatedProperites", GoGetter: "UpdatedProperites"},
			_jsii_.MemberProperty{JsiiProperty: "updatedProperties", GoGetter: "UpdatedProperties"},
			_jsii_.MemberMethod{JsiiMethod: "validateProperties", GoMethod: "ValidateProperties"},
			_jsii_.MemberMethod{JsiiMethod: "with", GoMethod: "With"},
		},
		func() interface{} {
			j := jsiiProxy_CfnCloudVmCluster{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkCfnResource)
			_jsii_.InitJsiiProxy(&j.Type__awscdkIInspectable)
			_jsii_.InitJsiiProxy(&j.Type__interfacesawsodbICloudVmClusterRef)
			_jsii_.InitJsiiProxy(&j.Type__awscdkITaggableV2)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnCloudVmCluster.DataCollectionOptionsProperty",
		reflect.TypeOf((*CfnCloudVmCluster_DataCollectionOptionsProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnCloudVmCluster.DbNodeProperty",
		reflect.TypeOf((*CfnCloudVmCluster_DbNodeProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnCloudVmCluster.IamRoleProperty",
		reflect.TypeOf((*CfnCloudVmCluster_IamRoleProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnCloudVmClusterProps",
		reflect.TypeOf((*CfnCloudVmClusterProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"aws-cdk-lib.aws_odb.CfnOdbNetwork",
		reflect.TypeOf((*CfnOdbNetwork)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "addDeletionOverride", GoMethod: "AddDeletionOverride"},
			_jsii_.MemberMethod{JsiiMethod: "addDependency", GoMethod: "AddDependency"},
			_jsii_.MemberMethod{JsiiMethod: "addDependsOn", GoMethod: "AddDependsOn"},
			_jsii_.MemberMethod{JsiiMethod: "addMetadata", GoMethod: "AddMetadata"},
			_jsii_.MemberMethod{JsiiMethod: "addOverride", GoMethod: "AddOverride"},
			_jsii_.MemberMethod{JsiiMethod: "addPropertyDeletionOverride", GoMethod: "AddPropertyDeletionOverride"},
			_jsii_.MemberMethod{JsiiMethod: "addPropertyOverride", GoMethod: "AddPropertyOverride"},
			_jsii_.MemberMethod{JsiiMethod: "addResourceDependency", GoMethod: "AddResourceDependency"},
			_jsii_.MemberMethod{JsiiMethod: "applyCrossStackReferenceStrength", GoMethod: "ApplyCrossStackReferenceStrength"},
			_jsii_.MemberMethod{JsiiMethod: "applyRemovalPolicy", GoMethod: "ApplyRemovalPolicy"},
			_jsii_.MemberProperty{JsiiProperty: "attrEc2PlacementGroupIds", GoGetter: "AttrEc2PlacementGroupIds"},
			_jsii_.MemberProperty{JsiiProperty: "attrManagedServices", GoGetter: "AttrManagedServices"},
			_jsii_.MemberProperty{JsiiProperty: "attrOciNetworkAnchorId", GoGetter: "AttrOciNetworkAnchorId"},
			_jsii_.MemberProperty{JsiiProperty: "attrOciResourceAnchorName", GoGetter: "AttrOciResourceAnchorName"},
			_jsii_.MemberProperty{JsiiProperty: "attrOciVcnUrl", GoGetter: "AttrOciVcnUrl"},
			_jsii_.MemberProperty{JsiiProperty: "attrOdbNetworkArn", GoGetter: "AttrOdbNetworkArn"},
			_jsii_.MemberProperty{JsiiProperty: "attrOdbNetworkId", GoGetter: "AttrOdbNetworkId"},
			_jsii_.MemberProperty{JsiiProperty: "availabilityZone", GoGetter: "AvailabilityZone"},
			_jsii_.MemberProperty{JsiiProperty: "availabilityZoneId", GoGetter: "AvailabilityZoneId"},
			_jsii_.MemberProperty{JsiiProperty: "backupSubnetCidr", GoGetter: "BackupSubnetCidr"},
			_jsii_.MemberProperty{JsiiProperty: "cdkTagManager", GoGetter: "CdkTagManager"},
			_jsii_.MemberProperty{JsiiProperty: "cfnOptions", GoGetter: "CfnOptions"},
			_jsii_.MemberProperty{JsiiProperty: "cfnProperties", GoGetter: "CfnProperties"},
			_jsii_.MemberMethod{JsiiMethod: "cfnPropertyName", GoMethod: "CfnPropertyName"},
			_jsii_.MemberProperty{JsiiProperty: "cfnPropertyNames", GoGetter: "CfnPropertyNames"},
			_jsii_.MemberProperty{JsiiProperty: "cfnResourceType", GoGetter: "CfnResourceType"},
			_jsii_.MemberProperty{JsiiProperty: "clientSubnetCidr", GoGetter: "ClientSubnetCidr"},
			_jsii_.MemberProperty{JsiiProperty: "creationStack", GoGetter: "CreationStack"},
			_jsii_.MemberProperty{JsiiProperty: "crossRegionS3RestoreSources", GoGetter: "CrossRegionS3RestoreSources"},
			_jsii_.MemberProperty{JsiiProperty: "customDomainName", GoGetter: "CustomDomainName"},
			_jsii_.MemberProperty{JsiiProperty: "defaultDnsPrefix", GoGetter: "DefaultDnsPrefix"},
			_jsii_.MemberProperty{JsiiProperty: "deleteAssociatedResources", GoGetter: "DeleteAssociatedResources"},
			_jsii_.MemberProperty{JsiiProperty: "displayName", GoGetter: "DisplayName"},
			_jsii_.MemberProperty{JsiiProperty: "env", GoGetter: "Env"},
			_jsii_.MemberMethod{JsiiMethod: "getAtt", GoMethod: "GetAtt"},
			_jsii_.MemberMethod{JsiiMethod: "getMetadata", GoMethod: "GetMetadata"},
			_jsii_.MemberMethod{JsiiMethod: "inspect", GoMethod: "Inspect"},
			_jsii_.MemberProperty{JsiiProperty: "kmsAccess", GoGetter: "KmsAccess"},
			_jsii_.MemberProperty{JsiiProperty: "kmsPolicyDocument", GoGetter: "KmsPolicyDocument"},
			_jsii_.MemberProperty{JsiiProperty: "logicalId", GoGetter: "LogicalId"},
			_jsii_.MemberProperty{JsiiProperty: "node", GoGetter: "Node"},
			_jsii_.MemberMethod{JsiiMethod: "obtainDependencies", GoMethod: "ObtainDependencies"},
			_jsii_.MemberProperty{JsiiProperty: "odbNetworkRef", GoGetter: "OdbNetworkRef"},
			_jsii_.MemberMethod{JsiiMethod: "overrideLogicalId", GoMethod: "OverrideLogicalId"},
			_jsii_.MemberProperty{JsiiProperty: "ref", GoGetter: "Ref"},
			_jsii_.MemberMethod{JsiiMethod: "removeDependency", GoMethod: "RemoveDependency"},
			_jsii_.MemberMethod{JsiiMethod: "removeResourceDependency", GoMethod: "RemoveResourceDependency"},
			_jsii_.MemberMethod{JsiiMethod: "renderProperties", GoMethod: "RenderProperties"},
			_jsii_.MemberMethod{JsiiMethod: "replaceDependency", GoMethod: "ReplaceDependency"},
			_jsii_.MemberProperty{JsiiProperty: "s3Access", GoGetter: "S3Access"},
			_jsii_.MemberProperty{JsiiProperty: "s3PolicyDocument", GoGetter: "S3PolicyDocument"},
			_jsii_.MemberMethod{JsiiMethod: "shouldSynthesize", GoMethod: "ShouldSynthesize"},
			_jsii_.MemberProperty{JsiiProperty: "stack", GoGetter: "Stack"},
			_jsii_.MemberProperty{JsiiProperty: "stsAccess", GoGetter: "StsAccess"},
			_jsii_.MemberProperty{JsiiProperty: "stsPolicyDocument", GoGetter: "StsPolicyDocument"},
			_jsii_.MemberProperty{JsiiProperty: "tags", GoGetter: "Tags"},
			_jsii_.MemberMethod{JsiiMethod: "toString", GoMethod: "ToString"},
			_jsii_.MemberProperty{JsiiProperty: "updatedProperites", GoGetter: "UpdatedProperites"},
			_jsii_.MemberProperty{JsiiProperty: "updatedProperties", GoGetter: "UpdatedProperties"},
			_jsii_.MemberMethod{JsiiMethod: "validateProperties", GoMethod: "ValidateProperties"},
			_jsii_.MemberMethod{JsiiMethod: "with", GoMethod: "With"},
			_jsii_.MemberProperty{JsiiProperty: "zeroEtlAccess", GoGetter: "ZeroEtlAccess"},
		},
		func() interface{} {
			j := jsiiProxy_CfnOdbNetwork{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkCfnResource)
			_jsii_.InitJsiiProxy(&j.Type__awscdkIInspectable)
			_jsii_.InitJsiiProxy(&j.Type__interfacesawsodbIOdbNetworkRef)
			_jsii_.InitJsiiProxy(&j.Type__awscdkITaggableV2)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnOdbNetwork.CrossRegionS3RestoreSourcesAccessProperty",
		reflect.TypeOf((*CfnOdbNetwork_CrossRegionS3RestoreSourcesAccessProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnOdbNetwork.KmsAccessProperty",
		reflect.TypeOf((*CfnOdbNetwork_KmsAccessProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnOdbNetwork.ManagedS3BackupAccessProperty",
		reflect.TypeOf((*CfnOdbNetwork_ManagedS3BackupAccessProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnOdbNetwork.ManagedServicesProperty",
		reflect.TypeOf((*CfnOdbNetwork_ManagedServicesProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnOdbNetwork.S3AccessProperty",
		reflect.TypeOf((*CfnOdbNetwork_S3AccessProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnOdbNetwork.ServiceNetworkEndpointProperty",
		reflect.TypeOf((*CfnOdbNetwork_ServiceNetworkEndpointProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnOdbNetwork.StsAccessProperty",
		reflect.TypeOf((*CfnOdbNetwork_StsAccessProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnOdbNetwork.ZeroEtlAccessProperty",
		reflect.TypeOf((*CfnOdbNetwork_ZeroEtlAccessProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnOdbNetworkProps",
		reflect.TypeOf((*CfnOdbNetworkProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"aws-cdk-lib.aws_odb.CfnOdbPeeringConnection",
		reflect.TypeOf((*CfnOdbPeeringConnection)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "addDeletionOverride", GoMethod: "AddDeletionOverride"},
			_jsii_.MemberMethod{JsiiMethod: "addDependency", GoMethod: "AddDependency"},
			_jsii_.MemberMethod{JsiiMethod: "addDependsOn", GoMethod: "AddDependsOn"},
			_jsii_.MemberProperty{JsiiProperty: "additionalPeerNetworkCidrs", GoGetter: "AdditionalPeerNetworkCidrs"},
			_jsii_.MemberMethod{JsiiMethod: "addMetadata", GoMethod: "AddMetadata"},
			_jsii_.MemberMethod{JsiiMethod: "addOverride", GoMethod: "AddOverride"},
			_jsii_.MemberMethod{JsiiMethod: "addPropertyDeletionOverride", GoMethod: "AddPropertyDeletionOverride"},
			_jsii_.MemberMethod{JsiiMethod: "addPropertyOverride", GoMethod: "AddPropertyOverride"},
			_jsii_.MemberMethod{JsiiMethod: "addResourceDependency", GoMethod: "AddResourceDependency"},
			_jsii_.MemberMethod{JsiiMethod: "applyCrossStackReferenceStrength", GoMethod: "ApplyCrossStackReferenceStrength"},
			_jsii_.MemberMethod{JsiiMethod: "applyRemovalPolicy", GoMethod: "ApplyRemovalPolicy"},
			_jsii_.MemberProperty{JsiiProperty: "attrOdbNetworkArn", GoGetter: "AttrOdbNetworkArn"},
			_jsii_.MemberProperty{JsiiProperty: "attrOdbPeeringConnectionArn", GoGetter: "AttrOdbPeeringConnectionArn"},
			_jsii_.MemberProperty{JsiiProperty: "attrOdbPeeringConnectionId", GoGetter: "AttrOdbPeeringConnectionId"},
			_jsii_.MemberProperty{JsiiProperty: "attrPeerNetworkArn", GoGetter: "AttrPeerNetworkArn"},
			_jsii_.MemberProperty{JsiiProperty: "attrPeerNetworkCidrs", GoGetter: "AttrPeerNetworkCidrs"},
			_jsii_.MemberProperty{JsiiProperty: "cdkTagManager", GoGetter: "CdkTagManager"},
			_jsii_.MemberProperty{JsiiProperty: "cfnOptions", GoGetter: "CfnOptions"},
			_jsii_.MemberProperty{JsiiProperty: "cfnProperties", GoGetter: "CfnProperties"},
			_jsii_.MemberMethod{JsiiMethod: "cfnPropertyName", GoMethod: "CfnPropertyName"},
			_jsii_.MemberProperty{JsiiProperty: "cfnPropertyNames", GoGetter: "CfnPropertyNames"},
			_jsii_.MemberProperty{JsiiProperty: "cfnResourceType", GoGetter: "CfnResourceType"},
			_jsii_.MemberProperty{JsiiProperty: "creationStack", GoGetter: "CreationStack"},
			_jsii_.MemberProperty{JsiiProperty: "displayName", GoGetter: "DisplayName"},
			_jsii_.MemberProperty{JsiiProperty: "env", GoGetter: "Env"},
			_jsii_.MemberMethod{JsiiMethod: "getAtt", GoMethod: "GetAtt"},
			_jsii_.MemberMethod{JsiiMethod: "getMetadata", GoMethod: "GetMetadata"},
			_jsii_.MemberMethod{JsiiMethod: "inspect", GoMethod: "Inspect"},
			_jsii_.MemberProperty{JsiiProperty: "logicalId", GoGetter: "LogicalId"},
			_jsii_.MemberProperty{JsiiProperty: "node", GoGetter: "Node"},
			_jsii_.MemberMethod{JsiiMethod: "obtainDependencies", GoMethod: "ObtainDependencies"},
			_jsii_.MemberProperty{JsiiProperty: "odbNetworkId", GoGetter: "OdbNetworkId"},
			_jsii_.MemberProperty{JsiiProperty: "odbPeeringConnectionRef", GoGetter: "OdbPeeringConnectionRef"},
			_jsii_.MemberMethod{JsiiMethod: "overrideLogicalId", GoMethod: "OverrideLogicalId"},
			_jsii_.MemberProperty{JsiiProperty: "peerNetworkId", GoGetter: "PeerNetworkId"},
			_jsii_.MemberProperty{JsiiProperty: "peerNetworkRouteTableIds", GoGetter: "PeerNetworkRouteTableIds"},
			_jsii_.MemberProperty{JsiiProperty: "ref", GoGetter: "Ref"},
			_jsii_.MemberMethod{JsiiMethod: "removeDependency", GoMethod: "RemoveDependency"},
			_jsii_.MemberMethod{JsiiMethod: "removeResourceDependency", GoMethod: "RemoveResourceDependency"},
			_jsii_.MemberMethod{JsiiMethod: "renderProperties", GoMethod: "RenderProperties"},
			_jsii_.MemberMethod{JsiiMethod: "replaceDependency", GoMethod: "ReplaceDependency"},
			_jsii_.MemberMethod{JsiiMethod: "shouldSynthesize", GoMethod: "ShouldSynthesize"},
			_jsii_.MemberProperty{JsiiProperty: "stack", GoGetter: "Stack"},
			_jsii_.MemberProperty{JsiiProperty: "tags", GoGetter: "Tags"},
			_jsii_.MemberMethod{JsiiMethod: "toString", GoMethod: "ToString"},
			_jsii_.MemberProperty{JsiiProperty: "updatedProperites", GoGetter: "UpdatedProperites"},
			_jsii_.MemberProperty{JsiiProperty: "updatedProperties", GoGetter: "UpdatedProperties"},
			_jsii_.MemberMethod{JsiiMethod: "validateProperties", GoMethod: "ValidateProperties"},
			_jsii_.MemberMethod{JsiiMethod: "with", GoMethod: "With"},
		},
		func() interface{} {
			j := jsiiProxy_CfnOdbPeeringConnection{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkCfnResource)
			_jsii_.InitJsiiProxy(&j.Type__awscdkIInspectable)
			_jsii_.InitJsiiProxy(&j.Type__interfacesawsodbIOdbPeeringConnectionRef)
			_jsii_.InitJsiiProxy(&j.Type__awscdkITaggableV2)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"aws-cdk-lib.aws_odb.CfnOdbPeeringConnectionProps",
		reflect.TypeOf((*CfnOdbPeeringConnectionProps)(nil)).Elem(),
	)
}
