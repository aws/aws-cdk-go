package awsnetworkfirewall


// Settings that are available for use in the rules in the rule group where this is defined.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   ruleVariablesProperty := &RuleVariablesProperty{
//   	ContextSets: map[string]interface{}{
//   		"contextSetsKey": &ContextSetProperty{
//   			Definition: &[]*string{
//   				jsii.String("definition"),
//   			},
//   		},
//   	},
//   	IpSets: map[string]interface{}{
//   		"ipSetsKey": map[string][]*string{
//   			"definition": []*string{
//   				jsii.String("definition"),
//   			},
//   		},
//   	},
//   	PortSets: map[string]interface{}{
//   		"portSetsKey": &PortSetProperty{
//   			Definition: &[]*string{
//   				jsii.String("definition"),
//   			},
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-networkfirewall-rulegroup-rulevariables.html
//
type CfnRuleGroupPropsMixin_RuleVariablesProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-networkfirewall-rulegroup-rulevariables.html#cfn-networkfirewall-rulegroup-rulevariables-contextsets
	//
	ContextSets interface{} `field:"optional" json:"contextSets" yaml:"contextSets"`
	// A list of IP addresses and address ranges, in CIDR notation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-networkfirewall-rulegroup-rulevariables.html#cfn-networkfirewall-rulegroup-rulevariables-ipsets
	//
	IpSets interface{} `field:"optional" json:"ipSets" yaml:"ipSets"`
	// A list of port ranges.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-networkfirewall-rulegroup-rulevariables.html#cfn-networkfirewall-rulegroup-rulevariables-portsets
	//
	PortSets interface{} `field:"optional" json:"portSets" yaml:"portSets"`
}

