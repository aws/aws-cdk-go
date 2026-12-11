package awsapiportal


// Three-mode content: write with either Overrides or None;
//
// the service populates ApiUrl, OperationName and Body on Read.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var none interface{}
//
//   displayContentProperty := &DisplayContentProperty{
//   	ApiUrl: jsii.String("apiUrl"),
//   	Body: jsii.String("body"),
//   	None: none,
//   	OperationName: jsii.String("operationName"),
//   	Overrides: &DisplayContentOverridesProperty{
//   		ApiUrl: jsii.String("apiUrl"),
//   		Body: jsii.String("body"),
//   		OperationName: jsii.String("operationName"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-productapipage-displaycontent.html
//
type CfnProductApiPagePropsMixin_DisplayContentProperty struct {
	// Service-rendered API URL.
	//
	// Read-only.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-productapipage-displaycontent.html#cfn-apiportal-productapipage-displaycontent-apiurl
	//
	ApiUrl *string `field:"optional" json:"apiUrl" yaml:"apiUrl"`
	// Service-rendered documentation body.
	//
	// Read-only.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-productapipage-displaycontent.html#cfn-apiportal-productapipage-displaycontent-body
	//
	Body *string `field:"optional" json:"body" yaml:"body"`
	// Marker selecting the default service-rendered content with no overrides.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-productapipage-displaycontent.html#cfn-apiportal-productapipage-displaycontent-none
	//
	None interface{} `field:"optional" json:"none" yaml:"none"`
	// Service-rendered operation name.
	//
	// Read-only.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-productapipage-displaycontent.html#cfn-apiportal-productapipage-displaycontent-operationname
	//
	OperationName *string `field:"optional" json:"operationName" yaml:"operationName"`
	// Customer-supplied overrides for the service-rendered API documentation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-productapipage-displaycontent.html#cfn-apiportal-productapipage-displaycontent-overrides
	//
	Overrides interface{} `field:"optional" json:"overrides" yaml:"overrides"`
}

