package awscloudwatch


// Options for `Space.addAccessGrant()`: the common options plus the principal.
//
// Example:
//   var space Space
//   var operators IRole
//
//
//   space.addAccessGrant(jsii.String("OperatorsAdmin"), &AccessGrantOptions{
//   	Principal: cloudwatch.AccessGrantPrincipal_IamRole(operators),
//   	Permission: cloudwatch.AccessGrantPermission_SPACE_ADMIN(),
//   })
//
type AccessGrantOptions struct {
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
}

