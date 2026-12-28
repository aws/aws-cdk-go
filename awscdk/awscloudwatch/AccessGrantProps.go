package awscloudwatch

import (
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawscloudwatch"
)

// Properties for a CloudWatch Omni access grant.
//
// Example:
//   var space Space
//   var sre IRole
//
//
//   // Lists and opens only the dashboards tagged Team=sre
//   cloudwatch.NewAccessGrant(this, jsii.String("SreDashboards"), &AccessGrantProps{
//   	Space: Space,
//   	Principal: cloudwatch.AccessGrantPrincipal_IamRole(sre),
//   	Permission: cloudwatch.AccessGrantPermission_Custom([]ScopedAction{
//   		&ScopedAction{
//   			Actions: &[]*string{
//   				jsii.String("cloudwatch:ListOmniDashboards"),
//   				jsii.String("cloudwatch:GetOmniDashboard"),
//   			},
//   			Resources: &[]ResourceScope{
//   				&ResourceScope{
//   					ResourceType: cloudwatch.ScopedResourceType_OMNI_DASHBOARD(),
//   					Tags: map[string]*string{
//   						"Team": jsii.String("sre"),
//   					},
//   				},
//   			},
//   		},
//   	}),
//   })
//
type AccessGrantProps struct {
	// What the principal can do in the space.
	//
	// Create-only. A change to it replaces the grant.
	Permission AccessGrantPermission `field:"required" json:"permission" yaml:"permission"`
	// The name of the access grant, 1 to 64 letters, digits, `_` and `-`.
	//
	// Create-only. A change to it replaces the grant.
	// Default: - a name generated from the construct path.
	//
	AccessGrantName *string `field:"optional" json:"accessGrantName" yaml:"accessGrantName"`
	// The domain of the space.
	//
	// Needed only when the space does not carry its domain ID, for example a space from
	// `Space.fromSpaceArn()`. When the space carries one, that ID is used.
	// Default: - the domain ID of the space.
	//
	Domain DomainIdentifier `field:"optional" json:"domain" yaml:"domain"`
	// Up to 50 tags for the access grant.
	//
	// Create-only. A change to them, including one made with `Tags.of()`, replaces the grant.
	// Default: - no tags.
	//
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// Who receives access.
	//
	// Create-only. A change to it replaces the grant.
	Principal AccessGrantPrincipal `field:"required" json:"principal" yaml:"principal"`
	// The space that the grant gives access to.
	//
	// The grant needs the ID of the space's domain, which a `Space` or `CfnSpace` of the app and a
	// space referenced with `Space.fromSpaceAttributes({ domainId })` carry. A space referenced with
	// `Space.fromSpaceArn()` does not.
	//
	// Create-only. A change to it replaces the grant.
	Space interfacesawscloudwatch.ISpaceRef `field:"required" json:"space" yaml:"space"`
}

