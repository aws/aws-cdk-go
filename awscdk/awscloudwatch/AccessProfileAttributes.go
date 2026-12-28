package awscloudwatch

import (
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawscloudwatch"
)

// Attributes for referencing an existing access profile.
//
// Example:
//   var space ISpace
//
//
//   profile := cloudwatch.AccessProfile_FromAccessProfileAttributes(this, jsii.String("Profile"), &AccessProfileAttributes{
//   	Space: Space,
//   	AccessProfileId: jsii.String("cw-ap-123456789012-use1-readers-a1b2c3d4"),
//   })
//   profile.AddAccessGrant(jsii.String("View"), &AccessProfileGrantOptions{
//   	Permission: cloudwatch.AccessGrantPermission_READ(),
//   })
//
type AccessProfileAttributes struct {
	// The ID of the access profile.
	AccessProfileId *string `field:"required" json:"accessProfileId" yaml:"accessProfileId"`
	// The space that the access profile belongs to.
	Space interfacesawscloudwatch.ISpaceRef `field:"required" json:"space" yaml:"space"`
}

