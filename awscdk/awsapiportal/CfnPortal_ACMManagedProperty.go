package awsapiportal


// Represents a domain name and certificate for a portal.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   aCMManagedProperty := &ACMManagedProperty{
//   	CertificateArn: jsii.String("certificateArn"),
//   	DomainName: jsii.String("domainName"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-portal-acmmanaged.html
//
type CfnPortal_ACMManagedProperty struct {
	// The certificate ARN.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-portal-acmmanaged.html#cfn-apiportal-portal-acmmanaged-certificatearn
	//
	CertificateArn *string `field:"required" json:"certificateArn" yaml:"certificateArn"`
	// The domain name.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-portal-acmmanaged.html#cfn-apiportal-portal-acmmanaged-domainname
	//
	DomainName *string `field:"required" json:"domainName" yaml:"domainName"`
}

