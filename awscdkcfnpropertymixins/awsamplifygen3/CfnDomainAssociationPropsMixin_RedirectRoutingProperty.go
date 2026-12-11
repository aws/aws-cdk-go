package awsamplifygen3


// Redirects requests for the domain to a URL.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   redirectRoutingProperty := &RedirectRoutingProperty{
//   	StatusCode: jsii.String("statusCode"),
//   	TargetUrl: jsii.String("targetUrl"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-domainassociation-redirectrouting.html
//
type CfnDomainAssociationPropsMixin_RedirectRoutingProperty struct {
	// The HTTP status code of the redirect.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-domainassociation-redirectrouting.html#cfn-amplifygen3-domainassociation-redirectrouting-statuscode
	//
	StatusCode *string `field:"optional" json:"statusCode" yaml:"statusCode"`
	// The URL to redirect to.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-domainassociation-redirectrouting.html#cfn-amplifygen3-domainassociation-redirectrouting-targeturl
	//
	TargetUrl *string `field:"optional" json:"targetUrl" yaml:"targetUrl"`
}

