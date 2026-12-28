package awscloudwatch


// Options for an IAM Identity Center user principal.
//
// Give a user ID, attributes, or both.
//
// Example:
//   var space Space
//
//
//   // Every active Identity Center user in the SRE department gets Viewer access
//   cloudwatch.NewAccessGrant(this, jsii.String("SreDepartmentView"), &AccessGrantProps{
//   	Space: Space,
//   	Principal: cloudwatch.AccessGrantPrincipal_IdentityCenterUser(&IdentityCenterUserPrincipalOptions{
//   		Attributes: map[string]*string{
//   			"enterprise.department": jsii.String("sre"),
//   			"active": jsii.String("true"),
//   		},
//   	}),
//   	Permission: cloudwatch.AccessGrantPermission_READ(),
//   })
//
type IdentityCenterUserPrincipalOptions struct {
	// Up to 10 user attributes that a user must all match, for example `{ email: 'jane@example.com' }`.
	//
	// The keys are `userName`, `active`, `userStatus`, `displayName`, `email`, `name.givenName`,
	// `name.familyName`, `enterprise.department`, `enterprise.division`, `enterprise.organization`,
	// `enterprise.costCenter` and `enterprise.employeeNumber`. The value of `active` is `true` or `false`.
	// Default: - the user is selected by ID only.
	//
	Attributes *map[string]*string `field:"optional" json:"attributes" yaml:"attributes"`
	// The Identity Store ID of the user, a UUID.
	// Default: - the user is selected by attributes only.
	//
	UserId *string `field:"optional" json:"userId" yaml:"userId"`
}

