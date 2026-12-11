package awsinspectorv2

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsinspectorv2/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates and manages a multi-cloud connector for Amazon Inspector, enabling vulnerability scanning of Azure or GCP resources.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnConnectorPropsMixin := awscdkcfnpropertymixins.Aws_inspectorv2.NewCfnConnectorPropsMixin(&CfnConnectorMixinProps{
//   	Description: jsii.String("description"),
//   	Name: jsii.String("name"),
//   	Provider: jsii.String("provider"),
//   	ProviderConfiguration: &ProviderConfigurationProperty{
//   		Azure: &AzureProviderConfigurationProperty{
//   			AutoInstallVmScanner: jsii.Boolean(false),
//   			AwsConfigConnectorArn: jsii.String("awsConfigConnectorArn"),
//   			AzureRegions: &[]*string{
//   				jsii.String("azureRegions"),
//   			},
//   			ScopeConfiguration: &AzureScopeConfigurationMapProperty{
//   				ContainerImageScanning: &ScopeConfigurationProperty{
//   					ScopeType: jsii.String("scopeType"),
//   					ScopeValues: &[]*string{
//   						jsii.String("scopeValues"),
//   					},
//   					State: jsii.String("state"),
//   					StateReason: jsii.String("stateReason"),
//   				},
//   				ServerlessScanning: &ScopeConfigurationProperty{
//   					ScopeType: jsii.String("scopeType"),
//   					ScopeValues: &[]*string{
//   						jsii.String("scopeValues"),
//   					},
//   					State: jsii.String("state"),
//   					StateReason: jsii.String("stateReason"),
//   				},
//   				VmScanning: &ScopeConfigurationProperty{
//   					ScopeType: jsii.String("scopeType"),
//   					ScopeValues: &[]*string{
//   						jsii.String("scopeValues"),
//   					},
//   					State: jsii.String("state"),
//   					StateReason: jsii.String("stateReason"),
//   				},
//   			},
//   		},
//   		Gcp: &GcpProviderConfigurationProperty{
//   			AutoInstallVmScanner: jsii.Boolean(false),
//   			AwsConfigConnectorArn: jsii.String("awsConfigConnectorArn"),
//   			GcpRegions: &[]*string{
//   				jsii.String("gcpRegions"),
//   			},
//   			ScopeConfiguration: &GcpScopeConfigurationMapProperty{
//   				ContainerImageScanning: &ScopeConfigurationProperty{
//   					ScopeType: jsii.String("scopeType"),
//   					ScopeValues: &[]*string{
//   						jsii.String("scopeValues"),
//   					},
//   					State: jsii.String("state"),
//   					StateReason: jsii.String("stateReason"),
//   				},
//   				ServerlessScanning: &ScopeConfigurationProperty{
//   					ScopeType: jsii.String("scopeType"),
//   					ScopeValues: &[]*string{
//   						jsii.String("scopeValues"),
//   					},
//   					State: jsii.String("state"),
//   					StateReason: jsii.String("stateReason"),
//   				},
//   				VmScanning: &ScopeConfigurationProperty{
//   					ScopeType: jsii.String("scopeType"),
//   					ScopeValues: &[]*string{
//   						jsii.String("scopeValues"),
//   					},
//   					State: jsii.String("state"),
//   					StateReason: jsii.String("stateReason"),
//   				},
//   			},
//   		},
//   	},
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-inspectorv2-connector.html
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


// Create a mixin to apply properties to `AWS::InspectorV2::Connector`.
func NewCfnConnectorPropsMixin(props *CfnConnectorMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnConnectorPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnConnectorPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnConnectorPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_inspectorv2.CfnConnectorPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::InspectorV2::Connector`.
func NewCfnConnectorPropsMixin_Override(c CfnConnectorPropsMixin, props *CfnConnectorMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_inspectorv2.CfnConnectorPropsMixin",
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
		"@aws-cdk/cfn-property-mixins.aws_inspectorv2.CfnConnectorPropsMixin",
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
		"@aws-cdk/cfn-property-mixins.aws_inspectorv2.CfnConnectorPropsMixin",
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

