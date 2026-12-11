package awsnetworkfirewall

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsnetworkfirewall/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Use the firewall policy to define the stateless and stateful network traffic filtering behavior for your firewall.
//
// You can use one firewall policy for multiple firewalls.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnFirewallPolicyPropsMixin := awscdkcfnpropertymixins.Aws_networkfirewall.NewCfnFirewallPolicyPropsMixin(&CfnFirewallPolicyMixinProps{
//   	Description: jsii.String("description"),
//   	FirewallPolicy: &FirewallPolicyProperty{
//   		EnableTlsSessionHolding: jsii.Boolean(false),
//   		PolicyVariables: &PolicyVariablesProperty{
//   			RuleVariables: map[string]interface{}{
//   				"ruleVariablesKey": map[string][]*string{
//   					"definition": []*string{
//   						jsii.String("definition"),
//   					},
//   				},
//   			},
//   		},
//   		Route53ResolvedIpValidation: &Route53ResolvedIPValidationProperty{
//   			Action: jsii.String("action"),
//   			BypassDestinationValidationIpRanges: &[]interface{}{
//   				&AddressProperty{
//   					AddressDefinition: jsii.String("addressDefinition"),
//   				},
//   			},
//   			DnsExpiryExceptionPolicy: jsii.String("dnsExpiryExceptionPolicy"),
//   			DnsFirewallRuleGroupId: jsii.String("dnsFirewallRuleGroupId"),
//   			SourceIpRanges: &[]interface{}{
//   				&AddressProperty{
//   					AddressDefinition: jsii.String("addressDefinition"),
//   				},
//   			},
//   		},
//   		StatefulDefaultActions: &[]*string{
//   			jsii.String("statefulDefaultActions"),
//   		},
//   		StatefulEngineOptions: &StatefulEngineOptionsProperty{
//   			FlowTimeouts: &FlowTimeoutsProperty{
//   				TcpIdleTimeoutSeconds: jsii.Number(123),
//   			},
//   			RuleOrder: jsii.String("ruleOrder"),
//   			StreamExceptionPolicy: jsii.String("streamExceptionPolicy"),
//   		},
//   		StatefulRuleGroupReferences: &[]interface{}{
//   			&StatefulRuleGroupReferenceProperty{
//   				DeepThreatInspection: jsii.Boolean(false),
//   				Override: &StatefulRuleGroupOverrideProperty{
//   					Action: jsii.String("action"),
//   				},
//   				Priority: jsii.Number(123),
//   				ResourceArn: jsii.String("resourceArn"),
//   			},
//   		},
//   		StatelessCustomActions: &[]interface{}{
//   			&CustomActionProperty{
//   				ActionDefinition: &ActionDefinitionProperty{
//   					PublishMetricAction: &PublishMetricActionProperty{
//   						Dimensions: &[]interface{}{
//   							&DimensionProperty{
//   								Value: jsii.String("value"),
//   							},
//   						},
//   					},
//   				},
//   				ActionName: jsii.String("actionName"),
//   			},
//   		},
//   		StatelessDefaultActions: &[]*string{
//   			jsii.String("statelessDefaultActions"),
//   		},
//   		StatelessFragmentDefaultActions: &[]*string{
//   			jsii.String("statelessFragmentDefaultActions"),
//   		},
//   		StatelessRuleGroupReferences: &[]interface{}{
//   			&StatelessRuleGroupReferenceProperty{
//   				Priority: jsii.Number(123),
//   				ResourceArn: jsii.String("resourceArn"),
//   			},
//   		},
//   		TlsInspectionConfigurationArn: jsii.String("tlsInspectionConfigurationArn"),
//   	},
//   	FirewallPolicyName: jsii.String("firewallPolicyName"),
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-networkfirewall-firewallpolicy.html
//
type CfnFirewallPolicyPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnFirewallPolicyMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnFirewallPolicyPropsMixin
type jsiiProxy_CfnFirewallPolicyPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnFirewallPolicyPropsMixin) Props() *CfnFirewallPolicyMixinProps {
	var returns *CfnFirewallPolicyMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnFirewallPolicyPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::NetworkFirewall::FirewallPolicy`.
func NewCfnFirewallPolicyPropsMixin(props *CfnFirewallPolicyMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnFirewallPolicyPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnFirewallPolicyPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnFirewallPolicyPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_networkfirewall.CfnFirewallPolicyPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::NetworkFirewall::FirewallPolicy`.
func NewCfnFirewallPolicyPropsMixin_Override(c CfnFirewallPolicyPropsMixin, props *CfnFirewallPolicyMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_networkfirewall.CfnFirewallPolicyPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnFirewallPolicyPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnFirewallPolicyPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_networkfirewall.CfnFirewallPolicyPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnFirewallPolicyPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_networkfirewall.CfnFirewallPolicyPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnFirewallPolicyPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnFirewallPolicyPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

