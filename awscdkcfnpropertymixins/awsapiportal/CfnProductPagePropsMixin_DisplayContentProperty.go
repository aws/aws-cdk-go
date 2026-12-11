package awsapiportal


// The displayed content of the product page.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   displayContentProperty := &DisplayContentProperty{
//   	Body: jsii.String("body"),
//   	Title: jsii.String("title"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-productpage-displaycontent.html
//
type CfnProductPagePropsMixin_DisplayContentProperty struct {
	// Markdown-formatted body of the product page.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-productpage-displaycontent.html#cfn-apiportal-productpage-displaycontent-body
	//
	Body *string `field:"optional" json:"body" yaml:"body"`
	// The title of the product page.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-productpage-displaycontent.html#cfn-apiportal-productpage-displaycontent-title
	//
	Title *string `field:"optional" json:"title" yaml:"title"`
}

