package awsobservabilityadmin

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsobservabilityadmin/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates a CloudWatch Observability Admin connector, which collects telemetry from another cloud provider into CloudWatch.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var all interface{}
//   var mergeStrategy IMergeStrategy
//
//   cfnConnectorPropsMixin := awscdkcfnpropertymixins.Aws_observabilityadmin.NewCfnConnectorPropsMixin(&CfnConnectorMixinProps{
//   	ConnectorConfiguration: &ConnectorConfigurationProperty{
//   		Azure: &AzureConnectorConfigurationProperty{
//   			ClientIdentifier: jsii.String("clientIdentifier"),
//   			TenantIdentifier: jsii.String("tenantIdentifier"),
//   		},
//   	},
//   	Name: jsii.String("name"),
//   	RoleArn: jsii.String("roleArn"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	TelemetryManifest: &TelemetryManifestProperty{
//   		Infrastructure: &TelemetryManifestInfrastructureProperty{
//   			Azure: &AzureInfrastructureProperty{
//   				EventHubs: &[]interface{}{
//   					&AzureEventHubConfigurationProperty{
//   						PartitionCount: jsii.Number(123),
//   						Tier: jsii.String("tier"),
//   					},
//   				},
//   				FlowLogs: &AzureFlowLogsInfrastructureProperty{
//   					AwsManaged: &AwsManagedProperty{
//   						RetentionDays: jsii.Number(123),
//   					},
//   					CustomerManaged: &CustomerManagedProperty{
//   						StorageAccounts: &[]interface{}{
//   							&AzureFlowLogStorageAccountScopeProperty{
//   								Region: jsii.String("region"),
//   								StorageAccountIds: &[]*string{
//   									jsii.String("storageAccountIds"),
//   								},
//   							},
//   						},
//   					},
//   				},
//   				SubscriptionId: jsii.String("subscriptionId"),
//   			},
//   		},
//   		Source: &TelemetryManifestSourceProperty{
//   			Azure: &[]interface{}{
//   				&AzureScopeItemProperty{
//   					Scope: &AzureScopeProperty{
//   						Regions: &[]*string{
//   							jsii.String("regions"),
//   						},
//   						Resources: &[]interface{}{
//   							&AzureResourceIdScopeProperty{
//   								Region: jsii.String("region"),
//   								ResourceIds: &[]*string{
//   									jsii.String("resourceIds"),
//   								},
//   							},
//   						},
//   						ResourceTypes: &[]*string{
//   							jsii.String("resourceTypes"),
//   						},
//   						Subscriptions: &AzureSubscriptionScopeProperty{
//   							All: all,
//   							Ids: &[]*string{
//   								jsii.String("ids"),
//   							},
//   						},
//   						TagFilters: &[]interface{}{
//   							&TagFilterProperty{
//   								Key: jsii.String("key"),
//   								Values: &[]*string{
//   									jsii.String("values"),
//   								},
//   							},
//   						},
//   					},
//   					TelemetryTypes: &[]*string{
//   						jsii.String("telemetryTypes"),
//   					},
//   				},
//   			},
//   		},
//   	},
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-observabilityadmin-connector.html
//
type CfnConnectorPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnConnectorMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnConnectorPropsMixin
type jsiiProxy_CfnConnectorPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnConnectorPropsMixin) Props() *CfnConnectorMixinProps {
	var returns *CfnConnectorMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnConnectorPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::ObservabilityAdmin::Connector`.
func NewCfnConnectorPropsMixin(props *CfnConnectorMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnConnectorPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnConnectorPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnConnectorPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnConnectorPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::ObservabilityAdmin::Connector`.
func NewCfnConnectorPropsMixin_Override(c CfnConnectorPropsMixin, props *CfnConnectorMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnConnectorPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnConnectorPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnConnectorPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnConnectorPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnConnectorPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_observabilityadmin.CfnConnectorPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnConnectorPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnConnectorPropsMixin) Supports(construct constructs.IConstruct) *bool {
	if err := c.validateSupportsParameters(construct); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.Invoke(
		c,
		"supports",
		[]interface{}{construct},
		&returns,
	)

	return returns
}

