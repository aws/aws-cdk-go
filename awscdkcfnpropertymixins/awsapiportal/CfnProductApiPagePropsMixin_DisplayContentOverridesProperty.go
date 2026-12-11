package awsapiportal


// Customer-supplied overrides for the service-rendered API documentation.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   displayContentOverridesProperty := &DisplayContentOverridesProperty{
//   	ApiUrl: jsii.String("apiUrl"),
//   	Body: jsii.String("body"),
//   	OperationName: jsii.String("operationName"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-productapipage-displaycontentoverrides.html
//
type CfnProductApiPagePropsMixin_DisplayContentOverridesProperty struct {
	// Override for the API URL.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-productapipage-displaycontentoverrides.html#cfn-apiportal-productapipage-displaycontentoverrides-apiurl
	//
	ApiUrl *string `field:"optional" json:"apiUrl" yaml:"apiUrl"`
	// Override for the documentation body.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-productapipage-displaycontentoverrides.html#cfn-apiportal-productapipage-displaycontentoverrides-body
	//
	Body *string `field:"optional" json:"body" yaml:"body"`
	// Override for the operation name.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-productapipage-displaycontentoverrides.html#cfn-apiportal-productapipage-displaycontentoverrides-operationname
	//
	OperationName *string `field:"optional" json:"operationName" yaml:"operationName"`
}

