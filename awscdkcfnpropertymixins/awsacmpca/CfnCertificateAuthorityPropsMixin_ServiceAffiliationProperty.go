package awsacmpca


// The service affiliation of a service-affiliated certificate authority.
//
// A service-affiliated certificate authority issues certificates only for the single AWS service named by its affiliation, and requires UsageMode to be set to SERVICE_AFFILIATED at creation. A certificate authority whose affiliation requires multiple Regions (for example, IAM_WORKLOAD_IDENTITY) is created as a multi-Region primary; its Region replicas are created and managed outside CloudFormation, and while any replica exists the certificate authority cannot be deleted, so stack deletion fails until every replica is removed.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   serviceAffiliationProperty := &ServiceAffiliationProperty{
//   	ServiceAffiliationCode: jsii.String("serviceAffiliationCode"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-acmpca-certificateauthority-serviceaffiliation.html
//
type CfnCertificateAuthorityPropsMixin_ServiceAffiliationProperty struct {
	// The token that names the single AWS service permitted to issue from the CA.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-acmpca-certificateauthority-serviceaffiliation.html#cfn-acmpca-certificateauthority-serviceaffiliation-serviceaffiliationcode
	//
	ServiceAffiliationCode *string `field:"optional" json:"serviceAffiliationCode" yaml:"serviceAffiliationCode"`
}

