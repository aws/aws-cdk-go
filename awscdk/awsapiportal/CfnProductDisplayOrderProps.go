package awsapiportal


// Properties for defining a `CfnProductDisplayOrder`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnProductDisplayOrderProps := &CfnProductDisplayOrderProps{
//   	ProductId: jsii.String("productId"),
//
//   	// the properties below are optional
//   	Contents: &[]interface{}{
//   		&SectionProperty{
//   			ProductApiPageArns: &[]*string{
//   				jsii.String("productApiPageArns"),
//   			},
//   			SectionName: jsii.String("sectionName"),
//   		},
//   	},
//   	OverviewPageArn: jsii.String("overviewPageArn"),
//   	ProductPageArns: &[]*string{
//   		jsii.String("productPageArns"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-productdisplayorder.html
//
type CfnProductDisplayOrderProps struct {
	// The identifier of the parent Product.
	//
	// Singleton key for this CFN type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-productdisplayorder.html#cfn-apiportal-productdisplayorder-productid
	//
	ProductId *string `field:"required" json:"productId" yaml:"productId"`
	// Sectioned arrangement of ProductApiPage ARNs.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-productdisplayorder.html#cfn-apiportal-productdisplayorder-contents
	//
	Contents interface{} `field:"optional" json:"contents" yaml:"contents"`
	// ARN of the ProductPage rendered as the overview/landing page.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-productdisplayorder.html#cfn-apiportal-productdisplayorder-overviewpagearn
	//
	OverviewPageArn *string `field:"optional" json:"overviewPageArn" yaml:"overviewPageArn"`
	// Top-level ProductPage ARNs in display order.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-productdisplayorder.html#cfn-apiportal-productdisplayorder-productpagearns
	//
	ProductPageArns *[]*string `field:"optional" json:"productPageArns" yaml:"productPageArns"`
}

