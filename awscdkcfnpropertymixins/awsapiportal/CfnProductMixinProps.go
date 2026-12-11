package awsapiportal

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnProductPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   cfnProductMixinProps := &CfnProductMixinProps{
//   	ApiSelectionConfiguration: &ApiSelectionConfigurationProperty{
//   		ApiSelectionMode: jsii.String("apiSelectionMode"),
//   		RuleFilters: &[]interface{}{
//   			&RuleFilterProperty{
//   				Key: jsii.String("key"),
//   				Values: &[]*string{
//   					jsii.String("values"),
//   				},
//   			},
//   		},
//   	},
//   	Description: jsii.String("description"),
//   	DisplayName: jsii.String("displayName"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-product.html
//
type CfnProductMixinProps struct {
	// Configuration controlling how APIs are selected for the product.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-product.html#cfn-apiportal-product-apiselectionconfiguration
	//
	ApiSelectionConfiguration interface{} `field:"optional" json:"apiSelectionConfiguration" yaml:"apiSelectionConfiguration"`
	// A description of the product.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-product.html#cfn-apiportal-product-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// The display name of the product.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-product.html#cfn-apiportal-product-displayname
	//
	DisplayName *string `field:"optional" json:"displayName" yaml:"displayName"`
	// The tags associated with the product.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-product.html#cfn-apiportal-product-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

