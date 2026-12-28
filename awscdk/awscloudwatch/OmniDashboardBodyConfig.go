package awscloudwatch


// The result of binding an `OmniDashboardBody`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   omniDashboardBodyConfig := &OmniDashboardBodyConfig{
//   	Json: jsii.String("json"),
//   }
//
type OmniDashboardBodyConfig struct {
	// The dashboard body as a JSON string.
	//
	// May contain tokens.
	Json *string `field:"required" json:"json" yaml:"json"`
}

