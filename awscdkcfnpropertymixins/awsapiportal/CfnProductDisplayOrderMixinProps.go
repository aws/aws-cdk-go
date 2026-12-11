package awsapiportal


// Properties for CfnProductDisplayOrderPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   cfnProductDisplayOrderMixinProps := &CfnProductDisplayOrderMixinProps{
//   	Contents: &[]interface{}{
//   		&SectionProperty{
//   			ProductApiPageArns: &[]*string{
//   				jsii.String("productApiPageArns"),
//   			},
//   			SectionName: jsii.String("sectionName"),
//   		},
//   	},
//   	OverviewPageArn: jsii.String("overviewPageArn"),
//   	ProductId: jsii.String("productId"),
//   	ProductPageArns: &[]*string{
//   		jsii.String("productPageArns"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-productdisplayorder.html
//
type CfnProductDisplayOrderMixinProps struct {
	// Sectioned arrangement of ProductApiPage ARNs.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-productdisplayorder.html#cfn-apiportal-productdisplayorder-contents
	//
	Contents interface{} `field:"optional" json:"contents" yaml:"contents"`
	// ARN of the ProductPage rendered as the overview/landing page.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-productdisplayorder.html#cfn-apiportal-productdisplayorder-overviewpagearn
	//
	OverviewPageArn *string `field:"optional" json:"overviewPageArn" yaml:"overviewPageArn"`
	// The identifier of the parent Product.
	//
	// Singleton key for this CFN type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-productdisplayorder.html#cfn-apiportal-productdisplayorder-productid
	//
	ProductId *string `field:"optional" json:"productId" yaml:"productId"`
	// Top-level ProductPage ARNs in display order.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-productdisplayorder.html#cfn-apiportal-productdisplayorder-productpagearns
	//
	ProductPageArns *[]*string `field:"optional" json:"productPageArns" yaml:"productPageArns"`
}

