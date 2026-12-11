package awsnetworkfirewall


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   contextSetProperty := &ContextSetProperty{
//   	Definition: &[]*string{
//   		jsii.String("definition"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-networkfirewall-rulegroup-contextset.html
//
type CfnRuleGroupPropsMixin_ContextSetProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-networkfirewall-rulegroup-contextset.html#cfn-networkfirewall-rulegroup-contextset-definition
	//
	Definition *[]*string `field:"optional" json:"definition" yaml:"definition"`
}

