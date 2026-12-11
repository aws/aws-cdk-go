package awscloudwatch


// A service target reached over HTTPS.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   httpsEndpointDefinitionProperty := &HttpsEndpointDefinitionProperty{
//   	BaseUrl: jsii.String("baseUrl"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-experiment-httpsendpointdefinition.html
//
type CfnExperimentPropsMixin_HttpsEndpointDefinitionProperty struct {
	// The base URL of the service.
	//
	// Must use https:// and cannot include userinfo, a query, or a fragment.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudwatch-experiment-httpsendpointdefinition.html#cfn-cloudwatch-experiment-httpsendpointdefinition-baseurl
	//
	BaseUrl *string `field:"optional" json:"baseUrl" yaml:"baseUrl"`
}

