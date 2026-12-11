package awsroute53resolver


// Firewall rule type union.
//
// Exactly one member must be set. Mutually exclusive with FirewallDomainListId and DnsThreatProtection/ConfidenceThreshold.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   firewallRuleTypeProperty := &FirewallRuleTypeProperty{
//   	AutoAllowlist: &AutoAllowlistConfigProperty{
//   		InitialDataTimeframeHours: jsii.Number(123),
//
//   		// the properties below are optional
//   		AutoAllowlistFirewallDomainListId: jsii.String("autoAllowlistFirewallDomainListId"),
//   		ImportFromFirewallDomainListId: jsii.String("importFromFirewallDomainListId"),
//   	},
//   	FirewallAdvancedContentCategory: &FirewallAdvancedContentCategoryConfigProperty{
//   		Category: jsii.String("category"),
//   	},
//   	FirewallAdvancedThreatCategory: &FirewallAdvancedThreatCategoryConfigProperty{
//   		Category: jsii.String("category"),
//   	},
//   	PartnerThreatProtection: &PartnerThreatProtectionConfigProperty{
//   		Partner: jsii.String("partner"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53resolver-firewallrulegroup-firewallruletype.html
//
type CfnFirewallRuleGroup_FirewallRuleTypeProperty struct {
	// Configuration for an AutoAllowlist rule, which observes the domains resolved in the DNS traffic of the VPCs associated with the rule group.
	//
	// To review the observed domains, call ListFirewallRuleDomains. The rule allows only the domains on its managed domain list: the domains copied from ImportFromFirewallDomainListId when the rule is created and the domains that you add with UpdateFirewallDomains, such as suggestions that you approve. The rule is ALLOW-only, takes no Qtype or block settings, and uses INSPECT_REDIRECTION_DOMAIN. If CloudFormation replaces the rule group, for example when you change Name, or you remove this rule, DNS Firewall deletes the rule's domain list and the domains you added to it, and a new rule starts without the old rule's suggestions or denied domains; set UpdateReplacePolicy to Retain to keep the old rule group and its list. An AutoAllowlist rule that this stack did not create, for example one in an imported rule group, is left in place with its domain list when you remove it from the template; delete it with DeleteFirewallRule. If an update that removes the rule later rolls back, CloudFormation can recreate the rule but cannot restore the removed managed list or its domains.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53resolver-firewallrulegroup-firewallruletype.html#cfn-route53resolver-firewallrulegroup-firewallruletype-autoallowlist
	//
	AutoAllowlist interface{} `field:"optional" json:"autoAllowlist" yaml:"autoAllowlist"`
	// Configuration for an advanced content category rule type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53resolver-firewallrulegroup-firewallruletype.html#cfn-route53resolver-firewallrulegroup-firewallruletype-firewalladvancedcontentcategory
	//
	FirewallAdvancedContentCategory interface{} `field:"optional" json:"firewallAdvancedContentCategory" yaml:"firewallAdvancedContentCategory"`
	// Configuration for an advanced threat category rule type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53resolver-firewallrulegroup-firewallruletype.html#cfn-route53resolver-firewallrulegroup-firewallruletype-firewalladvancedthreatcategory
	//
	FirewallAdvancedThreatCategory interface{} `field:"optional" json:"firewallAdvancedThreatCategory" yaml:"firewallAdvancedThreatCategory"`
	// Configuration for a partner threat protection rule type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-route53resolver-firewallrulegroup-firewallruletype.html#cfn-route53resolver-firewallrulegroup-firewallruletype-partnerthreatprotection
	//
	PartnerThreatProtection interface{} `field:"optional" json:"partnerThreatProtection" yaml:"partnerThreatProtection"`
}

