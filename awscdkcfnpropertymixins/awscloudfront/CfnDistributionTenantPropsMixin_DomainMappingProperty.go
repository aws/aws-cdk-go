package awscloudfront


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   domainMappingProperty := &DomainMappingProperty{
//   	Domain: jsii.String("domain"),
//   	ServeOn: jsii.String("serveOn"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudfront-distributiontenant-domainmapping.html
//
type CfnDistributionTenantPropsMixin_DomainMappingProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudfront-distributiontenant-domainmapping.html#cfn-cloudfront-distributiontenant-domainmapping-domain
	//
	Domain *string `field:"optional" json:"domain" yaml:"domain"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudfront-distributiontenant-domainmapping.html#cfn-cloudfront-distributiontenant-domainmapping-serveon
	//
	ServeOn *string `field:"optional" json:"serveOn" yaml:"serveOn"`
}

