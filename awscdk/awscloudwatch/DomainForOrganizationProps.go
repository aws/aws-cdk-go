package awscloudwatch

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawsiam"
)

// Properties for a CloudWatch Omni organization domain.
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
type DomainForOrganizationProps struct {
	// The name of the organization domain, 3 to 63 lowercase letters, digits and single hyphens.
	//
	// The name must be unique across all CloudWatch domains. Names that start with `aws-`, `amazon-`,
	// `cloudwatch-` or `omni-` are reserved.
	//
	// Users can also reach the domain at `https://<domain-name>.cloudwatch-omni.global.app.aws`.
	// Updatable in place.
	DomainName *string `field:"required" json:"domainName" yaml:"domainName"`
	// How users sign in to the organization domain. One or two providers.
	//
	// A list that includes `IdentityProvider.IDC` requires `identityCenterInstance`.
	IdentityProviders *[]IdentityProvider `field:"required" json:"identityProviders" yaml:"identityProviders"`
	// The role that CloudWatch Omni assumes to manage the organization domain.
	//
	// Create-only. A change to it, including between the default role and a supplied one, fails the
	// deployment, because the replacement domain is created before the old one is deleted and an
	// organization has at most one organization domain.
	// Default: - a role that trusts `cloudwatch.amazonaws.com` for this account's organization domains,
	// with the AWS managed policy `CloudWatchOmniDomainAccessPolicy`. The role has the removal policy
	// of the organization domain.
	//
	DomainAccessRole interfacesawsiam.IRoleRef `field:"optional" json:"domainAccessRole" yaml:"domainAccessRole"`
	// The IAM Identity Center instance users sign in through.
	//
	// Required when `identityProviders` includes `IdentityProvider.IDC`. Without `IdentityProvider.IDC`, users
	// cannot sign in through the instance, and synthesis adds a warning.
	// Default: - no Identity Center instance.
	//
	IdentityCenterInstance IdentityCenterInstance `field:"optional" json:"identityCenterInstance" yaml:"identityCenterInstance"`
	// What happens to the organization domain when it is removed from the stack or replaced.
	// Default: RemovalPolicy.RETAIN
	//
	RemovalPolicy awscdk.RemovalPolicy `field:"optional" json:"removalPolicy" yaml:"removalPolicy"`
	// Tags for the organization domain.
	//
	// Updatable in place.
	// Default: - no tags.
	//
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
}

