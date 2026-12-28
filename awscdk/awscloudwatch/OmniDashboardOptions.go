package awscloudwatch


// Options for a CloudWatch Omni dashboard in a given space.
//
// Example:
//   var space ISpace
//
//
//   space.AddOmniDashboard(jsii.String("Overview"), &OmniDashboardOptions{
//   	OmniDashboardName: jsii.String("overview"),
//   	Body: cloudwatch.OmniDashboardBody_FromString(jsii.String("{\"panels\":[]}")),
//   })
//
type OmniDashboardOptions struct {
	// The body of the dashboard.
	//
	// Updatable in place.
	Body OmniDashboardBody `field:"required" json:"body" yaml:"body"`
	// The name of the dashboard, 1 to 256 letters, digits and the characters `_.@~()-`.
	//
	// Updatable in place.
	OmniDashboardName *string `field:"required" json:"omniDashboardName" yaml:"omniDashboardName"`
	// A description of the dashboard, 1 to 1,024 characters.
	//
	// Updatable in place. Removing it leaves the previous description on the dashboard.
	// Default: - no description.
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// Tags for the dashboard.
	//
	// Updatable in place.
	// Default: - no tags.
	//
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
}

