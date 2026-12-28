package awscloudwatch

import (
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawscloudwatch"
)

// Properties for a CloudWatch Omni access profile.
//
// Example:
//   var space Space
//
//
//   profile := cloudwatch.NewAccessProfile(this, jsii.String("ReadersProfile"), &AccessProfileProps{
//   	Space: Space,
//   	AccessProfileName: jsii.String("readers"),
//   	Description: jsii.String("Read-only access profile for the service space."),
//   })
//
type AccessProfileProps struct {
	// The name of the access profile, 1 to 256 letters, digits, spaces and the characters `_.:/=+@-`.
	//
	// Updatable in place.
	AccessProfileName *string `field:"required" json:"accessProfileName" yaml:"accessProfileName"`
	// The space that the access profile belongs to.
	//
	// Create-only. A change to it replaces the profile.
	Space interfacesawscloudwatch.ISpaceRef `field:"required" json:"space" yaml:"space"`
	// A description of the access profile, up to 1,024 characters.
	//
	// Updatable in place. Removing it leaves the previous description on the profile.
	// Default: - no description.
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// Up to 50 tags for the access profile.
	//
	// Updatable in place.
	// Default: - no tags.
	//
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
}

