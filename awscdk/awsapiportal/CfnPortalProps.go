package awsapiportal

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnPortal`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var none interface{}
//
//   cfnPortalProps := &CfnPortalProps{
//   	Authorization: &AuthorizationProperty{
//   		AuthorizationConfig: &AuthorizationConfigProperty{
//   			CognitoConfig: &CognitoConfigProperty{
//   				AppClientId: jsii.String("appClientId"),
//   				UserPoolArn: jsii.String("userPoolArn"),
//   				UserPoolDomain: jsii.String("userPoolDomain"),
//   			},
//   			None: none,
//   		},
//   		FineGrainedAccessControl: jsii.String("fineGrainedAccessControl"),
//   	},
//   	EndpointConfiguration: &EndpointConfigurationProperty{
//   		AcmManaged: &ACMManagedProperty{
//   			CertificateArn: jsii.String("certificateArn"),
//   			DomainName: jsii.String("domainName"),
//   		},
//   		CertificateArn: jsii.String("certificateArn"),
//   		DomainName: jsii.String("domainName"),
//   		None: none,
//   		PortalDefaultDomainName: jsii.String("portalDefaultDomainName"),
//   		PortalDomainHostedZoneId: jsii.String("portalDomainHostedZoneId"),
//   	},
//   	PortalContent: &PortalContentProperty{
//   		DisplayName: jsii.String("displayName"),
//   		Theme: &PortalThemeProperty{
//   			CustomColors: &CustomColorsProperty{
//   				AccentColor: jsii.String("accentColor"),
//   				BackgroundColor: jsii.String("backgroundColor"),
//   				ErrorValidationColor: jsii.String("errorValidationColor"),
//   				HeaderColor: jsii.String("headerColor"),
//   				NavigationColor: jsii.String("navigationColor"),
//   				TextColor: jsii.String("textColor"),
//   			},
//
//   			// the properties below are optional
//   			LogoUploadedAt: jsii.String("logoUploadedAt"),
//   		},
//
//   		// the properties below are optional
//   		Description: jsii.String("description"),
//   	},
//
//   	// the properties below are optional
//   	IncludedProductArns: &[]*string{
//   		jsii.String("includedProductArns"),
//   	},
//   	LogoUri: jsii.String("logoUri"),
//   	RumAppMonitorName: jsii.String("rumAppMonitorName"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-portal.html
//
type CfnPortalProps struct {
	// Represents an authorization configuration for a portal.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-portal.html#cfn-apiportal-portal-authorization
	//
	Authorization interface{} `field:"required" json:"authorization" yaml:"authorization"`
	// Represents an endpoint configuration for a portal.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-portal.html#cfn-apiportal-portal-endpointconfiguration
	//
	EndpointConfiguration interface{} `field:"required" json:"endpointConfiguration" yaml:"endpointConfiguration"`
	// Contains the content that is visible to portal consumers including the themes, display names, and description.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-portal.html#cfn-apiportal-portal-portalcontent
	//
	PortalContent interface{} `field:"required" json:"portalContent" yaml:"portalContent"`
	// The ARNs of the products included in the portal.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-portal.html#cfn-apiportal-portal-includedproductarns
	//
	IncludedProductArns *[]*string `field:"optional" json:"includedProductArns" yaml:"includedProductArns"`
	// The logo URI.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-portal.html#cfn-apiportal-portal-logouri
	//
	LogoUri *string `field:"optional" json:"logoUri" yaml:"logoUri"`
	// The name of the Amazon CloudWatch RUM app monitor.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-portal.html#cfn-apiportal-portal-rumappmonitorname
	//
	RumAppMonitorName *string `field:"optional" json:"rumAppMonitorName" yaml:"rumAppMonitorName"`
	// The tags associated with a portal.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-apiportal-portal.html#cfn-apiportal-portal-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

