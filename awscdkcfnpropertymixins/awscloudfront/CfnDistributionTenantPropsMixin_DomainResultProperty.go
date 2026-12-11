package awscloudfront


// The details about the domain result.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   domainResultProperty := &DomainResultProperty{
//   	Domain: jsii.String("domain"),
//   	ServeOn: jsii.String("serveOn"),
//   	Status: jsii.String("status"),
//   	StatusReason: jsii.String("statusReason"),
//   	StatusReasonCode: jsii.String("statusReasonCode"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudfront-distributiontenant-domainresult.html
//
type CfnDistributionTenantPropsMixin_DomainResultProperty struct {
	// The specified domain.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudfront-distributiontenant-domainresult.html#cfn-cloudfront-distributiontenant-domainresult-domain
	//
	Domain *string `field:"optional" json:"domain" yaml:"domain"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudfront-distributiontenant-domainresult.html#cfn-cloudfront-distributiontenant-domainresult-serveon
	//
	ServeOn *string `field:"optional" json:"serveOn" yaml:"serveOn"`
	// Whether the domain is active or inactive.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudfront-distributiontenant-domainresult.html#cfn-cloudfront-distributiontenant-domainresult-status
	//
	Status *string `field:"optional" json:"status" yaml:"status"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudfront-distributiontenant-domainresult.html#cfn-cloudfront-distributiontenant-domainresult-statusreason
	//
	StatusReason *string `field:"optional" json:"statusReason" yaml:"statusReason"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudfront-distributiontenant-domainresult.html#cfn-cloudfront-distributiontenant-domainresult-statusreasoncode
	//
	StatusReasonCode *string `field:"optional" json:"statusReasonCode" yaml:"statusReasonCode"`
}

