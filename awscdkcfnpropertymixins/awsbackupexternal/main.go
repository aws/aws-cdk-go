package awsbackupexternal

import (
	"reflect"

	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
)

func init() {
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnApplianceMixinProps",
		reflect.TypeOf((*CfnApplianceMixinProps)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnApplianceNodeMixinProps",
		reflect.TypeOf((*CfnApplianceNodeMixinProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnApplianceNodePropsMixin",
		reflect.TypeOf((*CfnApplianceNodePropsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "props", GoGetter: "Props"},
			_jsii_.MemberProperty{JsiiProperty: "strategy", GoGetter: "Strategy"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnApplianceNodePropsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
	_jsii_.RegisterClass(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnAppliancePropsMixin",
		reflect.TypeOf((*CfnAppliancePropsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "props", GoGetter: "Props"},
			_jsii_.MemberProperty{JsiiProperty: "strategy", GoGetter: "Strategy"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnAppliancePropsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnAppliancePropsMixin.NetworkConfigurationProperty",
		reflect.TypeOf((*CfnAppliancePropsMixin_NetworkConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnResourceProviderMixinProps",
		reflect.TypeOf((*CfnResourceProviderMixinProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnResourceProviderPropsMixin",
		reflect.TypeOf((*CfnResourceProviderPropsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "props", GoGetter: "Props"},
			_jsii_.MemberProperty{JsiiProperty: "strategy", GoGetter: "Strategy"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnResourceProviderPropsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnResourceProviderPropsMixin.MssqlDatabaseTargetConfigurationProperty",
		reflect.TypeOf((*CfnResourceProviderPropsMixin_MssqlDatabaseTargetConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnResourceProviderPropsMixin.MssqlServerConfigurationProperty",
		reflect.TypeOf((*CfnResourceProviderPropsMixin_MssqlServerConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnResourceProviderPropsMixin.NasFilesystemTargetConfigurationProperty",
		reflect.TypeOf((*CfnResourceProviderPropsMixin_NasFilesystemTargetConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnResourceProviderPropsMixin.NasShareConfigurationProperty",
		reflect.TypeOf((*CfnResourceProviderPropsMixin_NasShareConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnResourceProviderPropsMixin.OracledbClusterConfigurationProperty",
		reflect.TypeOf((*CfnResourceProviderPropsMixin_OracledbClusterConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnResourceProviderPropsMixin.OracledbDatabaseTargetConfigurationProperty",
		reflect.TypeOf((*CfnResourceProviderPropsMixin_OracledbDatabaseTargetConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnResourceProviderPropsMixin.OracledbServerConfigurationProperty",
		reflect.TypeOf((*CfnResourceProviderPropsMixin_OracledbServerConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnResourceProviderPropsMixin.PostBackupScriptProperty",
		reflect.TypeOf((*CfnResourceProviderPropsMixin_PostBackupScriptProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnResourceProviderPropsMixin.PreBackupScriptProperty",
		reflect.TypeOf((*CfnResourceProviderPropsMixin_PreBackupScriptProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnResourceProviderPropsMixin.ResourceProviderConfigurationProperty",
		reflect.TypeOf((*CfnResourceProviderPropsMixin_ResourceProviderConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnResourceProviderPropsMixin.ResourceTargetConfigurationsProperty",
		reflect.TypeOf((*CfnResourceProviderPropsMixin_ResourceTargetConfigurationsProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnResourceProviderPropsMixin.ServerFilesystemTargetConfigurationProperty",
		reflect.TypeOf((*CfnResourceProviderPropsMixin_ServerFilesystemTargetConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnResourceProviderPropsMixin.ServerHostConfigurationProperty",
		reflect.TypeOf((*CfnResourceProviderPropsMixin_ServerHostConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnResourceProviderPropsMixin.VmwareEsxiConfigurationProperty",
		reflect.TypeOf((*CfnResourceProviderPropsMixin_VmwareEsxiConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnResourceProviderPropsMixin.VmwareVcenterConfigurationProperty",
		reflect.TypeOf((*CfnResourceProviderPropsMixin_VmwareVcenterConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnResourceProviderPropsMixin.VmwareVmTargetConfigurationProperty",
		reflect.TypeOf((*CfnResourceProviderPropsMixin_VmwareVmTargetConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnResourceTargetMixinProps",
		reflect.TypeOf((*CfnResourceTargetMixinProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnResourceTargetPropsMixin",
		reflect.TypeOf((*CfnResourceTargetPropsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "props", GoGetter: "Props"},
			_jsii_.MemberProperty{JsiiProperty: "strategy", GoGetter: "Strategy"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnResourceTargetPropsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnResourceTargetPropsMixin.MssqlDatabaseTargetConfigurationProperty",
		reflect.TypeOf((*CfnResourceTargetPropsMixin_MssqlDatabaseTargetConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnResourceTargetPropsMixin.NasFilesystemTargetConfigurationProperty",
		reflect.TypeOf((*CfnResourceTargetPropsMixin_NasFilesystemTargetConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnResourceTargetPropsMixin.OracledbDatabaseTargetConfigurationProperty",
		reflect.TypeOf((*CfnResourceTargetPropsMixin_OracledbDatabaseTargetConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnResourceTargetPropsMixin.PostBackupScriptProperty",
		reflect.TypeOf((*CfnResourceTargetPropsMixin_PostBackupScriptProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnResourceTargetPropsMixin.PreBackupScriptProperty",
		reflect.TypeOf((*CfnResourceTargetPropsMixin_PreBackupScriptProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnResourceTargetPropsMixin.ResourceTargetConfigurationProperty",
		reflect.TypeOf((*CfnResourceTargetPropsMixin_ResourceTargetConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnResourceTargetPropsMixin.ServerFilesystemTargetConfigurationProperty",
		reflect.TypeOf((*CfnResourceTargetPropsMixin_ServerFilesystemTargetConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_backupexternal.CfnResourceTargetPropsMixin.VmwareVmTargetConfigurationProperty",
		reflect.TypeOf((*CfnResourceTargetPropsMixin_VmwareVmTargetConfigurationProperty)(nil)).Elem(),
	)
}
