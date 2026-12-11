package awsapiportal

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnProductPagePropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   cfnProductPageMixinProps := &CfnProductPageMixinProps{
//   	DisplayContent: &DisplayContentProperty{
//   		Body: jsii.String("body"),
//   		Title: jsii.String("title"),
//   	},
//   	ProductId: jsii.String("productId"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-productpage.html
//
type CfnProductPageMixinProps struct {
	// The displayed content of the product page.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-productpage.html#cfn-apiportal-productpage-displaycontent
	//
	DisplayContent interface{} `field:"optional" json:"displayContent" yaml:"displayContent"`
	// The identifier of the parent Product.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-productpage.html#cfn-apiportal-productpage-productid
	//
	ProductId *string `field:"optional" json:"productId" yaml:"productId"`
	// The tags associated with the product page.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-productpage.html#cfn-apiportal-productpage-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

