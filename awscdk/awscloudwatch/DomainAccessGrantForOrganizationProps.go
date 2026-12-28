package awscloudwatch

import (
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawscloudwatch"
)

// Properties for a CloudWatch Omni organization access grant.
//
// Example:
//   var orgDomain DomainForOrganization
//   var platformAdmins IRole
//
//
//   cloudwatch.NewDomainAccessGrantForOrganization(this, jsii.String("PlatformAdmins"), &DomainAccessGrantForOrganizationProps{
//   	Domain: orgDomain,
//   	Principal: cloudwatch.DomainAccessGrantForOrganizationPrincipal_IamRole(platformAdmins),
//   })
//
type DomainAccessGrantForOrganizationProps struct {
	// Who receives administrative access to the organization domain.
	//
	// Create-only. A change to it replaces the grant.
	Principal DomainAccessGrantForOrganizationPrincipal `field:"required" json:"principal" yaml:"principal"`
	// The name of the organization access grant, 1 to 64 letters, digits, `_` and `-`.
	//
	// Create-only. A change to it replaces the grant.
	// Default: - a name generated from the construct path.
	//
	AccessGrantName *string `field:"optional" json:"accessGrantName" yaml:"accessGrantName"`
	// Up to 50 tags for the organization access grant.
	//
	// Create-only. A change to them, including one made with `Tags.of()`, replaces the grant.
	// Default: - no tags.
	//
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// The organization domain that the grant gives administrative access to.
	//
	// Create-only. A change to it replaces the grant.
	Domain interfacesawscloudwatch.IDomainForOrganizationRef `field:"required" json:"domain" yaml:"domain"`
}

