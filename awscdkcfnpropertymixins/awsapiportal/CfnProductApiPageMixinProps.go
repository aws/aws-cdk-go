package awsapiportal

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnProductApiPagePropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var none interface{}
//
//   cfnProductApiPageMixinProps := &CfnProductApiPageMixinProps{
//   	DisplayContent: &DisplayContentProperty{
//   		ApiUrl: jsii.String("apiUrl"),
//   		Body: jsii.String("body"),
//   		None: none,
//   		OperationName: jsii.String("operationName"),
//   		Overrides: &DisplayContentOverridesProperty{
//   			ApiUrl: jsii.String("apiUrl"),
//   			Body: jsii.String("body"),
//   			OperationName: jsii.String("operationName"),
//   		},
//   	},
//   	ManagedApiId: jsii.String("managedApiId"),
//   	ProductId: jsii.String("productId"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	TryItState: jsii.String("tryItState"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-productapipage.html
//
type CfnProductApiPageMixinProps struct {
	// Three-mode content: write with either Overrides or None;
	//
	// the service populates ApiUrl, OperationName and Body on Read.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-productapipage.html#cfn-apiportal-productapipage-displaycontent
	//
	DisplayContent interface{} `field:"optional" json:"displayContent" yaml:"displayContent"`
	// Identifier of the Managed API this page documents.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-productapipage.html#cfn-apiportal-productapipage-managedapiid
	//
	ManagedApiId *string `field:"optional" json:"managedApiId" yaml:"managedApiId"`
	// The identifier of the parent Product.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-productapipage.html#cfn-apiportal-productapipage-productid
	//
	ProductId *string `field:"optional" json:"productId" yaml:"productId"`
	// The tags associated with the product API page.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-productapipage.html#cfn-apiportal-productapipage-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// Whether the interactive TryIt UI is enabled for this API.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-productapipage.html#cfn-apiportal-productapipage-tryitstate
	//
	TryItState *string `field:"optional" json:"tryItState" yaml:"tryItState"`
}

