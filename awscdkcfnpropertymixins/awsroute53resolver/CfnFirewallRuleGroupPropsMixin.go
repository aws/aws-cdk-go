package awsroute53resolver

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsroute53resolver/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// High-level information for a firewall rule group.
//
// A firewall rule group is a collection of rules that DNS Firewall uses to filter DNS network traffic for a VPC. To retrieve the rules for the rule group, call [ListFirewallRules](https://docs.aws.amazon.com/Route53/latest/APIReference/API_route53resolver_ListFirewallRules.html) .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnFirewallRuleGroupPropsMixin := awscdkcfnpropertymixins.Aws_route53resolver.NewCfnFirewallRuleGroupPropsMixin(&CfnFirewallRuleGroupMixinProps{
//   	FirewallRules: &[]interface{}{
//   		&FirewallRuleProperty{
//   			Action: jsii.String("action"),
//   			BlockOverrideDnsType: jsii.String("blockOverrideDnsType"),
//   			BlockOverrideDomain: jsii.String("blockOverrideDomain"),
//   			BlockOverrideTtl: jsii.Number(123),
//   			BlockResponse: jsii.String("blockResponse"),
//   			ConfidenceThreshold: jsii.String("confidenceThreshold"),
//   			DnsThreatProtection: jsii.String("dnsThreatProtection"),
//   			FirewallDomainListId: jsii.String("firewallDomainListId"),
//   			FirewallDomainRedirectionAction: jsii.String("firewallDomainRedirectionAction"),
//   			FirewallRuleType: &FirewallRuleTypeProperty{
//   				AutoAllowlist: &AutoAllowlistConfigProperty{
//   					AutoAllowlistFirewallDomainListId: jsii.String("autoAllowlistFirewallDomainListId"),
//   					ImportFromFirewallDomainListId: jsii.String("importFromFirewallDomainListId"),
//   					InitialDataTimeframeHours: jsii.Number(123),
//   				},
//   				FirewallAdvancedContentCategory: &FirewallAdvancedContentCategoryConfigProperty{
//   					Category: jsii.String("category"),
//   				},
//   				FirewallAdvancedThreatCategory: &FirewallAdvancedThreatCategoryConfigProperty{
//   					Category: jsii.String("category"),
//   				},
//   				PartnerThreatProtection: &PartnerThreatProtectionConfigProperty{
//   					Partner: jsii.String("partner"),
//   				},
//   			},
//   			FirewallThreatProtectionId: jsii.String("firewallThreatProtectionId"),
//   			Priority: jsii.Number(123),
//   			Qtype: jsii.String("qtype"),
//   			Status: jsii.String("status"),
//   		},
//   	},
//   	Name: jsii.String("name"),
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-route53resolver-firewallrulegroup.html
//
type CfnFirewallRuleGroupPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnFirewallRuleGroupMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnFirewallRuleGroupPropsMixin
type jsiiProxy_CfnFirewallRuleGroupPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnFirewallRuleGroupPropsMixin) Props() *CfnFirewallRuleGroupMixinProps {
	var returns *CfnFirewallRuleGroupMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnFirewallRuleGroupPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::Route53Resolver::FirewallRuleGroup`.
func NewCfnFirewallRuleGroupPropsMixin(props *CfnFirewallRuleGroupMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnFirewallRuleGroupPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnFirewallRuleGroupPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnFirewallRuleGroupPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_route53resolver.CfnFirewallRuleGroupPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::Route53Resolver::FirewallRuleGroup`.
func NewCfnFirewallRuleGroupPropsMixin_Override(c CfnFirewallRuleGroupPropsMixin, props *CfnFirewallRuleGroupMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_route53resolver.CfnFirewallRuleGroupPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnFirewallRuleGroupPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnFirewallRuleGroupPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_route53resolver.CfnFirewallRuleGroupPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnFirewallRuleGroupPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_route53resolver.CfnFirewallRuleGroupPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnFirewallRuleGroupPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnFirewallRuleGroupPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

