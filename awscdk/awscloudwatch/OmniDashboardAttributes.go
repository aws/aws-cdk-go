package awscloudwatch

import (
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawscloudwatch"
)

// Attributes for referencing an existing dashboard.
//
// Example:
//   var space ISpace
//
//
//   dashboard := cloudwatch.OmniDashboard_FromOmniDashboardAttributes(this, jsii.String("Existing"), &OmniDashboardAttributes{
//   	Space: Space,
//   	OmniDashboardId: jsii.String("c3d4e5f6-7a8b-4c9d-8e0f-1a2b3c4d5e6f"),
//   })
//
type OmniDashboardAttributes struct {
	// The ID of the dashboard.
	OmniDashboardId *string `field:"required" json:"omniDashboardId" yaml:"omniDashboardId"`
	// The space that contains the dashboard.
	Space interfacesawscloudwatch.ISpaceRef `field:"required" json:"space" yaml:"space"`
}

