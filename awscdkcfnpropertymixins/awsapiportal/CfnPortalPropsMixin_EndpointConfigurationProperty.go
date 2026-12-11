package awsapiportal


// Represents an endpoint configuration for a portal.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   var none interface{}
//
//   endpointConfigurationProperty := &EndpointConfigurationProperty{
//   	AcmManaged: &ACMManagedProperty{
//   		CertificateArn: jsii.String("certificateArn"),
//   		DomainName: jsii.String("domainName"),
//   	},
//   	CertificateArn: jsii.String("certificateArn"),
//   	DomainName: jsii.String("domainName"),
//   	None: none,
//   	PortalDefaultDomainName: jsii.String("portalDefaultDomainName"),
//   	PortalDomainHostedZoneId: jsii.String("portalDomainHostedZoneId"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-portal-endpointconfiguration.html
//
type CfnPortalPropsMixin_EndpointConfigurationProperty struct {
	// Represents a domain name and certificate for a portal.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-portal-endpointconfiguration.html#cfn-apiportal-portal-endpointconfiguration-acmmanaged
	//
	AcmManaged interface{} `field:"optional" json:"acmManaged" yaml:"acmManaged"`
	// The ARN of the ACM certificate.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-portal-endpointconfiguration.html#cfn-apiportal-portal-endpointconfiguration-certificatearn
	//
	CertificateArn *string `field:"optional" json:"certificateArn" yaml:"certificateArn"`
	// The domain name.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-portal-endpointconfiguration.html#cfn-apiportal-portal-endpointconfiguration-domainname
	//
	DomainName *string `field:"optional" json:"domainName" yaml:"domainName"`
	// Provide no authorization for your portal.
	//
	// This makes your portal publicly accessible on the web.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-portal-endpointconfiguration.html#cfn-apiportal-portal-endpointconfiguration-none
	//
	None interface{} `field:"optional" json:"none" yaml:"none"`
	// The portal default domain name.
	//
	// Generated and managed by API Portal.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-portal-endpointconfiguration.html#cfn-apiportal-portal-endpointconfiguration-portaldefaultdomainname
	//
	PortalDefaultDomainName *string `field:"optional" json:"portalDefaultDomainName" yaml:"portalDefaultDomainName"`
	// The portal domain hosted zone identifier.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-portal-endpointconfiguration.html#cfn-apiportal-portal-endpointconfiguration-portaldomainhostedzoneid
	//
	PortalDomainHostedZoneId *string `field:"optional" json:"portalDomainHostedZoneId" yaml:"portalDomainHostedZoneId"`
}

