package interfacesawsconnectcampaignsv2


// A reference to a InstanceOnboarding resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   instanceOnboardingReference := &InstanceOnboardingReference{
//   	ConnectInstanceId: jsii.String("connectInstanceId"),
//   }
//
type InstanceOnboardingReference struct {
	// The ConnectInstanceId of the InstanceOnboarding resource.
	ConnectInstanceId *string `field:"required" json:"connectInstanceId" yaml:"connectInstanceId"`
}

