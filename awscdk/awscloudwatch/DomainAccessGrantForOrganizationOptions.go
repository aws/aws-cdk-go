package awscloudwatch


// The properties of a CloudWatch Omni organization access grant other than its domain, for `DomainForOrganization.addAccessGrant()`.
//
// Example:
//   orgDomain := cloudwatch.NewDomainForOrganization(this, jsii.String("OrgDomain"), &DomainForOrganizationProps{
//   	DomainName: jsii.String("org-observability"),
//   	IdentityProviders: &[]IdentityProvider{
//   		cloudwatch.IdentityProvider_IDC(),
//   	},
//   	IdentityCenterInstance: cloudwatch.IdentityCenterInstance_FromInstanceArn(jsii.String("arn:aws:sso:::instance/ssoins-1a2b3c4d5e6f7a8b")),
//   })
//
//   orgDomain.addAccessGrant(jsii.String("PlatformAdmins"), &DomainAccessGrantForOrganizationOptions{
//   	AccessGrantName: jsii.String("platform-admins"),
//   	Principal: cloudwatch.DomainAccessGrantForOrganizationPrincipal_IdentityCenterGroup(jsii.String("a1b2c3d4-e5f6-7a8b-9c0d-e1f2a3b4c5d6")),
//   })
//
type DomainAccessGrantForOrganizationOptions struct {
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
}

