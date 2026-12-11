package awsapiportal


// A named grouping of ProductApiPage ARNs inside DisplayOrder.Contents. To represent a labeled placeholder section without endpoints, supply an empty ProductApiPageArns list.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   sectionProperty := &SectionProperty{
//   	ProductApiPageArns: &[]*string{
//   		jsii.String("productApiPageArns"),
//   	},
//   	SectionName: jsii.String("sectionName"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-productdisplayorder-section.html
//
type CfnProductDisplayOrderPropsMixin_SectionProperty struct {
	// Ordered ProductApiPage ARNs shown under this section.
	//
	// Required; use an empty list for a placeholder section.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-productdisplayorder-section.html#cfn-apiportal-productdisplayorder-section-productapipagearns
	//
	ProductApiPageArns *[]*string `field:"optional" json:"productApiPageArns" yaml:"productApiPageArns"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-productdisplayorder-section.html#cfn-apiportal-productdisplayorder-section-sectionname
	//
	SectionName *string `field:"optional" json:"sectionName" yaml:"sectionName"`
}

