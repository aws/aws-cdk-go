package awsobservabilityadmin

import (
	"reflect"

	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
)

func init() {
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnConnectorMixinProps",
		reflect.TypeOf((*CfnConnectorMixinProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnConnectorPropsMixin",
		reflect.TypeOf((*CfnConnectorPropsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "props", GoGetter: "Props"},
			_jsii_.MemberProperty{JsiiProperty: "strategy", GoGetter: "Strategy"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnConnectorPropsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnConnectorPropsMixin.AwsManagedProperty",
		reflect.TypeOf((*CfnConnectorPropsMixin_AwsManagedProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnConnectorPropsMixin.AzureConnectorConfigurationProperty",
		reflect.TypeOf((*CfnConnectorPropsMixin_AzureConnectorConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnConnectorPropsMixin.AzureEventHubConfigurationProperty",
		reflect.TypeOf((*CfnConnectorPropsMixin_AzureEventHubConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnConnectorPropsMixin.AzureFlowLogStorageAccountScopeProperty",
		reflect.TypeOf((*CfnConnectorPropsMixin_AzureFlowLogStorageAccountScopeProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnConnectorPropsMixin.AzureFlowLogsInfrastructureProperty",
		reflect.TypeOf((*CfnConnectorPropsMixin_AzureFlowLogsInfrastructureProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnConnectorPropsMixin.AzureInfrastructureProperty",
		reflect.TypeOf((*CfnConnectorPropsMixin_AzureInfrastructureProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnConnectorPropsMixin.AzureResourceIdScopeProperty",
		reflect.TypeOf((*CfnConnectorPropsMixin_AzureResourceIdScopeProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnConnectorPropsMixin.AzureScopeItemProperty",
		reflect.TypeOf((*CfnConnectorPropsMixin_AzureScopeItemProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnConnectorPropsMixin.AzureScopeProperty",
		reflect.TypeOf((*CfnConnectorPropsMixin_AzureScopeProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnConnectorPropsMixin.AzureSubscriptionScopeProperty",
		reflect.TypeOf((*CfnConnectorPropsMixin_AzureSubscriptionScopeProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnConnectorPropsMixin.ConnectorConfigurationProperty",
		reflect.TypeOf((*CfnConnectorPropsMixin_ConnectorConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnConnectorPropsMixin.CustomerManagedProperty",
		reflect.TypeOf((*CfnConnectorPropsMixin_CustomerManagedProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnConnectorPropsMixin.TagFilterProperty",
		reflect.TypeOf((*CfnConnectorPropsMixin_TagFilterProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnConnectorPropsMixin.TelemetryManifestInfrastructureProperty",
		reflect.TypeOf((*CfnConnectorPropsMixin_TelemetryManifestInfrastructureProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnConnectorPropsMixin.TelemetryManifestProperty",
		reflect.TypeOf((*CfnConnectorPropsMixin_TelemetryManifestProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnConnectorPropsMixin.TelemetryManifestSourceProperty",
		reflect.TypeOf((*CfnConnectorPropsMixin_TelemetryManifestSourceProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnDatasetIntegrationMixinProps",
		reflect.TypeOf((*CfnDatasetIntegrationMixinProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnDatasetIntegrationPropsMixin",
		reflect.TypeOf((*CfnDatasetIntegrationPropsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "props", GoGetter: "Props"},
			_jsii_.MemberProperty{JsiiProperty: "strategy", GoGetter: "Strategy"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnDatasetIntegrationPropsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnOrganizationCentralizationRuleMixinProps",
		reflect.TypeOf((*CfnOrganizationCentralizationRuleMixinProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnOrganizationCentralizationRulePropsMixin",
		reflect.TypeOf((*CfnOrganizationCentralizationRulePropsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "props", GoGetter: "Props"},
			_jsii_.MemberProperty{JsiiProperty: "strategy", GoGetter: "Strategy"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnOrganizationCentralizationRulePropsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnOrganizationCentralizationRulePropsMixin.CentralizationRuleDestinationProperty",
		reflect.TypeOf((*CfnOrganizationCentralizationRulePropsMixin_CentralizationRuleDestinationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnOrganizationCentralizationRulePropsMixin.CentralizationRuleProperty",
		reflect.TypeOf((*CfnOrganizationCentralizationRulePropsMixin_CentralizationRuleProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnOrganizationCentralizationRulePropsMixin.CentralizationRuleSourceProperty",
		reflect.TypeOf((*CfnOrganizationCentralizationRulePropsMixin_CentralizationRuleSourceProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnOrganizationCentralizationRulePropsMixin.DestinationLogsConfigurationProperty",
		reflect.TypeOf((*CfnOrganizationCentralizationRulePropsMixin_DestinationLogsConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnOrganizationCentralizationRulePropsMixin.DestinationMetricsConfigurationProperty",
		reflect.TypeOf((*CfnOrganizationCentralizationRulePropsMixin_DestinationMetricsConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnOrganizationCentralizationRulePropsMixin.DestinationProfilesConfigurationProperty",
		reflect.TypeOf((*CfnOrganizationCentralizationRulePropsMixin_DestinationProfilesConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnOrganizationCentralizationRulePropsMixin.LogGroupNameConfigurationProperty",
		reflect.TypeOf((*CfnOrganizationCentralizationRulePropsMixin_LogGroupNameConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnOrganizationCentralizationRulePropsMixin.LogsBackupConfigurationProperty",
		reflect.TypeOf((*CfnOrganizationCentralizationRulePropsMixin_LogsBackupConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnOrganizationCentralizationRulePropsMixin.LogsEncryptionConfigurationProperty",
		reflect.TypeOf((*CfnOrganizationCentralizationRulePropsMixin_LogsEncryptionConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnOrganizationCentralizationRulePropsMixin.MetricsBackupConfigurationProperty",
		reflect.TypeOf((*CfnOrganizationCentralizationRulePropsMixin_MetricsBackupConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnOrganizationCentralizationRulePropsMixin.ProfilesBackupConfigurationProperty",
		reflect.TypeOf((*CfnOrganizationCentralizationRulePropsMixin_ProfilesBackupConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnOrganizationCentralizationRulePropsMixin.SourceLogsConfigurationProperty",
		reflect.TypeOf((*CfnOrganizationCentralizationRulePropsMixin_SourceLogsConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnOrganizationCentralizationRulePropsMixin.SourceMetricsConfigurationProperty",
		reflect.TypeOf((*CfnOrganizationCentralizationRulePropsMixin_SourceMetricsConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnOrganizationCentralizationRulePropsMixin.SourceProfilesConfigurationProperty",
		reflect.TypeOf((*CfnOrganizationCentralizationRulePropsMixin_SourceProfilesConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnOrganizationCentralizationRulePropsMixin.TagPropagationConfigurationProperty",
		reflect.TypeOf((*CfnOrganizationCentralizationRulePropsMixin_TagPropagationConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnOrganizationTelemetryRuleMixinProps",
		reflect.TypeOf((*CfnOrganizationTelemetryRuleMixinProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnOrganizationTelemetryRulePropsMixin",
		reflect.TypeOf((*CfnOrganizationTelemetryRulePropsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "props", GoGetter: "Props"},
			_jsii_.MemberProperty{JsiiProperty: "strategy", GoGetter: "Strategy"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnOrganizationTelemetryRulePropsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnOrganizationTelemetryRulePropsMixin.ActionConditionProperty",
		reflect.TypeOf((*CfnOrganizationTelemetryRulePropsMixin_ActionConditionProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnOrganizationTelemetryRulePropsMixin.AdvancedEventSelectorProperty",
		reflect.TypeOf((*CfnOrganizationTelemetryRulePropsMixin_AdvancedEventSelectorProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnOrganizationTelemetryRulePropsMixin.AdvancedFieldSelectorProperty",
		reflect.TypeOf((*CfnOrganizationTelemetryRulePropsMixin_AdvancedFieldSelectorProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnOrganizationTelemetryRulePropsMixin.CloudtrailParametersProperty",
		reflect.TypeOf((*CfnOrganizationTelemetryRulePropsMixin_CloudtrailParametersProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnOrganizationTelemetryRulePropsMixin.ConditionProperty",
		reflect.TypeOf((*CfnOrganizationTelemetryRulePropsMixin_ConditionProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnOrganizationTelemetryRulePropsMixin.ELBLoadBalancerLoggingParametersProperty",
		reflect.TypeOf((*CfnOrganizationTelemetryRulePropsMixin_ELBLoadBalancerLoggingParametersProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnOrganizationTelemetryRulePropsMixin.FieldToMatchProperty",
		reflect.TypeOf((*CfnOrganizationTelemetryRulePropsMixin_FieldToMatchProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnOrganizationTelemetryRulePropsMixin.FilterProperty",
		reflect.TypeOf((*CfnOrganizationTelemetryRulePropsMixin_FilterProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnOrganizationTelemetryRulePropsMixin.LabelNameConditionProperty",
		reflect.TypeOf((*CfnOrganizationTelemetryRulePropsMixin_LabelNameConditionProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnOrganizationTelemetryRulePropsMixin.LogDeliveryParametersProperty",
		reflect.TypeOf((*CfnOrganizationTelemetryRulePropsMixin_LogDeliveryParametersProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnOrganizationTelemetryRulePropsMixin.LoggingFilterProperty",
		reflect.TypeOf((*CfnOrganizationTelemetryRulePropsMixin_LoggingFilterProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnOrganizationTelemetryRulePropsMixin.MskMonitoringParametersProperty",
		reflect.TypeOf((*CfnOrganizationTelemetryRulePropsMixin_MskMonitoringParametersProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnOrganizationTelemetryRulePropsMixin.RegionStatusProperty",
		reflect.TypeOf((*CfnOrganizationTelemetryRulePropsMixin_RegionStatusProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnOrganizationTelemetryRulePropsMixin.SingleHeaderProperty",
		reflect.TypeOf((*CfnOrganizationTelemetryRulePropsMixin_SingleHeaderProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnOrganizationTelemetryRulePropsMixin.TelemetryDestinationConfigurationProperty",
		reflect.TypeOf((*CfnOrganizationTelemetryRulePropsMixin_TelemetryDestinationConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnOrganizationTelemetryRulePropsMixin.TelemetryRuleProperty",
		reflect.TypeOf((*CfnOrganizationTelemetryRulePropsMixin_TelemetryRuleProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnOrganizationTelemetryRulePropsMixin.VPCFlowLogParametersProperty",
		reflect.TypeOf((*CfnOrganizationTelemetryRulePropsMixin_VPCFlowLogParametersProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnOrganizationTelemetryRulePropsMixin.WAFLoggingParametersProperty",
		reflect.TypeOf((*CfnOrganizationTelemetryRulePropsMixin_WAFLoggingParametersProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnS3TableIntegrationMixinProps",
		reflect.TypeOf((*CfnS3TableIntegrationMixinProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnS3TableIntegrationPropsMixin",
		reflect.TypeOf((*CfnS3TableIntegrationPropsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "props", GoGetter: "Props"},
			_jsii_.MemberProperty{JsiiProperty: "strategy", GoGetter: "Strategy"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnS3TableIntegrationPropsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnS3TableIntegrationPropsMixin.EncryptionConfigProperty",
		reflect.TypeOf((*CfnS3TableIntegrationPropsMixin_EncryptionConfigProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnS3TableIntegrationPropsMixin.LogSourceProperty",
		reflect.TypeOf((*CfnS3TableIntegrationPropsMixin_LogSourceProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnTelemetryEnrichmentMixinProps",
		reflect.TypeOf((*CfnTelemetryEnrichmentMixinProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnTelemetryEnrichmentPropsMixin",
		reflect.TypeOf((*CfnTelemetryEnrichmentPropsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "props", GoGetter: "Props"},
			_jsii_.MemberProperty{JsiiProperty: "strategy", GoGetter: "Strategy"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnTelemetryEnrichmentPropsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnTelemetryPipelinesMixinProps",
		reflect.TypeOf((*CfnTelemetryPipelinesMixinProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnTelemetryPipelinesPropsMixin",
		reflect.TypeOf((*CfnTelemetryPipelinesPropsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "props", GoGetter: "Props"},
			_jsii_.MemberProperty{JsiiProperty: "strategy", GoGetter: "Strategy"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnTelemetryPipelinesPropsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnTelemetryPipelinesPropsMixin.TelemetryPipelineConfigurationProperty",
		reflect.TypeOf((*CfnTelemetryPipelinesPropsMixin_TelemetryPipelineConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnTelemetryPipelinesPropsMixin.TelemetryPipelineProperty",
		reflect.TypeOf((*CfnTelemetryPipelinesPropsMixin_TelemetryPipelineProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnTelemetryPipelinesPropsMixin.TelemetryPipelineStatusReasonProperty",
		reflect.TypeOf((*CfnTelemetryPipelinesPropsMixin_TelemetryPipelineStatusReasonProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnTelemetryRuleMixinProps",
		reflect.TypeOf((*CfnTelemetryRuleMixinProps)(nil)).Elem(),
	)
	_jsii_.RegisterClass(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnTelemetryRulePropsMixin",
		reflect.TypeOf((*CfnTelemetryRulePropsMixin)(nil)).Elem(),
		[]_jsii_.Member{
			_jsii_.MemberMethod{JsiiMethod: "applyTo", GoMethod: "ApplyTo"},
			_jsii_.MemberProperty{JsiiProperty: "props", GoGetter: "Props"},
			_jsii_.MemberProperty{JsiiProperty: "strategy", GoGetter: "Strategy"},
			_jsii_.MemberMethod{JsiiMethod: "supports", GoMethod: "Supports"},
		},
		func() interface{} {
			j := jsiiProxy_CfnTelemetryRulePropsMixin{}
			_jsii_.InitJsiiProxy(&j.Type__awscdkMixin)
			_jsii_.InitJsiiProxy(&j.Type__constructsIMixin)
			return &j
		},
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnTelemetryRulePropsMixin.ActionConditionProperty",
		reflect.TypeOf((*CfnTelemetryRulePropsMixin_ActionConditionProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnTelemetryRulePropsMixin.AdvancedEventSelectorProperty",
		reflect.TypeOf((*CfnTelemetryRulePropsMixin_AdvancedEventSelectorProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnTelemetryRulePropsMixin.AdvancedFieldSelectorProperty",
		reflect.TypeOf((*CfnTelemetryRulePropsMixin_AdvancedFieldSelectorProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnTelemetryRulePropsMixin.CloudtrailParametersProperty",
		reflect.TypeOf((*CfnTelemetryRulePropsMixin_CloudtrailParametersProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnTelemetryRulePropsMixin.ConditionProperty",
		reflect.TypeOf((*CfnTelemetryRulePropsMixin_ConditionProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnTelemetryRulePropsMixin.ELBLoadBalancerLoggingParametersProperty",
		reflect.TypeOf((*CfnTelemetryRulePropsMixin_ELBLoadBalancerLoggingParametersProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnTelemetryRulePropsMixin.FieldToMatchProperty",
		reflect.TypeOf((*CfnTelemetryRulePropsMixin_FieldToMatchProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnTelemetryRulePropsMixin.FilterProperty",
		reflect.TypeOf((*CfnTelemetryRulePropsMixin_FilterProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnTelemetryRulePropsMixin.LabelNameConditionProperty",
		reflect.TypeOf((*CfnTelemetryRulePropsMixin_LabelNameConditionProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnTelemetryRulePropsMixin.LogDeliveryParametersProperty",
		reflect.TypeOf((*CfnTelemetryRulePropsMixin_LogDeliveryParametersProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnTelemetryRulePropsMixin.LoggingFilterProperty",
		reflect.TypeOf((*CfnTelemetryRulePropsMixin_LoggingFilterProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnTelemetryRulePropsMixin.MskMonitoringParametersProperty",
		reflect.TypeOf((*CfnTelemetryRulePropsMixin_MskMonitoringParametersProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnTelemetryRulePropsMixin.RegionStatusProperty",
		reflect.TypeOf((*CfnTelemetryRulePropsMixin_RegionStatusProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnTelemetryRulePropsMixin.SingleHeaderProperty",
		reflect.TypeOf((*CfnTelemetryRulePropsMixin_SingleHeaderProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnTelemetryRulePropsMixin.TelemetryDestinationConfigurationProperty",
		reflect.TypeOf((*CfnTelemetryRulePropsMixin_TelemetryDestinationConfigurationProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnTelemetryRulePropsMixin.TelemetryRuleProperty",
		reflect.TypeOf((*CfnTelemetryRulePropsMixin_TelemetryRuleProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnTelemetryRulePropsMixin.VPCFlowLogParametersProperty",
		reflect.TypeOf((*CfnTelemetryRulePropsMixin_VPCFlowLogParametersProperty)(nil)).Elem(),
	)
	_jsii_.RegisterStruct(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnTelemetryRulePropsMixin.WAFLoggingParametersProperty",
		reflect.TypeOf((*CfnTelemetryRulePropsMixin_WAFLoggingParametersProperty)(nil)).Elem(),
	)
}
