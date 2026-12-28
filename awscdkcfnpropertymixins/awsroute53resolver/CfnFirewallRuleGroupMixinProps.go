package awsroute53resolver

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnFirewallRuleGroupPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_route53resolver as route53resolver } from '@aws-cdk/cfn-property-mixins';
//   const cfnFirewallRuleGroupMixinProps: route53resolver.CfnFirewallRuleGroupMixinProps = {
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
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-route53resolver-firewallrulegroup.html
//
type CfnFirewallRuleGroupMixinProps struct {
	// A list of the rules that you have defined.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-route53resolver-firewallrulegroup.html#cfn-route53resolver-firewallrulegroup-firewallrules
	//
	FirewallRules interface{} `field:"optional" json:"firewallRules" yaml:"firewallRules"`
	// The name of the rule group.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-route53resolver-firewallrulegroup.html#cfn-route53resolver-firewallrulegroup-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// A list of the tag keys and values that you want to associate with the rule group.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-route53resolver-firewallrulegroup.html#cfn-route53resolver-firewallrulegroup-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

