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
//   import { aws_route53resolver as route53resolver } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnFirewallRuleGroupPropsMixin = new route53resolver.CfnFirewallRuleGroupPropsMixin({
//     firewallRules: [{
//       action: 'action',
//       blockOverrideDnsType: 'blockOverrideDnsType',
//       blockOverrideDomain: 'blockOverrideDomain',
//       blockOverrideTtl: 123,
//       blockResponse: 'blockResponse',
//       confidenceThreshold: 'confidenceThreshold',
//       dnsThreatProtection: 'dnsThreatProtection',
//       firewallDomainListId: 'firewallDomainListId',
//       firewallDomainRedirectionAction: 'firewallDomainRedirectionAction',
//       firewallRuleType: {
//         autoAllowlist: {
//           autoAllowlistFirewallDomainListId: 'autoAllowlistFirewallDomainListId',
//           importFromFirewallDomainListId: 'importFromFirewallDomainListId',
//           initialDataTimeframeHours: 123,
//         },
//         firewallAdvancedContentCategory: {
//           category: 'category',
//         },
//         firewallAdvancedThreatCategory: {
//           category: 'category',
//         },
//         partnerThreatProtection: {
//           partner: 'partner',
//         },
//       },
//       firewallThreatProtectionId: 'firewallThreatProtectionId',
//       priority: 123,
//       qtype: 'qtype',
//       status: 'status',
//     }],
//     name: 'name',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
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

