package awscomputeoptimizer


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   organizationConfigurationProperty := &OrganizationConfigurationProperty{
//   	AccountIds: &[]*string{
//   		jsii.String("accountIds"),
//   	},
//   	ExcludedAccountIds: &[]*string{
//   		jsii.String("excludedAccountIds"),
//   	},
//   	ExcludedOrganizationalUnitIds: &[]*string{
//   		jsii.String("excludedOrganizationalUnitIds"),
//   	},
//   	OrganizationalUnitIds: &[]*string{
//   		jsii.String("organizationalUnitIds"),
//   	},
//   	RuleApplyOrder: jsii.String("ruleApplyOrder"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-computeoptimizer-automationrule-organizationconfiguration.html
//
type CfnAutomationRulePropsMixin_OrganizationConfigurationProperty struct {
	// List of account IDs where the organization rule applies.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-computeoptimizer-automationrule-organizationconfiguration.html#cfn-computeoptimizer-automationrule-organizationconfiguration-accountids
	//
	AccountIds *[]*string `field:"optional" json:"accountIds" yaml:"accountIds"`
	// List of account IDs to exclude from the organization rule.
	//
	// Excluded accounts take precedence over included organizational units and accounts.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-computeoptimizer-automationrule-organizationconfiguration.html#cfn-computeoptimizer-automationrule-organizationconfiguration-excludedaccountids
	//
	ExcludedAccountIds *[]*string `field:"optional" json:"excludedAccountIds" yaml:"excludedAccountIds"`
	// List of organizational unit or organization root IDs to exclude from the organization rule.
	//
	// Exclusions include accounts in descendant organizational units and take precedence over included organizational units and accounts.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-computeoptimizer-automationrule-organizationconfiguration.html#cfn-computeoptimizer-automationrule-organizationconfiguration-excludedorganizationalunitids
	//
	ExcludedOrganizationalUnitIds *[]*string `field:"optional" json:"excludedOrganizationalUnitIds" yaml:"excludedOrganizationalUnitIds"`
	// List of organizational unit or organization root IDs where the organization rule applies.
	//
	// The rule also applies to accounts in descendant organizational units.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-computeoptimizer-automationrule-organizationconfiguration.html#cfn-computeoptimizer-automationrule-organizationconfiguration-organizationalunitids
	//
	OrganizationalUnitIds *[]*string `field:"optional" json:"organizationalUnitIds" yaml:"organizationalUnitIds"`
	// When the rule should be applied relative to account rules.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-computeoptimizer-automationrule-organizationconfiguration.html#cfn-computeoptimizer-automationrule-organizationconfiguration-ruleapplyorder
	//
	RuleApplyOrder *string `field:"optional" json:"ruleApplyOrder" yaml:"ruleApplyOrder"`
}

