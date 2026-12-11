package awselasticloadbalancingproxy


// Properties for defining a `CfnCertificateAssociation`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnCertificateAssociationProps := &CfnCertificateAssociationProps{
//   	CertificateArn: jsii.String("certificateArn"),
//   	ProxyArn: jsii.String("proxyArn"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-elasticloadbalancingproxy-certificateassociation.html
//
type CfnCertificateAssociationProps struct {
	// The ARN of the ACM certificate to associate with the proxy.
	//
	// The certificate must be in the same account and Region as the proxy. A certificate from another account fails as not found.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-elasticloadbalancingproxy-certificateassociation.html#cfn-elasticloadbalancingproxy-certificateassociation-certificatearn
	//
	CertificateArn *string `field:"required" json:"certificateArn" yaml:"certificateArn"`
	// The ARN of the proxy to associate the certificate with.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-elasticloadbalancingproxy-certificateassociation.html#cfn-elasticloadbalancingproxy-certificateassociation-proxyarn
	//
	ProxyArn *string `field:"required" json:"proxyArn" yaml:"proxyArn"`
}

