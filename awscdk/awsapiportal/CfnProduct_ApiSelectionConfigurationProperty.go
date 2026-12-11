package awsapiportal


// Configuration controlling how APIs are selected for the product.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   apiSelectionConfigurationProperty := &ApiSelectionConfigurationProperty{
//   	ApiSelectionMode: jsii.String("apiSelectionMode"),
//
//   	// the properties below are optional
//   	RuleFilters: &[]interface{}{
//   		&RuleFilterProperty{
//   			Key: jsii.String("key"),
//   			Values: &[]*string{
//   				jsii.String("values"),
//   			},
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-product-apiselectionconfiguration.html
//
type CfnProduct_ApiSelectionConfigurationProperty struct {
	// The mode used to select APIs for the product.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-product-apiselectionconfiguration.html#cfn-apiportal-product-apiselectionconfiguration-apiselectionmode
	//
	ApiSelectionMode *string `field:"required" json:"apiSelectionMode" yaml:"apiSelectionMode"`
	// The filters that select the product's Managed APIs.
	//
	// Required for RULE_BASED, rejected for CUSTOM. Filters are combined with AND, the values within one filter with OR, and evaluated only over the account's Managed APIs. Replaced as a whole on update, not merged.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-product-apiselectionconfiguration.html#cfn-apiportal-product-apiselectionconfiguration-rulefilters
	//
	RuleFilters interface{} `field:"optional" json:"ruleFilters" yaml:"ruleFilters"`
}

