package awsamplifygen3

import (
	"reflect"

	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
)

func init() {
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnAppMixinProps",
		reflect.TypeOf((*CfnAppMixinProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnAppPropsMixin",
		reflect.TypeOf((*CfnAppPropsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "props", GoGetter: "Props"},
			_jsii_.MemberProperty{JsiiProperty: "strategy", GoGetter: "Strategy"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnAppPropsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnAppPropsMixin.AccessLogCloudWatchLogsConfigProperty",
		reflect.TypeOf((*CfnAppPropsMixin_AccessLogCloudWatchLogsConfigProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnAppPropsMixin.AccessLogConfigProperty",
		reflect.TypeOf((*CfnAppPropsMixin_AccessLogConfigProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnAppPropsMixin.AccessLogS3ConfigProperty",
		reflect.TypeOf((*CfnAppPropsMixin_AccessLogS3ConfigProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnAppPropsMixin.AppBackendProperty",
		reflect.TypeOf((*CfnAppPropsMixin_AppBackendProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnAppPropsMixin.AppSourceConfigProperty",
		reflect.TypeOf((*CfnAppPropsMixin_AppSourceConfigProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnAppPropsMixin.AppWebProperty",
		reflect.TypeOf((*CfnAppPropsMixin_AppWebProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnAppPropsMixin.BuildConfigProperty",
		reflect.TypeOf((*CfnAppPropsMixin_BuildConfigProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnAppPropsMixin.DatabaseCloudWatchLogsConfigProperty",
		reflect.TypeOf((*CfnAppPropsMixin_DatabaseCloudWatchLogsConfigProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnAppPropsMixin.DatabaseConfigProperty",
		reflect.TypeOf((*CfnAppPropsMixin_DatabaseConfigProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnAppPropsMixin.DatabaseLogConfigProperty",
		reflect.TypeOf((*CfnAppPropsMixin_DatabaseLogConfigProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnAppPropsMixin.DatabaseS3ConfigProperty",
		reflect.TypeOf((*CfnAppPropsMixin_DatabaseS3ConfigProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnAppPropsMixin.EnvironmentAliasConfigProperty",
		reflect.TypeOf((*CfnAppPropsMixin_EnvironmentAliasConfigProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnAppPropsMixin.EnvironmentBackendProperty",
		reflect.TypeOf((*CfnAppPropsMixin_EnvironmentBackendProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnAppPropsMixin.EnvironmentSourceConfigProperty",
		reflect.TypeOf((*CfnAppPropsMixin_EnvironmentSourceConfigProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnAppPropsMixin.EnvironmentVariableProperty",
		reflect.TypeOf((*CfnAppPropsMixin_EnvironmentVariableProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnAppPropsMixin.EnvironmentWebProperty",
		reflect.TypeOf((*CfnAppPropsMixin_EnvironmentWebProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnAppPropsMixin.GitHubSourceProperty",
		reflect.TypeOf((*CfnAppPropsMixin_GitHubSourceProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnAppPropsMixin.GitLabSourceProperty",
		reflect.TypeOf((*CfnAppPropsMixin_GitLabSourceProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnAppPropsMixin.GitSourceProperty",
		reflect.TypeOf((*CfnAppPropsMixin_GitSourceProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnAppPropsMixin.GradualRolloutConfigProperty",
		reflect.TypeOf((*CfnAppPropsMixin_GradualRolloutConfigProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnAppPropsMixin.NetworkConfigProperty",
		reflect.TypeOf((*CfnAppPropsMixin_NetworkConfigProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnAppPropsMixin.PrescribedEnvironmentProperty",
		reflect.TypeOf((*CfnAppPropsMixin_PrescribedEnvironmentProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnAppPropsMixin.PresetConfigProperty",
		reflect.TypeOf((*CfnAppPropsMixin_PresetConfigProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnAppPropsMixin.SkewProtectionConfigProperty",
		reflect.TypeOf((*CfnAppPropsMixin_SkewProtectionConfigProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnAppPropsMixin.WafCloudWatchLogsConfigProperty",
		reflect.TypeOf((*CfnAppPropsMixin_WafCloudWatchLogsConfigProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnAppPropsMixin.WafLogConfigProperty",
		reflect.TypeOf((*CfnAppPropsMixin_WafLogConfigProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnAppPropsMixin.WafS3ConfigProperty",
		reflect.TypeOf((*CfnAppPropsMixin_WafS3ConfigProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnDomainAssociationMixinProps",
		reflect.TypeOf((*CfnDomainAssociationMixinProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnDomainAssociationPropsMixin",
		reflect.TypeOf((*CfnDomainAssociationPropsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "props", GoGetter: "Props"},
			_jsii_.MemberProperty{JsiiProperty: "strategy", GoGetter: "Strategy"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnDomainAssociationPropsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnDomainAssociationPropsMixin.AliasRoutingProperty",
		reflect.TypeOf((*CfnDomainAssociationPropsMixin_AliasRoutingProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnDomainAssociationPropsMixin.RedirectRoutingProperty",
		reflect.TypeOf((*CfnDomainAssociationPropsMixin_RedirectRoutingProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnDomainAssociationPropsMixin.RoutingProperty",
		reflect.TypeOf((*CfnDomainAssociationPropsMixin_RoutingProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnEnvironmentMixinProps",
		reflect.TypeOf((*CfnEnvironmentMixinProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnEnvironmentPropsMixin",
		reflect.TypeOf((*CfnEnvironmentPropsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "props", GoGetter: "Props"},
			_jsii_.MemberProperty{JsiiProperty: "strategy", GoGetter: "Strategy"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnEnvironmentPropsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnEnvironmentPropsMixin.AccessLogCloudWatchLogsConfigProperty",
		reflect.TypeOf((*CfnEnvironmentPropsMixin_AccessLogCloudWatchLogsConfigProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnEnvironmentPropsMixin.AccessLogConfigProperty",
		reflect.TypeOf((*CfnEnvironmentPropsMixin_AccessLogConfigProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnEnvironmentPropsMixin.AccessLogS3ConfigProperty",
		reflect.TypeOf((*CfnEnvironmentPropsMixin_AccessLogS3ConfigProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnEnvironmentPropsMixin.DatabaseCloudWatchLogsConfigProperty",
		reflect.TypeOf((*CfnEnvironmentPropsMixin_DatabaseCloudWatchLogsConfigProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnEnvironmentPropsMixin.DatabaseConfigProperty",
		reflect.TypeOf((*CfnEnvironmentPropsMixin_DatabaseConfigProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnEnvironmentPropsMixin.DatabaseLogConfigProperty",
		reflect.TypeOf((*CfnEnvironmentPropsMixin_DatabaseLogConfigProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnEnvironmentPropsMixin.DatabaseS3ConfigProperty",
		reflect.TypeOf((*CfnEnvironmentPropsMixin_DatabaseS3ConfigProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnEnvironmentPropsMixin.EnvironmentAliasConfigProperty",
		reflect.TypeOf((*CfnEnvironmentPropsMixin_EnvironmentAliasConfigProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnEnvironmentPropsMixin.EnvironmentBackendProperty",
		reflect.TypeOf((*CfnEnvironmentPropsMixin_EnvironmentBackendProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnEnvironmentPropsMixin.EnvironmentSourceConfigProperty",
		reflect.TypeOf((*CfnEnvironmentPropsMixin_EnvironmentSourceConfigProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnEnvironmentPropsMixin.EnvironmentVariableProperty",
		reflect.TypeOf((*CfnEnvironmentPropsMixin_EnvironmentVariableProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnEnvironmentPropsMixin.EnvironmentWebProperty",
		reflect.TypeOf((*CfnEnvironmentPropsMixin_EnvironmentWebProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnEnvironmentPropsMixin.GitSourceProperty",
		reflect.TypeOf((*CfnEnvironmentPropsMixin_GitSourceProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnEnvironmentPropsMixin.GradualRolloutConfigProperty",
		reflect.TypeOf((*CfnEnvironmentPropsMixin_GradualRolloutConfigProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnEnvironmentPropsMixin.NetworkConfigProperty",
		reflect.TypeOf((*CfnEnvironmentPropsMixin_NetworkConfigProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnEnvironmentPropsMixin.PresetConfigProperty",
		reflect.TypeOf((*CfnEnvironmentPropsMixin_PresetConfigProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnEnvironmentPropsMixin.SkewProtectionConfigProperty",
		reflect.TypeOf((*CfnEnvironmentPropsMixin_SkewProtectionConfigProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnEnvironmentPropsMixin.WafCloudWatchLogsConfigProperty",
		reflect.TypeOf((*CfnEnvironmentPropsMixin_WafCloudWatchLogsConfigProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnEnvironmentPropsMixin.WafLogConfigProperty",
		reflect.TypeOf((*CfnEnvironmentPropsMixin_WafLogConfigProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnEnvironmentPropsMixin.WafS3ConfigProperty",
		reflect.TypeOf((*CfnEnvironmentPropsMixin_WafS3ConfigProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnIntegrationConfigurationMixinProps",
		reflect.TypeOf((*CfnIntegrationConfigurationMixinProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnIntegrationConfigurationPropsMixin",
		reflect.TypeOf((*CfnIntegrationConfigurationPropsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "props", GoGetter: "Props"},
			_jsii_.MemberProperty{JsiiProperty: "strategy", GoGetter: "Strategy"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnIntegrationConfigurationPropsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnIntegrationConfigurationPropsMixin.BedrockConfigurationProperty",
		reflect.TypeOf((*CfnIntegrationConfigurationPropsMixin_BedrockConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnIntegrationConfigurationPropsMixin.CustomConfigurationProperty",
		reflect.TypeOf((*CfnIntegrationConfigurationPropsMixin_CustomConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnIntegrationConfigurationPropsMixin.DsqlConfigurationProperty",
		reflect.TypeOf((*CfnIntegrationConfigurationPropsMixin_DsqlConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnIntegrationConfigurationPropsMixin.EnvironmentVariableProperty",
		reflect.TypeOf((*CfnIntegrationConfigurationPropsMixin_EnvironmentVariableProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnIntegrationConfigurationPropsMixin.ResourceConfigurationProperty",
		reflect.TypeOf((*CfnIntegrationConfigurationPropsMixin_ResourceConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnIntegrationConfigurationPropsMixin.S3ConfigurationProperty",
		reflect.TypeOf((*CfnIntegrationConfigurationPropsMixin_S3ConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnIntegrationConnectionMixinProps",
		reflect.TypeOf((*CfnIntegrationConnectionMixinProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnIntegrationConnectionPropsMixin",
		reflect.TypeOf((*CfnIntegrationConnectionPropsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "props", GoGetter: "Props"},
			_jsii_.MemberProperty{JsiiProperty: "strategy", GoGetter: "Strategy"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnIntegrationConnectionPropsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnNetworkConnectorMixinProps",
		reflect.TypeOf((*CfnNetworkConnectorMixinProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/cfn-property-mixins.aws_amplifygen3.CfnNetworkConnectorPropsMixin",
		reflect.TypeOf((*CfnNetworkConnectorPropsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "props", GoGetter: "Props"},
			_jsii_.MemberProperty{JsiiProperty: "strategy", GoGetter: "Strategy"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnNetworkConnectorPropsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
}
