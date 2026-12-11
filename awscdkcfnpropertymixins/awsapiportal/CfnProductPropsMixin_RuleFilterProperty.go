package awsapiportal


// A filter that selects Managed APIs by one attribute.
//
// Values are compared to the attribute as literals: exact and case-sensitive, no wildcards.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   ruleFilterProperty := &RuleFilterProperty{
//   	Key: jsii.String("key"),
//   	Values: &[]*string{
//   		jsii.String("values"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-product-rulefilter.html
//
type CfnProductPropsMixin_RuleFilterProperty struct {
	// The Managed API attribute to match on.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-product-rulefilter.html#cfn-apiportal-product-rulefilter-key
	//
	Key *string `field:"optional" json:"key" yaml:"key"`
	// The values to match.
	//
	// The filter matches when the attribute equals any of them.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-product-rulefilter.html#cfn-apiportal-product-rulefilter-values
	//
	Values *[]*string `field:"optional" json:"values" yaml:"values"`
}

