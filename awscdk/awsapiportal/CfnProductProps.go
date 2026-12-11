package awsapiportal

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnProduct`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnProductProps := &CfnProductProps{
//   	DisplayName: jsii.String("displayName"),
//
//   	// the properties below are optional
//   	ApiSelectionConfiguration: &ApiSelectionConfigurationProperty{
//   		ApiSelectionMode: jsii.String("apiSelectionMode"),
//
//   		// the properties below are optional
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
type CfnProductProps struct {
	// The display name of the product.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-product.html#cfn-apiportal-product-displayname
	//
	DisplayName *string `field:"required" json:"displayName" yaml:"displayName"`
	// Configuration controlling how APIs are selected for the product.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-product.html#cfn-apiportal-product-apiselectionconfiguration
	//
	ApiSelectionConfiguration interface{} `field:"optional" json:"apiSelectionConfiguration" yaml:"apiSelectionConfiguration"`
	// A description of the product.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-product.html#cfn-apiportal-product-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// The tags associated with the product.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-product.html#cfn-apiportal-product-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

