package awsodb

import (
	"reflect"

	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
)

func init() {
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnAutonomousDatabaseBackupMixinProps",
		reflect.TypeOf((*CfnAutonomousDatabaseBackupMixinProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnAutonomousDatabaseBackupPropsMixin",
		reflect.TypeOf((*CfnAutonomousDatabaseBackupPropsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "props", GoGetter: "Props"},
			_jsii_.MemberProperty{JsiiProperty: "strategy", GoGetter: "Strategy"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnAutonomousDatabaseBackupPropsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnAutonomousDatabaseMixinProps",
		reflect.TypeOf((*CfnAutonomousDatabaseMixinProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnAutonomousDatabasePropsMixin",
		reflect.TypeOf((*CfnAutonomousDatabasePropsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "props", GoGetter: "Props"},
			_jsii_.MemberProperty{JsiiProperty: "strategy", GoGetter: "Strategy"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnAutonomousDatabasePropsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnAutonomousDatabasePropsMixin.AdminPasswordSourceConfigurationProperty",
		reflect.TypeOf((*CfnAutonomousDatabasePropsMixin_AdminPasswordSourceConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnAutonomousDatabasePropsMixin.AutonomousDatabaseApexProperty",
		reflect.TypeOf((*CfnAutonomousDatabasePropsMixin_AutonomousDatabaseApexProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnAutonomousDatabasePropsMixin.AutonomousDatabaseConnectionStringsProperty",
		reflect.TypeOf((*CfnAutonomousDatabasePropsMixin_AutonomousDatabaseConnectionStringsProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnAutonomousDatabasePropsMixin.AutonomousDatabaseConnectionUrlsProperty",
		reflect.TypeOf((*CfnAutonomousDatabasePropsMixin_AutonomousDatabaseConnectionUrlsProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnAutonomousDatabasePropsMixin.AwsEncryptionKeyConfigurationProperty",
		reflect.TypeOf((*CfnAutonomousDatabasePropsMixin_AwsEncryptionKeyConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnAutonomousDatabasePropsMixin.CloneToRefreshableConfigurationProperty",
		reflect.TypeOf((*CfnAutonomousDatabasePropsMixin_CloneToRefreshableConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnAutonomousDatabasePropsMixin.CrossRegionDataGuardConfigurationProperty",
		reflect.TypeOf((*CfnAutonomousDatabasePropsMixin_CrossRegionDataGuardConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnAutonomousDatabasePropsMixin.CrossRegionDisasterRecoveryConfigurationProperty",
		reflect.TypeOf((*CfnAutonomousDatabasePropsMixin_CrossRegionDisasterRecoveryConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnAutonomousDatabasePropsMixin.CustomerContactProperty",
		reflect.TypeOf((*CfnAutonomousDatabasePropsMixin_CustomerContactProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnAutonomousDatabasePropsMixin.DatabaseCloneConfigurationProperty",
		reflect.TypeOf((*CfnAutonomousDatabasePropsMixin_DatabaseCloneConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnAutonomousDatabasePropsMixin.DatabaseStandbySummaryProperty",
		reflect.TypeOf((*CfnAutonomousDatabasePropsMixin_DatabaseStandbySummaryProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnAutonomousDatabasePropsMixin.DatabaseToolProperty",
		reflect.TypeOf((*CfnAutonomousDatabasePropsMixin_DatabaseToolProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnAutonomousDatabasePropsMixin.DisasterRecoveryConfigurationProperty",
		reflect.TypeOf((*CfnAutonomousDatabasePropsMixin_DisasterRecoveryConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnAutonomousDatabasePropsMixin.EncryptionKeyConfigurationProperty",
		reflect.TypeOf((*CfnAutonomousDatabasePropsMixin_EncryptionKeyConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnAutonomousDatabasePropsMixin.LongTermBackupScheduleProperty",
		reflect.TypeOf((*CfnAutonomousDatabasePropsMixin_LongTermBackupScheduleProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnAutonomousDatabasePropsMixin.PointInTimeRestoreConfigurationProperty",
		reflect.TypeOf((*CfnAutonomousDatabasePropsMixin_PointInTimeRestoreConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnAutonomousDatabasePropsMixin.ResourcePoolSummaryProperty",
		reflect.TypeOf((*CfnAutonomousDatabasePropsMixin_ResourcePoolSummaryProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnAutonomousDatabasePropsMixin.RestoreFromBackupConfigurationProperty",
		reflect.TypeOf((*CfnAutonomousDatabasePropsMixin_RestoreFromBackupConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnAutonomousDatabasePropsMixin.ScheduledOperationDetailsProperty",
		reflect.TypeOf((*CfnAutonomousDatabasePropsMixin_ScheduledOperationDetailsProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnAutonomousDatabasePropsMixin.SourceConfigurationProperty",
		reflect.TypeOf((*CfnAutonomousDatabasePropsMixin_SourceConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnCloudAutonomousVmClusterMixinProps",
		reflect.TypeOf((*CfnCloudAutonomousVmClusterMixinProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnCloudAutonomousVmClusterPropsMixin",
		reflect.TypeOf((*CfnCloudAutonomousVmClusterPropsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "props", GoGetter: "Props"},
			_jsii_.MemberProperty{JsiiProperty: "strategy", GoGetter: "Strategy"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnCloudAutonomousVmClusterPropsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnCloudAutonomousVmClusterPropsMixin.IamRoleProperty",
		reflect.TypeOf((*CfnCloudAutonomousVmClusterPropsMixin_IamRoleProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnCloudAutonomousVmClusterPropsMixin.MaintenanceWindowProperty",
		reflect.TypeOf((*CfnCloudAutonomousVmClusterPropsMixin_MaintenanceWindowProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnCloudExadataInfrastructureMixinProps",
		reflect.TypeOf((*CfnCloudExadataInfrastructureMixinProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnCloudExadataInfrastructurePropsMixin",
		reflect.TypeOf((*CfnCloudExadataInfrastructurePropsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "props", GoGetter: "Props"},
			_jsii_.MemberProperty{JsiiProperty: "strategy", GoGetter: "Strategy"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnCloudExadataInfrastructurePropsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnCloudExadataInfrastructurePropsMixin.CustomerContactProperty",
		reflect.TypeOf((*CfnCloudExadataInfrastructurePropsMixin_CustomerContactProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnCloudExadataInfrastructurePropsMixin.MaintenanceWindowProperty",
		reflect.TypeOf((*CfnCloudExadataInfrastructurePropsMixin_MaintenanceWindowProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnCloudVmClusterMixinProps",
		reflect.TypeOf((*CfnCloudVmClusterMixinProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnCloudVmClusterPropsMixin",
		reflect.TypeOf((*CfnCloudVmClusterPropsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "props", GoGetter: "Props"},
			_jsii_.MemberProperty{JsiiProperty: "strategy", GoGetter: "Strategy"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnCloudVmClusterPropsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnCloudVmClusterPropsMixin.DataCollectionOptionsProperty",
		reflect.TypeOf((*CfnCloudVmClusterPropsMixin_DataCollectionOptionsProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnCloudVmClusterPropsMixin.DbNodeProperty",
		reflect.TypeOf((*CfnCloudVmClusterPropsMixin_DbNodeProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnCloudVmClusterPropsMixin.IamRoleProperty",
		reflect.TypeOf((*CfnCloudVmClusterPropsMixin_IamRoleProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnOdbNetworkMixinProps",
		reflect.TypeOf((*CfnOdbNetworkMixinProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnOdbNetworkPropsMixin",
		reflect.TypeOf((*CfnOdbNetworkPropsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "props", GoGetter: "Props"},
			_jsii_.MemberProperty{JsiiProperty: "strategy", GoGetter: "Strategy"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnOdbNetworkPropsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnOdbNetworkPropsMixin.CrossRegionS3RestoreSourcesAccessProperty",
		reflect.TypeOf((*CfnOdbNetworkPropsMixin_CrossRegionS3RestoreSourcesAccessProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnOdbNetworkPropsMixin.KmsAccessProperty",
		reflect.TypeOf((*CfnOdbNetworkPropsMixin_KmsAccessProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnOdbNetworkPropsMixin.ManagedS3BackupAccessProperty",
		reflect.TypeOf((*CfnOdbNetworkPropsMixin_ManagedS3BackupAccessProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnOdbNetworkPropsMixin.ManagedServicesProperty",
		reflect.TypeOf((*CfnOdbNetworkPropsMixin_ManagedServicesProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnOdbNetworkPropsMixin.S3AccessProperty",
		reflect.TypeOf((*CfnOdbNetworkPropsMixin_S3AccessProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnOdbNetworkPropsMixin.ServiceNetworkEndpointProperty",
		reflect.TypeOf((*CfnOdbNetworkPropsMixin_ServiceNetworkEndpointProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnOdbNetworkPropsMixin.StsAccessProperty",
		reflect.TypeOf((*CfnOdbNetworkPropsMixin_StsAccessProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnOdbNetworkPropsMixin.ZeroEtlAccessProperty",
		reflect.TypeOf((*CfnOdbNetworkPropsMixin_ZeroEtlAccessProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnOdbPeeringConnectionMixinProps",
		reflect.TypeOf((*CfnOdbPeeringConnectionMixinProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/cfn-property-mixins.aws_odb.CfnOdbPeeringConnectionPropsMixin",
		reflect.TypeOf((*CfnOdbPeeringConnectionPropsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "props", GoGetter: "Props"},
			_jsii_.MemberProperty{JsiiProperty: "strategy", GoGetter: "Strategy"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnOdbPeeringConnectionPropsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
}
