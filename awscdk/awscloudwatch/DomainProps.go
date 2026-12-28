package awscloudwatch

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for a CloudWatch Omni domain.
//
// Example:
//   domain := cloudwatch.NewDomain(this, jsii.String("Domain"), &DomainProps{
//   	DomainName: jsii.String("observability"),
//   	IdentityProviders: &[]IdentityProvider{
//   		cloudwatch.IdentityProvider_IAM(),
//   	},
//   	Tags: map[string]*string{
//   		"Team": jsii.String("observability"),
//   	},
//   })
//
//   // The ID-based URL of the domain
//   awscdk.NewCfnOutput(this, jsii.String("DomainUrl"), &CfnOutputProps{
//   	Value: domain.DomainEndpointUrl,
//   })
//
type DomainProps struct {
	// The name of the domain, 3 to 63 lowercase letters, digits and single hyphens.
	//
	// Users can also reach the domain at `https://<domain-name>.cloudwatch-omni.global.app.aws`.
	// Updatable in place.
	DomainName *string `field:"required" json:"domainName" yaml:"domainName"`
	// How users sign in to the domain. One or two providers.
	//
	// A list that includes `IdentityProvider.IDC` requires `identityCenterInstance`.
	IdentityProviders *[]IdentityProvider `field:"required" json:"identityProviders" yaml:"identityProviders"`
	// The IAM Identity Center instance users sign in through.
	//
	// Required when `identityProviders` includes `IdentityProvider.IDC`. Without `IdentityProvider.IDC`, users
	// cannot sign in through the instance, and synthesis adds a warning.
	// Default: - no Identity Center instance.
	//
	IdentityCenterInstance IdentityCenterInstance `field:"optional" json:"identityCenterInstance" yaml:"identityCenterInstance"`
	// What happens to the domain when it is removed from the stack or replaced.
	// Default: RemovalPolicy.RETAIN
	//
	RemovalPolicy awscdk.RemovalPolicy `field:"optional" json:"removalPolicy" yaml:"removalPolicy"`
	// Tags for the domain.
	//
	// Updatable in place.
	// Default: - no tags.
	//
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
}

